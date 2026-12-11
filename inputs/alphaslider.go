package inputs

import (
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// alpha track metrics.
const (
	cwAlphaHMult    = 4.5
	cwCheckTileMult = 1.5
)

// alphaSlider is the transparency track that sits under [ColorWheelChooser]'s
// wheel: a horizontal checkerboard bar washed with the working colour from
// fully transparent at the left to fully opaque at the right, with a draggable
// marker. It publishes the alpha channel in 0..255 so it can drive
// [ColorWheel.SetA] directly.
//
// It is unexported because it is meaningless without a colour to wash toward —
// callers get it through the chooser, which owns the "Alpha" caption beside it.
//
// **invariant:** the track paints and reports the same alpha — SetColor is the
// only way to move the marker, and dragging publishes exactly the value the
// marker lands on.
type alphaSlider struct {
	*core.BaseWidget

	// rgba is the working colour: RGB is what the wash runs toward, A is the
	// current value the marker sits at.
	rgba color.RGBA

	changed  core.Publisher[float64]
	dragging bool

	// Cached wash, keyed on size + the RGB it washes toward.
	img    *image.RGBA
	imgW   int
	imgH   int
	imgKey uint32
}

func newAlphaSlider(id string) *alphaSlider {
	a := &alphaSlider{
		BaseWidget: core.NewBaseWidget(id),
		rgba:       initialPickerColor(),
	}
	a.SetSelf(a)
	a.SetStretch(1, 0)
	a.SetMinSize(48, cwAlphaH())
	a.SetMaxSize(0, cwAlphaH())

	a.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft || !a.Bounds().ContainsPoint(ev.Pos) {
			return
		}
		a.dragging = true
		a.setFromPoint(ev.Pos)
		dispatch.CaptureMouse(a)
		ev.Handled = true
	}
	a.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if !a.dragging {
			return
		}
		if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
			a.dragging = false
			dispatch.ReleaseMouseFor(a)
			return
		}
		a.setFromPoint(ev.Pos)
	}
	a.OnMouseUp = func(ev *core.MouseEvent) {
		if !a.dragging {
			if dispatch.ActiveDispatcher() != nil && dispatch.ActiveDispatcher().Captured() == core.Widget(a) {
				dispatch.ReleaseMouseFor(a)
			}
			return
		}
		a.dragging = false
		if dispatch.ActiveDispatcher() != nil && dispatch.ActiveDispatcher().Captured() == core.Widget(a) {
			dispatch.ReleaseMouseFor(a)
		}
	}
	return a
}

// SubscribeChanged registers fn for alpha changes (0..255). Returns a handle
// that unsubscribes fn when called.
func (a *alphaSlider) SubscribeChanged(fn func(float64)) func() {
	return a.changed.Subscribe(fn)
}

// SetColor updates both the wash colour and the marker position without
// publishing — it is the "pull" direction, driven by the wheel.
func (a *alphaSlider) SetColor(c color.RGBA) {
	if c == a.rgba {
		return
	}
	if c.R != a.rgba.R || c.G != a.rgba.G || c.B != a.rgba.B {
		a.img = nil // the wash depends on RGB
	}
	a.rgba = c
	a.RepaintSelf()
}

// Alpha returns the current alpha channel.
func (a *alphaSlider) Alpha() uint8 { return a.rgba.A }

func (a *alphaSlider) setFromPoint(p render.Point) {
	b := a.Bounds()
	if b.W <= 1 {
		return
	}
	x := p.X - b.X
	if x < 0 {
		x = 0
	}
	if x > b.W-1 {
		x = b.W - 1
	}
	v := uint8(math.Round(float64(x) / float64(b.W-1) * 255))
	if v == a.rgba.A {
		return
	}
	a.rgba.A = v
	a.RepaintSelf()
	a.changed.Publish(float64(v))
}

func (a *alphaSlider) Measure(con render.Constraints) render.Size {
	w := con.MaxW
	if w <= 0 || w >= 1<<13 {
		w = 120
	}
	return a.ClampToHints(render.Size{W: w, H: cwAlphaH()}, con)
}

func (a *alphaSlider) Layout(r render.Rect) {
	a.SetBounds(r)
}

func (a *alphaSlider) Draw(s canvas.Surface) {
	b := a.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	drawCheckerboard(s, b, cwCheckTile())
	a.ensureImage()
	if a.img != nil {
		s.DrawImageRect(a.img, image.Rect(b.X, b.Y,
			b.X+a.img.Bounds().Dx(), b.Y+a.img.Bounds().Dy()))
	}
	drawOutline(s, b, theme.Active().Tokens.OutlineVariant)
	x := b.X + int(math.Round(float64(a.rgba.A)/255*float64(b.W-1)))
	drawBarMarkerV(s, b, x)
}

// ensureImage paints the transparent→opaque wash, alpha-premultiplied as
// ebiten expects so the checkerboard shows through correctly.
func (a *alphaSlider) ensureImage() {
	b := a.Bounds()
	if b.W <= 1 || b.H <= 0 {
		a.img = nil
		return
	}
	key := uint32(a.rgba.R)<<16 | uint32(a.rgba.G)<<8 | uint32(a.rgba.B)
	if a.img != nil && a.imgW == b.W && a.imgH == b.H && a.imgKey == key {
		return
	}
	w, h := b.W, b.H
	pixels := make([]byte, w*h*4)
	for x := 0; x < w; x++ {
		t := float64(x) / float64(w-1)
		av := uint8(math.Round(t * 255))
		pr := uint8(float64(a.rgba.R) * t)
		pg := uint8(float64(a.rgba.G) * t)
		pb := uint8(float64(a.rgba.B) * t)
		for y := 0; y < h; y++ {
			i := (y*w + x) * 4
			pixels[i+0] = pr
			pixels[i+1] = pg
			pixels[i+2] = pb
			pixels[i+3] = av
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	copy(img.Pix, pixels)
	a.img = img
	a.imgW, a.imgH, a.imgKey = w, h, key
}

var _ core.Widget = (*alphaSlider)(nil)

func cwAlphaH() int    { return theme.Active().Tokens.Space(cwAlphaHMult) }
func cwCheckTile() int { return theme.Active().Tokens.Space(cwCheckTileMult) }
