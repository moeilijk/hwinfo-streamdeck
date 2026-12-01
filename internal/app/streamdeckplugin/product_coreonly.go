//go:build coreonly

package streamdeckplugin

import (
	"encoding/json"
	"errors"
	"time"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

// The product the core is built with when it is built on its own
// (-tags coreonly): fixed names, no settings of its own, and one service that
// has no source. Building and testing the core with this file instead
// of the product files of a plugin proves that no core file uses a name from
// a product file.

// noSourceBackend is the backend of this product: it has no source. The
// core tests bring their own (backend_double_test.go).
type noSourceBackend struct{}

var errNoSource = errors.New("this product has no sensor source")

func (noSourceBackend) Start() error   { return nil }
func (noSourceBackend) Stop()          {}
func (noSourceBackend) Restart(string) {}
func (noSourceBackend) Sources(time.Duration) ([]hwsensorsservice.Source, error) {
	return nil, errNoSource
}
func (noSourceBackend) Sensors(time.Duration) ([]hwsensorsservice.Sensor, error) {
	return nil, errNoSource
}
func (noSourceBackend) Readings(string, time.Duration) ([]hwsensorsservice.Reading, error) {
	return nil, errNoSource
}

// coreOnlyProduct is the Product of the core built on its own.
type coreOnlyProduct struct{}

func builtProduct() Product { return coreOnlyProduct{} }

func (coreOnlyProduct) Info() ProductInfo {
	return ProductInfo{ID: "com.example.core", Name: "Core Test Source", Short: "CORE", Bin: "core"}
}

func (coreOnlyProduct) NewSourceBackend(p *Plugin) sourceBackend { return noSourceBackend{} }

func (coreOnlyProduct) ConvertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool) {
	return raw, false
}

func (coreOnlyProduct) ConvertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool) {
	return raw, false
}

func (coreOnlyProduct) GlobalSettingsLoaded(data productData) (productData, bool) {
	return data, false
}

func (coreOnlyProduct) SettingsChanged(p *Plugin) {}

func (coreOnlyProduct) HandleSettingsMessage(p *Plugin, context string, payload map[string]*json.RawMessage) bool {
	return false
}

func (coreOnlyProduct) SettingsStatus(p *Plugin, context string, payload map[string]interface{}, full bool) bool {
	pt, err := p.primaryPollTime()
	return err == nil && pt != 0
}

var errResetUnsupported = errors.New("the sensor source cannot reset MIN/MAX")

func (coreOnlyProduct) ResetSupported() bool { return false }

func (coreOnlyProduct) ResetMinMax(p *Plugin, sensorUID string, readingID int32) error {
	return errResetUnsupported
}
