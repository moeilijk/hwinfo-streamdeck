package product

import (
	"testing"

	"github.com/moeilijk/hwinfo-streamdeck/internal/hwinfo"
)

// The product hands the core the reading types of HWiNFO, names and labels,
// in their order: the Sensor type list of the Settings inspector.
func TestProductListsTheReadingTypesOfHWiNFO(t *testing.T) {
	got := New().Info().ReadingTypes
	if len(got) != len(hwinfo.ReadingTypes) || len(got) == 0 {
		t.Fatalf("the product lists %d reading types, want %d", len(got), len(hwinfo.ReadingTypes))
	}
	for i, want := range hwinfo.ReadingTypes {
		if got[i].Name != want.Name || got[i].Label != want.Label {
			t.Errorf("reading type %d is %+v, want %+v", i, got[i], want)
		}
	}
}
