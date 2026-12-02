package streamdeckplugin

import (
	"encoding/json"
	"fmt"
	"image/color"
	"time"

	"github.com/moeilijk/hwinfo-streamdeck/pkg/graph"
	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck"
)

// TestDeck is what the tests of a product work with: a plugin without its
// ticker, on which a test shows tiles from the json Stream Deck stores for
// them, draws them, and reads back what they hold. A product test uses this
// and the functions of the product, and nothing else of the core.

// TileKind is a kind of tile a test can show.
type TileKind int

const (
	ReadingTile TileKind = iota
	CompositeTile
	DerivedTile
	DialTile
)

func (k TileKind) action() string {
	switch k {
	case CompositeTile:
		return compositeAction
	case DerivedTile:
		return derivedAction
	case DialTile:
		return dialAction
	}
	return readingAction
}

// Actions lists the UUID of every action of the plugin.
func Actions() []string {
	return []string{clockAction, compositeAction, derivedAction, dialAction, readingAction, settingsAction}
}

// SourceUnavailableMessage is the text a tile shows without its source.
func SourceUnavailableMessage() string { return sourceUnavailableMessage }

type TestDeck struct {
	p     *Plugin
	kinds map[string]TileKind
}

// NewTestDeck returns a plugin that sends through sd, polls at interval and
// holds stored as its global settings (the json object Stream Deck stores).
// Its backend is the one of the product, until SetBackend replaces it.
func NewTestDeck(sd *streamdeck.StreamDeck, interval time.Duration, stored string) (*TestDeck, error) {
	p := &Plugin{
		am:                newActionManager(interval),
		sd:                sd,
		graphs:            map[string]*graph.Graph{},
		lastPollTime:      map[string]uint64{},
		lastRenderTime:    map[string]time.Time{},
		smoothedValues:    map[string]float64{},
		divisorCache:      map[string]divisorCacheEntry{},
		thresholdDirty:    map[string]bool{},
		thresholdStates:   map[string]map[string]*thresholdRuntimeState{},
		thresholdSnoozes:  map[string]*thresholdSnoozeState{},
		settingsContexts:  map[string]*settingsTileSettings{},
		compositeSettings: map[string]*compositeActionSettings{},
		compositeStates:   map[string]*compositeState{},
		derivedSettings:   map[string]*derivedActionSettings{},
		derivedStates:     map[string]*derivedState{},
		dialSettings:      map[string]*dialActionSettings{},
		dialStates:        map[string]*dialState{},
		placeholderImage:  []byte("png"),
	}
	if stored != "" {
		if err := json.Unmarshal([]byte(stored), &p.globalSettings); err != nil {
			return nil, fmt.Errorf("global settings: %v", err)
		}
	}
	p.backend = product.NewSourceBackend(p)
	return &TestDeck{p: p, kinds: map[string]TileKind{}}, nil
}

// Plugin is the plugin, for the functions of the product that take one.
func (d *TestDeck) Plugin() *Plugin { return d.p }

// SetBackend replaces the source backend.
func (d *TestDeck) SetBackend(b SourceBackend) { d.p.backend = b }

// InvalidateSources drops the cached source list, as a new ticker cycle
// finds it.
func (d *TestDeck) InvalidateSources() { d.p.invalidateSourceCache() }

