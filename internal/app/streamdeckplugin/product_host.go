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
func (p *Plugin) pollInterval() time.Duration {
	if p.am == nil {
		return defaultPollInterval
	}
	return p.am.GetInterval()
}

// storeGlobalSettings writes global settings to Stream Deck, which replaces
// what it had: gs has to be complete. what names the caller in the log.
func (p *Plugin) storeGlobalSettings(gs globalSettings, what string) {
	if err := p.sd.SetGlobalSettings(gs); err != nil {
		log.Printf("%s SetGlobalSettings: %v\n", what, err)
	}
}

// sourcesChanged tells the core that the list of sources or their state can
// have changed, so it asks the backend again. With restart the backend is
// started again as well, to pick up a source whose address changed.
func (p *Plugin) sourcesChanged(restart bool, what string) {
	p.invalidateSourceCache()
	if !restart {
		return
	}
	if err := p.backend.Start(); err != nil {
		log.Printf("%s backend Start: %v\n", what, err)
	}
}

// sourceHasData reports whether a source is listed and has been polled.
func (p *Plugin) sourceHasData(sourceID string) bool {
	pt, err := p.pollTimeForUID(hwsensorsservice.ComposeSensorUID(sourceID, ""))
	return err == nil && pt != 0
}
