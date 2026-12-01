package streamdeckplugin

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/moeilijk/hwinfo-streamdeck/pkg/graph"
	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck"
)

// valueReading is a reading with a value of its own.
type valueReading struct {
	stubReading
	value float64
}

func (r valueReading) Value() float64 { return r.value }

// valueHW gives every sensor the same three readings: 20 %, 60 % and
// 2048 KB/s. A test can stop its poll time.
type valueHW struct {
	pollTime uint64
}

func (h *valueHW) PollTime() (uint64, error)                   { return h.pollTime, nil }
func (h *valueHW) Sensors() ([]hwsensorsservice.Sensor, error) { return nil, nil }
func (h *valueHW) ReadingsForSensorID(string) ([]hwsensorsservice.Reading, error) {
	return []hwsensorsservice.Reading{
		valueReading{stubReading{id: 1, typ: "Load", label: "Core 1", unit: "%"}, 20},
		valueReading{stubReading{id: 2, typ: "Load", label: "Core 2", unit: "%"}, 60},
		valueReading{stubReading{id: 3, typ: "Throughput", label: "Download", unit: "KB/s"}, 2048},
	}, nil
}
func (h *valueHW) Sources() ([]hwsensorsservice.Source, error) {
	return []hwsensorsservice.Source{
		stubSource{id: hwsensorsservice.LocalSourceID, pollTime: h.pollTime, available: true},
	}, nil
}

// derivedDialFixture is a plugin on valueHW with the Derived tile "d" and a
// dial whose only page is derived, both over the same slots.
type derivedDialFixture struct {
	*tileFixture
	hw       *valueHW
	settings *dialActionSettings
	state    *dialState
}

func newDerivedDialFixture(t *testing.T, formula string, slots ...derivedSlotSettings) *derivedDialFixture {
	t.Helper()
	useRepoFont(t)
	f := newTileFixture(t)
	hw := &valueHW{pollTime: uint64(time.Now().UnixNano())}
	f.p.backend = &testBackend{hw: hw}

	source := &derivedSource{Formula: formula, SlotCount: len(slots)}
	copy(source.Slots[:], slots)
	settings := &dialActionSettings{Pages: []actionSettings{{Title: "Cores", IsValid: true, Min: 0, Max: 100, Derived: source}}}
	state := &dialState{graphs: []*graph.Graph{newDialGraph(&settings.Pages[0])}}

	tile := &derivedActionSettings{Formula: formula, SlotCount: len(slots), Min: 0, Max: 100}
	copy(tile.Slots[:], slots)
	f.p.derivedSettings["d"] = tile
	f.p.derivedStates["d"] = &derivedState{graph: initDerivedGraph(tile)}
	return &derivedDialFixture{tileFixture: f, hw: hw, settings: settings, state: state}
}

func (f *derivedDialFixture) page() (dialPageRender, string) {
	f.t.Helper()
	render, _ := f.p.updateDialPage("dl", f.settings, f.state, 0, true, time.Now())
	return render, f.state.graphs[0].LabelText(1)
}

func coreSlot(readingID int32) derivedSlotSettings {
	return derivedSlotSettings{SensorUID: localUID, ReadingID: readingID, IsValid: true}
}

// A derived dial page shows the outcome of its formula, with a graph, and the
// same text the Derived tile shows for the same slots.
func TestDerivedDialPageShowsWhatTheDerivedTileShows(t *testing.T) {
	for formula, want := range map[string]string{
		"average": "40%",
		"sum":     "80%",
		"max":     "60%",
		"min":     "20%",
		"delta":   "40%", // the last slot minus the first
	} {
		t.Run(formula, func(t *testing.T) {
			f := newDerivedDialFixture(t, formula, coreSlot(1), coreSlot(2))
			render, text := f.page()
			if render.messageValue != "" || len(render.image) == 0 {
				t.Fatalf("message %q and %d image bytes, want the page image", render.messageValue, len(render.image))
			}
			if text != want {
				t.Fatalf("the page shows %q, want %q", text, want)
			}
			f.p.updateDerivedTile("d")
			if tile := f.p.derivedStates["d"].graph.LabelText(1); tile != text {
				t.Fatalf("the Derived tile shows %q and the dial page %q", tile, text)
			}
			if title := f.state.graphs[0].LabelText(0); title != "Cores" {
				t.Fatalf("title %q, want the title of the page", title)
			}
		})
	}
}

// The percentage formula has % as its unit, whatever the slots measure.
func TestDerivedDialPagePercentage(t *testing.T) {
	f := newDerivedDialFixture(t, "pct", coreSlot(3), coreSlot(3))
	if _, text := f.page(); text != "100%" {
		t.Fatalf("2048 KB/s as a share of 2048 KB/s shows %q, want 100%%", text)
	}
}

