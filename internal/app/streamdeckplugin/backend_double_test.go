package streamdeckplugin

import (
	"fmt"
	"time"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

// testBackend is the backend of the core tests: one service that serves every
// source and takes full, source-qualified UIDs. The tests of a product's own
// backend live with that product.
type testBackend struct {
	hw hwsensorsservice.HardwareService
}

func (b *testBackend) Start() error { return nil }
func (b *testBackend) Stop()        {}
func (b *testBackend) Restart(string) {
}

func (b *testBackend) service() (hwsensorsservice.HardwareService, error) {
	if b.hw == nil {
		return nil, fmt.Errorf("test backend has no service")
	}
	return b.hw, nil
}

func (b *testBackend) Sources(timeout time.Duration) ([]hwsensorsservice.Source, error) {
	hw, err := b.service()
	if err != nil {
		return nil, err
	}
	return WithTimeout(timeout, "sources", hw.Sources)
}

func (b *testBackend) Sensors(timeout time.Duration) ([]hwsensorsservice.Sensor, error) {
	hw, err := b.service()
	if err != nil {
		return nil, err
	}
	return WithTimeout(timeout, "sensors", hw.Sensors)
}

func (b *testBackend) Readings(uid string, timeout time.Duration) ([]hwsensorsservice.Reading, error) {
	hw, err := b.service()
	if err != nil {
		return nil, err
	}
	return WithTimeout(timeout, "readings", func() ([]hwsensorsservice.Reading, error) {
		return hw.ReadingsForSensorID(uid)
	})
}
