package util

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"

	hwsensorsservice "github.com/moeilijk/streamdeck-core/service"
)

// CString returns the string up to the first NUL byte of b.
func CString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		return string(b[:i])
	}
	return string(b)
}

// DecodeLegacy decodes a legacy shared-memory string. These fields are ANSI
// in the codepage of the Windows locale, which we cannot identify from the
// bytes alone: valid UTF-8 passes through untouched (covers plain ASCII and
// tools that already write UTF-8 here), anything else is approximated as
// ISO8859-1. Non-Latin codepages (Cyrillic, CJK, ...) therefore come out as
// mojibake; use PickUTF with the v2 utf fields to avoid that.
func DecodeLegacy(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	ds, err := isodecoder.String(s)
	if err != nil {
		return s
	}
	return ds
}

// PickUTF returns the v2 UTF-8 field when it is present (non-nil), non-empty,
// and valid UTF-8; otherwise it falls back to the decoded legacy string.
func PickUTF(utf []byte, legacy string) string {
	if s := CString(utf); s != "" && utf8.ValidString(s) {
		return s
	}
	return legacy
}

// SensorName picks the name to show for a sensor from its user name and its
// original name. The user name wins, as it is the one the user can change in
// HWiNFO. Two cases fall back to the original name: shared memory from before
// HWiNFO v7.33 has no UTF-8 user name, and for the sensors of a remote machine
// HWiNFO writes only the machine prefix ("[name] ") as the user name, while
// the original name carries the prefix and the sensor name.
func SensorName(user, orig string) string {
	if user == "" {
		return orig
	}
	prefix := strings.TrimSpace(user)
	if strings.HasPrefix(prefix, "[") && strings.HasSuffix(prefix, "]") &&
		len(orig) > len(user) && strings.HasPrefix(orig, user) {
		return orig
	}
	return user
}

// systemPrefix starts the original name of the sensor that HWiNFO names
// after the mainboard: "System: <board>".
const systemPrefix = "System: "

// stripMachinePrefix removes the "[name] " that HWiNFO puts before the
// original name of every sensor of a remote machine.
func stripMachinePrefix(orig string) string {
	if !strings.HasPrefix(orig, "[") {
		return orig
	}
	if i := strings.Index(orig, "] "); i >= 0 {
		return orig[i+2:]
	}
	return orig
}

// BoardName returns the mainboard name from the original name of the System
// sensor ("System: <board>"), or "" for any other sensor.
func BoardName(orig string) string {
	name := stripMachinePrefix(orig)
	if !strings.HasPrefix(name, systemPrefix) {
		return ""
	}
	return strings.TrimSpace(name[len(systemPrefix):])
}

// SensorCategory tells which kind of hardware a sensor belongs to, from its
// original name. Shared memory has no field for it, and the sensor id does
// not say it either: "System" and "Memory Timings" share one id and differ
// by instance only, and on a remote machine HWiNFO replaces the instance by
// the index of the sensor. The original name is always English and does not
// follow a rename by the user; HWiNFO starts it with the component for most
// sensors ("CPU [#0]: ", "Drive: ", ...).
//
// The sensors of the mainboard (chipset, Super I/O) have no such start; their
// name carries the board name, as in "<board> (ITE IT8696E)". Any sensor
// that names the board belongs to it, whatever the make of the board or the
// chip. board is that name (BoardName of the System sensor of the same
// source), or "" where the source has no System sensor: those sensors are
// then "other".
//
// A sensor that fits none of the rules is "other". The answer is never empty,
// so the core never guesses from the name.
func SensorCategory(orig, board string) string {
	name := stripMachinePrefix(orig)
	switch {
	case strings.HasPrefix(name, "CPU [#"):
		return hwsensorsservice.CategoryCPU
	case strings.HasPrefix(name, "GPU [#"),
		strings.HasPrefix(name, "iGPU [#"),
		strings.HasPrefix(name, "dGPU [#"):
		return hwsensorsservice.CategoryGPU
	case strings.HasPrefix(name, "S.M.A.R.T.: "),
		strings.HasPrefix(name, "Drive: "):
		return hwsensorsservice.CategoryDisk
	case strings.HasPrefix(name, "Network: "):
		return hwsensorsservice.CategoryNetwork
	case strings.HasPrefix(name, systemPrefix), name == "Memory Timings",
		strings.HasPrefix(name, "DIMM"):
		// The readings of the System sensor are the memory use of Windows
		// (virtual memory, physical memory, page file). A memory module
		// with a thermal sensor is "DIMM Temperature Sensor".
		return hwsensorsservice.CategoryMemory
	case board != "" && strings.Contains(name, board):
		return hwsensorsservice.CategoryMotherboard
	default:
		return hwsensorsservice.CategoryOther
	}
}

var isodecoder = charmap.ISO8859_1.NewDecoder()
