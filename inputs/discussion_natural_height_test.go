package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestScrollingDiscussionReportsContentHeight(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	t.Cleanup(clock.Set(clock.Fixed(discNow)))
	d := NewDiscussion("d")
	d.OverflowY = OverflowScroll
	src := &CommentSliceSource{Items: []Comment{cm("a", "", "first"), cm("b", "", "second")}}
	d.SetSource(src)
	a := d.Measure(render.Constraints{MaxW: 600, MaxH: 2000})
	b := d.Measure(render.Constraints{MaxW: 600, MaxH: 3000})
	if a.H != b.H {
		t.Fatalf("natural height changed with offered height: 2000 -> %d, 3000 -> %d", a.H, b.H)
	}
	if a.H >= 2000 {
		t.Fatalf("natural height %d fills the offer, want below 2000", a.H)
	}
	if got := d.Measure(render.Constraints{MaxW: 600, MaxH: 50}); got.H != a.H {
		t.Fatalf("offered 50: height = %d, want the natural %d (Measure never caps at the offer)", got.H, a.H)
	}
}

// The regression for bug 16c0ef61: with content taller than the offer, an
// absorbing Discussion reported the offered height (1200 -> 1200) and its
// content height only under a taller offer (2400 -> 1268). Measure reports
// the content height whatever height is offered, for every OverflowY.
func TestDiscussionMeasureIgnoresOfferedHeight(t *testing.T) {
	for _, ov := range []Overflow{OverflowAuto, OverflowScroll, OverflowHidden, OverflowVisible} {
		d, _ := newTestDiscussion(t, manyComments(40)...)
		d.OverflowY = ov
		natural := d.Measure(render.Constraints{MaxW: 600}).H
		if natural <= 1200 {
			t.Fatalf("overflow %v: fixture content is %d tall, want above 1200 so the offer of 1200 is below it", ov, natural)
		}
		at1200 := d.Measure(render.Constraints{MaxW: 600, MaxH: 1200}).H
		at2400 := d.Measure(render.Constraints{MaxW: 600, MaxH: 2400}).H
		if at1200 != at2400 {
			t.Errorf("overflow %v: offered 1200 -> %d, offered 2400 -> %d, want the same height", ov, at1200, at2400)
		}
		if at1200 != natural {
			t.Errorf("overflow %v: offered 1200 -> %d, want the content height %d", ov, at1200, natural)
		}
	}
}

// Filling is the parent's job: a vertically stretched Discussion in a box
// shorter than its content is laid out at the box's height, with the
// composer pinned at the bottom and the timeline scrolling; in a box taller
// than its content it takes the whole box.
func TestDiscussionFillsThroughParentStretch(t *testing.T) {
	d, _ := newTestDiscussion(t, manyComments(40)...)
	d.SetStretch(0, 1)
	card := NewContainer("card")
	card.SetVariant(theme.ContainerPlain)
	card.SetLayout(layout.NewVerticalLayout(0))
	card.AddChild(d)
	card.Layout(render.Rect{W: 600, H: 400})
	if got := d.Bounds().H; got != 400 {
		t.Fatalf("short box: discussion laid out %d tall, want 400", got)
	}
	if cb := d.composer.Bounds(); cb.Bottom() != d.Bounds().Bottom() {
		t.Errorf("short box: composer bottom %d, discussion bottom %d", cb.Bottom(), d.Bounds().Bottom())
	}
	if !d.timeline.ScrollsY() || d.timeline.scroll.maxOffY() <= 0 {
		t.Errorf("short box: timeline does not scroll (max offset %d)", d.timeline.scroll.maxOffY())
	}

	small, _ := newTestDiscussion(t, cm("a", "", "first"), cm("b", "", "second"))
	small.SetStretch(0, 1)
	tall := NewContainer("tall")
	tall.SetVariant(theme.ContainerPlain)
	tall.SetLayout(layout.NewVerticalLayout(0))
	tall.AddChild(small)
	tall.Layout(render.Rect{W: 600, H: 2000})
	if got := small.Bounds().H; got != 2000 {
		t.Errorf("tall box: discussion laid out %d tall, want 2000", got)
	}
	if cb := small.composer.Bounds(); cb.Bottom() != small.Bounds().Bottom() {
		t.Errorf("tall box: composer bottom %d, discussion bottom %d", cb.Bottom(), small.Bounds().Bottom())
	}
}
