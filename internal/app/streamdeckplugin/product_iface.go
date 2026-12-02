package streamdeckplugin

import "encoding/json"

// ProductInfo names a product: the sensor source a plugin is built for.
type ProductInfo struct {
	ID    string // the plugin UUID; the action UUIDs start with it
	Name  string // the sensor source as the user knows it
	Short string // the name where there is little room, as on a dial
	Bin   string // the name of the plugin binary and of its files

	// GlobalKeys and TileKeys are the keys the product stores in the global
	// settings and in the settings of a Settings tile, in the order they are
	// written. The core keeps them and does not read them.
	GlobalKeys []string
	TileKeys   []string
	// SettingsKeys are the messages of the Settings inspector that belong to
	// the product.
	SettingsKeys []string
}

// Product is everything the core asks of the plugin it is built into. The
// core calls nothing else of a product. p is the plugin that asks.
type Product interface {
	Info() ProductInfo

	// NewSourceBackend makes the backend that serves the sensor sources.
	NewSourceBackend(p *Plugin) SourceBackend

	// ConvertStoredSources converts tile settings stored in an older format,
	// ConvertStoredGlobalSettings does so for global settings. Both return
	// the input unchanged, and false, when there is nothing to convert.
	ConvertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool)
	ConvertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool)

	// GlobalSettingsLoaded runs right after the core took over the global
	// settings Stream Deck handed it. It gets the product's part of them and
	// returns that part as it has to be, and whether it changed anything, so
	// the core stores them.
	GlobalSettingsLoaded(data ProductData) (ProductData, bool)

	// SettingsChanged runs whenever tile settings or global settings can
	// have changed.
	SettingsChanged(p *Plugin)

	// HandleSettingsMessage handles a message of the Settings inspector that
	// is named in SettingsKeys, and reports whether it did.
	HandleSettingsMessage(p *Plugin, context string, payload map[string]*json.RawMessage) bool

	// SettingsStatus adds the product's fields to the status the Settings
	// inspector of a settings tile gets, and reports whether the source that
	// tile monitors has data. A periodic refresh is not full.
	SettingsStatus(p *Plugin, context string, payload map[string]interface{}, full bool) bool

	// ResetSupported reports whether the sensor source can reset MIN/MAX,
	// ResetMinMax does so for one reading.
	ResetSupported() bool
	ResetMinMax(p *Plugin, sensorUID string, readingID int32) error
}

// product is the product this plugin is built with, productInfo what it
// says of itself. Both are set by Use.
var (
	product     Product
	productInfo ProductInfo
)

// Use tells the core which product it is built into. A plugin calls it once,
// before NewPlugin.
func Use(p Product) {
	product = p
	productInfo = p.Info()
	readingAction = productInfo.ID + ".reading"
	compositeAction = productInfo.ID + ".composite"
	derivedAction = productInfo.ID + ".derived"
	dialAction = productInfo.ID + ".dial"
	clockAction = productInfo.ID + ".clock"
	settingsAction = productInfo.ID + ".settings"
	sourceUnavailableMessage = productInfo.Name + " Unavailable"
}
