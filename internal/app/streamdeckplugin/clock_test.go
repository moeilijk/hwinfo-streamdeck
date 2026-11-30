package streamdeckplugin

import (
	"bytes"
	"encoding/json"
	"image/png"
	"testing"
	"time"

	"github.com/moeilijk/hwinfo-streamdeck/pkg/graph"
	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck"
	"golang.org/x/image/font"
)

func TestClockShowsLocalMinute(t *testing.T) {
	useRepoFont(t)
	now := time.Date(2026, 11, 6, 23, 59, 0, 0, time.FixedZone("UTC+3", 3*3600))
	frame, err := renderClock(now, clockSettings{})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(frame))
	if err != nil || img.Bounds().Dx() != 72 || img.Bounds().Dy() != 72 {
		t.Fatalf("invalid clock image: %v", err)
	}
	whitePixels := 0
	for y := 20; y < 55; y++ {
		for x := 0; x < 72; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r > 0x8000 {
				whitePixels++
			}
		}
	}
	if whitePixels < 100 {
		t.Fatal("clock text missing")
	}
	same, _ := renderClock(now.Add(8*time.Second), clockSettings{})
	if !bytes.Equal(frame, same) {
		t.Fatal("a full animation cycle should restore the same frame")
	}
	next, _ := renderClock(now.Add(time.Minute), clockSettings{})
	if bytes.Equal(frame, next) {
		t.Fatal("clock did not change at midnight")
	}
	utc, _ := renderClock(now.UTC(), clockSettings{})
	if bytes.Equal(frame, utc) {
		t.Fatal("clock ignored local timezone")
	}
}

func TestClockColonFadeAndWeekday(t *testing.T) {
	useRepoFont(t)
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	if clockColonOpacity(now) != 255 || clockColonOpacity(now.Add(4*time.Second)) != 0 {
		t.Fatal("colon should fade fully in and out")
	}
	previous := clockColonOpacity(now)
	for step := 1; step <= 80; step++ {
		current := clockColonOpacity(now.Add(time.Duration(step) * 50 * time.Millisecond))
		if current > previous || int(previous)-int(current) > clockColonStep {
			t.Fatal("colon fade should be gradual and monotonic")
		}
		previous = current
	}
	a, _ := renderClock(now, clockSettings{})
	b, _ := renderClock(now.Add(4*time.Second), clockSettings{})
	c, _ := renderClock(now.Add(24*time.Hour), clockSettings{})
	if bytes.Equal(a, b) {
		t.Fatal("colon animation missing")
	}
	if bytes.Equal(a, c) {
		t.Fatal("weekday did not change")
	}
}

func TestClockOptions(t *testing.T) {
	useRepoFont(t)
	now := time.Date(2026, 11, 6, 23, 59, 0, 0, time.UTC)
	day, date := clockCalendar(now, clockSettings{})
	if day != "FRI" || date != "06 NOV" {
		t.Fatalf("English date: %s %s", day, date)
	}
	a, err := renderClock(now, clockSettings{StaticColon: true})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := renderClock(now.Add(4*time.Second), clockSettings{StaticColon: true})
	if !bytes.Equal(a, b) {
		t.Fatal("static colon animated")
	}
	c, _ := renderClock(now, clockSettings{TwelveHour: true, StaticColon: true})
	if bytes.Equal(a, c) {
		t.Fatal("12-hour format did not change time")
	}
	d, _ := renderClock(now, clockSettings{Language: "ru", Weekdays: russianWeekdays, Months: russianMonths, StaticColon: true})
	if bytes.Equal(a, d) {
		t.Fatal("language did not change calendar")
	}
}

// clockFixture is a plugin with one clock key and a recorder in place of
// Stream Deck.
func clockFixture(t *testing.T, settings string) (*Plugin, *sdRecorder) {
	t.Helper()
	useRepoFont(t)
	rec := newSDRecorder(t)
	p := &Plugin{sd: rec.sd}
	raw := json.RawMessage(settings)
	p.setClockSettings("clock", &raw)
	return p, rec
}

func clockImages(rec *sdRecorder) int {
	n := 0
	for _, ev := range rec.take() {
		if ev.Event == "setImage" {
			n++
		}
	}
	return n
}

