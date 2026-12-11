package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// TestOverlayFSM exercises sequences of overlay operations (open dialog, press
// ESC, click inside/outside, open/dismiss popup, etc.) and asserts the confirmed
// invariants after every step. A failing subtest names the sequence and step
// where the invariant was violated.
//
// Invariants confirmed by user on 2026-05-27 (menu-specific invariants 3–6
// dropped: the List-based inputs.Menu lives on the popup layer, not the
// overlay+CaptureMouse layer, so it's covered by the popup invariants below):
//
//  1. dispatcher.Captured() is nil or exactly one known widget at all times.
//  2. Dialog.Show sets Captured to that dialog; Dialog.Close clears it.
//  7. Two dialogs opened: both remain open (Dialog is not DismissibleOverlay); newer dialog captures.
//  8. Dialog.Close on stacked dialog: closed dialog removed, capture stack pops to the dialog underneath (modal stacks restore properly).
//  9. ESC while dialog is focused: dialog hides, capture released.
//  10. DismissOnBackdropClick=true + outside click: dialog hides.
//  11. DismissOnBackdropClick=false + outside click: dialog stays open.
//  12. Popup (ComboBox-style): click outside popup bounds dismisses it; OnDismiss fires exactly once.
//  13. DismissPopup idempotent: calling twice fires OnDismiss exactly once.
//  14. Capture stops bubble: ancestors above captured widget do not receive events (regression test in dispatch package).
//  15. Show→Hide→Show→Hide round-trip: fully closed (IsOpen=false, Captured!=dialog).
func TestOverlayFSM(t *testing.T) {
	for _, seq := range overlaySeeds {
		seq := seq
		t.Run(seq.name, func(t *testing.T) {
			s := newFSMState(t)
			for i, op := range seq.ops {
				s.step = fmt.Sprintf("step %d", i+1)
				op(s)
				s.checkStructural()
				if t.Failed() {
					return
				}
			}
		})
	}
}

// ── State ──────────────────────────────────────────────────────────────────

const (
	fsmW = 800
	fsmH = 600
)

// fsmState holds live overlay/dispatch state for one sequence run.
type fsmState struct {
	t      *testing.T
	step   string
	d      *dispatch.Dispatcher
	root   core.Widget
	dlgs   []*dialogs.Dialog
	popups []*fakePopupWidget
}

func newFSMState(t *testing.T) *fsmState {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	d.AttachOverlayLayer(overlay.NewLayer())

	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: fsmW, H: fsmH})

	return &fsmState{t: t, d: d, root: root}
}

// checkStructural asserts invariants that must hold after every op:
//   - Captured() is nil or one of the known overlay widgets (invariant 1).
//   - No closed dialog holds capture (invariant 2).
func (s *fsmState) checkStructural() {
	s.t.Helper()
	cap := s.d.Captured()

	if cap != nil {
		found := false
		for _, d := range s.dlgs {
			if core.Widget(d) == cap {
				found = true
			}
		}
		for _, p := range s.popups {
			if core.Widget(p) == cap {
				found = true
			}
		}
		if !found {
			s.t.Errorf("[%s] invariant 1: Captured() %q is not one of the known widgets", s.step, cap.ID())
		}
	}

	for _, d := range s.dlgs {
		if !d.IsOpen() && cap == core.Widget(d) {
			s.t.Errorf("[%s] invariant 2: closed dialog %q still holds Captured()", s.step, d.ID())
		}
	}
}

// topOpenDialog returns the last-registered still-open dialog, or nil.
func (s *fsmState) topOpenDialog() *dialogs.Dialog {
	for i := len(s.dlgs) - 1; i >= 0; i-- {
		if s.dlgs[i].IsOpen() {
			return s.dlgs[i]
		}
	}
	return nil
}

// ── Fake popup ─────────────────────────────────────────────────────────────

// fakePopupWidget is a minimal popup.Popup for testing. Embedding *core.BaseWidget
// satisfies core.Widget (including Draw, Measure, Layout, etc.).
//
// **invariant:** dismissCount monotonically increases by 1 per DismissPopup call
// that finds this popup registered.
type fakePopupWidget struct {
	*core.BaseWidget
	dismissCount int
}

func newFakePopupWidget(id string, bounds render.Rect) *fakePopupWidget {
	p := &fakePopupWidget{BaseWidget: core.NewBaseWidget(id)}
	p.SetBounds(bounds)
	return p
}

// OnDismiss satisfies popup.Popup. Increments dismissCount on each call.
func (p *fakePopupWidget) OnDismiss() { p.dismissCount++ }

