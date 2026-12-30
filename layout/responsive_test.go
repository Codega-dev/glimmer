package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func makeNamedLeaf(id string) *core.BaseWidget {
	return core.NewBaseWidget(id)
}

func TestResponsive_PicksMobileBelowSmBreakpoint(t *testing.T) {
	mobile := makeNamedLeaf("mobile")
	desktop := makeNamedLeaf("desktop")
	r := NewResponsive("nav").
		Below(core.BreakpointSm, mobile).
		Default(desktop)

	r.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	if r.Active() != core.Widget(mobile) {
		t.Fatalf("expected mobile child active, got %v", r.Active())
	}
}

func TestResponsive_PicksDefaultAboveAllBreakpoints(t *testing.T) {
	mobile := makeNamedLeaf("mobile")
	tablet := makeNamedLeaf("tablet")
	desktop := makeNamedLeaf("desktop")
	r := NewResponsive("nav").
		Below(core.BreakpointSm, mobile).
		Below(core.BreakpointMd, tablet).
		Default(desktop)

	r.Measure(render.Constraints{MaxW: 1600, MaxH: 1000})
	if r.Active() != core.Widget(desktop) {
		t.Fatalf("expected desktop fallback, got %v", r.Active())
	}
}

func TestResponsive_PicksMiddleTier(t *testing.T) {
	mobile := makeNamedLeaf("mobile")
	tablet := makeNamedLeaf("tablet")
	desktop := makeNamedLeaf("desktop")
	r := NewResponsive("nav").
		Below(core.BreakpointSm, mobile).
		Below(core.BreakpointLg, tablet).
		Default(desktop)

	r.Measure(render.Constraints{MaxW: 800, MaxH: 600})
	if r.Active() != core.Widget(tablet) {
		t.Fatalf("expected tablet child for MaxW=800, got %v", r.Active())
	}
}

func TestResponsive_OnlyActiveChildVisible(t *testing.T) {
	mobile := makeNamedLeaf("mobile")
	desktop := makeNamedLeaf("desktop")
	r := NewResponsive("nav").
		Below(core.BreakpointSm, mobile).
		Default(desktop)

	r.Measure(render.Constraints{MaxW: 300})
	kids := r.Children()
	if len(kids) != 1 || kids[0] != core.Widget(mobile) {
		t.Fatalf("expected Children() == [mobile], got %v", kids)
	}

	r.Measure(render.Constraints{MaxW: 1500})
	kids = r.Children()
	if len(kids) != 1 || kids[0] != core.Widget(desktop) {
		t.Fatalf("expected Children() == [desktop] after switch, got %v", kids)
	}
}

func TestResponsive_SwitchingWidthsRepaints(t *testing.T) {
	mobile := makeNamedLeaf("mobile")
	desktop := makeNamedLeaf("desktop")
	r := NewResponsive("nav").
		Below(core.BreakpointSm, mobile).
		Default(desktop)

	r.Measure(render.Constraints{MaxW: 300})
	// Reset the dirty flag manually so we can detect a fresh repaint.
	core.ClearSubtreeRepaint(r)
	r.Measure(render.Constraints{MaxW: 1500})
	if !r.NeedsRepaint() {
		t.Fatalf("expected repaint flag after switching active child")
	}
}

func TestResponsive_AddChildIsNoop(t *testing.T) {
	r := NewResponsive("nav")
	rogue := makeNamedLeaf("rogue")
	r.AddChild(rogue)
	if len(r.Children()) != 0 {
		t.Fatalf("AddChild should be no-op on Responsive, got %v", r.Children())
	}
}

func TestResponsive_UnboundedConstraintFallsBackToDefault(t *testing.T) {
	mobile := makeNamedLeaf("mobile")
	desktop := makeNamedLeaf("desktop")
	r := NewResponsive("nav").
		Below(core.BreakpointSm, mobile).
		Default(desktop)

	r.Measure(render.Constraints{}) // MaxW == 0
	if r.Active() != core.Widget(desktop) {
		t.Fatalf("MaxW=0 should fall back to default, got %v", r.Active())
	}
}

func TestResponsive_MeasureAfterLayoutKeepsLaidOutCase(t *testing.T) {
	small := makeNamedLeaf("small")
	large := makeNamedLeaf("large")
	r := NewResponsive("nav").
		Below(600, small).
		Default(large)

	r.Measure(render.Constraints{MaxW: 1000, MaxH: 400})
	r.Layout(render.Rect{W: 240, H: 100})
	if r.Active() != core.Widget(small) {
		t.Fatalf("after Layout(W=240): Active = %v, want small", r.Active())
	}

	r.Measure(render.Constraints{MaxW: 1000, MaxH: 400})
	if r.Active() != core.Widget(small) {
		t.Fatalf("Measure after Layout must not switch case: Active = %v, want small", r.Active())
	}
	if b := small.Bounds(); b.W <= 0 || b.H <= 0 {
		t.Fatalf("laid-out small bounds = %v, want non-empty", b)
	}

	r.Layout(render.Rect{W: 900, H: 100})
	if r.Active() != core.Widget(large) {
		t.Fatalf("after Layout(W=900): Active = %v, want large", r.Active())
	}
	r.Measure(render.Constraints{MaxW: 200, MaxH: 400})
	if r.Active() != core.Widget(large) {
		t.Fatalf("Measure after second Layout must not switch case: Active = %v, want large", r.Active())
	}
}

// Every subtree is unmounted and found, not only the one that shows; of two
// with the same id the one that shows is found.
func TestResponsive_AllChildrenReachesInactive(t *testing.T) {
	narrow, wide := core.NewBaseWidget("page"), core.NewBaseWidget("page")
	only := core.NewBaseWidget("only-narrow")
	narrow.AddChild(only)
	unmounted := 0
	narrow.OnUnmount = func() { unmounted++ }
	wide.OnUnmount = func() { unmounted++ }
	r := NewResponsive("r")
	r.Below(600, narrow).Default(wide)
	r.Layout(render.Rect{W: 1000, H: 500})

	if got := core.FindByID(r, "page"); got != core.Widget(wide) {
		t.Error("the id both use does not find the subtree that shows")
	}
	if core.FindByID(r, "only-narrow") == nil {
		t.Error("a widget of the inactive subtree is not found")
	}
	core.FireUnmount(r)
	if unmounted != 2 {
		t.Errorf("unmount reached %d of 2 subtrees", unmounted)
	}
}
