package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

func useEditorTouchTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func newTouchEditor(t *testing.T, id string, lineCount int) *Editor {
	t.Helper()
	src := strings.TrimRight(strings.Repeat("x\n", lineCount), "\n")
	e := NewEditorFromSource(id, src, PlainTextFlavor{})
	t.Cleanup(func() { e.Close() })
	return e
}

func newEditorTouchEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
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

// editorTouchPoints is every point the gesture's touch steps visit.
func editorTouchPoints(g testutil.Gesture) []render.Point {
	var pts []render.Point
	for _, s := range g.Steps {
		if s.Kind == testutil.GestureTouch {
			pts = append(pts, render.Point{X: s.X, Y: s.Y})
		}
	}
	return pts
}

// runEditorTouchGesture runs g through a fresh dispatcher and checks the
// hit-test property on every frame for every point the touch steps visit.
func runEditorTouchGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture) {
	t.Helper()
	d, si := newEditorTouchEnv(t)
	pts := editorTouchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

func TestEditorSwipeScrolls(t *testing.T) {
	useEditorTouchTheme(t)

	t.Run("swipe moves offset and selects nothing", func(t *testing.T) {
		const w, h = 400, 200
		e := newTouchEditor(t, "swipe-editor", 500)
		e.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})

		at := render.Point{X: 60, Y: 50}
		if e.CanScroll(at, 0, 0) {
			t.Fatal("CanScroll(at, 0, 0) = true, want false")
		}
		if e.CanScroll(at, 0, -1) {
			t.Fatal("CanScroll(at, 0, -1) at the top = true, want false")
		}
		if !e.CanScroll(at, 0, 1) {
			t.Fatal("CanScroll(at, 0, 1) with content below = false, want true")
		}
		if e.CanScroll(at, 1, 0) || e.CanScroll(at, -1, 0) {
			t.Fatal("editor claimed horizontal scrollability")
		}
		if rx, ry := e.ScrollBy(0, 0); rx != 0 || ry != 0 || e.ScrollOffset() != 0 {
			t.Fatalf("ScrollBy(0, 0) = (%d, %d), offset %d; want (0, 0), offset 0", rx, ry, e.ScrollOffset())
		}

		selectionBefore := e.Selection
		downs, ups, clicks := 0, 0, 0
		origDown := e.Base().OnMouseDown
		e.Base().OnMouseDown = func(ev *core.MouseEvent) {
			downs++
			if origDown != nil {
				origDown(ev)
			}
		}
		origUp := e.Base().OnMouseUp
		e.Base().OnMouseUp = func(ev *core.MouseEvent) {
			ups++
			if origUp != nil {
				origUp(ev)
			}
		}
		origClick := e.Base().OnClick
		e.Base().OnClick = func(ev *core.MouseEvent) {
			clicks++
			if origClick != nil {
				origClick(ev)
			}
		}

		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 150},
			{Kind: testutil.GestureTouch, ID: 1, X: 60, Y: 50},
			{Kind: testutil.GestureWait, Frames: 5},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		runEditorTouchGesture(t, e, w, h, g)

		if got := e.ScrollOffset(); got != 100 {
			t.Fatalf("ScrollOffset after 100 px swipe = %d, want 100", got)
		}
		if e.Selection != selectionBefore {
			t.Fatalf("swipe changed selection from %+v to %+v", selectionBefore, e.Selection)
		}
		if downs != 0 || ups != 0 || clicks != 0 {
			t.Fatalf("editor pointer events during swipe: down=%d up=%d click=%d, want all 0", downs, ups, clicks)
		}
	})

	t.Run("swipe past end chains to enclosing container", func(t *testing.T) {
		const hostW, hostH = 400, 300
		host := inputs.NewContainer("swipe-chain-host")
		host.SetVariant(theme.ContainerPlain)
		host.OverflowX = inputs.OverflowVisible
		host.OverflowY = inputs.OverflowAuto

		e := newTouchEditor(t, "swipe-chain-editor", 500)
		e.SetFixedSize(300, 200)
		host.AddChild(e)
		host.AddChild(testutil.NewFakeLeaf("swipe-chain-tail", 300, 400))

		// Lay out once so the editor's layout cache and bounds exist before we
		// park it at its end and choose a touch point inside it.
		host.Measure(render.Constraints{MaxW: hostW, MaxH: hostH})
		host.Layout(render.Rect{X: 0, Y: 0, W: hostW, H: hostH})
		e.SetScrollOffset(e.maxScrollOffset())
		maxOffset := e.ScrollOffset()
		if maxOffset <= 0 {
			t.Fatalf("setup: editor max scroll offset = %d, want > 0", maxOffset)
		}
		at := render.Point{X: 60, Y: 50}
		if e.CanScroll(at, 0, 1) {
			t.Fatal("CanScroll(at, 0, 1) at the editor's end = true, want false")
		}
		if !e.CanScroll(at, 0, -1) {
			t.Fatal("CanScroll(at, 0, -1) at the editor's end = false, want true")
		}

		b := e.Bounds()
		startY := b.Y + b.H - 50
		endY := startY - 100
		g := testutil.Gesture{Steps: []testutil.Step{
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + 60, Y: startY},
			{Kind: testutil.GestureTouch, ID: 1, X: b.X + 60, Y: endY},
			{Kind: testutil.GestureWait, Frames: 5},
			{Kind: testutil.GestureLift, ID: 1},
		}}
		runEditorTouchGesture(t, host, hostW, hostH, g)

		if got := e.ScrollOffset(); got != maxOffset {
			t.Fatalf("editor offset after swiping past its end = %d, want max %d", got, maxOffset)
		}
		if _, hostY := host.ScrollOffset(); hostY != 100 {
			t.Fatalf("enclosing container scroll offset y after 100 px past-end swipe = %d, want 100", hostY)
		}
	})
}

func TestEditorScrollbarThumbByTouch(t *testing.T) {
	useEditorTouchTheme(t)

	const w, h = 400, 200
	e := newTouchEditor(t, "thumb-editor", 500)
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	if !e.scrollbarVisible() {
		t.Fatal("setup: scrollbar should be visible")
	}
	thumb := e.scrollbarThumbRect()
	start := render.Point{X: thumb.X + thumb.W/2, Y: thumb.Y + thumb.H/2}
	if !e.InScrollbar(start) {
		t.Fatalf("InScrollbar(%+v) = false, want true for the thumb", start)
	}

	lastObserved := -1
	downFrame := -1
	origDown := e.Base().OnMouseDown
	e.Base().OnMouseDown = func(ev *core.MouseEvent) {
		if downFrame < 0 {
			downFrame = lastObserved + 1
		}
		if origDown != nil {
			origDown(ev)
		}
	}

	g := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: start.X, Y: start.Y},
		{Kind: testutil.GestureTouch, ID: 1, X: start.X, Y: start.Y + 40},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}

	d, si := newEditorTouchEnv(t)
	pts := editorTouchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
		lastObserved = frame.Index
	}
	for _, p := range testutil.RunGesture(t, e, w, h, g, observe, d, si) {
		t.Error(p)
	}

	if downFrame != 0 {
		t.Fatalf("OnMouseDown delivered at frame %d, want the touch-down frame 0", downFrame)
	}
	if got := e.ScrollOffset(); got <= 0 {
		t.Fatalf("scroll offset after thumb drag = %d, want > 0", got)
	}
	if moved := e.scrollbarThumbRect(); moved.Y <= thumb.Y {
		t.Fatalf("thumb did not drag down: before Y=%d, after Y=%d", thumb.Y, moved.Y)
	}
}
