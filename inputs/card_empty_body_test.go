package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestCardEmptyBodyIsHidden pins the Card invariant that the body slot stays
// mounted but takes no space while empty: after Measure it is hidden, the
// visible children are exactly headline + supporting, hit-testing skips it
// while FindByID still resolves it, and filling it directly shows it again.
func TestCardEmptyBodyIsHidden(t *testing.T) {
	c := NewCard("card")
	c.SetHeadline("Title")
	c.SetSupporting("Sub")

	_ = c.Measure(render.Constraints{MaxW: 300, MaxH: 600})
	if c.Body().IsVisible() {
		t.Fatal("empty body should be hidden after Measure")
	}
	vis := core.VisibleChildren(c.Children())
	if len(vis) != 2 {
		t.Fatalf("VisibleChildren = %d, want 2 (headline + supporting)", len(vis))
	}
	for _, ch := range vis {
		if ch == core.Widget(c.Body()) {
			t.Fatal("hidden body appears in VisibleChildren")
		}
	}
	// The body is still mounted: Children() holds it and FindByID resolves it.
	foundBody := false
	for _, ch := range c.Children() {
		if ch == core.Widget(c.Body()) {
			foundBody = true
		}
	}
	if !foundBody {
		t.Fatal("empty body should stay mounted in Children()")
	}
	if core.FindByID(c, c.Body().ID()) != core.Widget(c.Body()) {
		t.Fatal("FindByID cannot resolve the hidden body")
	}

	// Lay out and sweep: no hit may resolve into the hidden body.
	sz := c.Measure(render.Constraints{MaxW: 300, MaxH: 600})
	c.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})
	if bb := c.Body().Bounds(); bb.W != 0 || bb.H != 0 {
		t.Fatalf("hidden body bounds = %+v, want zero size", bb)
	}
	for _, p := range []render.Point{{X: 150, Y: sz.H / 2}, {X: 5, Y: 5}, {X: 295, Y: sz.H - 1}} {
		hit := dispatch.HitTest(c, p)
		for w := hit; w != nil; w = w.Parent() {
			if w == core.Widget(c.Body()) {
				t.Fatalf("HitTest(%+v) resolved into the hidden body via %q", p, hit.ID())
			}
		}
	}

	// Fill the body directly (not via c.AddChild) and re-measure: visible.
	label := NewLabel("extra", "hello")
	c.Body().AddChild(label)
	_ = c.Measure(render.Constraints{MaxW: 300, MaxH: 600})
	if !c.Body().IsVisible() {
		t.Fatal("body with a child should be visible after Measure")
	}
	if core.FindByID(c, "extra") != core.Widget(label) {
		t.Fatal("FindByID cannot reach a label added directly to Body()")
	}
	if got := core.VisibleChildren(c.Children()); len(got) != 3 {
		t.Fatalf("VisibleChildren with body filled = %d, want 3", len(got))
	}

	// Empty it again: hidden once more.
	c.Body().RemoveChild(label)
	_ = c.Measure(render.Constraints{MaxW: 300, MaxH: 600})
	if c.Body().IsVisible() {
		t.Fatal("emptied body should be hidden again after Measure")
	}
	if core.FindByID(c, c.Body().ID()) != core.Widget(c.Body()) {
		t.Fatal("FindByID cannot resolve the re-hidden body")
	}
}

// TestCardEmptyBodyAddsNoGap pins that an empty body costs no space: a card
// with headline + supporting measures the same with or without an emptied
// body, and its height is exactly padding + headline + gap + supporting +
// padding with no body contribution.
func TestCardEmptyBodyAddsNoGap(t *testing.T) {
	const width = 300

	c1 := NewCard("c1")
	c1.SetHeadline("Title")
	c1.SetSupporting("Sub")

	c2 := NewCard("c2")
	c2.SetHeadline("Title")
	c2.SetSupporting("Sub")
	tmp := NewLabel("tmp", "one-label body")
	c2.Body().AddChild(tmp)
	mid := c2.Measure(render.Constraints{MaxW: width, MaxH: 800})
	c2.Body().RemoveChild(tmp)

	h1 := c1.Measure(render.Constraints{MaxW: width, MaxH: 800}).H
	h2 := c2.Measure(render.Constraints{MaxW: width, MaxH: 800}).H
	if h1 != h2 {
		t.Fatalf("emptied-body height = %d, want %d (same as headline + supporting only)", h2, h1)
	}
	_ = mid
	if got := c2.Measure(render.Constraints{MaxW: width, MaxH: 800}).H; got != h1 {
		t.Fatalf("re-measured emptied-body height = %d, want %d", got, h1)
	}

	pad := c1.EffectivePadding()
	gap := theme.Active().Tokens.Space(c1.GapUnits)
	vis := core.VisibleChildren(c1.Children())
	if len(vis) != 2 {
		t.Fatalf("VisibleChildren = %d, want 2", len(vis))
	}
	innerW := width - pad.Left - pad.Right
	hHead := vis[0].Measure(render.Constraints{MaxW: innerW, MaxH: 800}).H
	hSup := vis[1].Measure(render.Constraints{MaxW: innerW, MaxH: 800}).H
	want := pad.Top + hHead + gap + hSup + pad.Bottom
	if h1 != want {
		t.Fatalf("card height = %d, want pad.Top(%d)+head(%d)+gap(%d)+sup(%d)+pad.Bottom(%d) = %d",
			h1, pad.Top, hHead, gap, hSup, pad.Bottom, want)
	}
}
