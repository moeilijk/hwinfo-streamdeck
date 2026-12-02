package product

import (
	"errors"

	core "github.com/moeilijk/hwinfo-streamdeck/internal/app/streamdeckplugin"
)

// The product-specific side of "Reset on press" (see reset.go).
//
// The plugin reads HWiNFO through its shared memory and has no channel to
// send HWiNFO a command, so it cannot reset a sensor's MIN/MAX. The inspector
// does not offer the option and a key press never triggers a reset.

var errResetUnsupported = errors.New("the sensor source cannot reset MIN/MAX")

// resetSourceMinMax resets the MIN/MAX of the reading behind settings at the
// sensor source.
func resetSourceMinMax(p *core.Plugin, sensorUID string, readingID int32) error {
	return errResetUnsupported
}
