package tests

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// touchTreeDropCounter is a TreeDnDDelegate that forwards every entry point to
// the Tree's built-in row reorder while counting OnDrop.
type touchTreeDropCounter struct {
	tt    *inputs.Tree
	drops int
}

func (d *touchTreeDropCounter) builtin(fn func()) {
	d.tt.SetDnDDelegate(nil)
	defer d.tt.SetDnDDelegate(d)
	fn()
}

func (d *touchTreeDropCounter) StartDrag(at render.Point) *dnd.Payload {
	var p *dnd.Payload
	d.builtin(func() { p = d.tt.StartDrag(at) })
	return p
}

func (d *touchTreeDropCounter) AcceptedTypes() []string {
	var types []string
	d.builtin(func() { types = d.tt.AcceptedTypes() })
	return types
}

func (d *touchTreeDropCounter) OnDragEnter(ev *core.DragEvent) {
	d.builtin(func() { d.tt.OnDragEnter(ev) })
}

func (d *touchTreeDropCounter) OnDragOver(ev *core.DragEvent) {
	d.builtin(func() { d.tt.OnDragOver(ev) })
}

func (d *touchTreeDropCounter) OnDragLeave(ev *core.DragEvent) {
	d.builtin(func() { d.tt.OnDragLeave(ev) })
}

func (d *touchTreeDropCounter) OnDrop(ev *core.DropEvent) bool {
	d.drops++
	var ok bool
	d.builtin(func() { ok = d.tt.OnDrop(ev) })
	return ok
}

// TestTouchLongPressDragReordersTreeRow holds a finger on row A for a
// long-press and then moves to row B: the press arms the Tree as a drag
// source, the post-long-press moves start the drag, and the drop reorders the
// two rows exactly as the mouse DragGesture does in TestDnDWidgets.
func TestTouchLongPressDragReordersTreeRow(t *testing.T) {
	tt := newDnDTree("dnd-touch-tree")
	counter := &touchTreeDropCounter{tt: tt}
	tt.SetDnDDelegate(counter)
	const w, h = 600, 400
	_ = tt.Measure(render.Constraints{MaxW: w, MaxH: h})
	tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	y0, ok0 := tt.RowCenterY(0)
	y1, ok1 := tt.RowCenterY(1)
	if !ok0 || !ok1 {
		t.Fatalf("RowCenterY before drag: (%d,%v) (%d,%v)", y0, ok0, y1, ok1)
	}
	from := render.Point{X: tt.Bounds().X + 4, Y: y0}
	to := render.Point{X: tt.Bounds().X + 4, Y: y1 + (y1-y0)/2 - 3}

	steps := []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: from.X, Y: from.Y},
		{Kind: testutil.GestureWait, Frames: 30},
	}
	const moveSteps = 8
	for i := 1; i <= moveSteps; i++ {
		x := from.X + (to.X-from.X)*i/moveSteps
		y := from.Y + (to.Y-from.Y)*i/moveSteps
		steps = append(steps, testutil.Step{Kind: testutil.GestureTouch, ID: 1, X: x, Y: y})
	}
	steps = append(steps, testutil.Step{Kind: testutil.GestureLift, ID: 1})
	g := testutil.Gesture{Steps: steps}

	d, si, ctrl := newDnDDriver(t)
	active := 0
	problems := testutil.RunGesture(t, tt, w, h, g, func(testutil.Frame) {
		if ctrl.Active() {
			active++
		}
		testutil.AssertDragVisible(t, ctrl)
	}, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	if active == 0 {
		t.Fatal("the touch drag never went active after the long-press")
	}
	if counter.drops != 1 {
		t.Fatalf("OnDrop fired %d times, want exactly 1", counter.drops)
	}
	vis := tt.VisibleNodes()
	if len(vis) != 2 || vis[0].Label != "B" || vis[1].Label != "A" {
		labels := []string{"?", "?"}
		for i, n := range vis {
			if i < 2 {
				labels[i] = n.Label
			}
		}
		t.Fatalf("order after touch drag = %q, want [B A]", labels[:len(vis)])
	}
}