// A fading clock sends an image when the colon reaches its next level, not on
// every 50 ms tick. One fade cycle of 160 ticks gives 31 images: the first,
// fifteen levels down and fifteen up.
func TestClockSendsAnImagePerColonLevel(t *testing.T) {
	p, rec := clockFixture(t, `{}`)
	start := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	for tick := 0; tick < 160; tick++ {
		p.updateClocks(start.Add(time.Duration(tick) * 50 * time.Millisecond))
	}
	if got := clockImages(rec); got != 31 {
		t.Fatalf("%d images in one fade cycle of 8 s, want 31", got)
	}
}

// A clock with a static colon sends one image a minute.
func TestStaticClockSendsAnImagePerMinute(t *testing.T) {
	p, rec := clockFixture(t, `{"staticColon":true}`)
	start := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	for tick := 0; tick < 2400; tick++ { // two minutes
		p.updateClocks(start.Add(time.Duration(tick) * 50 * time.Millisecond))
	}
	if got := clockImages(rec); got != 2 {
		t.Fatalf("%d images in two minutes, want 2", got)
	}
}

// New settings from the inspector show on the next tick.
func TestClockFollowsNewSettings(t *testing.T) {
	p, rec := clockFixture(t, `{"staticColon":true}`)
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	p.updateClocks(now)
	p.updateClocks(now.Add(50 * time.Millisecond))
	if got := clockImages(rec); got != 1 {
		t.Fatalf("%d images for one minute, want 1", got)
	}
	raw := json.RawMessage(`{"staticColon":true,"twelveHour":true}`)
	p.setClockSettings("clock", &raw)
	p.updateClocks(now.Add(100 * time.Millisecond))
	if got := clockImages(rec); got != 1 {
		t.Fatalf("%d images after a settings change, want 1", got)
	}
}

// The inspector of a clock and its messages stay out of the code for sensor
// tiles: no settings of a reading tile are written to the key.
func TestClockEventsLeaveTheKeyAlone(t *testing.T) {
	f := newTileFixture(t)
	raw := json.RawMessage(`{}`)
	ev := &streamdeck.EvSendToPlugin{Action: clockAction, Context: "clock", Payload: &raw}
	f.p.OnPropertyInspectorConnected(ev)
	f.p.OnSendToPlugin(ev)
	for _, got := range f.rec.take() {
		t.Fatalf("a clock event sent %q to Stream Deck", got.Event)
	}
}

// The names as the inspector stores them for Russian (Intl, without the dots).
var (
	russianWeekdays = [7]string{"вс", "пн", "вт", "ср", "чт", "пт", "сб"}
	russianMonths   = [12]string{"янв", "февр", "март", "апр", "май", "июнь", "июль", "авг", "сент", "окт", "нояб", "дек"}
)

// The key shows the names from its settings in capitals, and English for a
// key that has none or only part of them.
func TestClockCalendarUsesTheNamesOfTheSettings(t *testing.T) {
	now := time.Date(2026, 11, 6, 23, 59, 0, 0, time.UTC) // a Friday
	day, date := clockCalendar(now, clockSettings{Weekdays: russianWeekdays, Months: russianMonths})
	if day != "ПТ" || date != "06 НОЯБ" {
		t.Fatalf("Russian names: %q %q", day, date)
	}
	var settings clockSettings
	if err := json.Unmarshal([]byte(`{"language":"nl","weekdays":["zo","ma","di","wo","do","vr","za"],"months":["jan","feb","mrt","apr","mei","jun","jul","aug","sep","okt","nov","dec"]}`), &settings); err != nil {
		t.Fatal(err)
	}
	if day, date = clockCalendar(now, settings); day != "VR" || date != "06 NOV" {
		t.Fatalf("names from stored settings: %q %q", day, date)
	}
	partial := clockSettings{Weekdays: [7]string{"zo"}}
	if day, date = clockCalendar(now, partial); day != "FRI" || date != "06 NOV" {
		t.Fatalf("missing names fall back to English: %q %q", day, date)
	}
}

// A long name is drawn smaller, so that it stays on the key.
func TestClockFitsLongNames(t *testing.T) {
	useRepoFont(t)
	if got := clockFitSize("FRI", 12); got != 12 {
		t.Fatalf("a short name at size %v, want 12", got)
	}
	long := "CETURTDIENA"
	size := clockFitSize(long, 12)
	face, err := graph.GetSharedFontFaceManager().GetFaceOfSize(size)
	if err != nil {
		t.Fatal(err)
	}
	if width := font.MeasureString(face, long).Ceil(); size >= 12 || width > tileWidth-8 {
		t.Fatalf("%q at size %v is %d px wide", long, size, width)
	}
}
