package prompts

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// footerGroup unwraps Confirm's single footer action for white-box assertions.
func footerGroup(t *testing.T, message, confirmLabel string, onConfirm func()) *inputs.ButtonGroup {
	t.Helper()
	d := newConfirmDialog(message, confirmLabel, onConfirm)
	if len(d.Actions) != 1 {
		t.Fatalf("Actions: got %d entries, want 1 (the DialogActions group)", len(d.Actions))
	}
	g, ok := d.Actions[0].(*inputs.ButtonGroup)
	if !ok {
		t.Fatalf("Actions[0] is %T, want *inputs.ButtonGroup", d.Actions[0])
	}
	return g
}

func TestConfirmDialog_FooterIsDialogActionsGroup(t *testing.T) {
	g := footerGroup(t, "Delete row?", "Delete", nil)

	// The Dialog footer right-aligns its own actions, so the preset's spacer
	// is dropped at build: cancel + confirm with a single live gap.
	if g.Len() != 2 {
		t.Fatalf("Len: got %d, want 2 (cancel + confirm, spacer removed)", g.Len())
	}
	if !g.IsAction(0) || !g.IsAction(1) {
		t.Fatalf("both entries should be actions (IsAction 0=%v 1=%v)", g.IsAction(0), g.IsAction(1))
	}
	if g.IsDestination(0) || g.IsDestination(1) {
		t.Fatalf("footer entries must not be destinations (no selection, no stack page)")
	}
	if g.Active() != -1 {
		t.Fatalf("Active: got %d, want -1", g.Active())
	}
	cancel, confirm := g.Button(0), g.Button(1)
	if cancel.Text != "Cancel" {
		t.Errorf("cancel label: got %q, want %q", cancel.Text, "Cancel")
	}
	if confirm.Text != "Delete" {
		t.Errorf("confirm label: got %q, want the confirmLabel", confirm.Text)
	}
	// Preset emphasis, matching the old hand-rolled footer: Text dismissive
	// action, Filled confirming action.
	if got := cancel.Variant; got != theme.ButtonOutlined {
		t.Errorf("cancel Variant: got %v, want ButtonOutlined", got)
	}
	if got := confirm.Variant; got != theme.ButtonFilled {
		t.Errorf("confirm Variant: got %v, want ButtonFilled", got)
	}
	if g.Gap <= 0 {
		t.Errorf("Gap: got %d, want > 0 (disconnected actions)", g.Gap)
	}
}

func TestConfirmDialog_CancelDismissesWithoutConfirming(t *testing.T) {
	confirmed := 0
	d := newConfirmDialog("Delete row?", "Delete", func() { confirmed++ })
	d.Show(800, 600)
	if !d.IsOpen() {
		t.Fatalf("dialog should be open after Show")
	}

	g := d.Actions[0].(*inputs.ButtonGroup)
	g.Button(0).TriggerClick() // Cancel

	if d.IsOpen() {
		t.Errorf("dialog should be hidden after Cancel")
	}
	if confirmed != 0 {
		t.Errorf("onConfirm fired %d times after Cancel, want 0", confirmed)
	}
}

func TestConfirmDialog_ConfirmDismissesAndFires(t *testing.T) {
	confirmed := 0
	d := newConfirmDialog("Delete row?", "Delete", func() { confirmed++ })
	d.Show(800, 600)

	g := d.Actions[0].(*inputs.ButtonGroup)
	g.Button(1).TriggerClick() // Delete

	if d.IsOpen() {
		t.Errorf("dialog should be hidden after confirm")
	}
	if confirmed != 1 {
		t.Errorf("onConfirm fired %d times, want 1", confirmed)
	}
	if g.Active() != -1 {
		t.Errorf("Active after confirm: got %d, want -1 (actions never select)", g.Active())
	}

	// Lifecycle exploration: the dialog re-shows and fires again — the footer
	// survives a Hide/Show cycle with its emphasis intact.
	d.Show(800, 600)
	g.Button(1).TriggerClick()
	if confirmed != 2 {
		t.Errorf("onConfirm fired %d times after re-show + confirm, want 2", confirmed)
	}
	if d.IsOpen() {
		t.Errorf("dialog should be hidden after second confirm")
	}
}

func TestConfirmDialog_FooterGeometryParity(t *testing.T) {
	// Regression lock on the migration's pixel parity: the footer stays a
	// right-aligned pair at the dialog's Padding inset with a single 8px gap
	// (the preset gap == dlgActionGap), i.e. identical to the old two-button
	// row — the dropped spacer must not leave a second dead gap behind.
	d := newConfirmDialog("Delete row?", "Delete", nil)
	d.Show(800, 600)

	g := d.Actions[0].(*inputs.ButtonGroup)
	frame := d.Bounds()
	cancel, confirm := g.Button(0), g.Button(1)

	if got := frame.Right() - g.Bounds().Right(); got != d.Padding {
		t.Errorf("group trailing inset: got %d, want Padding %d", got, d.Padding)
	}
	if got := confirm.Bounds().X - cancel.Bounds().Right(); got != g.Gap {
		t.Errorf("inter-button gap: got %d, want single group Gap %d (no spacer slot)", got, g.Gap)
	}
	if g.Gap != 8 {
		t.Errorf("Gap: got %d, want 8 (preset Space(2) == dlgActionGap)", g.Gap)
	}
	if confirm.Bounds().Right() != g.Bounds().Right() {
		t.Errorf("confirm should end flush with the group (trailing entry)")
	}
}

func TestConfirm_NilAnchorShowsWithoutPanic(t *testing.T) {
	// Exploratory: Confirm tolerates a nil anchor (zero-size viewport) — it
	// must open and dismiss cleanly rather than panic in rootBounds/Show.
	d := Confirm(nil, "Delete row?", "Delete", nil)
	if !d.IsOpen() {
		t.Fatalf("dialog should be open after Confirm(nil, ...)")
	}
	d.Close()
	if d.IsOpen() {
		t.Errorf("dialog should be hidden after Hide")
	}
}
