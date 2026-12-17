package testutil

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Step kinds understood by RunGesture.
const (
	GestureMove    = "move"
	GesturePress   = "press"
	GestureRelease = "release"
	GestureKey     = "key"
	GestureKeyUp   = "keyup"
	GestureType    = "type"
	GestureWheel   = "wheel"
	GestureWait    = "wait"
	GestureTouch   = "touch"
	GestureLift    = "lift"
	GestureCancel  = "cancel"
)

// Step is one scripted input action. Kind is one of move | press | release |
// key | keyup | type | wheel | wait | touch | lift | cancel.
//
// **invariant:** Kind is one of the Gesture* constants; X/Y name the cursor or
// finger position, Button the mouse button, Key the keyboard key, Text the
// typed text, DX/DY the wheel delta, ID the finger for touch | lift | cancel,
// and Frames the frame count for wait (1 when unset).
type Step struct {
	Kind   string
	X, Y   int
	Button core.MouseButton
	Key    core.Key
	Text   string
	DX, DY float64
	Frames int
	ID     int
}

// Gesture is an ordered script of input steps.
//
// **invariant:** Steps run in order; each step holds for Frames frames
// (one when unset), so a wait step advances time with no input change.
type Gesture struct {
	Steps []Step
}

// Frame is one rendered frame observed during RunGesture.
//
// **invariant:** Index counts frames from zero within the run; Root is the
// laid-out tree and Image is that frame's rendered pixels.
type Frame struct {
	Index int
	Root  core.Widget
	Image *image.RGBA
}

// GestureDispatcher is the minimal dispatcher surface RunGesture drives. It
// is declared here so this package need not import dispatch: any dispatcher
// whose DispatchFrame routes scripted input (notably *dispatch.Dispatcher)
// satisfies it implicitly. The caller installs the active dispatcher, the
// script input source, and the drag layer before calling RunGesture.
//
// **invariant:** RunGesture calls DispatchFrame once per scripted frame, on the
// calling goroutine.
type GestureDispatcher interface {
	DispatchFrame(root core.Widget)
}

// GestureInput is the scripted input surface RunGesture mutates once per
// step. It mirrors the setters on *dispatch.ScriptInput, which satisfies it
// implicitly, so the caller constructs the real script input (and installs
// it via dispatch.SetInputSource) and hands it here without this package
// importing dispatch.
//
// **invariant:** RunGesture calls NextFrame once after each DispatchFrame, so
// input set during a step is visible to exactly one dispatched frame.
type GestureInput interface {
	MoveTo(x, y int)
	SetButton(b core.MouseButton, down bool)
	SetKey(k core.Key, down bool)
	SetWheel(dx, dy float64)
	Type(text string)
	Touch(id, x, y int)
	Lift(id int)
	CancelTouch(id int)
	NextFrame()
}

// gestureOverlay is the overlay paint surface RunGesture needs. It matches
// overlay.Overlay's method set and is declared locally so this package does
// not import overlay (which imports dispatch and would reintroduce the
// test-only import cycle this file exists to avoid).
type gestureOverlay interface {
	DrawOverlay(s canvas.Surface)
}

// RunGesture drives root through a scripted gesture on the caller's
// dispatcher and renders each frame headless. The caller installs a fresh
// dispatcher and script input (restoring both on cleanup) and attaches a
// drag controller so row drags run the production path; RunGesture then lays
// out root at (0,0,w,h), and per step mutates the script input, calls
// DispatchFrame, advances with NextFrame, renders to a fresh CPU surface
// exactly as the scene sweep's paintScene does (background fill plus the
// overlay pass), records negative/absurd bounds problems, and calls observe.
// It returns the problems.
func RunGesture(t testing.TB, root core.Widget, w, h int, g Gesture, observe func(Frame), d GestureDispatcher, si GestureInput) []string {
	t.Helper()
	if d == nil || si == nil {
		t.Fatalf("RunGesture needs a dispatcher and script input (wire dispatch.NewDispatcher + dispatch.NewScriptInput + a drag layer before calling)")
	}

	_ = root.Measure(render.Constraints{MaxW: w, MaxH: h})
	root.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})

	var problems []string
	frameIdx := 0
	for _, s := range g.Steps {
		n := s.Frames
		if n <= 0 {
			n = 1
		}
		for i := 0; i < n; i++ {
			if i == 0 {
				applyGestureStep(si, s)
			}
			d.DispatchFrame(root)
			si.NextFrame()
			surf, frameProblems := renderGestureFrame(root, w, h)
			problems = append(problems, frameProblems...)
			if observe != nil {
				observe(Frame{Index: frameIdx, Root: root, Image: surf.Image()})
			}
			frameIdx++
		}
	}
	return problems
}

