package hwinfostreamdeckplugin

import (
	"testing"
	"time"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

type catalogSensor struct{ id, name string }

func (s catalogSensor) ID() string   { return s.id }
func (s catalogSensor) Name() string { return s.name }
func (s catalogSensor) SourceID() string {
	source, _ := hwsensorsservice.SplitSensorUID(s.id)
	return source
}

// catalogHW is a bridge with the same sensor on the local machine and on a
// remote one.
type catalogHW struct{ stubHardwareService }

func (catalogHW) Sensors() ([]hwsensorsservice.Sensor, error) {
	return []hwsensorsservice.Sensor{
		catalogSensor{id: "/cpu", name: "CPU"},
		catalogSensor{id: "remote0::/cpu", name: "CPU"},
	}, nil
}

// The catalog lists the sensors of every source but the readings of one
// source only, so an inspector opens as fast with many sources as with one.
func TestCatalogCarriesTheReadingsOfOneSource(t *testing.T) {
	reading := []hwsensorsservice.Reading{stubReading{id: 1, typ: "Load", label: "CPU Total", unit: "%"}}
	p := &Plugin{backend: &bridgeBackend{hw: catalogHW{stubHardwareService{
		readingsBySensor: map[string][]hwsensorsservice.Reading{"/cpu": reading, "remote0::/cpu": reading},
	}}}}
	sensors, err := p.backend.Sensors(time.Second)
	if err != nil {
		t.Fatalf("Sensors: %v", err)
	}

	for _, source := range []string{"", "remote0"} {
		catalog := p.buildCatalog(sensors, source)
		if catalog.Source != source {
			t.Fatalf("catalog source %q, want %q", catalog.Source, source)
		}
		if len(catalog.Sensors) != len(sensors) {
			t.Fatalf("catalog for %q lists %d sensors, want all %d", source, len(catalog.Sensors), len(sensors))
		}
		if len(catalog.Readings) == 0 {
			t.Fatalf("catalog for %q has no readings", source)
		}
		for _, r := range catalog.Readings {
			want := "/cpu"
			if source != "" {
				want = source + "::/cpu"
			}
			if r.SensorUID != want {
				t.Fatalf("catalog for %q carries a reading of %q", source, r.SensorUID)
			}
		}
	}
}
