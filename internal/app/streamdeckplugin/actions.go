package streamdeckplugin

// The actions of the plugin. Their UUIDs are the plugin UUID followed by the
// kind of action, as manifest.json lists them.
// They are set by Use, from the ID of the product.
var (
	readingAction   string
	compositeAction string
	derivedAction   string
	dialAction      string
	clockAction     string
	settingsAction  string
)

// sourceUnavailableMessage is what a Property Inspector shows when the sensor
// source does not answer.
var sourceUnavailableMessage string
