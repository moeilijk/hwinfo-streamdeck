//go:build coreonly

package streamdeckplugin

import "testing"

// The core's own product stores nothing in the global settings.
const productGlobalSettingsJSON = ``

func assertProductSettingsComplete(t *testing.T, gs globalSettings) {}
