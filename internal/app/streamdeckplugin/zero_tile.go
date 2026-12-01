package streamdeckplugin

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strconv"
	"time"

	"github.com/moeilijk/hwinfo-streamdeck/pkg/graph"
	"golang.org/x/image/font"
)

// A reading tile can show its title in place of the graph and the value:
// while it waits for data (ShowTitleWhenUnavailable) and after a time of zero
// readings (HideWhenZero). The change between the two is a fade of
// idleFadeSeconds, drawn by a 20 Hz ticker that adds no samples to the graph.

const (
	idleFadeSeconds     = 1.5
	defaultZeroHideWait = 10 // seconds, when the tile has none set
)

// zeroTileState is the fade of one reading tile. Plugin.mu guards it.
type zeroTileState struct {
	since, last   time.Time
	amount        float64 // 0 = the reading, 1 = the title
	hidden, dirty bool
	normal, idle  image.Image
	normalPNG     []byte
	identity      string
	waiting       bool
}

func (z *zeroTileState) observe(now time.Time, enabled bool, value float64, delay int) {
	if delay < 1 {
		delay = defaultZeroHideWait
	}
	if !enabled || value != 0 {
		z.since = time.Time{}
		z.hidden = false
		return
	}
	if z.since.IsZero() {
		z.since = now
	}
	z.hidden = now.Sub(z.since) >= time.Duration(delay)*time.Second
}

func (z *zeroTileState) advance(now time.Time) bool {
	if z.last.IsZero() {
		z.last = now
	}
	step := math.Max(0, now.Sub(z.last).Seconds()) / idleFadeSeconds
	z.last = now
	previous := z.amount
	if z.hidden {
		z.amount = math.Min(1, z.amount+step)
	} else {
		z.amount = math.Max(0, z.amount-step)
	}
	return previous != z.amount
}

// zeroHideDelayFromPI reads the wait the inspector sends, in seconds. The
// default is stored as 0, so a tile that never left it keeps no setting.
func zeroHideDelayFromPI(value string) (int, error) {
	delay, err := strconv.Atoi(value)
	if err != nil || delay < 1 || delay > 3600 {
		return 0, fmt.Errorf("idle wait must be 1-3600 seconds, got %q", value)
	}
	if delay == defaultZeroHideWait {
		return 0, nil
	}
	return delay, nil
}

// showsZero tells whether the value text of a tile reads as zero. A tile is
// idle by what it shows: 1.7 KB/s on a tile in MB/s reads "0.0".
func showsZero(valueText string) bool {
	zero := false
	for _, c := range valueText {
		if c >= '1' && c <= '9' {
			return false
		}
		if c == '0' {
			zero = true
		}
	}
	return zero
}

// readingIdentity names what a tile shows. A tile that moves to another
// reading starts a new fade.
func readingIdentity(s *actionSettings) string {
	return s.SensorUID + "/" + strconv.FormatInt(int64(s.ReadingID), 10) + "/" + s.ReadingLabel
}

// setReadingImage shows the image of a reading. A tile that uses neither
// option gets it at once. For the others the ticker draws it, mixed with the
// title for as far as the tile has faded.
func (p *Plugin) setReadingImage(context string, normal []byte, s *actionSettings, value float64) error {
	p.mu.Lock()
	z := p.zeroTiles[context]
	// Nothing to fade and nothing left of an earlier fade: the plain image.
	if !s.HideWhenZero && (z == nil || (z.amount == 0 && !z.waiting)) {
		delete(p.zeroTiles, context)
		p.mu.Unlock()
		return p.sd.SetImage(context, normal)
	}
	defer p.mu.Unlock()
	identity := readingIdentity(s)
	if z == nil || z.identity != identity {
		if p.zeroTiles == nil {
			p.zeroTiles = make(map[string]*zeroTileState)
		}
		z = &zeroTileState{identity: identity, last: time.Now()}
		p.zeroTiles[context] = z
	}
	z.normal, z.normalPNG = nil, normal // decoded when a fade needs it
	z.idle = readingTitleImage(s)
	z.waiting = false
	z.observe(time.Now(), s.HideWhenZero && s.CurrentThresholdID == "", value, s.ZeroHideDelaySeconds)
	z.dirty = true
	return nil
}

// readingTitleText is the title a tile fades to: its own title, else the
// label of its reading, else the short name of the product.
func readingTitleText(s *actionSettings) string {
	if s.Title != "" {
		return s.Title
	}
	if s.ReadingLabel != "" {
		return s.ReadingLabel
	}
	return productInfo.Short
}

