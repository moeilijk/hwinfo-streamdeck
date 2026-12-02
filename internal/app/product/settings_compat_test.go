package product

import (
	"testing"
	"time"

	core "github.com/moeilijk/hwinfo-streamdeck/internal/app/streamdeckplugin"
	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck/sdtest"
)

// The json names "sensorUid" and "readingId" and the form of their values
// are pinned in the core (settings_tags_test.go). These tests guard the part
// of the upgrade path that is HWiNFO's own: the plugin converts nothing, so
// a tile keeps the ids the hwinfo-bridge produces.

func showStoredTile(t *testing.T, stored string) (uid string, converted bool) {
	t.Helper()
	d, err := core.NewTestDeck(sdtest.NewRecorder(t).SD(), time.Second, "")
	if err != nil {
		t.Fatal(err)
	}
	converted, err = d.ShowTile(core.ReadingTile, "ctx", stored)
	if err != nil {
		t.Fatalf("stored settings: %v", err)
	}
	uids := d.SensorUIDs("ctx")
	if len(uids) != 1 {
		t.Fatalf("the tile holds %v", uids)
	}
	return uids[0], converted
}

// TestDecodeActionSettingsHWiNFOv205 guards the upgrade path for tiles that
// were configured with the original HWiNFO plugin (v2.0.5): numeric
// sensor/reading ids pass through untouched.
func TestDecodeActionSettingsHWiNFOv205(t *testing.T) {
	uid, converted := showStoredTile(t, `{
		"sensorUid": "1229870",
		"readingId": "134217730",
		"title": "CPU",
		"titleFontSize": 10.5,
		"valueFontSize": 10.5,
		"min": 0,
		"max": 100,
		"format": "%.0f°",
		"divisor": "",
		"isValid": true,
		"titleColor": "#b7b7b7",
		"foregroundColor": "#005128",
		"backgroundColor": "#000000",
		"highlightColor": "#009e00",
		"valueTextColor": "#ffffff",
		"inErrorState": false
	}`)
	if converted {
		t.Fatal("v2.0.5 settings must not be converted")
	}
	if uid != "1229870" {
		t.Errorf("sensor UID = %q, want %q", uid, "1229870")
	}
}

// TestDecodeActionSettingsRemoteSourceUID guards the remote-sensor uid
// scheme: a source-qualified sensorUid is kept as an opaque string.
func TestDecodeActionSettingsRemoteSourceUID(t *testing.T) {
	uid, converted := showStoredTile(t, `{
		"sensorUid": "remote0::1229870",
		"readingId": "134217730",
		"isValid": true
	}`)
	if converted {
		t.Fatal("a remote uid must not be converted")
	}
	if uid != "remote0::1229870" {
		t.Errorf("sensor UID = %q, want the source-qualified uid as stored", uid)
	}
}
