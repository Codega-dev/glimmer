package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestNumberInput_VariantSizeRoundTrip covers the proxy pair: what is set is
// what reads back, and the constructor defaults match TextInput's.
func TestNumberInput_VariantSizeRoundTrip(t *testing.T) {
	n := NewNumberInput("n")
	// Plan 690: a new field is Outlined (NumberInput builds its frame with
	// NewTextInput, so it follows).
	if n.Variant() != theme.TextInputOutlined {
		t.Errorf("default Variant: want Outlined, got %v", n.Variant())
	}
	if n.Size() != theme.TextInputSizeMedium {
		t.Errorf("default Size: want Medium, got %v", n.Size())
	}
	n.SetVariant(theme.TextInputBare)
	if n.Variant() != theme.TextInputBare {
		t.Errorf("Variant after SetVariant(Bare): got %v", n.Variant())
	}
	// The embedded field follows the proxy, so the painted surface changes too.
	if n.Input().Variant() != theme.TextInputBare {
		t.Errorf("embedded TextInput Variant: want Bare, got %v", n.Input().Variant())
	}
	n.SetSize(theme.TextInputSizeSmall)
	if n.Size() != theme.TextInputSizeSmall {
		t.Errorf("Size after SetSize(Small): got %v", n.Size())
	}
	if n.Input().Size() != theme.TextInputSizeSmall {
		t.Errorf("embedded TextInput Size: want Small, got %v", n.Input().Size())
	}
}
