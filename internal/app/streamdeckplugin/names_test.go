package streamdeckplugin

import (
	"strings"
	"testing"
	"time"

	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck"
)

func TestUniqueName(t *testing.T) {
	for _, c := range []struct {
		name  string
		taken []string
		want  string
	}{
		{"New", nil, "New"},
		{"New", []string{"Hot"}, "New"},
		{"New", []string{"New"}, "New 2"},
		{"New", []string{"New", "New 2"}, "New 3"},
		{"New", []string{"New", "New 3"}, "New 2"}, // the first free number
		{"New 2", []string{"New 2"}, "New 2 2"},
		{"new", []string{"New"}, "new"}, // names differ by case
	} {
		if got := UniqueName(c.name, c.taken); got != c.want {
			t.Errorf("UniqueName(%q, %q) = %q, want %q", c.name, c.taken, got, c.want)
		}
	}
}

// Every threshold the user adds gets a name of its own in its list: on a
// reading tile, in a composite slot and in the global library.
func TestAddedThresholdsGetAUniqueName(t *testing.T) {
	names := func(ts []Threshold) string { return strings.Join(thresholdNames(ts), ",") }

	f := newTileFixture(t)
	f.p.am = newActionManager(time.Second)
	f.p.am.SetAction(readingAction, "r", &actionSettings{SensorUID: localUID, ReadingID: 1, IsValid: true})
	event := &streamdeck.EvSendToPlugin{Action: readingAction, Context: "r"}
	for _, name := range []string{"", "", "Hot", "Hot", "Hot"} {
		if err := f.p.handleAddThreshold(event, &evSdpiCollection{Value: name}); err != nil {
			t.Fatal(err)
		}
	}
	settings, _ := f.p.am.getSettings("r")
	if got := names(settings.Thresholds); got != "New,New 2,Hot,Hot 2,Hot 3" {
		t.Errorf("reading tile thresholds are named %s", got)
	}

	f.composite("c", localUID, localUID)
	slotEvent := &streamdeck.EvSendToPlugin{Action: compositeAction, Context: "c"}
	for _, slot := range []int{0, 0, 1} {
		f.p.handleCompositeAddThreshold(slotEvent, &evSdpiCollection{Value: "Hot"}, slot)
	}
	cs := f.p.compositeSettings["c"]
	if got := names(cs.Slots[0].Thresholds); got != "Hot,Hot 2" {
		t.Errorf("slot 0 thresholds are named %s", got)
	}
	// Another slot is another list.
	if got := names(cs.Slots[1].Thresholds); got != "Hot" {
		t.Errorf("slot 1 thresholds are named %s", got)
	}

	for range 3 {
		f.p.handleGlobalAddThreshold("")
	}
	if got := names(f.p.globalSettings.GlobalThresholds); got != "New,New 2,New 3" {
		t.Errorf("global thresholds are named %s", got)
	}
}
