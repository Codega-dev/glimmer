package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

func TestProbeTap(t *testing.T) {
	noHover(t)
	tt := touchTree(t, ActionsRevealAlways, 3)
	nodes := tt.VisibleNodes()
	tt.Select(nodes[1])
	tt.Layout(tt.Bounds())
	slot := tt.rowDeleteRect(1)
	p := render.Point{X: slot.X + slot.W/2, Y: slot.Y + slot.H/2}
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	t.Logf("HoverAvailable before=%v", core.HoverAvailable())
	d.SimulateClick(tt, core.MouseButtonLeft, render.ScreenPoint(p), core.Modifiers(0), time.Now())
	t.Logf("AFTER: rows=%d sel=%d hover=%v", len(tt.VisibleNodes()), tt.SelectionCount(), core.HoverAvailable())
	_ = render.Rect{}
}
