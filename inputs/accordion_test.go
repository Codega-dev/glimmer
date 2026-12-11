package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installTypeScaleTheme stages a theme whose title and label roles resolve
// to different line heights, so typography-derived padding is observable.
func installTypeScaleTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	tokens := theme.Tokens{SpacingBase: 4}
	tokens.UITextStyles[theme.UITextStyleTitle].FontSize = 24
	tokens.UITextStyles[theme.UITextStyleLabel].FontSize = 12
	theme.SetTheme(&theme.Theme{Tokens: tokens})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// headerVPadding reads the header label's authored vertical padding.
func headerVPadding(a *Accordion) (top, bottom int) {
	pad := a.header.Style().Padding
	return pad.Top, pad.Bottom
}

// TestAccordion_PadHeaderCentersOnOwnTypography pins the pink-box fix: the
// header pad must be symmetric and derived from the header's own
// typography, not always the section-title scale. Label-scaled headers
// (chat tool/thinking rows) get label-derived padding so the text sits
// centred instead of riding high with extra space below.
func TestAccordion_PadHeaderCentersOnOwnTypography(t *testing.T) {
	installTypeScaleTheme(t)
	a := NewAccordion("a", "Section")

	top, bottom := headerVPadding(a)
	if top != bottom {
		t.Fatalf("header padding top=%d bottom=%d, want symmetric", top, bottom)
	}
	titlePad := top

	a.Header().Typography = theme.UITextStyleLabel
	a.padHeader()
	top, bottom = headerVPadding(a)
	if top != bottom {
		t.Fatalf("label header padding top=%d bottom=%d, want symmetric", top, bottom)
	}
	if top == titlePad {
		t.Errorf("label header padding = %d, same as title-scale %d: padHeader ignored the header typography", top, titlePad)
	}

	a.SetCompact(true)
	top, bottom = headerVPadding(a)
	if top != bottom {
		t.Fatalf("compact header padding top=%d bottom=%d, want symmetric", top, bottom)
	}
}

// TestAccordion_CollapsedBodyCarriesEmptyBounds pins the stale-bounds fix: a
// collapsed accordion used to keep its body's last expanded bounds, so a
// raw-bounds walk resolved drops into the hidden body. After the collapse
// animation drains, the body's bounds must be empty and dispatch.HitTest
// must never return the body or anything under it.
func TestAccordion_CollapsedBodyCarriesEmptyBounds(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Section")
	a.AddChild(NewLabel("body-label", "content"))
	r := render.Rect{X: 0, Y: 0, W: 300, H: 400}
	a.Layout(r)
	body := a.Body()
	if body.Bounds().IsEmpty() {
		t.Fatalf("setup: expanded body should have bounds, got %+v", body.Bounds())
	}
	bb := body.Bounds()
	centre := render.Point{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2}

	a.SetExpanded(false)
	for i := 0; i < 6; i++ {
		a.Update()
	}
	a.Layout(r)

	if !body.Bounds().IsEmpty() {
		t.Errorf("collapsed body bounds = %+v, want empty", body.Bounds())
	}
	// Sweep points across the body's old footprint: none may resolve into
	// the hidden body. (The accordion itself still answers for its own
	// rect — it is laid out at r — but the body subtree must be absent.)
	for _, p := range []render.Point{
		centre,
		{X: bb.X + 1, Y: bb.Y + 1},
		{X: bb.Right() - 1, Y: bb.Bottom() - 1},
	} {
		hit := dispatch.HitTest(a, p)
		for w := hit; w != nil; w = w.Parent() {
			if w == body {
				t.Errorf("HitTest(%+v) resolved into the collapsed body via %q", p, hit.ID())
				break
			}
		}
	}
}

// TestAccordion_ExpandedBodyKeepsBounds guards the other side: while the
// section is open the body must keep real bounds and stay hittable, so the
// zeroing above cannot leak into the visible state.
func TestAccordion_ExpandedBodyKeepsBounds(t *testing.T) {
	a := NewAccordion("a", "Section")
	a.AddChild(NewLabel("body-label", "content"))
	a.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	body := a.Body()
	if body.Bounds().IsEmpty() {
		t.Fatalf("expanded body bounds = %+v, want non-empty", body.Bounds())
	}
	bb := body.Bounds()
	hit := dispatch.HitTest(a, render.Point{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2})
	if hit == nil {
		t.Fatalf("HitTest over the expanded body returned nil")
	}
	found := false
	for w := hit; w != nil; w = w.Parent() {
		if w == core.Widget(body) {
			found = true
		}
	}
	if !found {
		t.Errorf("HitTest over the expanded body = %q, want the body subtree", hit.ID())
	}
}
