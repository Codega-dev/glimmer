package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// A Segmented strip granted less than its measured size squeezes its
// segments inside the grant instead of laying them past it (regression: the
// clocks' AM/PM toggle and time columns overflowed their slots, Plan 663).
func TestSegmentedSqueezesToNarrowGrant(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	inside := func(t *testing.T, g *inputs.ButtonGroup) {
		t.Helper()
		gb := g.Bounds()
		for i := 0; i < g.Len(); i++ {
			b := g.EntryBounds(i)
			if b.X < gb.X || b.Y < gb.Y || b.X+b.W > gb.X+gb.W || b.Y+b.H > gb.Y+gb.H {
				t.Errorf("segment %d %v escapes group %v", i, b, gb)
			}
		}
	}

	h := inputs.NewSegmentedGroup("h", "Morning", "Evening")
	nat := h.Measure(render.Constraints{})
	h.Layout(render.Rect{X: 10, Y: 10, W: nat.W / 2, H: nat.H})
	inside(t, h)
	if w0, w1 := h.EntryBounds(0).W, h.EntryBounds(1).W; w0+w1 != nat.W/2 {
		t.Errorf("squeezed segments %d+%d do not tile the %dpx grant", w0, w1, nat.W/2)
	}
	// The natural grant still tiles at the natural widths.
	h.Layout(render.Rect{X: 10, Y: 10, W: nat.W, H: nat.H})
	inside(t, h)
	if got := h.EntryBounds(0).W; got != nat.W/2 {
		t.Errorf("natural grant: segment width %d, want %d", got, nat.W/2)
	}

	v := inputs.NewSegmentedGroup("v", "12:00 AM", "12:30 AM", "1:00 AM")
	v.Vertical = true
	vn := v.Measure(render.Constraints{})
	v.Layout(render.Rect{X: 10, Y: 10, W: vn.W / 2, H: vn.H})
	inside(t, v)
	v.Layout(render.Rect{X: 10, Y: 10, W: vn.W, H: vn.H / 2})
	inside(t, v)
	// A taller grant keeps the natural row heights.
	v.Layout(render.Rect{X: 10, Y: 10, W: vn.W, H: vn.H * 2})
	if got, want := v.EntryBounds(0).H, vn.H/3; got != want {
		t.Errorf("tall grant: row height %d, want natural %d", got, want)
	}
}
