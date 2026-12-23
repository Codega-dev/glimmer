package numberinputshots

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestVariantOutlinedDiffersFromWithLabel guards the twin scenes apart:
// numberinput-with-label and numberinput-variant-outlined render
// identically when they share a value, because Outlined is the default
// variant, so the outlined scene must keep a different value.
func TestVariantOutlinedDiffersFromWithLabel(t *testing.T) {
	a := shotWithLabel().Make()
	b := shotVariantOutlined().Make()
	if b.Variant() != theme.TextInputOutlined {
		t.Fatalf("numberinput-variant-outlined: Variant() = %v, want theme.TextInputOutlined", b.Variant())
	}
	if a.Value() == b.Value() {
		t.Fatalf("numberinput-variant-outlined must differ from numberinput-with-label: both have value %v", a.Value())
	}
}
