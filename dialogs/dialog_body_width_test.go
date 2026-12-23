package dialogs_test

// External test package: the regression dialog is built from the real field
// and button widgets whose wrapping triggers the bug, and both inputs and
// themes import dialogs (inputs via colorpicker.go, themes via
// catalog_imports.go), so an internal test cannot import either. The tests
// run under themes.Light().

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// useLightTheme installs the light theme for the test, restoring the previous
// theme on cleanup.
func useLightTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// newWithdrawDialog builds the dialog garnish's Training page opens for a
// withdrawal: a Vertical layout host with a labelled TextInput carrying
// helper text and two buttons — the composition whose helper text wraps to
// an extra line at the dialog's body width.
func newWithdrawDialog(t *testing.T) *dialogs.Dialog {
	t.Helper()
	d := dialogs.NewDialog("withdraw-dialog")
	d.Title = "Withdraw run"
	d.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(4)))
	reason := inputs.NewTextInput("reason")
	reason.SetLabel("Reason")
	reason.SetHelperText("Kept on the run; the withdrawn step shows it.")
	d.AddChild(reason)
	d.AddChild(inputs.NewButton("withdraw", "Withdraw"))
	d.AddChild(inputs.NewButton("cancel", "Cancel"))
	return d
}

// bodyOf returns the dialog's body host — the only child a dialog with no
// actions and no header actions exposes.
func bodyOf(t *testing.T, d *dialogs.Dialog) core.Widget {
	t.Helper()
	kids := d.Children()
	if len(kids) != 1 {
		t.Fatalf("a dialog with no actions exposes only its body, got %d children", len(kids))
	}
	return kids[0]
}

// TestDialogBodyMeasuredAtFrameWidth is the regression for a frame sized
// from its body measured at a width the frame never uses. The body's natural
// width is below dlgMinW, so the frame clamps up to the minimum width and
// lays the body out wider than it was measured — where the helper text
// wraps to an extra line and the content runs taller than the frame
// reserved, escaping it. The body and every child must stay inside the
// frame.
func TestDialogBodyMeasuredAtFrameWidth(t *testing.T) {
	useLightTheme(t)
	d := newWithdrawDialog(t)
	d.Show(1000, 700)
	t.Cleanup(d.Close)

	frame := d.Bounds()
	body := bodyOf(t, d)
	if bb := body.Bounds(); bb.Bottom() > frame.Bottom() {
		t.Errorf("body %v escapes the dialog frame %v (bottom %d > %d)", bb, frame, bb.Bottom(), frame.Bottom())
	}
	for _, child := range body.Children() {
		cb := child.Bounds()
		if cb.X < frame.X || cb.Y < frame.Y || cb.Right() > frame.Right() || cb.Bottom() > frame.Bottom() {
			t.Errorf("body child %q %v escapes the dialog frame %v", child.ID(), cb, frame)
		}
	}
}

// TestDialogUpdateSettles pins that Update is inert on an open, settled
// dialog: the frame was sized from the body measured at the frame's own
// width, so the per-frame re-measure agrees with it and must not re-run
// sizeToScreen. (contentH itself is unexported and unreachable from this
// external package; the frame and body bounds are its observable — contentH
// only moves through sizeToScreen, which re-lays both.)
func TestDialogUpdateSettles(t *testing.T) {
	useLightTheme(t)
	d := newWithdrawDialog(t)
	d.Show(1000, 700)
	t.Cleanup(d.Close)

	frame := d.Bounds()
	bodyFrame := bodyOf(t, d).Bounds()

	d.Update()
	d.Update()

	if got := d.Bounds(); got != frame {
		t.Errorf("two Updates moved the dialog frame: %v after Show, %v after", frame, got)
	}
	if got := bodyOf(t, d).Bounds(); got != bodyFrame {
		t.Errorf("two Updates moved the body: %v after Show, %v after", bodyFrame, got)
	}
}
