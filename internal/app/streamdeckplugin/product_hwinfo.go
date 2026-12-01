//go:build !coreonly

package streamdeckplugin

import "encoding/json"

// hwinfoProduct is HWiNFO as the core knows it: the Product of this plugin.
// lhm-streamdeck has its own. HWiNFO is read through one bridge and stores
// nothing of its own, so most of what the core asks does nothing here.
type hwinfoProduct struct{}

func builtProduct() Product { return hwinfoProduct{} }

func (hwinfoProduct) Info() ProductInfo {
	return ProductInfo{
		ID:    productID,
		Name:  productName,
		Short: productShort,
		Bin:   productBin,
	}
}

func (hwinfoProduct) NewSourceBackend(p *Plugin) sourceBackend { return newBridgeBackend() }

func (hwinfoProduct) ConvertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool) {
	return convertStoredSources(raw)
}

// ConvertStoredGlobalSettings: there is no older format to convert.
func (hwinfoProduct) ConvertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool) {
	return raw, false
}

func (hwinfoProduct) GlobalSettingsLoaded(data productData) (productData, bool) {
	return data, false
}

func (hwinfoProduct) SettingsChanged(p *Plugin) {}

// HandleSettingsMessage: the Settings inspector has no part of the product.
func (hwinfoProduct) HandleSettingsMessage(p *Plugin, context string, payload map[string]*json.RawMessage) bool {
	return false
}

// SettingsStatus reports whether the source has data: the local machine
// HWiNFO runs on.
func (hwinfoProduct) SettingsStatus(p *Plugin, context string, payload map[string]interface{}, full bool) bool {
	pt, err := p.primaryPollTime()
	return err == nil && pt != 0
}

func (hwinfoProduct) ResetSupported() bool { return false }

func (hwinfoProduct) ResetMinMax(p *Plugin, sensorUID string, readingID int32) error {
	return p.resetSourceMinMax(sensorUID, readingID)
}
