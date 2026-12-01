//go:build !coreonly

package streamdeckplugin

import "encoding/json"

// convertStoredSources converts tile settings stored in an older source
// format. HWiNFO sources have always lived in the sensor UID, so there is
// nothing to convert: the settings are returned unchanged, and false.
func convertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool) {
	return raw, false
}
