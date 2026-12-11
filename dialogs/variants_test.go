package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestDialogCatalogVariantsPinPresentation checks the named variants route
// through the registered Variant field into SetVariant, and that applying
// Basic after an anchored one restores the centred modal.
func TestDialogCatalogVariantsPinPresentation(t *testing.T) {
	cases := map[string]DialogVariant{
		"Basic":        DialogCentered,
		"FullScreen":   DialogFullScreen,
		"AnchorTop":    DialogAnchorTop,
		"AnchorBottom": DialogAnchorBottom,
	}
	for name, want := range cases {
		d := NewDialog("d")
		d.SetVariant(DialogAnchorTop) // start somewhere else so Basic has to move it
		if err := catalog.ApplyVariant(d, "Dialog", name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := d.effectiveVariant(); got != want {
			t.Errorf("%s: effectiveVariant=%d, want %d", name, got, want)
		}
	}
}