func readingTitleImage(s *actionSettings) *image.RGBA {
	idle := image.NewRGBA(image.Rect(0, 0, tileWidth, tileHeight))
	// The colours of the tile, with the defaults OnWillAppear gives a tile
	// that has none set.
	bg := &color.RGBA{0, 0, 0, 255}
	if s.BackgroundColor != "" {
		bg = hexToRGBA(s.BackgroundColor)
	}
	fg := &color.RGBA{183, 183, 183, 255}
	if s.TitleColor != "" {
		fg = hexToRGBA(s.TitleColor)
	}
	draw.Draw(idle, idle.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	title := readingTitleText(s)
	size := 18.0
	baseline := 42
	// Fit the title inside six-pixel side margins and center its ink vertically.
	for {
		face, err := graph.GetSharedFontFaceManager().GetFaceOfSize(size)
		if err != nil {
			break
		}
		bounds, advance := font.BoundString(face, title)
		if advance.Ceil() <= tileWidth-12 || size <= 1 {
			baseline = tileHeight/2 - (bounds.Min.Y+bounds.Max.Y).Round()/2
			break
		}
		size -= .5
	}
	drawCompositeCenteredText(idle, title, baseline, size, fg, nil)
	return idle
}

// Seed the first frame before polling starts; retain it as the fade's origin.
func waitingReadingState(s *actionSettings, now time.Time) (*zeroTileState, error) {
	idle := readingTitleImage(s)
	var b bytes.Buffer
	if err := png.Encode(&b, idle); err != nil {
		return nil, err
	}
	return &zeroTileState{
		normal: idle, idle: idle, normalPNG: b.Bytes(), amount: 1,
		hidden: true, waiting: true, last: now,
		identity: readingIdentity(s),
	}, nil
}

// showReadingTitle puts the title on a tile that has no data yet.
func (p *Plugin) showReadingTitle(context string, s *actionSettings) error {
	p.mu.Lock()
	if z := p.zeroTiles[context]; z != nil && z.waiting {
		p.mu.Unlock()
		return nil
	}
	z, err := waitingReadingState(s, time.Now())
	if err != nil {
		p.mu.Unlock()
		return err
	}
	if p.zeroTiles == nil {
		p.zeroTiles = make(map[string]*zeroTileState)
	}
	p.zeroTiles[context] = z
	frame := z.normalPNG
	p.mu.Unlock()
	return p.sd.SetImage(context, frame)
}

// idleFrame is one image the ticker has to send.
type idleFrame struct {
	context      string
	state        *zeroTileState
	normalPNG    []byte
	normal, idle image.Image
	amount       float64
}

// updateZeroTiles moves every fade one tick on and sends the images that
// changed. It collects them under the lock and draws and sends them outside
// it, so a fade never holds up the other tiles.
func (p *Plugin) updateZeroTiles(now time.Time) {
	var frames []idleFrame
	p.mu.Lock()
	for context, z := range p.zeroTiles {
		changed := z.advance(now)
		if !changed && !z.dirty {
			continue
		}
		z.dirty = false
		frames = append(frames, idleFrame{context, z, z.normalPNG, z.normal, z.idle, z.amount})
	}
	p.mu.Unlock()

	for _, f := range frames {
		frame := f.normalPNG
		if f.amount > 0 {
			normal := f.normal
			if normal == nil {
				decoded, err := png.Decode(bytes.NewReader(f.normalPNG))
				if err != nil {
					continue
				}
				normal = decoded
			}
			blended, err := blendIdleFrame(normal, f.idle, f.amount)
			if err != nil {
				continue
			}
			frame = blended
		}
		if err := p.sd.SetImage(f.context, frame); err != nil {
			p.mu.Lock()
			if p.zeroTiles[f.context] == f.state {
				f.state.dirty = true // send it again on the next tick
			}
			p.mu.Unlock()
		}
	}
}

// blendIdleFrame mixes the reading and the title. Smoothstep makes the fade
// settle gently at both ends.
func blendIdleFrame(normal, idle image.Image, amount float64) ([]byte, error) {
	img := image.NewRGBA(normal.Bounds())
	a := amount * amount * (3 - 2*amount)
	mix := func(v, w uint8) uint8 { return uint8(math.Round(float64(v)*(1-a) + float64(w)*a)) }
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			n := color.RGBAModel.Convert(normal.At(x, y)).(color.RGBA)
			h := color.RGBAModel.Convert(idle.At(x, y)).(color.RGBA)
			img.SetRGBA(x, y, color.RGBA{mix(n.R, h.R), mix(n.G, h.G), mix(n.B, h.B), 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (p *Plugin) runIdleTiles(done <-chan struct{}) {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case now := <-ticker.C:
			p.updateZeroTiles(now)
		}
	}
}
