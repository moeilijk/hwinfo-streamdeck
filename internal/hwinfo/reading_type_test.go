package hwinfo

import "testing"

// Every reading type of HWiNFO (SENSOR_READING_TYPE in hwisenssm2.h) gets the
// name stored Global Thresholds carry, and that name is in the list the
// Settings inspector offers.
func TestReadingTypeGetsANameOfTheList(t *testing.T) {
	listed := map[string]bool{}
	for _, rt := range ReadingTypes {
		if rt.Name == "" || rt.Label == "" {
			t.Errorf("reading type %+v has no name or no label", rt)
		}
		if listed[rt.Name] {
			t.Errorf("reading type %q is listed twice", rt.Name)
		}
		listed[rt.Name] = true
	}

	// The list of the Settings inspector as it was in settings_pi.html.
	wantList := []ListedReadingType{
		{"Temp", "Temperature"}, {"Volt", "Voltage"}, {"Fan", "Fan"}, {"Current", "Current"},
		{"Power", "Power"}, {"Clock", "Clock"}, {"Usage", "Usage"}, {"Other", "Other"},
	}
	if len(ReadingTypes) != len(wantList) {
		t.Fatalf("the list has %d types, want %d", len(ReadingTypes), len(wantList))
	}
	for i, want := range wantList {
		if ReadingTypes[i] != want {
			t.Errorf("type %d of the list is %+v, want %+v", i, ReadingTypes[i], want)
		}
	}

	// SENSOR_TYPE_TEMP .. SENSOR_TYPE_OTHER, by their value in the header.
	want := map[ReadingType]string{
		1: "Temp", 2: "Volt", 3: "Fan", 4: "Current", 5: "Power", 6: "Clock", 7: "Usage", 8: "Other",
	}
	for typ, name := range want {
		if got := typ.TypeName(); got != name {
			t.Errorf("reading type %d has the name %q, want %q", typ, got, name)
		}
		if !listed[typ.TypeName()] {
			t.Errorf("reading type %d has the name %q, which the list lacks", typ, typ.TypeName())
		}
		if got := typ.String(); got != name {
			t.Errorf("reading type %d tells its source type as %q, want %q", typ, got, name)
		}
	}
}

// SENSOR_TYPE_NONE keeps the name it always had. The Settings inspector never
// offered it, so no Global Threshold is stored for it: a reading without a
// type gets the Global Thresholds for all types and no others.
func TestReadingWithoutTypeKeepsItsName(t *testing.T) {
	if got := ReadingTypeNone.TypeName(); got != "None" {
		t.Errorf("a reading without a type has the name %q, want %q", got, "None")
	}
	if got := ReadingTypeNone.String(); got != "None" {
		t.Errorf("a reading without a type tells its source type as %q, want %q", got, "None")
	}
	for _, rt := range ReadingTypes {
		if rt.Name == "None" {
			t.Errorf("the list offers %q, which it never did", rt.Name)
		}
	}
}

// A value outside the header's enum is a reading of another kind, not a crash
// of the bridge.
func TestUnknownReadingTypeIsOther(t *testing.T) {
	for _, typ := range []ReadingType{9, 200, -1} {
		if got := typ.TypeName(); got != "Other" {
			t.Errorf("reading type %d has the name %q, want %q", typ, got, "Other")
		}
		if got := typ.String(); got != "Other" {
			t.Errorf("reading type %d tells its source type as %q, want %q", typ, got, "Other")
		}
	}
}

// The mock bridge and anything else that has the type as text get the same
// names.
func TestReadingTypeNameOfText(t *testing.T) {
	for text, want := range map[string]string{
		"Temp": "Temp", "Usage": "Usage", "Volt": "Volt", "Fan": "Fan", "Current": "Current",
		"Power": "Power", "Clock": "Clock", "Other": "Other", "None": "None", "Humidity": "Other", "": "Other",
	} {
		if got := ReadingTypeNameOf(text); got != want {
			t.Errorf("the type text %q has the name %q, want %q", text, got, want)
		}
	}
}
