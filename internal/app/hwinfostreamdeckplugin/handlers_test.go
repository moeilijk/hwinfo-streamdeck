package hwinfostreamdeckplugin

import (
	"image/color"
	"testing"
	"time"

	"github.com/moeilijk/hwinfo-streamdeck/pkg/graph"
	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

func TestApplyReadingSettingsUsesBridge(t *testing.T) {
	const (
		sensorUID = "/cpu"
		readingID = int32(42)
	)

	p := &Plugin{
		backend: &bridgeBackend{
			hw: stubHardwareService{
				readingsBySensor: map[string][]hwsensorsservice.Reading{
					sensorUID: {
						stubReading{id: readingID, typ: "Load", label: "CPU Total", unit: "%"},
					},
				},
			},
		},
		graphs: map[string]*graph.Graph{
			"ctx": graph.NewGraph(
				72, 72, 0, 100,
				&color.RGBA{255, 255, 255, 255},
				&color.RGBA{0, 0, 0, 255},
				&color.RGBA{255, 0, 0, 255},
			),
		},
	}

	settings := &actionSettings{
		SensorUID: sensorUID,
		ReadingID: readingID,
	}

	if err := p.applyReadingSettings("ctx", settings); err != nil {
		t.Fatalf("applyReadingSettings() error = %v", err)
	}
	if settings.ReadingLabel != "CPU Total" {
		t.Fatalf("ReadingLabel = %q, want %q", settings.ReadingLabel, "CPU Total")
	}
	if !settings.IsValid {
		t.Fatalf("IsValid = false, want true")
	}
}

type stubHardwareService struct {
	readingsBySensor map[string][]hwsensorsservice.Reading
	sources          []hwsensorsservice.Source
	// pollTime is the local poll time; unset it is 1, a source that stopped
	// polling long ago.
	pollTime uint64
}

func (s stubHardwareService) PollTime() (uint64, error) {
	if s.pollTime != 0 {
		return s.pollTime, nil
	}
	return 1, nil
}

func (s stubHardwareService) Sensors() ([]hwsensorsservice.Sensor, error) {
	return nil, nil
}

func (s stubHardwareService) ReadingsForSensorID(id string) ([]hwsensorsservice.Reading, error) {
	return s.readingsBySensor[id], nil
}

func (s stubHardwareService) Sources() ([]hwsensorsservice.Source, error) {
	if s.sources != nil {
		return s.sources, nil
	}
	local, _ := s.PollTime()
	return []hwsensorsservice.Source{stubSource{id: hwsensorsservice.LocalSourceID, pollTime: local, available: true}}, nil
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

// The tile's own thresholds come first, then the globals of the reading's
// type and those for every type, without the suppressed ones. The result is
// a copy: the tile's slice is not written to, also when it has room left.
func TestResolveThresholdsForEval(t *testing.T) {
	p := &Plugin{globalSettings: globalSettings{GlobalThresholds: []Threshold{
		{ID: "g-temp", ReadingType: "Temp"},
		{ID: "g-fan", ReadingType: "Fan"},
		{ID: "g-all"},
		{ID: "g-off", ReadingType: "Temp"},
	}}}
	ids := func(ts []Threshold) string {
		out := ""
		for _, th := range ts {
			out += th.ID + " "
		}
		return out
	}

	backing := []Threshold{{ID: "own-1"}, {ID: "own-2"}, {ID: "spare"}}
	local := backing[:2]
	got := p.resolveThresholdsForEval(local, []string{"g-off"}, hwsensorsservice.ReadingType(1))
	if ids(got) != "own-1 own-2 g-temp g-all " {
		t.Fatalf("thresholds %q", ids(got))
	}
	if backing[2].ID != "spare" {
		t.Fatalf("the tile's own slice was written to: %q", backing[2].ID)
	}

	if got := p.resolveThresholdsForEval(nil, nil, hwsensorsservice.ReadingType(3)); ids(got) != "g-fan g-all " {
		t.Fatalf("thresholds without own ones %q", ids(got))
	}

	p.globalSettings.GlobalThresholds = nil
	if got := p.resolveThresholdsForEval(local, nil, hwsensorsservice.ReadingType(1)); ids(got) != "own-1 own-2 " {
		t.Fatalf("thresholds without globals %q", ids(got))
	}
}