// DrawOverlay is a no-op; the fake popup has no visual.
func (p *fakePopupWidget) DrawOverlay(_ *ebiten.Image) {}

// ── Operation type ─────────────────────────────────────────────────────────

type fsmOp func(*fsmState)

// ── Operations ─────────────────────────────────────────────────────────────

// opOpenDialog creates and shows a modal dialog (DismissOnBackdropClick=true).
func opOpenDialog() fsmOp {
	return func(s *fsmState) {
		id := fmt.Sprintf("dlg-%d", len(s.dlgs))
		d := dialogs.NewDialog(id)
		s.dlgs = append(s.dlgs, d)
		d.Show(fsmW, fsmH)
	}
}

// opOpenDialogNoDismiss creates a dialog that does not close on backdrop click.
func opOpenDialogNoDismiss() fsmOp {
	return func(s *fsmState) {
		id := fmt.Sprintf("dlg-%d", len(s.dlgs))
		d := dialogs.NewDialog(id)
		d.DismissOnBackdropClick = false
		s.dlgs = append(s.dlgs, d)
		d.Show(fsmW, fsmH)
	}
}

func opCloseTopDialog() fsmOp {
	return func(s *fsmState) {
		if d := s.topOpenDialog(); d != nil {
			d.Close()
		}
	}
}

// opPressEsc fires an ESC key event to the currently focused widget.
func opPressEsc() fsmOp {
	return func(s *fsmState) {
		focused := s.d.Focused()
		if focused == nil {
			return
		}
		if cb := focused.Base().OnKeyDown; cb != nil {
			cb(&core.KeyEvent{ID: core.NextEventID(), Key: core.KeyEscape, When: time.Now()})
		}
	}
}

// opClickInside simulates a click at the centre of the top open overlay.
func opClickInside() fsmOp {
	return func(s *fsmState) {
		var target core.Widget
		if d := s.topOpenDialog(); d != nil {
			target = d
		}
		if target == nil {
			return
		}
		b := target.Bounds()
		pt := render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}
		s.d.SimulateMouseDown(s.root, core.MouseButtonLeft, pt, 0, time.Now())
	}
}

// opClickOutside simulates a click well outside all overlay bounds.
func opClickOutside() fsmOp {
	return func(s *fsmState) {
		// Bottom-right corner, well outside any dialog or menu.
		pt := render.ScreenPoint{X: fsmW - 5, Y: fsmH - 5}
		s.d.SimulateMouseDown(s.root, core.MouseButtonLeft, pt, 0, time.Now())
	}
}

func opOpenDropdown() fsmOp {
	return func(s *fsmState) {
		id := fmt.Sprintf("drop-%d", len(s.popups))
		p := newFakePopupWidget(id, render.Rect{X: 100, Y: 100, W: 150, H: 80})
		s.popups = append(s.popups, p)
		popup.ShowPopup(p)
	}
}

func opCloseTopDropdown() fsmOp {
	return func(s *fsmState) {
		for i := len(s.popups) - 1; i >= 0; i-- {
			if s.popups[i].dismissCount == 0 {
				popup.DismissPopup(s.popups[i])
				return
			}
		}
	}
}

// ── Assertion operations ────────────────────────────────────────────────────
// These are embedded directly in sequences and call s.t.Errorf on failure.

func assertDlgOpen(i int, want bool) fsmOp {
	return func(s *fsmState) {
		if i >= len(s.dlgs) {
			s.t.Errorf("[%s] assertDlgOpen(%d): only %d dialogs exist", s.step, i, len(s.dlgs))
			return
		}
		if got := s.dlgs[i].IsOpen(); got != want {
			s.t.Errorf("[%s] assertDlgOpen(%d): IsOpen=%v, want %v", s.step, i, got, want)
		}
	}
}

// assertCapturedID checks the captured widget's ID. Pass "" to assert nil capture.
func assertCapturedID(wantID string) fsmOp {
	return func(s *fsmState) {
		cap := s.d.Captured()
		gotID := ""
		if cap != nil {
			gotID = cap.ID()
		}
		if gotID != wantID {
			s.t.Errorf("[%s] assertCapturedID: got %q, want %q", s.step, gotID, wantID)
		}
	}
}

func assertDismissCount(i, want int) fsmOp {
	return func(s *fsmState) {
		if i >= len(s.popups) {
			s.t.Errorf("[%s] assertDismissCount(%d): only %d popups exist", s.step, i, len(s.popups))
			return
		}
		if got := s.popups[i].dismissCount; got != want {
			s.t.Errorf("[%s] assertDismissCount(%d): got %d, want %d", s.step, i, got, want)
		}
	}
}

