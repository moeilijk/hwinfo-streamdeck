package streamdeckplugin

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck"
)

func TestStartupTitleFadesIntoFirstReading(t *testing.T) {
	now := time.Unix(100, 0)
	z, err := waitingReadingState(&actionSettings{Title: "FPS"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(z.normalPNG)); err != nil {
		t.Fatal(err)
	}
	if z.amount != 1 || !z.hidden || !z.waiting {
		t.Fatal("startup must show only the title")
	}
	z.advance(now.Add(time.Minute))
	if z.amount != 1 {
		t.Fatal("title faded before any data arrived")
	}
	z.observe(now.Add(time.Minute), false, 60, 10)
	if z.amount != 1 || z.hidden {
		t.Fatal("first reading must start, not skip, the fade")
	}
	z.advance(now.Add(time.Minute + 750*time.Millisecond))
	if z.amount != .5 {
		t.Fatalf("mid-fade = %v", z.amount)
	}
	z.advance(now.Add(time.Minute + 1500*time.Millisecond))
	if z.amount != 0 {
		t.Fatal("graph not fully revealed")
	}
}

func TestZeroWaitResetsOnNonzero(t *testing.T) {
	now := time.Unix(100, 0)
	z := &zeroTileState{}
	z.observe(now, true, 0, 10)
	z.observe(now.Add(9*time.Second), true, 0, 10)
	if z.hidden {
		t.Fatal("hidden before timeout")
	}
	z.observe(now.Add(10*time.Second), true, 1, 10)
	z.observe(now.Add(11*time.Second), true, 0, 10)
	z.observe(now.Add(20*time.Second), true, 0, 10)
	if z.hidden {
		t.Fatal("nonzero sample did not reset timeout")
	}
	z.observe(now.Add(21*time.Second), true, 0, 10)
	if !z.hidden {
		t.Fatal("did not hide after uninterrupted zero readings")
	}
	z.observe(now.Add(22*time.Second), false, 0, 10)
	if z.hidden {
		t.Fatal("disabled setting must restore tile")
	}
}

func TestZeroFadeReversesContinuously(t *testing.T) {
	now := time.Unix(100, 0)
	z := &zeroTileState{last: now, hidden: true}
	z.advance(now.Add(750 * time.Millisecond))
	if z.amount != .5 {
		t.Fatalf("mid-fade = %v", z.amount)
	}
	z.observe(now.Add(750*time.Millisecond), true, 60, 10)
	if z.amount != .5 || z.hidden {
		t.Fatal("returning FPS jumped instead of reversing")
	}
	z.advance(now.Add(time.Second))
	if z.amount <= 0 || z.amount >= .5 {
		t.Fatal("fade did not reverse gradually")
	}
	z.advance(now.Add(2 * time.Second))
	if z.amount != 0 {
		t.Fatal("normal display not restored")
	}
}

// solidPNG is a stand-in for the image of a reading: one colour.
func solidPNG(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, tileWidth, tileHeight))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// keyImages decodes the images the plugin sent to one key.
func keyImages(t *testing.T, rec *sdRecorder, context string) []image.Image {
	t.Helper()
	var out []image.Image
	for _, ev := range rec.take() {
		if ev.Event != "setImage" || ev.Context != context {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(ev.Payload.Image[strings.Index(ev.Payload.Image, ",")+1:])
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, img)
	}
	return out
}

func sameImage(a, b image.Image) bool {
	for y := 0; y < tileHeight; y++ {
		for x := 0; x < tileWidth; x++ {
			if color.RGBAModel.Convert(a.At(x, y)) != color.RGBAModel.Convert(b.At(x, y)) {
				return false
			}
		}
	}
	return true
}

// A tile that uses neither option gets its image at once and keeps no state.
func TestTileWithoutIdleOptionsKeepsNoState(t *testing.T) {
	rec := newSDRecorder(t)
	p := &Plugin{sd: rec.sd}
	red := solidPNG(t, color.RGBA{200, 0, 0, 255})

	if err := p.setReadingImage("r", red, &actionSettings{SensorUID: "/cpu", ReadingID: 1}, 0); err != nil {
		t.Fatal(err)
	}
	if got := keyImages(t, rec, "r"); len(got) != 1 {
		t.Fatalf("%d images, want the reading at once", len(got))
	}
	if len(p.zeroTiles) != 0 {
		t.Fatalf("a tile without the options keeps a fade state")
	}
}

