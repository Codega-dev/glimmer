package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestKanbanSteadyStateLayoutDirtiesNothing pins the Board idle rule at the
// glimmer level: a settled Kanban with lanes and tiles stays clean across
// repeated Measure/Layout passes. Hosts re-run child Layout on every frame,
// so an unconditional Repaint in a Layout/Measure path re-rasterises the
// whole tree at the frame rate (the idle-GPU repro: 100+ dirtied widgets
// under a settled Board, traced to Chip restyling on the first pass after
// every layout — its style key baked the bounds-derived corner radius, which
// Button's sizedStyle memo already owns per bounds).
func TestKanbanSteadyStateLayoutDirtiesNothing(t *testing.T) {
	installSelectionTheme(t)
	kb := testBoard()
	r := render.Rect{W: 600, H: 400}
	settleLayout(t, kb, r)
	for i := 0; i < 2; i++ {
		_ = kb.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
		kb.Layout(r)
		var dirtied []string
		var walk func(w core.Widget)
		walk = func(w core.Widget) {
			if w == nil {
				return
			}
			if w.Base().NeedsRepaint() {
				dirtied = append(dirtied, w.Base().ID())
			}
			for _, ch := range w.Children() {
				walk(ch)
			}
		}
		walk(kb)
		if len(dirtied) != 0 {
			t.Fatalf("pass %d: steady-state Kanban Layout dirtied %d widgets %v — layout must be side-effect free", i, len(dirtied), dirtied)
		}
	}
}
