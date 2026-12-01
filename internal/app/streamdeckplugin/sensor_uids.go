package streamdeckplugin

import "log"

// The sensor UIDs of everything on the deck. A product that moves tiles from
// one source to another, or needs to know which sources are in use, goes
// through these two functions and never walks the settings itself.

// sensorUIDsInUse lists the sensor UID of every reading a tile on the deck
// shows: reading tiles, the slots of composite and derived tiles, and the
// pages of dials.
func (p *Plugin) sensorUIDsInUse() []string {
	var uids []string
	add := func(uid string) {
		if uid != "" {
			uids = append(uids, uid)
		}
	}
	if p.am != nil {
		for _, a := range p.am.AllActions() {
			if a.settings != nil {
				add(a.settings.SensorUID)
			}
		}
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, cs := range p.compositeSettings {
		for i := 0; i < cs.SlotCount && i < len(cs.Slots); i++ {
			add(cs.Slots[i].SensorUID)
		}
	}
	for _, ds := range p.derivedSettings {
		for i := 0; i < ds.SlotCount && i < len(ds.Slots); i++ {
			add(ds.Slots[i].SensorUID)
		}
	}
	for _, dl := range p.dialSettings {
		for i := range dl.Pages {
			for _, uid := range dialPageSensorUIDs(&dl.Pages[i]) {
				add(uid)
			}
		}
	}
	return uids
}

// rewriteSensorUIDs gives every sensor UID on the deck and in the favorites
// to rewrite, takes over the UIDs it changes, and stores the tiles and the
// favorites that changed. rewrite returns the new UID and true, or false to
// leave a UID as it is.
//
// A favorite's id is built from its UID, so it follows; a favorite that then
// exists twice is kept once.
func (p *Plugin) rewriteSensorUIDs(rewrite func(uid string) (string, bool)) {
	type stored struct {
		ctx      string
		settings any
	}
	var changed []stored

	if p.am != nil {
		for _, a := range p.am.AllActions() {
			if a.settings == nil {
				continue
			}
			uid, ok := rewrite(a.settings.SensorUID)
			if !ok {
				continue
			}
			settings := *a.settings
			settings.SensorUID = uid
			p.am.SetAction(a.action, a.context, &settings)
			changed = append(changed, stored{a.context, &settings})
		}
	}

	p.mu.Lock()
	for ctx, cs := range p.compositeSettings {
		tileChanged := false
		for i := range cs.Slots {
			if uid, ok := rewrite(cs.Slots[i].SensorUID); ok {
				cs.Slots[i].SensorUID = uid
				tileChanged = true
			}
		}
		if tileChanged {
			changed = append(changed, stored{ctx, cs})
		}
	}
	for ctx, ds := range p.derivedSettings {
		tileChanged := false
		for i := range ds.Slots {
			if uid, ok := rewrite(ds.Slots[i].SensorUID); ok {
				ds.Slots[i].SensorUID = uid
				tileChanged = true
			}
		}
		if tileChanged {
			changed = append(changed, stored{ctx, ds})
		}
	}
	for ctx, dl := range p.dialSettings {
		tileChanged := false
		for i := range dl.Pages {
			if uid, ok := rewrite(dl.Pages[i].SensorUID); ok {
				dl.Pages[i].SensorUID = uid
				tileChanged = true
			}
			// A derived page reads through its slots.
			if derived := dl.Pages[i].Derived; derived != nil {
				for j := range derived.Slots {
					if uid, ok := rewrite(derived.Slots[j].SensorUID); ok {
						derived.Slots[j].SensorUID = uid
						tileChanged = true
					}
				}
			}
		}
		if tileChanged {
			changed = append(changed, stored{ctx, dl})
		}
	}
	favoritesChanged := p.rewriteFavoriteUIDs(rewrite)
	persist := p.globalSettings
	p.mu.Unlock()

	if p.sd == nil {
		return
	}
	for _, c := range changed {
		if err := p.sd.SetSettings(c.ctx, c.settings); err != nil {
			log.Printf("rewriteSensorUIDs SetSettings: %v\n", err)
		}
	}
	if favoritesChanged {
		if err := p.sd.SetGlobalSettings(persist); err != nil {
			log.Printf("rewriteSensorUIDs SetGlobalSettings: %v\n", err)
		}
	}
}

// rewriteFavoriteUIDs does the same for the favorites. Caller holds p.mu.
func (p *Plugin) rewriteFavoriteUIDs(rewrite func(uid string) (string, bool)) bool {
	changed := false
	favs := p.globalSettings.FavoriteReadings
	out := make([]favoriteReading, 0, len(favs))
	seen := map[string]bool{}
	for _, fav := range favs {
		if uid, ok := rewrite(fav.SensorUID); ok {
			fav.SensorUID = uid
			fav.ID = favoriteID(uid, fav.ReadingID)
			changed = true
		}
		if seen[fav.ID] {
			changed = true
			continue
		}
		seen[fav.ID] = true
		out = append(out, fav)
	}
	if changed {
		sortFavorites(out)
		p.globalSettings.FavoriteReadings = out
	}
	return changed
}
