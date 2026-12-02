package product

import (
	"encoding/json"

	core "github.com/moeilijk/hwinfo-streamdeck/internal/app/streamdeckplugin"
	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

// hwinfoProduct is HWiNFO as the core knows it: the Product of this plugin.
// lhm-streamdeck has its own. HWiNFO is read through one bridge and stores
// nothing of its own, so most of what the core asks does nothing here.
type hwinfoProduct struct{}

// New returns the product, for the plugin to hand to the core.
func New() core.Product { return hwinfoProduct{} }

func (hwinfoProduct) Info() core.ProductInfo {
	return core.ProductInfo{
		ID:    productID,
		Name:  productName,
		Short: productShort,
		Bin:   productBin,
	}
}

func (hwinfoProduct) NewSourceBackend(p *core.Plugin) core.SourceBackend { return newBridgeBackend() }

func (hwinfoProduct) ConvertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool) {
	return convertStoredSources(raw)
}

// ConvertStoredGlobalSettings: there is no older format to convert.
func (hwinfoProduct) ConvertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool) {
	return raw, false
}

func (hwinfoProduct) GlobalSettingsLoaded(data core.ProductData) (core.ProductData, bool) {
	return data, false
}

func (hwinfoProduct) SettingsChanged(p *core.Plugin) {}

// HandleSettingsMessage: the Settings inspector has no part of the product.
func (hwinfoProduct) HandleSettingsMessage(p *core.Plugin, context string, payload map[string]*json.RawMessage) bool {
	return false
}

// SettingsStatus reports whether the source has data: the local machine
// HWiNFO runs on.
func (hwinfoProduct) SettingsStatus(p *core.Plugin, context string, payload map[string]interface{}, full bool) bool {
	return p.SourceHasData(hwsensorsservice.LocalSourceID)
}

func (hwinfoProduct) ResetSupported() bool { return false }

func (hwinfoProduct) ResetMinMax(p *core.Plugin, sensorUID string, readingID int32) error {
	return resetSourceMinMax(p, sensorUID, readingID)
}
