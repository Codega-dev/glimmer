package inputs

import (
	"image"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// fitWidthMinMult is the least side, in Space multiples, also of one without content.
const fitWidthMinMult = 4

// FitWidth shows a widget that is made for a wider place than there is, such as a whole
// page beside an editor's panels. It lays the content out at the content's width and shows
// it smaller, so nothing folds or is cut off, and the content still takes clicks and keys.
//
// A Stage also shows content at another size, as a picture that takes no clicks.
//
// **invariant:** the content never knows that it is shown smaller. Its bounds, the pointer
// positions it gets and what it draws are all in its own pixels; only TransformCursor,
// LocalToScreen and Draw convert.
// **invariant:** with room for the content, or no content width, the content has the
// widget's own bounds and draws straight to the screen. It is never shown larger.
// **invariant:** the content is the first child; it holds no other reference to it.
type FitWidth struct {
	*core.BaseWidget
	contentW int
	scale    float64 // of a content pixel on the screen; 1 when the content fits
	layer    canvas.Surface
}

// NewFitWidth is an empty one. Give it a child and the width that is made for.
func NewFitWidth(id string) *FitWidth {
	f := &FitWidth{BaseWidget: core.NewBaseWidget(id), scale: 1}
	f.SetSelf(f)
	side := theme.Active().Tokens.Space(fitWidthMinMult)
	f.SetMinSize(side, side)
	return f
}

// Content is the widget that is shown, the first child, or nil.
func (f *FitWidth) Content() core.Widget {
	if ch := f.Children(); len(ch) > 0 {
		return ch[0]
	}
	return nil
}

// ContentWidth is the width that the content is made for, 0 for any.
func (f *FitWidth) ContentWidth() int { return f.contentW }

// SetContentWidth changes the width that the content is made for.
func (f *FitWidth) SetContentWidth(w int) {
	if f.contentW == w {
		return
	}
	f.contentW = w
	if !f.Bounds().IsEmpty() {
		f.Layout(f.Bounds())
	}
	f.Repaint()
}

// Scale is the size of a content pixel on the screen.
func (f *FitWidth) Scale() float64 { return f.scale }

func (f *FitWidth) Measure(c render.Constraints) render.Size {
	content := f.Content()
	if content == nil {
		return f.ClampToHints(render.Size{}, c)
	}
	return f.ClampToHints(content.Measure(c), c)
}

func (f *FitWidth) Layout(r render.Rect) {
	f.SetBounds(r)
	content := f.Content()
	if content == nil {
		return
	}
	if r.W <= 0 || r.H <= 0 || r.W >= f.contentW {
		f.scale = 1
		f.dropLayer()
		content.Layout(r)
		return
	}
	f.scale = float64(r.W) / float64(f.contentW)
	content.Layout(render.Rect{W: f.contentW, H: int(math.Ceil(float64(r.H) / f.scale))})
}

// dropLayer gives the picture back: on the GPU it is a texture that nothing else frees soon.
func (f *FitWidth) dropLayer() {
	if f.layer != nil {
		canvas.ReleaseLayer(f.layer)
		f.layer = nil
	}
}

func (f *FitWidth) Draw(s canvas.Surface) {
	content := f.Content()
	if content == nil || f.scale == 1 {
		f.BaseWidget.Draw(s)
		return
	}
	b, full := f.Bounds(), content.Bounds()
	if b.IsEmpty() || full.IsEmpty() {
		return
	}
	if f.layer == nil || f.layer.Bounds().Dx() != full.W || f.layer.Bounds().Dy() != full.H {
		f.dropLayer()
		f.layer = s.NewLayer(full.W, full.H)
	} else {
		f.layer.Clear()
	}
	content.Draw(f.layer)
	s.SubSurface(image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H)).DrawSurfaceScaled(f.layer,
		image.Rect(b.X, b.Y, b.X+b.W, b.Y+int(math.Round(float64(full.H)*f.scale))))
}

// TransformCursor is the place in the content under a point of the screen.
func (f *FitWidth) TransformCursor(p render.ScreenPoint) render.Point {
	if f.scale == 1 {
		return render.Point(p)
	}
	b := f.Bounds()
	return render.Point{X: int(float64(p.X-b.X) / f.scale), Y: int(float64(p.Y-b.Y) / f.scale)}
}

// LocalToScreen is where a place in the content shows.
func (f *FitWidth) LocalToScreen(p render.Point) render.ScreenPoint {
	if f.scale == 1 {
		return render.ScreenPoint(p)
	}
	b := f.Bounds()
	return render.ScreenPoint{X: b.X + int(math.Round(float64(p.X)*f.scale)), Y: b.Y + int(math.Round(float64(p.Y)*f.scale))}
}

// ScrollsX and ScrollsY report that the content's bounds are not in the widget's
// coordinates while it is shown smaller, so the two cannot be compared.
func (f *FitWidth) ScrollsX() bool { return f.scale != 1 }

// ScrollsY is the vertical counterpart of ScrollsX.
func (f *FitWidth) ScrollsY() bool { return f.scale != 1 }
