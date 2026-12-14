package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

func TestGanttCriticalPathLongestChain(t *testing.T) {
	edges := []GanttEdge{
		{From: "a", To: "b"},
		{From: "b", To: "c"},
		{From: "a", To: "side"},
	}
	crit := GanttCriticalPath(edges)
	if want := []RowKey{"a", "b", "c"}; !reflect.DeepEqual(crit, want) {
		t.Errorf("critical path = %v, want %v (side branch excluded)", crit, want)
	}
	if got := GanttCriticalPath(nil); len(got) != 0 {
		t.Errorf("empty edges critical = %v, want empty", got)
	}
}

func TestGanttOverlayWiringEndToEnd(t *testing.T) {
	tasks := ganttTestTasks()
	src := GanttFixture(tasks)
	tt := NewTree("overlay")
	tt.SetSource(src)
	tt.Layout(newGanttTestBounds())
	var rows []Row
	src.Page("", 0, 0, func(p Page, err error) { rows = p.Items })
	tt.SetupGantt(ganttTestScale(), rows, 2, 600)
	tt.Layout(newGanttTestBounds())
	edges := []GanttEdge{{From: "design", To: "build"}}
	tt.GanttOverlay = &GanttOverlayConfig{
		Edges:        edges,
		Critical:     GanttCriticalPath(edges),
		ShowToday:    true,
		ShowBoundary: true,
	}
	// Must not panic with a live overlay, scrolled or not.
	s := canvas.NewCPUSurface(900, 400)
	tt.Draw(s)
	tt.ScrollX = 120
	tt.Layout(newGanttTestBounds())
	tt.Draw(s)
}
