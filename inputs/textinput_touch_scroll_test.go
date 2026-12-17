package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func newTextInputTouchEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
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

func textInputGesturePoints(g testutil.Gesture) []render.Point {
	var pts []render.Point
	for _, s := range g.Steps {
		if s.Kind == testutil.GestureTouch {
			pts = append(pts, render.Point{X: s.X, Y: s.Y})
		}
	}
	return pts
}

// runTextInputGesture runs g through a fresh dispatcher and checks the
// hit-test property on every frame for every point the gesture's touch
// steps visit.
func runTextInputGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture) {
	t.Helper()
	d, si := newTextInputTouchEnv(t)
	pts := textInputGesturePoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

func textInputRowHeight() int {
	if h := render.UITextHeight; h > 0 {
		return h
	}
	return 16
}

func watchTextInputButton(btn *Button) (downs, ups, clicks int) {
	origDown := btn.Base().OnMouseDown
	btn.Base().OnMouseDown = func(ev *core.MouseEvent) {
		downs++
		if origDown != nil {
			origDown(ev)
		}
	}
	origUp := btn.Base().OnMouseUp
	btn.Base().OnMouseUp = func(ev *core.MouseEvent) {
		ups++
		if origUp != nil {
			origUp(ev)
		}
	}
	origClick := btn.Base().OnClick
	btn.Base().OnClick = func(ev *core.MouseEvent) {
		clicks++
		if origClick != nil {
			origClick(ev)
		}
	}
	return downs, ups, clicks
}

func TestMultilineTextInputSwipeScrolls(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.MaxRows = 2
	ti.SetText("a\nb\nc\nd\ne\nf\ng\nh") // 8 lines; maxScroll = 6
	btn := NewButton("btn", "B")
	downs, ups, clicks := watchTextInputButton(btn)
	root := NewContainer("root")
	root.AddChild(ti)
	root.AddChild(btn)
	root.Measure(render.Constraints{MaxW: 240, MaxH: 200})
	root.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	b := ti.Bounds()
	rowH := textInputRowHeight()
	D := 3 * rowH
	x := b.X + b.W/2
	y0 := b.Y + b.H/2
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: x, Y: y0},
		{Kind: testutil.GestureTouch, ID: 1, X: x, Y: y0 - D},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTextInputGesture(t, root, 240, 200, g)
	d := ti.scrollLine*rowH - D
	if d < 0 {
		d = -d
	}
	if d >= rowH {
		t.Fatalf("scrollLine %d: |scrollLine*rowHeight - fingerDistance| = %d, want < rowHeight %d", ti.scrollLine, d, rowH)
	}
	if downs != 0 || ups != 0 || clicks != 0 {
		t.Fatalf("button events during pan: down=%d up=%d click=%d, want all 0", downs, ups, clicks)
	}
}

func TestMultilineTextInputSwipePastLastLineMovesEnclosingContainer(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.MaxRows = 1
	ti.SetText("a\nb\nc\nd\ne") // 5 lines; maxScroll = 4
	root := NewContainer("root")
	root.OverflowY = OverflowAuto
	root.AddChild(ti)
	root.AddChild(testutil.NewFakeLeaf("tail", 100, 400))
	root.Measure(render.Constraints{MaxW: 240, MaxH: 200})
	root.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	b := ti.Bounds()
	rowH := textInputRowHeight()
	D := 5 * rowH // past maxScroll*rowH = 4*rowH
	x := b.X + b.W/2
	y0 := b.Y + b.H/2
	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: x, Y: y0},
		{Kind: testutil.GestureTouch, ID: 1, X: x, Y: y0 - D},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runTextInputGesture(t, root, 240, 200, g)
	if ti.scrollLine != ti.maxScrollLine() {
		t.Fatalf("scrollLine = %d, want maxScrollLine %d", ti.scrollLine, ti.maxScrollLine())
	}
	_, y := root.ScrollOffset()
	if y <= 0 {
		t.Fatalf("enclosing container ScrollOffset y = %d, want > 0 after a swipe past the TextInput's last line", y)
	}
}

func TestTextInputScrollByContract(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.MaxRows = 2
	ti.SetText("a\nb\nc\nd\ne")
	rx, ry := ti.ScrollBy(0, 0)
	if rx != 0 || ry != 0 {
		t.Fatalf("ScrollBy(0, 0) = (%d, %d), want (0, 0)", rx, ry)
	}
	if ti.CanScroll(render.Point{}, 0, 0) {
		t.Fatal("CanScroll(at, 0, 0) should be false")
	}
	s := NewTextInput("s")
	if s.CanScroll(render.Point{}, 0, 1) || s.CanScroll(render.Point{}, 1, 0) {
		t.Fatal("single-line input CanScroll should be false")
	}
	rx, ry = s.ScrollBy(0, 5)
	if rx != 0 || ry != 5 {
		t.Fatalf("single-line ScrollBy(0, 5) = (%d, %d), want (0, 5)", rx, ry)
	}
	ni := NewTextInput("ni")
	ni.Multiline = true
	ni.MaxRows = 5
	ni.SetText("a\nb")
	if ni.CanScroll(render.Point{}, 0, 1) {
		t.Fatal("non-overflowing multiline input CanScroll should be false")
	}
	if !ti.CanScroll(render.Point{}, 0, 1) {
		t.Fatal("scrollable multiline input CanScroll(0, 1) should be true")
	}
}