// A slot keeps its own unit and divisor on a dial page.
func TestDerivedDialPageUsesTheSlotUnitAndDivisor(t *testing.T) {
	inMB := derivedSlotSettings{SensorUID: localUID, ReadingID: 3, IsValid: true, GraphUnit: "MB"}
	f := newDerivedDialFixture(t, "sum", inMB, inMB)
	values, unit, _ := f.p.derivedSlotValues(f.settings.Pages[0].Derived.Slots[:2], func(int, string) float64 { return 1 })
	if len(values) != 2 || values[0] != 2 || unit != "MB" {
		t.Fatalf("2048 KB/s in MB gives %v %q, want 2 and MB", values, unit)
	}

	halved := derivedSlotSettings{SensorUID: localUID, ReadingID: 2, IsValid: true, Divisor: "2"}
	f = newDerivedDialFixture(t, "sum", coreSlot(1), halved)
	if _, text := f.page(); text != "50%" {
		t.Fatalf("20 plus 60 divided by 2 shows %q, want 50%%", text)
	}
}

// Without a source the page says so, and with fewer than two live slots it
// has nothing to compute.
func TestDerivedDialPageWithoutData(t *testing.T) {
	f := newDerivedDialFixture(t, "average", coreSlot(1), coreSlot(2))
	f.hw.pollTime = uint64(time.Now().Add(-time.Minute).UnixNano())
	f.p.invalidateSourceCache()
	if render, _ := f.page(); render.messageValue != productInfo.Short+" unavailable" || len(render.image) != 0 {
		t.Fatalf("a stopped source gives %q and %d image bytes", render.messageValue, len(render.image))
	}

	f = newDerivedDialFixture(t, "average", coreSlot(1), coreSlot(99))
	if render, _ := f.page(); render.messageValue != "Reading missing" {
		t.Fatalf("one missing reading gives %q, want \"Reading missing\"", render.messageValue)
	}
}

// A page that is not derived stores no derived field, so the settings of
// existing dials and tiles stay as they are.
func TestDerivedFieldOnlyOnDerivedPages(t *testing.T) {
	plain, _ := json.Marshal(dialActionSettings{Pages: []actionSettings{{SensorUID: localUID, ReadingID: 1, IsValid: true}}})
	if strings.Contains(string(plain), "derived") {
		t.Fatalf("a reading page stores %s", plain)
	}

	f := newDerivedDialFixture(t, "average", coreSlot(1), coreSlot(2))
	stored, _ := json.Marshal(f.settings)
	raw := json.RawMessage(stored)
	back, err := decodeDialSettings(&raw)
	if err != nil {
		t.Fatal(err)
	}
	got := back.Pages[0].Derived
	if got == nil || got.Formula != "average" || got.SlotCount != 2 || got.Slots[1].ReadingID != 2 {
		t.Fatalf("a derived page came back as %+v", got)
	}
}

// The graph of a page keeps its history as long as the page plots the same
// thing: the same formula over the same slots.
func TestDerivedDialPageKeepsItsGraph(t *testing.T) {
	derived := func(formula string) *actionSettings {
		return &actionSettings{IsValid: true, Derived: &derivedSource{Formula: formula, SlotCount: 2, Slots: [8]derivedSlotSettings{coreSlot(1), coreSlot(2)}}}
	}
	reading := &actionSettings{IsValid: true}
	if !dialPageSameReading(derived("sum"), derived("sum")) {
		t.Fatal("the same formula over the same slots is another series")
	}
	if dialPageSameReading(derived("sum"), derived("max")) {
		t.Fatal("another formula is the same series")
	}
	if dialPageSameReading(derived("sum"), reading) || dialPageSameReading(reading, derived("sum")) {
		t.Fatal("a derived page and a reading page are the same series")
	}
}

// The sensors of a page are those of its slots, for the code that restarts
// or follows a source.
func TestDialPageSensorUIDs(t *testing.T) {
	page := &actionSettings{SensorUID: "ignored", Derived: &derivedSource{SlotCount: 2, Slots: [8]derivedSlotSettings{
		{SensorUID: "/cpu", IsValid: true}, {SensorUID: remoteUID, IsValid: true}, {SensorUID: "/unused", IsValid: true},
	}}}
	if got := strings.Join(dialPageSensorUIDs(page), ","); got != "/cpu,"+remoteUID {
		t.Fatalf("sensors of a derived page: %q", got)
	}
	if got := strings.Join(dialPageSensorUIDs(&actionSettings{SensorUID: "/gpu"}), ","); got != "/gpu" {
		t.Fatalf("sensors of a reading page: %q", got)
	}
}

// The dial inspector gets the presets of the Derived inspector next to its
// settings, and an empty list when none is saved.
func TestDialInspectorGetsTheDerivedPresets(t *testing.T) {
	presetsSent := func(f *tileFixture) string {
		t.Helper()
		f.p.handleDialPropertyInspectorConnected(&streamdeck.EvSendToPlugin{Action: dialAction, Context: "dl"})
		for _, ev := range f.rec.take() {
			if ev.Event == "sendToPropertyInspector" && ev.Payload.DerivedPresets != nil {
				return string(ev.Payload.DerivedPresets)
			}
		}
		t.Fatal("the inspector got no derivedPresets")
		return ""
	}

	f := newTileFixture(t)
	f.poll(true, true)
	if got := presetsSent(f); got != "[]" {
		t.Fatalf("without presets the inspector got %s, want []", got)
	}

	f.p.globalSettings.DerivedPresets = json.RawMessage(`[{"name":"Core average","formula":"average","slotCount":2}]`)
	if got := presetsSent(f); !strings.Contains(got, `"Core average"`) {
		t.Fatalf("the inspector got %s, want the saved preset", got)
	}
}
