//go:build !coreonly

package streamdeckplugin

import "testing"

// HWiNFO stores nothing of its own in the global settings.
const productGlobalSettingsJSON = ``

func assertProductSettingsComplete(t *testing.T, gs globalSettings) {}
