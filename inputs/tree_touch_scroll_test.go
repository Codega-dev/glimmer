package inputs_test

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

func newTreeTouchEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	return d, si
}

func treeTouchPoints(g testutil.Gesture) []render.Point {
	var pts []render.Point
	for _, s := range g.Steps {
		if s.Kind == testutil.GestureTouch {
			pts = append(pts, render.Point{X: s.X, Y: s.Y})
		}
	}
	return pts
}

func runTreeTouchGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture) {
	t.Helper()
	d, si := newTreeTouchEnv(t)
	pts := treeTouchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

func newScrollableTree(id string, rows int) *inputs.Tree {
	tt := inputs.NewTree(id)
	tt.OverflowY = inputs.OverflowAuto
	tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}, {Title: "State"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
		return inputs.NewLabel(n.Label+"-"+strconv.Itoa(col), n.Label)
	}
	items := make([]inputs.Row, 0, rows)
	for i := 0; i < rows; i++ {
		name := "row " + strconv.Itoa(i)
		items = append(items, inputs.Row{Key: inputs.RowKey("row-" + strconv.Itoa(i)), Label: name})
	}
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: items,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	tt.Refresh()
	return tt
}

func TestTreeSwipeScrollsWithoutSelecting(t *testing.T) {
	useLightTheme(t)
	tt := newScrollableTree("swipe-tree", 50)

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: 150},
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: 30},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTreeTouchGesture(t, tt, 320, 200, g)

	_, y := tt.ScrollOffset()
	if y != 120 {
		t.Fatalf("ScrollOffset y after 120 px swipe = %d, want 120", y)
	}
	if got := len(tt.SelectedNodes()); got != 0 {
		t.Fatalf("selected rows after swipe = %d, want 0", got)
	}

	// A swipe past its end moves an enclosing OverflowY Auto Container.
	outer := inputs.NewContainer("outer")
	outer.SetVariant(theme.ContainerPlain)
	outer.OverflowX = inputs.OverflowVisible
	outer.OverflowY = inputs.OverflowAuto
	inner := newScrollableTree("inner-tree", 5)
	inner.SetFixedSize(320, 120)
	outer.AddChild(inner)
	outer.AddChild(testutil.NewFakeLeaf("tail", 320, 600))

	g2 := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: 100},
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: 20},
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: -180},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTreeTouchGesture(t, outer, 320, 220, g2)

	_, innerY := inner.ScrollOffset()
	_, outerY := outer.ScrollOffset()
	if innerY <= 0 {
		t.Fatalf("inner tree did not scroll on chained swipe, y=%d bounds=%v totalRows=%d", innerY, inner.Bounds(), inner.TotalRowsHeight())
	}
	if outerY <= 0 {
		t.Fatalf("outer container did not scroll past tree end, outerY=%d innerY=%d innerBounds=%v totalRows=%d", outerY, innerY, inner.Bounds(), inner.TotalRowsHeight())
	}
}

func TestTreeTapSelectsOnce(t *testing.T) {
	useLightTheme(t)
	tt := newScrollableTree("tap-tree", 10)
	// Tap on first data row area. Header takes top strip; y=60 lands on a row.
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 100, Y: 60},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTreeTouchGesture(t, tt, 320, 200, g)

	sel := tt.SelectedNodes()
	if len(sel) != 1 {
		t.Fatalf("selected rows after tap = %d, want 1; bounds=%v", len(sel), tt.Bounds())
	}
}
