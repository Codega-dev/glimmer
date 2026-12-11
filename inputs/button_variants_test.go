package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/cmd/widget-shots/buttonshots"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonVariants exercises every Button shot factory from
// cmd/widget-shots/buttonshots and asserts the widget's observable state
// matches the variant's intent. Mirrors numberinput_variants_test.go.
func TestButtonVariants(t *testing.T) {
	for _, shot := range buttonshots.All() {
		shot := shot
		t.Run(shot.Name, func(t *testing.T) {
			b := shot.Make()
			b.Layout(render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H})
			checkButtonState(t, shot.Name, b)
		})
	}
}

func checkButtonState(t *testing.T, name string, b *inputs.Button) {
	t.Helper()
	switch name {
	case "button-filled":
		assertVariant(t, b, theme.ButtonFilled)
		assertEnabled(t, b, true)
		assertText(t, b, "Submit")

	case "button-outlined":
		assertVariant(t, b, theme.ButtonOutlined)
		assertEnabled(t, b, true)
		assertText(t, b, "Cancel")

	case "button-elevated":
		assertVariant(t, b, theme.ButtonElevated)
		assertEnabled(t, b, true)
		assertText(t, b, "Upload")

	case "button-text":
		assertVariant(t, b, theme.ButtonText)
		assertEnabled(t, b, true)
		assertText(t, b, "Learn more")

	case "button-tab":
		assertVariant(t, b, theme.ButtonTab)
		if !b.Checkable {
			t.Errorf("Checkable: want true")
		}
		if b.Checked() {
			t.Errorf("Checked: want false (idle tab)")
		}
		assertText(t, b, "Tab one")

	case "button-tab-selected":
		assertVariant(t, b, theme.ButtonTab)
		if !b.Checkable {
			t.Errorf("Checkable: want true")
		}
		if !b.Checked() {
			t.Errorf("Checked: want true (selected tab)")
		}
		assertText(t, b, "Active tab")

	case "button-filled-disabled":
		assertVariant(t, b, theme.ButtonFilled)
		assertEnabled(t, b, false)

	case "button-outlined-disabled":
		assertVariant(t, b, theme.ButtonOutlined)
		assertEnabled(t, b, false)

	case "button-text-disabled":
		assertVariant(t, b, theme.ButtonText)
		assertEnabled(t, b, false)

	case "button-start-icon":
		assertVariant(t, b, theme.ButtonFilled)
		if got := b.Label.IconName; got != "save" {
			t.Errorf("IconName: want %q, got %q", "save", got)
		}
		if b.Label.EndIconName != "" {
			t.Errorf("EndIconName: want empty, got %q", b.Label.EndIconName)
		}
		assertText(t, b, "Save")

	case "button-end-icon":
		assertVariant(t, b, theme.ButtonFilled)
		if got := b.Label.EndIconName; got != "arrow_forward" {
			t.Errorf("EndIconName: want %q, got %q", "arrow_forward", got)
		}
		if b.Label.IconName != "" {
			t.Errorf("IconName: want empty, got %q", b.Label.IconName)
		}
		assertText(t, b, "Continue")

	case "button-start-and-end-icon":
		if b.Label.IconName != "cloud" {
			t.Errorf("IconName: want %q, got %q", "cloud", b.Label.IconName)
		}
		if b.Label.EndIconName != "arrow_forward" {
			t.Errorf("EndIconName: want %q, got %q", "arrow_forward", b.Label.EndIconName)
		}
		assertText(t, b, "Upload")

	case "button-size-small":
		assertVariant(t, b, theme.ButtonFilled)
		if b.Size != theme.ButtonSizeSmall {
			t.Errorf("Size: want Small, got %v", b.Size)
		}

	case "button-size-large":
		assertVariant(t, b, theme.ButtonFilled)
		if b.Size != theme.ButtonSizeLarge {
			t.Errorf("Size: want Large, got %v", b.Size)
		}

	case "button-loading":
		assertVariant(t, b, theme.ButtonFilled)
		if !b.Loading {
			t.Errorf("Loading: want true")
		}

	case "button-loading-outlined":
		assertVariant(t, b, theme.ButtonOutlined)
		if !b.Loading {
			t.Errorf("Loading: want true")
		}

	case "button-full-width":
		if !b.FullWidth {
			t.Errorf("FullWidth: want true")
		}
		assertText(t, b, "Continue")

	case "button-checkable-checked":
		if !b.Checkable {
			t.Errorf("Checkable: want true")
		}
		if !b.Checked() {
			t.Errorf("Checked: want true")
		}
		assertText(t, b, "On")

	default:
		t.Fatalf("no state check defined for shot %q — add one when introducing a new variant", name)
	}
}

func assertVariant(t *testing.T, b *inputs.Button, want theme.ButtonVariant) {
	t.Helper()
	if b.Variant != want {
		t.Errorf("Variant: want %v, got %v", want, b.Variant)
	}
}

func assertEnabled(t *testing.T, b *inputs.Button, want bool) {
	t.Helper()
	if b.Enabled != want {
		t.Errorf("Enabled: want %v, got %v", want, b.Enabled)
	}
}

func assertText(t *testing.T, b *inputs.Button, want string) {
	t.Helper()
	if got := b.Label.Text; got != want {
		t.Errorf("Text: want %q, got %q", want, got)
	}
}