// applyGestureStep mutates the script input once for a step. Wait advances
// frames with no change; multi-frame non-wait steps hold their state after
// the first frame (a held button stays held, wheel/chars fire once).
func applyGestureStep(si GestureInput, s Step) {
	switch s.Kind {
	case GestureMove:
		si.MoveTo(s.X, s.Y)
	case GesturePress:
		si.MoveTo(s.X, s.Y)
		si.SetButton(s.Button, true)
	case GestureRelease:
		si.MoveTo(s.X, s.Y)
		si.SetButton(s.Button, false)
	case GestureKey:
		si.SetKey(s.Key, true)
	case GestureKeyUp:
		si.SetKey(s.Key, false)
	case GestureType:
		si.Type(s.Text)
	case GestureWheel:
		si.MoveTo(s.X, s.Y)
		si.SetWheel(s.DX, s.DY)
	case GestureTouch:
		si.Touch(s.ID, s.X, s.Y)
	case GestureLift:
		si.Lift(s.ID)
	case GestureCancel:
		si.CancelTouch(s.ID)
	case GestureWait:
		// No change: hover settles and double-click timing advances.
	default:
		panic(fmt.Sprintf("gesture: unknown step kind %q", s.Kind))
	}
}

// renderGestureFrame paints root onto a fresh CPU surface over the theme's
// container colour (mirroring the scene sweep's paintScene, overlay pass
// included) and reports negative/absurd bounds. A panicking Draw is reported
// as a problem rather than aborting the run.
func renderGestureFrame(root core.Widget, w, h int) (surf *canvas.CPUSurface, problems []string) {
	bg := theme.Active().Tokens.SurfaceDim
	if bg.A == 0 {
		bg = color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff}
	}
	surf = canvas.NewCPUSurface(w, h)
	surf.FillRect(image.Rect(0, 0, w, h), bg)
	func() {
		defer func() {
			if r := recover(); r != nil {
				problems = append(problems, fmt.Sprintf("Draw panicked: %v", r))
			}
		}()
		root.Draw(surf)
		if ov, ok := root.(gestureOverlay); ok {
			ov.DrawOverlay(surf)
		}
	}()
	problems = append(problems, gestureBoundsProblems(root)...)
	return surf, problems
}

// gestureBoundsProblems copies the scene sweep's saneBoundsProblems rule: no
// negative or absurd sizes. Containment is deliberately not asserted —
// scrolled content legitimately extends past its viewport.
func gestureBoundsProblems(root core.Widget) []string {
	const absurd = 1 << 20
	const maxDepth = 64
	var out []string
	var walk func(w core.Widget, depth int)
	walk = func(w core.Widget, depth int) {
		if w == nil || depth > maxDepth || len(out) > 4 {
			return
		}
		b := w.Bounds()
		switch {
		case b.W < 0 || b.H < 0:
			out = append(out, fmt.Sprintf("Layout: %s got negative bounds %+v", w.ID(), b))
		case b.W > absurd || b.H > absurd:
			out = append(out, fmt.Sprintf("Layout: %s got bounds %+v, past any real surface", w.ID(), b))
		}
		for _, c := range w.Children() {
			walk(c, depth+1)
		}
	}
	walk(root, 0)
	return out
}