// After the wait of zero readings the ticker fades the key to the title, and
// a reading above zero fades it back.
func TestIdleFadeGoesToTheTitleAndBack(t *testing.T) {
	useRepoFont(t)
	rec := newSDRecorder(t)
	p := &Plugin{sd: rec.sd}
	s := &actionSettings{SensorUID: "/gpu", ReadingID: 7, Title: "FPS", HideWhenZero: true, ZeroHideDelaySeconds: 1}
	red := solidPNG(t, color.RGBA{200, 0, 0, 255})
	redImage, _ := png.Decode(bytes.NewReader(red))

	if err := p.setReadingImage("r", red, s, 0); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	p.updateZeroTiles(start)
	if got := keyImages(t, rec, "r"); len(got) != 1 || !sameImage(got[0], redImage) {
		t.Fatalf("before the wait is over the key shows the reading (%d images)", len(got))
	}

	// The reading has been zero for longer than the wait.
	p.mu.Lock()
	p.zeroTiles["r"].since = time.Now().Add(-2 * time.Second)
	p.mu.Unlock()
	if err := p.setReadingImage("r", red, s, 0); err != nil {
		t.Fatal(err)
	}
	p.updateZeroTiles(start.Add(750 * time.Millisecond))
	p.updateZeroTiles(start.Add(1500 * time.Millisecond))
	p.updateZeroTiles(start.Add(2250 * time.Millisecond))
	got := keyImages(t, rec, "r")
	if len(got) < 2 {
		t.Fatalf("%d images during the fade, want the steps of it", len(got))
	}
	if sameImage(got[0], redImage) || sameImage(got[0], readingTitleImage(s)) {
		t.Fatalf("the first step of the fade is a mix of reading and title")
	}
	if !sameImage(got[len(got)-1], readingTitleImage(s)) {
		t.Fatalf("the fade ends on the title")
	}

	// A reading above zero: back to the reading.
	if err := p.setReadingImage("r", red, s, 60); err != nil {
		t.Fatal(err)
	}
	p.updateZeroTiles(start.Add(3 * time.Second))
	p.updateZeroTiles(start.Add(5 * time.Second))
	got = keyImages(t, rec, "r")
	if len(got) == 0 || !sameImage(got[len(got)-1], redImage) {
		t.Fatalf("a reading above zero brings the reading back (%d images)", len(got))
	}
}

// Switching the option off ends the fade state once the reading is back, and
// the tile gets its images at once again.
func TestIdleStateEndsWhenTheOptionIsSwitchedOff(t *testing.T) {
	useRepoFont(t)
	rec := newSDRecorder(t)
	p := &Plugin{sd: rec.sd}
	s := &actionSettings{SensorUID: "/gpu", ReadingID: 7, HideWhenZero: true}
	red := solidPNG(t, color.RGBA{200, 0, 0, 255})
	if err := p.setReadingImage("r", red, s, 5); err != nil {
		t.Fatal(err)
	}
	if len(p.zeroTiles) != 1 {
		t.Fatalf("a tile with the option has a fade state")
	}
	rec.take()

	s.HideWhenZero = false
	if err := p.setReadingImage("r", red, s, 5); err != nil {
		t.Fatal(err)
	}
	if len(p.zeroTiles) != 0 {
		t.Fatalf("the fade state stays after the option is switched off")
	}
	if got := keyImages(t, rec, "r"); len(got) != 1 {
		t.Fatalf("%d images, want the reading at once", len(got))
	}
}

// A threshold alert keeps the reading on the key, also at zero.
func TestActiveAlertKeepsTheReading(t *testing.T) {
	useRepoFont(t)
	rec := newSDRecorder(t)
	p := &Plugin{sd: rec.sd}
	s := &actionSettings{SensorUID: "/gpu", ReadingID: 7, HideWhenZero: true, ZeroHideDelaySeconds: 1, CurrentThresholdID: "t1"}
	red := solidPNG(t, color.RGBA{200, 0, 0, 255})
	if err := p.setReadingImage("r", red, s, 0); err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	p.zeroTiles["r"].since = time.Now().Add(-time.Hour)
	p.mu.Unlock()
	if err := p.setReadingImage("r", red, s, 0); err != nil {
		t.Fatal(err)
	}
	if p.zeroTiles["r"].hidden {
		t.Fatalf("a tile with an active alert fades to its title")
	}
}

// The ticker draws and sends outside the plugin lock. With a Stream Deck
// that has stopped reading, the send of a fade blocks; the lock must stay
// free for the other tiles meanwhile.
func TestIdleFadeSendsOutsideTheLock(t *testing.T) {
	release := make(chan struct{})
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		<-release // never reads
	}))
	defer srv.Close()
	defer close(release)
	sd := streamdeck.NewStreamDeck(srv.URL[strings.LastIndex(srv.URL, ":")+1:], "test", "registerPlugin", "")
	if err := sd.Connect(); err != nil {
		t.Fatal(err)
	}
	defer sd.Close()

	// Far more than the socket buffers hold: the sends block.
	frame := bytes.Repeat([]byte{0x55}, 256*1024)
	p := &Plugin{sd: sd, zeroTiles: map[string]*zeroTileState{}}
	for i := 0; i < 400; i++ {
		p.zeroTiles[string(rune('a'+i%26))+strings.Repeat("x", i/26)] = &zeroTileState{normalPNG: frame, dirty: true}
	}
	go p.updateZeroTiles(time.Now())

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	if !p.mu.TryLock() {
		t.Fatalf("the plugin lock is held while a fade waits on Stream Deck")
	}
	p.mu.Unlock()
}

