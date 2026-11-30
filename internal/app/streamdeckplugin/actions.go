package streamdeckplugin

// The actions of the plugin. Their UUIDs are the plugin UUID followed by the
// kind of action, as manifest.json lists them.
const (
	readingAction   = productID + ".reading"
	compositeAction = productID + ".composite"
	derivedAction   = productID + ".derived"
	dialAction      = productID + ".dial"
	clockAction     = productID + ".clock"
	settingsAction  = productID + ".settings"
)

// sourceUnavailableMessage is what a Property Inspector shows when the sensor
// source does not answer.
const sourceUnavailableMessage = productName + " Unavailable"
