//go:build !coreonly

package streamdeckplugin

import (
	"testing"
	"time"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

// Tests of the HWiNFO source backend (source_backend_hwinfo.go).

// Until the bridge has read the local shared memory it lists no local
// source; the backend lists it as not available, so the list always holds
// the primary source and a plain UID is judged unavailable, not absent.
func TestBridgeBackendListsTheLocalSourceBeforeItIsRead(t *testing.T) {
	now := uint64(time.Now().UnixNano())
	b := &bridgeBackend{hw: stubHardwareService{sources: []hwsensorsservice.Source{
		stubSource{id: "remote0", pollTime: now, available: true},
	}}}
	sources, err := b.Sources(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 2 || sources[0].ID() != hwsensorsservice.LocalSourceID || sources[0].Available() || sources[0].PollTime() != 0 {
		t.Fatalf("sources = %v, want the local source first, not available, without a poll time", sources)
	}

	p := &Plugin{backend: b}
	if _, fresh := p.freshPollTimeForUID("/cpu"); fresh {
		t.Error("a local source that was never read must not be fresh")
	}
	if _, fresh := p.freshPollTimeForUID("remote0::/cpu"); !fresh {
		t.Error("the remote source must stay usable")
	}
}

// Without a bridge the backend reports that no source is available at all.
func TestBridgeBackendWithoutBridge(t *testing.T) {
	b := newBridgeBackend()
	if _, err := b.Sources(time.Second); err == nil {
		t.Error("Sources without a bridge: want error")
	}
	if _, err := b.Sensors(time.Second); err == nil {
		t.Error("Sensors without a bridge: want error")
	}
	if _, err := b.Readings("/cpu", time.Second); err == nil {
		t.Error("Readings without a bridge: want error")
	}
}