// ShowTile puts a tile on the deck from its stored settings, decoded as
// willAppear decodes them. It does not draw the tile. converted reports that
// a Reading tile was stored in an older format.
func (d *TestDeck) ShowTile(kind TileKind, context, stored string) (converted bool, err error) {
	raw := json.RawMessage(stored)
	switch kind {
	case ReadingTile:
		s, migrated, err := decodeActionSettings(&raw)
		if err != nil {
			return false, err
		}
		d.p.am.SetAction(readingAction, context, &s)
		black := &color.RGBA{A: 255}
		d.p.mu.Lock()
		d.p.graphs[context] = graph.NewGraph(tileWidth, tileHeight, 0, 100, black, black, black)
		d.p.mu.Unlock()
		converted = migrated
	case CompositeTile:
		s, err := decodeCompositeSettings(&raw)
		if err != nil {
			return false, err
		}
		d.p.mu.Lock()
		d.p.compositeSettings[context] = &s
		d.p.compositeStates[context] = &compositeState{graphs: initCompositeGraphs(&s)}
		d.p.mu.Unlock()
	case DerivedTile:
		s, err := decodeDerivedSettings(&raw)
		if err != nil {
			return false, err
		}
		d.p.mu.Lock()
		d.p.derivedSettings[context] = &s
		d.p.derivedStates[context] = &derivedState{graph: initDerivedGraph(&s)}
		d.p.mu.Unlock()
	case DialTile:
		s, err := decodeDialSettings(&raw)
		if err != nil {
			return false, err
		}
		d.p.mu.Lock()
		d.p.dialSettings[context] = &s
		delete(d.p.dialStates, context)
		d.p.mu.Unlock()
	}
	d.kinds[context] = kind
	return converted, nil
}

// ShowSettingsTile puts a Settings tile on the deck.
func (d *TestDeck) ShowSettingsTile(context string) {
	d.p.mu.Lock()
	d.p.settingsContexts[context] = &settingsTileSettings{}
	d.p.mu.Unlock()
}

// Render draws a tile once, every page of a dial included.
func (d *TestDeck) Render(context string) {
	switch d.kinds[context] {
	case ReadingTile:
		s, err := d.p.am.getSettings(context)
		if err != nil {
			return
		}
		d.p.updateTiles(&actionData{action: readingAction, context: context, settings: &s})
	case CompositeTile:
		d.p.updateCompositeTile(context)
	case DerivedTile:
		d.p.updateDerivedTile(context)
	case DialTile:
		d.p.mu.Lock()
		s := d.p.dialSettings[context]
		state := d.p.dialStates[context]
		if state == nil && s != nil {
			state = initDialState(s)
			d.p.dialStates[context] = state
		}
		d.p.mu.Unlock()
		if s == nil {
			return
		}
		for i := range s.Pages {
			d.p.updateDialPage(context, s, state, i, true, time.Now())
		}
	}
}

// SensorUIDs lists the sensor UIDs a tile holds: the one of a Reading tile,
// those of the slots in use of a Composite or Derived tile, and of a dial
// the UID of every page, or the UIDs of its slots when the page is derived.
func (d *TestDeck) SensorUIDs(context string) []string {
	var out []string
	switch d.kinds[context] {
	case ReadingTile:
		s, err := d.p.am.getSettings(context)
		if err != nil {
			return nil
		}
		return []string{s.SensorUID}
	case CompositeTile:
		d.p.mu.RLock()
		defer d.p.mu.RUnlock()
		if s := d.p.compositeSettings[context]; s != nil {
			for i := 0; i < s.SlotCount && i < len(s.Slots); i++ {
				out = append(out, s.Slots[i].SensorUID)
			}
		}
	case DerivedTile:
		d.p.mu.RLock()
		defer d.p.mu.RUnlock()
		if s := d.p.derivedSettings[context]; s != nil {
			for i := 0; i < s.SlotCount && i < len(s.Slots); i++ {
				out = append(out, s.Slots[i].SensorUID)
			}
		}
	case DialTile:
		d.p.mu.RLock()
		defer d.p.mu.RUnlock()
		if s := d.p.dialSettings[context]; s != nil {
			for _, page := range s.Pages {
				if page.Derived == nil {
					out = append(out, page.SensorUID)
					continue
				}
				for i := 0; i < page.Derived.SlotCount && i < len(page.Derived.Slots); i++ {
					out = append(out, page.Derived.Slots[i].SensorUID)
				}
			}
		}
	}
	return out
}

