package product

import (
	"testing"
	"time"

	core "github.com/moeilijk/hwinfo-streamdeck/internal/app/streamdeckplugin"
	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck/sdtest"
)

// Tests of the HWiNFO source backend (source_backend.go).

// stubBridge is the bridge of these tests: it lists the sources it is given.
type stubBridge struct {
	sources []hwsensorsservice.Source
}

func (s stubBridge) PollTime() (uint64, error)                   { return 0, nil }
func (s stubBridge) Sensors() ([]hwsensorsservice.Sensor, error) { return nil, nil }
func (s stubBridge) Sources() ([]hwsensorsservice.Source, error) { return s.sources, nil }
func (s stubBridge) ReadingsForSensorID(string) ([]hwsensorsservice.Reading, error) {
	return nil, nil
}

type stubSource struct {
	id        string
	pollTime  uint64
	available bool
}

func (s stubSource) ID() string                { return s.id }
func (s stubSource) Name() string              { return hwsensorsservice.SourceDisplayName(s.id) }
func (s stubSource) PollTime() uint64          { return s.pollTime }
func (s stubSource) Available() bool           { return s.available }
func (s stubSource) PollPeriod() time.Duration { return 0 }

// Until the bridge has read the local shared memory it lists no local
// source; the backend lists it as not available, so the list always holds
// the primary source and a plain UID is judged unavailable, not absent.
func TestBridgeBackendListsTheLocalSourceBeforeItIsRead(t *testing.T) {
	now := uint64(time.Now().UnixNano())
	b := &bridgeBackend{hw: stubBridge{sources: []hwsensorsservice.Source{
		stubSource{id: "remote0", pollTime: now, available: true},
	}}}
	sources, err := b.Sources(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 2 || sources[0].ID() != hwsensorsservice.LocalSourceID || sources[0].Available() || sources[0].PollTime() != 0 {
		t.Fatalf("sources = %v, want the local source first, not available, without a poll time", sources)
	}

	d, err := core.NewTestDeck(sdtest.NewRecorder(t).SD(), time.Second, "")
	if err != nil {
		t.Fatal(err)
	}
	d.SetBackend(b)
	p := d.Plugin()
	if p.SourceHasData(hwsensorsservice.LocalSourceID) {
		t.Error("a local source that was never read must be without data")
	}
	if !p.SourceHasData("remote0") {
		t.Error("the remote source must stay usable")
	}
	// The Settings inspector reports the local machine.
	if (hwinfoProduct{}).SettingsStatus(p, "ctx", map[string]interface{}{}, true) {
		t.Error("the status must follow the local source")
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
