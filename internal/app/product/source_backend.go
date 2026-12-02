package product

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/hashicorp/go-plugin"
	core "github.com/moeilijk/hwinfo-streamdeck/internal/app/streamdeckplugin"
	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

// The product-specific side of the sensor sources (see source_backend.go).
//
// One bridge process reads HWiNFO's shared memory and serves every source
// from it: the local machine (the primary source, "") and the remote
// machines HWiNFO monitors itself. Restarting it restarts all sources at
// once.

// bridgeBackend holds the HWiNFO bridge process and its gRPC client.
type bridgeBackend struct {
	mu  sync.RWMutex
	c   *plugin.Client
	hw  hwsensorsservice.HardwareService
	peg core.ProcessExitGroup

	startOnce sync.Once
	stopOnce  sync.Once
	stop      chan struct{}
}

func newBridgeBackend() *bridgeBackend {
	return &bridgeBackend{stop: make(chan struct{})}
}

// bridgeBinaryName returns the sensor bridge binary. Windows runs the real
// HWiNFO shared-memory bridge; other platforms exist only for the test
// harness, which ships a mock bridge serving the same gRPC interface.
func bridgeBinaryName() string {
	if runtime.GOOS == "windows" {
		return "./hwinfo-bridge.exe"
	}
	return "./mock-bridge"
}

// Start runs the watchdog: it starts the bridge, and starts it again within
// a second whenever it is not running or has exited.
func (b *bridgeBackend) Start() error {
	b.startOnce.Do(func() {
		go b.watch()
	})
	return nil
}

func (b *bridgeBackend) watch() {
	for {
		b.mu.RLock()
		needsStart := b.hw == nil
		needsRestart := !needsStart && b.c != nil && b.c.Exited()
		b.mu.RUnlock()

		if needsStart || needsRestart {
			if err := b.startClient(); err != nil {
				log.Printf("startBridgeClient failed: %v\n", err)
			}
		}
		select {
		case <-b.stop:
			return
		case <-time.After(time.Second):
		}
	}
}

// Stop ends the watchdog and the bridge process.
func (b *bridgeBackend) Stop() {
	b.stopOnce.Do(func() {
		if b.stop != nil {
			close(b.stop)
		}
	})
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.c != nil {
		b.c.Kill()
	}
	if b.peg != nil {
		_ = b.peg.Dispose()
	}
}

func (b *bridgeBackend) startClient() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.startClientLocked()
}

// startClientLocked starts the sensor bridge. Caller holds b.mu.
func (b *bridgeBackend) startClientLocked() error {
	cmd := exec.Command(bridgeBinaryName())

	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig:  hwsensorsservice.Handshake,
		Plugins:          hwsensorsservice.PluginMap,
		Cmd:              cmd,
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolGRPC},
		AutoMTLS:         true,
	})

	rpcClient, err := client.Client()
	if err != nil {
		return err
	}

	g, err := core.NewProcessExitGroup()
	if err == nil {
		if core.AttachProcessToJob(g, cmd.Process) == nil {
			b.peg = g
		}
	}

	raw, err := rpcClient.Dispense(hwsensorsservice.PluginKey)
	if err != nil {
		return err
	}

	b.c = client
	b.hw = raw.(hwsensorsservice.HardwareService)
	return nil
}

// Restart kills and restarts the bridge. It serves every source, so all of
// them restart, whatever sourceID asks for.
func (b *bridgeBackend) Restart(string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.c != nil {
		b.c.Kill()
	}
	_ = b.startClientLocked()
}

func (b *bridgeBackend) service() (hwsensorsservice.HardwareService, error) {
	b.mu.RLock()
	hw := b.hw
	b.mu.RUnlock()
	if hw == nil {
		return nil, fmt.Errorf("HWiNFO bridge not ready")
	}
	return hw, nil
}

// Sources lists the sources the bridge reports. The bridge lists the local
// machine only once its shared memory has been read; until then it is listed
// here as not available, without a poll time.
func (b *bridgeBackend) Sources(timeout time.Duration) ([]hwsensorsservice.Source, error) {
	hw, err := b.service()
	if err != nil {
		return nil, err
	}
	sources, err := core.WithTimeout(timeout, "sources", hw.Sources)
	if err != nil {
		return nil, err
	}
	for _, s := range sources {
		if s.ID() == hwsensorsservice.LocalSourceID {
			return sources, nil
		}
	}
	return append([]hwsensorsservice.Source{absentLocalSource{}}, sources...), nil
}

// Sensors lists the sensors of all sources. The bridge answers for all of
// them at once.
func (b *bridgeBackend) Sensors(timeout time.Duration) ([]hwsensorsservice.Sensor, error) {
	hw, err := b.service()
	if err != nil {
		return nil, err
	}
	return core.WithTimeout(timeout, "sensors", hw.Sensors)
}

// Readings returns the readings of one sensor; the bridge takes the full,
// source-qualified UID.
func (b *bridgeBackend) Readings(uid string, timeout time.Duration) ([]hwsensorsservice.Reading, error) {
	hw, err := b.service()
	if err != nil {
		return nil, err
	}
	return core.WithTimeout(timeout, "readings", func() ([]hwsensorsservice.Reading, error) {
		return hw.ReadingsForSensorID(uid)
	})
}

// absentLocalSource stands in for the local machine before the bridge has
// read its shared memory.
type absentLocalSource struct{}

func (absentLocalSource) ID() string { return hwsensorsservice.LocalSourceID }
func (absentLocalSource) Name() string {
	return hwsensorsservice.SourceDisplayName(hwsensorsservice.LocalSourceID)
}
func (absentLocalSource) PollTime() uint64          { return 0 }
func (absentLocalSource) Available() bool           { return false }
func (absentLocalSource) PollPeriod() time.Duration { return 0 }
