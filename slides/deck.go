package slides

import (
	"fmt"
	"slices"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// deckGapUnits is the space between two slides of a page, in grid units.
const deckGapUnits = 4

// Deck shows a SlideScript deck as a page to read: its slides one under the
// other, each as wide as the deck and with every callout shown. Present opens it
// full screen. It is as tall as its slides, so it goes in a scrolling Container
// like any long content.
//
// Set the text with SetSource and what reads it and loads its pictures with
// SetFlavor; call Refresh when a picture has come. The slides are shared through
// Show with a Filmstrip or a Presenter of the same deck.
//
// **invariant:** there is one Slide for each slide of the show, in order.
type Deck struct {
	*core.BaseWidget
	// Speaker reads a presentation aloud; see Presenter.
	Speaker Speaker

	links  core.Publisher[string]
	show   *Show
	slides []*Slide
	empty  *inputs.Label
	stage  *presentation
	// autoMin is the least size Measure set, so an owner's own is told apart.
	autoMin render.Size
}

// NewDeck returns a deck with no slides that reads plain markdown.
func NewDeck(id string) *Deck {
	d := &Deck{BaseWidget: core.NewBaseWidget(id), show: NewShow(editors.MarkdownFlavor{})}
	d.SetSelf(d)
	d.syncMin(0)
	d.Build()
	d.wire()
	d.show.Subscribe(d.sync)
	d.sync()
	return d
}

// wire resolves the line Build declared.
func (d *Deck) wire() { d.empty = core.FindByID(d.BaseWidget, d.ID()+".empty").(*inputs.Label) }

// SubscribeLinkFollowed calls fn with the address of a link clicked on a slide.
func (d *Deck) SubscribeLinkFollowed(fn func(href string)) func() { return d.links.Subscribe(fn) }

// Show is the deck's text and laid out slides, to share with other widgets.
func (d *Deck) Show() *Show { return d.show }

// Source is the deck's SlideScript text.
func (d *Deck) Source() string { return d.show.Source() }

// SetSource shows another text.
func (d *Deck) SetSource(src string) { d.show.SetSource(src) }

// SetFlavor sets what reads the slides' text and loads their pictures.
func (d *Deck) SetFlavor(fl editors.MarkdownFlavor) { d.show.SetFlavor(fl) }

// SetGround sets what the slides are drawn on: GroundPaper, the default, or the
// window's own surface.
func (d *Deck) SetGround(g Ground) { d.show.SetGround(g) }

// Refresh draws the slides anew, for a picture that has come.
func (d *Deck) Refresh() { d.show.Refresh() }

func (d *Deck) sync() {
	n := d.show.Len()
	for len(d.slides) < n {
		i := len(d.slides)
		s := NewSlide(fmt.Sprintf("%s-slide-%d", d.ID(), i+1), d.show)
		s.index = i
		s.SetParent(d)
		s.SubscribeLinkFollowed(d.links.Publish)
		d.slides = append(d.slides, s)
	}
	if len(d.slides) > n {
		for _, s := range d.slides[n:] {
			core.FireUnmount(s)
		}
		d.slides = slices.Delete(d.slides, n, len(d.slides))
	}
	switch {
	case d.show.Err() != nil && d.show.Source() != "":
		d.empty.SetText("This text is not a deck: it starts with the deck's settings between two lines of ---.")
	default:
		d.empty.SetText("This deck has no slides yet.")
	}
	d.empty.SetVisible(n == 0)
	d.Repaint()
}

// SlideAt is the slide nearest the middle of view, a rectangle in the space of
// the deck's bounds: the one a reader is looking at.
func (d *Deck) SlideAt(view render.Rect) int {
	mid, best, dist := view.Y+view.H/2, 0, -1
	for i, s := range d.slides {
		b := s.Bounds()
		off := max(b.Y-mid, mid-b.Bottom(), 0)
		if dist < 0 || off < dist {
			best, dist = i, off
		}
	}
	return best
}

// Children are the slides, or the line that says why there are none.
func (d *Deck) Children() []core.Widget {
	if len(d.slides) == 0 {
		return []core.Widget{d.empty}
	}
	out := make([]core.Widget, len(d.slides))
	for i, s := range d.slides {
		out[i] = s
	}
	return out
}

// deckMinW is the least width of a deck: a slide narrower than that cannot be read.
const deckMinW = 160

// syncMin keeps the least size at the height of the slides, which a deck does not
// scroll itself, unless an owner set another one.
func (d *Deck) syncMin(h int) {
	if d.Hints.Min == (render.Size{}) || d.Hints.Min == d.autoMin {
		d.autoMin = render.Size{W: deckMinW, H: h}
		d.Hints.Min = d.autoMin
	}
}

// Measure is the slides under one another at the width there is.
func (d *Deck) Measure(c render.Constraints) render.Size {
	w := c.MaxW
	if w <= 0 {
		w = CanvasW / 2
	}
	w = max(w, d.Hints.Min.W)
	h := 0
	if len(d.slides) == 0 {
		h = d.empty.Measure(render.Constraints{MaxW: w}).H
	} else {
		h = len(d.slides)*heightFor(w) + (len(d.slides)-1)*theme.Active().Tokens.Space(deckGapUnits)
	}
	d.syncMin(h)
	return d.ClampToHints(render.Size{W: w, H: h}, c)
}

// Layout stacks the slides.
func (d *Deck) Layout(b render.Rect) {
	d.SetBounds(b)
	if len(d.slides) == 0 {
		d.empty.Layout(render.Rect{X: b.X, Y: b.Y, W: b.W, H: d.empty.Measure(render.Constraints{MaxW: b.W}).H})
		return
	}
	h, gap := heightFor(b.W), theme.Active().Tokens.Space(deckGapUnits)
	for i, s := range d.slides {
		s.Layout(render.Rect{X: b.X, Y: b.Y + i*(h+gap), W: b.W, H: h})
	}
}

// Draw paints the slides that show.
func (d *Deck) Draw(s canvas.Surface) { core.DrawChildrenClipped(s, d.Bounds(), d.Children()) }

// ScrollToSlide asks the containers around the deck to scroll to slide i.
func (d *Deck) ScrollToSlide(i int) {
	if i < 0 || i >= len(d.slides) {
		return
	}
	for w := d.Parent(); w != nil; w = w.Parent() {
		if r, ok := w.(core.Revealer); ok && r.RevealChild(d.slides[i]) {
			return
		}
	}
}

// Present opens the deck full screen at slide i.
func (d *Deck) Present(i int) {
	if d.show.Len() == 0 {
		return
	}
	if d.stage == nil {
		d.stage = newPresentation(d.ID()+"-present", d)
	}
	d.stage.open(i)
}

// Presenting reports whether the deck is open full screen.
func (d *Deck) Presenting() bool { return d.stage != nil && d.stage.dialog.IsOpen() }
