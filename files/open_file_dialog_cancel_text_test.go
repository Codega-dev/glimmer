package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// TestDialogGlimmerFilesCancelIsText pins the normative footer rule for the
// open-file dialog's glimmer file: the Cancel button (id suffix ".cancel")
// is a Text button beside the Filled Open action.
func TestDialogGlimmerFilesCancelIsText(t *testing.T) {
	d := NewOpenFileDialog("test-open-file-dialog")
	cancel, ok := core.FindByID(d, d.ID()+".cancel").(*inputs.Button)
	if !ok {
		t.Fatalf("no %q button", d.ID()+".cancel")
	}
	if got := cancel.Variant; got != theme.ButtonText {
		t.Errorf("cancel Variant: got %v, want ButtonText", got)
	}
}