// The three settings stay out of the stored settings of a tile that never
// set them, and the default wait is stored as absent.
func TestIdleSettingsAreOmittedByDefault(t *testing.T) {
	raw, err := json.Marshal(&actionSettings{})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"showTitleWhenUnavailable", "hideWhenZero", "zeroHideDelaySeconds"} {
		if strings.Contains(string(raw), key) {
			t.Fatalf("%s is stored on a tile that never set it", key)
		}
	}
	if got, err := zeroHideDelayFromPI("10"); err != nil || got != 0 {
		t.Fatalf("the default wait is stored as %d (%v), want 0", got, err)
	}
	if got, err := zeroHideDelayFromPI("300"); err != nil || got != 300 {
		t.Fatalf("a wait of 300 s is stored as %d (%v)", got, err)
	}
	for _, bad := range []string{"0", "3601", "x", ""} {
		if _, err := zeroHideDelayFromPI(bad); err == nil {
			t.Fatalf("a wait of %q is accepted", bad)
		}
	}
}

// Without a title of its own a tile fades to the label of its reading, and
// without that to the short name of the product.
func TestIdleTitleText(t *testing.T) {
	if got := readingTitleText(&actionSettings{Title: "FAN", ReadingLabel: "Fan #1"}); got != "FAN" {
		t.Fatalf("title %q", got)
	}
	if got := readingTitleText(&actionSettings{ReadingLabel: "Fan #1"}); got != "Fan #1" {
		t.Fatalf("title %q", got)
	}
	if got := readingTitleText(&actionSettings{}); got != productInfo.Short {
		t.Fatalf("title %q, want %q", got, productInfo.Short)
	}
}

// litPixels counts the pixels that are clearly lighter than black.
func litPixels(img image.Image) int {
	n := 0
	for y := 0; y < tileHeight; y++ {
		for x := 0; x < tileWidth; x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			if c.R > 110 && c.G > 110 && c.B > 110 {
				n++
			}
		}
	}
	return n
}

// A tile without colours of its own draws its title in the default grey on
// black, as the tile itself does. With the colours of the tile the title
// follows them.
func TestIdleTitleUsesTheColoursOfTheTile(t *testing.T) {
	useRepoFont(t)
	plain := readingTitleImage(&actionSettings{ReadingLabel: "CPU Total"})
	if n := litPixels(plain); n < 50 {
		t.Fatalf("a tile without a title colour shows %d lit pixels: the title is unreadable", n)
	}
	if c := plain.RGBAAt(0, 0); c != (color.RGBA{0, 0, 0, 255}) {
		t.Fatalf("background %v, want black", c)
	}
	own := readingTitleImage(&actionSettings{ReadingLabel: "CPU Total", TitleColor: "#ff0000", BackgroundColor: "#000040"})
	if c := own.RGBAAt(0, 0); c != (color.RGBA{0, 0, 0x40, 255}) {
		t.Fatalf("background %v, want the colour of the tile", c)
	}
	red := 0
	for y := 0; y < tileHeight; y++ {
		for x := 0; x < tileWidth; x++ {
			if c := own.RGBAAt(x, y); c.R > 200 && c.G < 60 {
				red++
			}
		}
	}
	if red < 50 {
		t.Fatalf("%d pixels in the title colour of the tile", red)
	}
}

func TestTileIsIdleByTheValueItShows(t *testing.T) {
	for text, want := range map[string]bool{
		"0.0": true, "0": true, "-0.00": true, "0,0": true, "0 rpm": true,
		"0.1": false, "1.7": false, "10": false, "": false, "N/A": false,
	} {
		if got := showsZero(text); got != want {
			t.Errorf("showsZero(%q) = %v, want %v", text, got, want)
		}
	}
	// 1726.8 B/s on a tile in MB/s, as the default format shows it.
	p := &Plugin{}
	text, _ := p.formatDisplayValue(p.normalizeForGraph(1.7, "KB/s", "MB"), "MB/s", "", hwsensorsservice.ReadingTypeOther)
	if !showsZero(text) {
		t.Fatalf("1.7 KB/s in MB/s shows %q, want a zero", text)
	}
}
