package slides

import (
	"math"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// How long a callout takes to come in at its step, and a region when its slide
// is shown.
const (
	revealFor = 350 * time.Millisecond
	regionFor = 500 * time.Millisecond
)

// Slide shows one slide of a Show, as large as fits its bounds at 16:9, in the
// middle of them.
//
// Following a link in the slide's text reports it to SubscribeLinkFollowed.
//
// **invariant:** Step and the slide shown change only through SetStep and
// SetIndex, which repaint.
type Slide struct {
	*core.BaseWidget
	// Animate brings callouts and regions in softly when Step or the slide
	// changes. Off, a slide is shown as it ends up.
	Animate bool
	// Framed draws a hairline around the slide, which is white on what may be
	// a white page.
	Framed bool

	show    *Show
	links   core.Publisher[string]
	index   int
	step    int
	stepAt  time.Time
	shownAt time.Time
}

// NewSlide returns a widget showing the first slide of show, every callout
// included.
func NewSlide(id string, show *Show) *Slide {
	s := &Slide{BaseWidget: core.NewBaseWidget(id), show: show, step: AllSteps, Framed: true}
	s.SetSelf(s)
	s.SetMinSize(32, 18)
	s.AddUnmountCancel(show.Subscribe(s.Repaint))
	s.OnClick = func(e *core.MouseEvent) {
		if href := s.linkAt(e.Pos); href != "" {
			e.Handled = true
			s.links.Publish(href)
		}
	}
	s.OnMouseMove = func(e *core.MouseMoveEvent) {
		if s.linkAt(e.Pos) != "" {
			core.SetCursorShape(core.CursorShapePointer)
		}
	}
	return s
}

// SubscribeLinkFollowed calls fn with the address of a link that is clicked.
func (s *Slide) SubscribeLinkFollowed(fn func(href string)) func() { return s.links.Subscribe(fn) }

// Index is the slide shown.
func (s *Slide) Index() int { return s.index }

// SetIndex shows slide i.
func (s *Slide) SetIndex(i int) {
	if i != s.index {
		s.index, s.shownAt = i, clock.Now()
		s.Repaint()
	}
}

// Step is the last reveal step shown.
func (s *Slide) Step() int { return s.step }

// SetStep shows the callouts up to step n; AllSteps shows them all.
func (s *Slide) SetStep(n int) {
	if n != s.step {
		if n > s.step {
			s.stepAt = clock.Now()
		}
		s.step = n
		s.Repaint()
	}
}

// SlideRect is where the slide itself is drawn: the largest 16:9 box in the
// middle of the bounds.
func (s *Slide) SlideRect() render.Rect { return fitted(s.Bounds()) }

func fitted(b render.Rect) render.Rect {
	w, h := b.W, heightFor(b.W)
	if h > b.H {
		w, h = b.H*CanvasW/CanvasH, b.H
	}
	return render.Rect{X: b.X + (b.W-w)/2, Y: b.Y + (b.H-h)/2, W: w, H: h}
}

// heightFor is the height of a slide drawn w wide.
func heightFor(w int) int { return int(math.Round(float64(w) * CanvasH / CanvasW)) }

// Measure is a slide as wide as there is room.
func (s *Slide) Measure(c render.Constraints) render.Size {
	w := c.MaxW
	if w <= 0 {
		w = CanvasW / 2
	}
	return s.ClampToHints(render.Size{W: w, H: heightFor(w)}, c)
}

func (s *Slide) linkAt(p render.Point) string {
	r := s.SlideRect()
	d := s.show.Slide(s.index)
	if d == nil || r.W <= 0 {
		return ""
	}
	k := float64(r.W) / CanvasW
	return d.LinkAt(float64(p.X-r.X)/k, float64(p.Y-r.Y)/k)
}

// progress is how far something begun at `from` has come after d, 1 at rest.
func progress(from time.Time, d time.Duration) float64 {
	if from.IsZero() {
		return 1
	}
	return min(1, max(0.01, float64(clock.Now().Sub(from))/float64(d)))
}

// Draw paints the slide through the widget's own layer.
func (s *Slide) Draw(dst canvas.Surface) {
	o := PaintOptions{Step: s.step, Reveal: 1, Regions: 1}
	if s.Animate {
		o.Reveal, o.Regions = progress(s.stepAt, revealFor), progress(s.shownAt, regionFor)
	}
	b, r := s.Bounds(), s.SlideRect()
	r.X, r.Y = r.X-b.X, r.Y-b.Y
	s.DrawCachedSelf(dst, func(layer canvas.Surface) {
		if d := s.show.Slide(s.index); d != nil {
			d.Paint(layer, r, o)
		}
		if s.Framed {
			render.DrawRoundedOutline(layer, r, 0, 1, theme.Active().Tokens.OutlineVariant)
		}
	})
	if o.Reveal < 1 || o.Regions < 1 {
		s.RepaintSelf() // the next frame shows the next moment
	}
}
