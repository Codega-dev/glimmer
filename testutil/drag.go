package testutil

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// Shared gesture scripting for drag-and-drop interaction tests. These are
// the generic parts of the gesture harness (press/move/release scripts plus
// the every-frame visibility assertion) shared by glimmer's package tests
// and host suites: both drive the production dispatcher and
// drag controller through RunGesture, so a gesture that goes invisible or
// drops nowhere fails in either repo.
//
// **invariant:** none — see individual exported symbols.

// ClickGesture scripts a plain click at pt: hover, press, release. The
// dispatcher synthesizes OnClick from the down/up pairing exactly as with
// a real mouse.
func ClickGesture(pt render.Point) Gesture {
	return Gesture{Steps: []Step{
		{Kind: GestureMove, X: pt.X, Y: pt.Y},
		{Kind: GesturePress, X: pt.X, Y: pt.Y},
		{Kind: GestureRelease, X: pt.X, Y: pt.Y},
	}}
}

// DragGesture scripts the human gesture: hover the start point, press, move
// to the end point across steps frames, release. The total travel must cross
// the drag threshold (see dnd.PastThreshold — 8 px on either axis); each
// intermediate step lands within a frame of the last, mirroring a real
// pointer sweep.
func DragGesture(from, to render.Point, steps int) Gesture {
	if steps < 1 {
		steps = 1
	}
	g := Gesture{Steps: []Step{
		{Kind: GestureMove, X: from.X, Y: from.Y},
		{Kind: GesturePress, X: from.X, Y: from.Y},
	}}
	for i := 1; i <= steps; i++ {
		g.Steps = append(g.Steps, Step{Kind: GestureMove,
			X: from.X + (to.X-from.X)*i/steps, Y: from.Y + (to.Y-from.Y)*i/steps})
	}
	g.Steps = append(g.Steps, Step{Kind: GestureRelease, X: to.X, Y: to.Y})
	return g
}

// DragFeedback is the minimal drag-cue surface AssertDragVisible needs. It
// matches *dnd.DragController implicitly and is declared here so this package
// need not import dnd (which imports dispatch, which some testutil importers
// are tested by — a direct import would be an import cycle in test).
//
// **invariant:** Active reports whether a drag is in progress; when true,
// DragFeedbackVisible reports whether any cue is currently showing.
type DragFeedback interface {
	Active() bool
	DragFeedbackVisible() bool
}

// AssertDragVisible fails the test when a drag is active with no visible
// affordance this frame — no cursor ghost and no target inline preview. A
// drag that mutates the model invisibly reads as "nothing happened" and
// must fail. Call from RunGesture's observe on every frame; a nil or idle
// controller is a no-op so pre-threshold frames pass untouched.
func AssertDragVisible(t testing.TB, c DragFeedback) {
	t.Helper()
	if c == nil || !c.Active() {
		return
	}
	if !c.DragFeedbackVisible() {
		t.Errorf("drag active but INVISIBLE — no ghost and no target preview")
	}
}
