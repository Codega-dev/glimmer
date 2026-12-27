package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// TestDialogExampleHasOnePrimaryAction pins the Dialog Example's action
// band: exactly one Filled button, and Cancel as a Text button.
func TestDialogExampleHasOnePrimaryAction(t *testing.T) {
	entry, ok := catalog.Get("Dialog")
	if !ok {
		t.Fatal("Dialog not registered")
	}
	if entry.Example == nil {
		t.Fatal("Dialog has no Example")
	}
	d := entry.New("shot").(*Dialog)
	entry.Example(d)

	filled := 0
	for _, a := range d.Actions {
		sa, ok := a.(*shotAction)
		if !ok {
			t.Fatalf("action %T is not the Example's shotAction", a)
		}
		if sa.Variant == theme.ButtonFilled {
			filled++
		}
		if sa.label == "Cancel" && sa.Variant != theme.ButtonText {
			t.Errorf("Cancel variant: got %v, want ButtonText", sa.Variant)
		}
	}
	if filled != 1 {
		t.Errorf("Filled actions: got %d, want exactly 1", filled)
	}
	if len(d.Actions) != 2 {
		t.Errorf("actions: got %d, want Cancel and OK", len(d.Actions))
	}
}
