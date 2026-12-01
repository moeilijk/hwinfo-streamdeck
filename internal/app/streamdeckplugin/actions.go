package streamdeckplugin

// The actions of the plugin. Their UUIDs are the plugin UUID followed by the
// kind of action, as manifest.json lists them.
var (
	readingAction   = productInfo.ID + ".reading"
	compositeAction = productInfo.ID + ".composite"
	derivedAction   = productInfo.ID + ".derived"
	dialAction      = productInfo.ID + ".dial"
	clockAction     = productInfo.ID + ".clock"
	settingsAction  = productInfo.ID + ".settings"
)

// sourceUnavailableMessage is what a Property Inspector shows when the sensor
// source does not answer.
var sourceUnavailableMessage = productInfo.Name + " Unavailable"
