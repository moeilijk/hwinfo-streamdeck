//go:build !coreonly

package streamdeckplugin

// The product this plugin is built for. This is the one file of the shared
// plugin code that differs between lhm-streamdeck and hwinfo-streamdeck by
// design: everything else takes the product's names from here.
const (
	// productID is the plugin UUID; the action UUIDs start with it.
	productID = "com.moeilijk.hwinfo"
	// productName is the sensor source as the user knows it.
	productName = "HWiNFO"
	// productShort is the name where there is little room, as on a dial.
	productShort = "HWiNFO"
	// productBin is the name of the plugin binary and of its files.
	productBin = "hwinfo"
)
