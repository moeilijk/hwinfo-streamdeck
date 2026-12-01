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

const (
	productID    = "com.example.core"
	productName  = "Core Test Source"
	productShort = "CORE"
	productBin   = "core"
)

// productGlobalSettings and productSettingsTileSettings are what a product
// stores next to the core's settings: nothing here.
type productGlobalSettings struct{}
type productLegacyGlobalSettings struct{}
type productSettingsTileSettings struct{}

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

func newSourceBackend(p *Plugin) sourceBackend { return noSourceBackend{} }

func convertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool) { return raw, false }

func convertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool) { return raw, false }

func productGlobalSettingsLoaded(s *productGlobalSettings, legacy *productLegacyGlobalSettings) bool {
	return false
}

func (p *Plugin) productSettingsChanged() {}

var productSettingsKeys []string

func (p *Plugin) handleProductSettingsMessage(targetContext string, payload map[string]*json.RawMessage) bool {
	return false
}

func (p *Plugin) productSettingsStatus(context string, payload map[string]interface{}, full bool) bool {
	pt, err := p.primaryPollTime()
	return err == nil && pt != 0
}

var errResetUnsupported = errors.New("the sensor source cannot reset MIN/MAX")

func (p *Plugin) sourceResetSupported() bool { return false }

func (p *Plugin) resetSourceMinMax(sensorUID string, readingID int32) error {
	return errResetUnsupported
}
