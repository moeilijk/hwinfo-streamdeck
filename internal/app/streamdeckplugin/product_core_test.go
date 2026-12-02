package streamdeckplugin

import (
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

// The product the core tests run with: fixed names, two keys of its own in
// the global settings and one in a settings tile, and a backend without a
// source. The core imports no product, so these tests prove that it works
// without the files of one.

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

func init() { Use(coreOnlyProduct{}) }

func (coreOnlyProduct) Info() ProductInfo {
	return ProductInfo{
		ID: "com.example.core", Name: "Core Test Source", Short: "CORE", Bin: "core",
		GlobalKeys: []string{"testSources", "testDefault"},
		TileKeys:   []string{"testSelected"},
	}
}

func (coreOnlyProduct) NewSourceBackend(p *Plugin) SourceBackend { return noSourceBackend{} }

func (coreOnlyProduct) ConvertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool) {
	return raw, false
}

func (coreOnlyProduct) ConvertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool) {
	return raw, false
}

func (coreOnlyProduct) GlobalSettingsLoaded(data ProductData) (ProductData, bool) {
	return data, false
}

// settingsChangedCalls counts the calls of SettingsChanged.
var settingsChangedCalls atomic.Int32

func (coreOnlyProduct) SettingsChanged(p *Plugin) { settingsChangedCalls.Add(1) }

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

// What the test product stores in the global settings, for the tests in
// globalsettings_test.go.
const productGlobalSettingsJSON = `
 "testSources": [{"id":"a","host":"127.0.0.1"},{"id":"b","host":"192.168.1.20"}],
 "testDefault": "a",`

func assertProductSettingsComplete(t *testing.T, settings map[string]json.RawMessage) {
	t.Helper()
	if got := string(settings["testSources"]); got != `[{"id":"a","host":"127.0.0.1"},{"id":"b","host":"192.168.1.20"}]` {
		t.Errorf("testSources = %s, want both sources", got)
	}
	if got := string(settings["testDefault"]); got != `"a"` {
		t.Errorf("testDefault = %s, want \"a\"", got)
	}
}
