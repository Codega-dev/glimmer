package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// TestDialogGlimmerFilesCancelIsText pins the normative footer rule for the
// glimmer-file dialogs: the Cancel button (id suffix ".cancel") is a Text
// button beside the confirming Filled action.
func TestDialogGlimmerFilesCancelIsText(t *testing.T) {
	for _, tc := range []struct {
		name string
		root core.Widget
	}{
		{"image", NewImageDialog("test-image-dialog")},
		{"link", NewLinkDialog("test-link-dialog")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cancel, ok := core.FindByID(tc.root, tc.root.ID()+".cancel").(*inputs.Button)
			if !ok {
				t.Fatalf("no %q button", tc.root.ID()+".cancel")
			}
			if got := cancel.Variant; got != theme.ButtonText {
				t.Errorf("cancel Variant: got %v, want ButtonText", got)
			}
		})
	}
}
