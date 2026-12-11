package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// TestStacked_InactivePagesCarryEmptyBounds pins the stale-bounds fix:
// selecting page 1 then page 0 used to leave page 1 with bounds equal to
// the whole stack, so a raw-bounds walk resolved drops into the hidden
// page. Inactive pages must carry empty bounds, and dispatch.HitTest must
// never return them.
func TestStacked_InactivePagesCarryEmptyBounds(t *testing.T) {
	sw := NewStackedWidget("s")
	p0 := core.NewBaseWidget("p0")
	p1 := core.NewBaseWidget("p1")
	sw.AddPage(p0)
	sw.AddPage(p1)
	r := render.Rect{X: 0, Y: 0, W: 200, H: 200}
	sw.Layout(r)

	sw.Select(1)
	if got := p1.Bounds(); got != r {
		t.Fatalf("active page bounds = %+v, want %+v", got, r)
	}
	if !p0.Bounds().IsEmpty() {
		t.Fatalf("after Select(1), page 0 bounds = %+v, want empty", p0.Bounds())
	}

	sw.Select(0)
	if !p1.Bounds().IsEmpty() {
		t.Errorf("after Select(1) then Select(0), page 1 bounds = %+v, want empty", p1.Bounds())
	}
	if got := p0.Bounds(); got != r {
		t.Errorf("re-activated page bounds = %+v, want %+v", got, r)
	}

	// The stack centre must resolve into the active page, never the hidden one.
	hit := dispatch.HitTest(sw, render.Point{X: 100, Y: 100})
	if hit == nil {
		t.Fatalf("HitTest at stack centre returned nil")
	}
	for w := hit; w != nil; w = w.Parent() {
		if w == core.Widget(p1) {
			t.Fatalf("HitTest at stack centre resolved into hidden page 1 via %q", hit.ID())
		}
	}
	if hit != core.Widget(p0) {
		t.Errorf("HitTest at stack centre = %q, want the active page p0", hit.ID())
	}
}

// TestStacked_NeverLaidOutPageStaysEmpty guards the initial state: a page
// that has never been active must not report bounds either.
func TestStacked_NeverLaidOutPageStaysEmpty(t *testing.T) {
	sw := NewStackedWidget("s")
	p0 := core.NewBaseWidget("p0")
	p1 := core.NewBaseWidget("p1")
	sw.AddPage(p0)
	sw.AddPage(p1)
	sw.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	if !p1.Bounds().IsEmpty() {
		t.Errorf("never-active page bounds = %+v, want empty", p1.Bounds())
	}
}
