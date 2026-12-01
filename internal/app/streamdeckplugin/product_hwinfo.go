//go:build !coreonly

package streamdeckplugin

import "encoding/json"

// What the core asks the product. lhm-streamdeck defines the same names in
// its own product files, and the core calls nothing else of a product. HWiNFO
// is read through one bridge and has no settings of its own, so most of
// these do nothing.

// productGlobalSettings, productLegacyGlobalSettings and
// productSettingsTileSettings are what a product stores next to the core's
// settings: nothing here.
type productGlobalSettings struct{}
type productLegacyGlobalSettings struct{}
type productSettingsTileSettings struct{}

// newSourceBackend makes the backend that serves the sensor sources.
func newSourceBackend(p *Plugin) sourceBackend {
	return newBridgeBackend()
}

// convertStoredGlobalSettings converts global settings stored in an older
// format. There is no older format to convert.
func convertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool) {
	return raw, false
}

// productGlobalSettingsLoaded runs right after the core took over the global
// settings Stream Deck handed it. It reports whether the product changed
// them, so the core stores them.
func productGlobalSettingsLoaded(s *productGlobalSettings, legacy *productLegacyGlobalSettings) bool {
	return false
}

// productSettingsChanged runs whenever tile settings or global settings can
// have changed.
func (p *Plugin) productSettingsChanged() {}

// productSettingsKeys are the messages of the product's part of the Settings
// inspector, which has none.
var productSettingsKeys []string

// handleProductSettingsMessage handles one of those messages and reports
// whether it did.
func (p *Plugin) handleProductSettingsMessage(targetContext string, payload map[string]*json.RawMessage) bool {
	return false
}

// productSettingsStatus adds the product's fields to the status the Settings
// inspector gets, and reports whether the source has data: the local machine
// HWiNFO runs on.
func (p *Plugin) productSettingsStatus(context string, payload map[string]interface{}, full bool) bool {
	pt, err := p.primaryPollTime()
	return err == nil && pt != 0
}
