package hwinfostreamdeckplugin

import (
	"log"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

// The tile source: the inspector's "Tile source" choice moves every sensor of
// a tile to another source. The sensor id and reading id stay; only the
// source part of each sensor UID changes. Slots without a sensor stay empty.
// This handles the Reading, Composite and Derived tiles; the Dial inspector
// stores its pages itself and moves them there.

// moveUIDToSource gives a sensor UID another source.
func moveUIDToSource(uid, sourceID string) string {
	if uid == "" {
		return ""
	}
	_, sensorID := hwsensorsservice.SplitSensorUID(uid)
	return hwsensorsservice.ComposeSensorUID(sourceID, sensorID)
}

// setTileSource moves the sensors of the tile behind ctx to sourceID and
// stores the result.
func (p *Plugin) setTileSource(action, ctx, sourceID string) {
	switch action {
	case compositeAction:
		p.mu.Lock()
		cs, ok := p.compositeSettings[ctx]
		if ok {
			for i := 0; i < cs.SlotCount && i < len(cs.Slots); i++ {
				cs.Slots[i].SensorUID = moveUIDToSource(cs.Slots[i].SensorUID, sourceID)
			}
		}
		p.mu.Unlock()
		if ok {
			p.storeTileSource(ctx, cs)
			p.updateCompositeTile(ctx)
		}
	case derivedAction:
		p.mu.Lock()
		ds, ok := p.derivedSettings[ctx]
		if ok {
			for i := 0; i < ds.SlotCount && i < len(ds.Slots); i++ {
				ds.Slots[i].SensorUID = moveUIDToSource(ds.Slots[i].SensorUID, sourceID)
			}
		}
		p.mu.Unlock()
		if ok {
			p.storeTileSource(ctx, ds)
			p.updateDerivedTile(ctx)
		}
	default:
		settings, err := p.am.getSettings(ctx)
		if err != nil {
			log.Printf("setTileSource getSettings: %v", err)
			return
		}
		settings.SensorUID = moveUIDToSource(settings.SensorUID, sourceID)
		p.storeTileSource(ctx, &settings)
		p.am.SetAction(action, ctx, &settings)
		p.mu.Lock()
		delete(p.lastPollTime, ctx)
		p.mu.Unlock()
	}
}

func (p *Plugin) storeTileSource(ctx string, settings any) {
	if err := p.sd.SetSettings(ctx, settings); err != nil {
		log.Printf("setTileSource SetSettings: %v", err)
	}
}