// ── Seed sequences ─────────────────────────────────────────────────────────

type overlaySeq struct {
	name string
	ops  []fsmOp
}

var overlaySeeds = []overlaySeq{
	// (Menus formerly participated here on the overlay+CaptureMouse layer;
	// the List-based inputs.Menu lives on the popup layer instead, so the
	// menu-specific overlay invariants no longer apply and those seeds were
	// removed. Dialog + popup coverage below is unaffected.)

	// Invariant 7: two dialogs stack without dismissing each other.
	{
		name: "two_dialogs_stack",
		ops: []fsmOp{
			opOpenDialog(),
			assertDlgOpen(0, true),
			opOpenDialog(),
			assertDlgOpen(0, true), // first stays open
			assertDlgOpen(1, true), // second also open
			assertCapturedID("dlg-1"),
		},
	},

	// Invariant 8: closing top dialog does not restore capture to the lower one.
	{
		name: "stacked_dialogs_hide_top",
		ops: []fsmOp{
			opOpenDialog(),
			opOpenDialog(),
			assertDlgOpen(0, true),
			assertDlgOpen(1, true),
			opCloseTopDialog(),
			assertDlgOpen(1, false),
			assertDlgOpen(0, true),
			// Capture stack pops dlg-1 → restores dlg-0's modal capture.
			// The underlying dialog reclaims focus naturally, as modal
			// dialog stacks expect; the alternative (clear-on-pop) left
			// the underneath dialog visually open but inert.
			assertCapturedID("dlg-0"),
		},
	},

	// Invariant 9: ESC closes the focused dialog.
	{
		name: "esc_closes_dialog",
		ops: []fsmOp{
			opOpenDialog(),
			assertDlgOpen(0, true),
			opPressEsc(),
			assertDlgOpen(0, false),
			assertCapturedID(""),
		},
	},

	// Invariant 10: backdrop click closes dialog (DismissOnBackdropClick=true).
	{
		name: "backdrop_click_dismisses_dialog",
		ops: []fsmOp{
			opOpenDialog(),
			assertDlgOpen(0, true),
			opClickOutside(),
			assertDlgOpen(0, false),
			assertCapturedID(""),
		},
	},

	// Invariant 11: backdrop click does NOT close dialog (DismissOnBackdropClick=false).
	{
		name: "backdrop_no_dismiss",
		ops: []fsmOp{
			opOpenDialogNoDismiss(),
			assertDlgOpen(0, true),
			opClickOutside(),
			assertDlgOpen(0, true), // dialog stays open
		},
	},

	// Invariant 13: DismissPopup idempotent — OnDismiss fires exactly once.
	{
		name: "double_dismiss_popup_idempotent",
		ops: []fsmOp{
			opOpenDropdown(),
			assertDismissCount(0, 0),
			opCloseTopDropdown(),
			assertDismissCount(0, 1),
			opCloseTopDropdown(), // already gone — no-op
			assertDismissCount(0, 1),
		},
	},

	// Invariant 15: Show→Hide→Show→Hide round-trip fully closes.
	{
		name: "show_hide_roundtrip",
		ops: []fsmOp{
			opOpenDialog(),
			opCloseTopDialog(),
			assertDlgOpen(0, false),
			assertCapturedID(""),
			opOpenDialog(),
			opCloseTopDialog(),
			assertDlgOpen(1, false),
			assertCapturedID(""),
		},
	},

	// Invariant 12: popup click outside dismisses it.
	{
		name: "popup_outside_click_dismisses",
		ops: []fsmOp{
			opOpenDropdown(),
			assertDismissCount(0, 0),
			opClickOutside(), // dispatcher.DismissMissed routes through popup layer
			assertDismissCount(0, 1),
		},
	},

	// Dialog closed, then popup — capture is nil between them.
	{
		name: "dialog_close_then_popup",
		ops: []fsmOp{
			opOpenDialog(),
			opCloseTopDialog(),
			assertCapturedID(""),
			opOpenDropdown(),
			assertDismissCount(0, 0),
			opCloseTopDropdown(),
			assertDismissCount(0, 1),
		},
	},

	// Click inside a dialog does not close it.
	{
		name: "click_inside_dialog_stays_open",
		ops: []fsmOp{
			opOpenDialog(),
			assertDlgOpen(0, true),
			opClickInside(),
			assertDlgOpen(0, true),
		},
	},
}