// TestFavorite is a favorite as SetFavorites and Favorites pass it.
type TestFavorite struct {
	ID        string
	SensorUID string
	ReadingID int32
}

// SetFavorites replaces the favorites.
func (d *TestDeck) SetFavorites(favorites []TestFavorite) {
	list := make([]favoriteReading, 0, len(favorites))
	for _, f := range favorites {
		list = append(list, favoriteReading{ID: f.ID, SensorUID: f.SensorUID, ReadingID: f.ReadingID})
	}
	d.p.mu.Lock()
	d.p.globalSettings.FavoriteReadings = list
	d.p.mu.Unlock()
}

// LoadFavorites replaces the favorites with those of stored global settings.
func (d *TestDeck) LoadFavorites(stored []byte) error {
	var gs globalSettings
	if err := json.Unmarshal(stored, &gs); err != nil {
		return err
	}
	d.p.mu.Lock()
	d.p.globalSettings.FavoriteReadings = gs.FavoriteReadings
	d.p.mu.Unlock()
	return nil
}

// Favorites lists the favorites in their stored order.
func (d *TestDeck) Favorites() []TestFavorite {
	d.p.mu.RLock()
	defer d.p.mu.RUnlock()
	var out []TestFavorite
	for _, f := range d.p.globalSettings.FavoriteReadings {
		out = append(out, TestFavorite{ID: f.ID, SensorUID: f.SensorUID, ReadingID: f.ReadingID})
	}
	return out
}

// ApplyFavorite chooses a favorite in the inspector of a Reading tile.
func (d *TestDeck) ApplyFavorite(context, favoriteID string) error {
	return d.p.handleApplyFavorite(
		&streamdeck.EvSendToPlugin{Action: readingAction, Context: context},
		&evSdpiCollection{Value: favoriteID})
}

// ApplyFavoriteToSlot chooses a favorite for a slot of a Derived tile.
func (d *TestDeck) ApplyFavoriteToSlot(context, favoriteID string, slot int) {
	d.p.handleDerivedSlotApplyFavorite(
		&streamdeck.EvSendToPlugin{Action: derivedAction, Context: context},
		&evSdpiCollection{Value: favoriteID}, slot)
}

// SetTileSource chooses a source under "Tile source" in a tile's inspector.
func (d *TestDeck) SetTileSource(context, source string) {
	d.p.setTileSource(d.kinds[context].action(), context, source)
}

// TestCatalog is what an inspector gets to fill its lists.
type TestCatalog struct {
	Source            string   // the source whose readings are included
	Sensors           int      // the number of sensors listed
	ReadingSensorUIDs []string // the sensor UID of every reading included
}

// Catalog builds the catalog of sensors for an inspector that shows source.
func (d *TestDeck) Catalog(sensors []hwsensorsservice.Sensor, source string) TestCatalog {
	c := d.p.buildCatalog(sensors, source)
	out := TestCatalog{Source: c.Source, Sensors: len(c.Sensors)}
	for _, r := range c.Readings {
		out.ReadingSensorUIDs = append(out.ReadingSensorUIDs, r.SensorUID)
	}
	return out
}

// RewriteGlobalSettings reads stored global settings and writes them again,
// as the plugin does. settings is what the product gets of them.
func RewriteGlobalSettings(stored []byte) (written []byte, settings map[string]json.RawMessage, err error) {
	var gs globalSettings
	if err := json.Unmarshal(stored, &gs); err != nil {
		return nil, nil, err
	}
	written, err = json.Marshal(gs)
	return written, gs.Product, err
}

// RewriteSettingsTile reads the stored settings of a Settings tile and writes
// them again, as the plugin does.
func RewriteSettingsTile(stored []byte) ([]byte, error) {
	var ts settingsTileSettings
	if err := json.Unmarshal(stored, &ts); err != nil {
		return nil, err
	}
	return json.Marshal(ts)
}
