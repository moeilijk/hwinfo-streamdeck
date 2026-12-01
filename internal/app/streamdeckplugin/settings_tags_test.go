package streamdeckplugin

import (
	"encoding/json"
	"testing"
)

// The settings of a reading tile are stored by Stream Deck under the json
// names the plugin gave them, and every installed tile holds them. These
// tests pin the two names a tile cannot do without and the form of their
// values: "sensorUid" as an opaque string and "readingId" as a number written
// as a string. A product whose sensor ids are plain numbers and one whose
// UIDs carry a source both go through the same fields.

// Settings as an early version of a plugin stored them, with numeric ids,
// come through untouched.
func TestStoredReadingSettingsKeepTheirTags(t *testing.T) {
	stored := json.RawMessage(`{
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

	settings, migrated, err := decodeActionSettings(&stored)
	if err != nil {
		t.Fatalf("decodeActionSettings: %v", err)
	}
	if migrated {
		t.Fatal("settings in the current form were taken for an older one")
	}
	if settings.SensorUID != "1229870" || settings.ReadingID != 134217730 || !settings.IsValid {
		t.Errorf("read sensor %q reading %d valid %v", settings.SensorUID, settings.ReadingID, settings.IsValid)
	}
	if settings.Title != "CPU" || settings.Format != "%.0f°" {
		t.Errorf("appearance fields altered: title=%q format=%q", settings.Title, settings.Format)
	}

	out, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	var written map[string]interface{}
	if err := json.Unmarshal(out, &written); err != nil {
		t.Fatal(err)
	}
	if written["sensorUid"] != "1229870" {
		t.Errorf("sensorUid is written as %v", written["sensorUid"])
	}
	if written["readingId"] != "134217730" {
		t.Errorf("readingId is written as %#v, want the string \"134217730\"", written["readingId"])
	}
}

// A sensor UID that names its source travels through "sensorUid" as it is,
// without a field of its own.
func TestSourceQualifiedSensorUIDIsStoredAsIs(t *testing.T) {
	stored := json.RawMessage(`{
		"sensorUid": "remote0::1229870",
		"readingId": "134217730",
		"isValid": true
	}`)

	settings, migrated, err := decodeActionSettings(&stored)
	if err != nil {
		t.Fatalf("decodeActionSettings: %v", err)
	}
	if migrated {
		t.Fatal("a source-qualified UID was taken for settings in an older form")
	}
	if settings.SensorUID != "remote0::1229870" {
		t.Errorf("SensorUID = %q, want the UID as stored", settings.SensorUID)
	}

	out, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	var written map[string]interface{}
	if err := json.Unmarshal(out, &written); err != nil {
		t.Fatal(err)
	}
	if written["sensorUid"] != "remote0::1229870" {
		t.Errorf("sensorUid is written as %v", written["sensorUid"])
	}
}
