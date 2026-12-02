package streamdeckplugin

import (
	"log"
	"time"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

// What the core offers a product, next to sensorUIDsInUse and
// rewriteSensorUIDs (sensor_uids.go). Product code uses these functions and
// leaves the state of the plugin alone.

// pollInterval is how often the plugin polls its sources.
func (p *Plugin) PollInterval() time.Duration {
	if p.am == nil {
		return defaultPollInterval
	}
	return p.am.GetInterval()
}

// storeGlobalSettings writes global settings to Stream Deck, which replaces
// what it had: gs has to be complete. what names the caller in the log.
func (p *Plugin) StoreGlobalSettings(gs globalSettings, what string) {
	if err := p.sd.SetGlobalSettings(gs); err != nil {
		log.Printf("%s SetGlobalSettings: %v\n", what, err)
	}
}

// sourcesChanged tells the core that the list of sources or their state can
// have changed, so it asks the backend again. With restart the backend is
// started again as well, to pick up a source whose address changed.
func (p *Plugin) SourcesChanged(restart bool, what string) {
	p.invalidateSourceCache()
	if !restart {
		return
	}
	if err := p.backend.Start(); err != nil {
		log.Printf("%s backend Start: %v\n", what, err)
	}
}

// sourceHasData reports whether a source is listed and has been polled.
func (p *Plugin) SourceHasData(sourceID string) bool {
	pt, err := p.pollTimeForUID(hwsensorsservice.ComposeSensorUID(sourceID, ""))
	return err == nil && pt != 0
}

// productGlobal is what the product stores in the global settings.
func (p *Plugin) ProductGlobal() ProductData {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.globalSettings.Product
}

// changeProductGlobal lets change edit a copy of what the product stores in
// the global settings, keeps the outcome, and returns the complete global
// settings as they are afterwards, for the caller to store.
func (p *Plugin) ChangeProductGlobal(change func(data ProductData)) globalSettings {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.globalSettings.Product = p.globalSettings.Product.with(change)
	return p.globalSettings
}

// settingsTilesProduct is what the product stores with each Settings tile on
// the deck, by context.
func (p *Plugin) SettingsTilesProduct() map[string]ProductData {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make(map[string]ProductData, len(p.settingsContexts))
	for context, ts := range p.settingsContexts {
		if ts != nil {
			out[context] = ts.Product
		}
	}
	return out
}

// changeSettingsTileProduct lets change edit a copy of what the product
// stores with the Settings tile of a context, and writes the settings of that
// tile to Stream Deck. what names the caller in the log.
func (p *Plugin) ChangeSettingsTileProduct(context string, change func(data ProductData), what string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	ts := p.settingsContexts[context]
	if ts == nil {
		return
	}
	ts.Product = ts.Product.with(change)
	if err := p.sd.SetSettings(context, ts); err != nil {
		log.Printf("%s SetSettings: %v\n", what, err)
	}
}

// GlobalSettings is the global settings as ChangeProductGlobal returns them
// and StoreGlobalSettings stores them.
type GlobalSettings = globalSettings

// SourceBackend is the backend the product made in NewSourceBackend.
func (p *Plugin) SourceBackend() SourceBackend { return p.backend }

// RefreshSettingsInspector sends the Settings inspector of a settings tile
// its full status again.
func (p *Plugin) RefreshSettingsInspector(context string) {
	p.sendSettingsStatus(settingsAction, context, true)
}
