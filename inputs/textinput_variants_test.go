package inputs_test

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/textinputshots"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTextInputVariants exercises every TextInput shot factory from
// cmd/widget-shots/textinputshots and asserts the widget's observable
// state matches the variant's intent. Mirrors the Tree / NumberInput
// layered approach: cheap state assertions in the fast loop, visual
// verification via the widget-shots binary + the verification doc.
func TestTextInputVariants(t *testing.T) {
	for _, shot := range textinputshots.All() {
		shot := shot
		t.Run(shot.Name, func(t *testing.T) {
			ti := shot.Make()
			ti.Layout(render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H})
			checkTextInputVariantState(t, shot.Name, ti)
		})
	}
}

func checkTextInputVariantState(t *testing.T, name string, ti *inputs.TextInput) {
	t.Helper()
	switch name {
	case "textinput-empty":
		if ti.Text() != "" {
			t.Errorf("Text: want empty, got %q", ti.Text())
		}
		if ti.Label() != "" {
			t.Errorf("Label: want empty, got %q", ti.Label())
		}

	case "textinput-placeholder":
		if ti.Text() != "" {
			t.Errorf("Text: want empty (only Placeholder set), got %q", ti.Text())
		}
		if ti.Placeholder() != "Search products..." {
			t.Errorf("Placeholder: want %q, got %q", "Search products...", ti.Placeholder())
		}

	case "textinput-with-value":
		if ti.Text() != "Hello world" {
			t.Errorf("Text: want %q, got %q", "Hello world", ti.Text())
		}

	case "textinput-variant-outlined":
		if ti.Variant() != theme.TextInputOutlined {
			t.Errorf("Variant: want Outlined")
		}
		if ti.Label() != "Email" {
			t.Errorf("Label: want %q, got %q", "Email", ti.Label())
		}
		if ti.Text() != "billing@example.com" {
			t.Errorf("Text: want %q, got %q", "billing@example.com", ti.Text())
		}

	case "textinput-variant-filled":
		if ti.Variant() != theme.TextInputFilled {
			t.Errorf("Variant: want Filled")
		}

	case "textinput-size-small":
		if ti.Size() != theme.TextInputSizeSmall {
			t.Errorf("Size: want Small")
		}

	case "textinput-label-idle":
		if ti.Label() != "First name" {
			t.Errorf("Label: want %q, got %q", "First name", ti.Label())
		}
		if ti.Text() != "" {
			t.Errorf("Text: want empty (label should be idle), got %q", ti.Text())
		}
		if ti.IsFocused() {
			t.Errorf("IsFocused: want false (idle state)")
		}

	case "textinput-label-floated":
		if ti.Label() != "First name" {
			t.Errorf("Label: want %q, got %q", "First name", ti.Label())
		}
		if ti.Text() == "" {
			t.Errorf("Text: want non-empty (so label floats), got empty")
		}

	case "textinput-label-required":
		if !ti.Required {
			t.Errorf("Required: want true")
		}
		if ti.Type != theme.TextInputTypePassword {
			t.Errorf("Type: want Password")
		}

	case "textinput-label-focused":
		if !ti.IsFocused() {
			t.Errorf("IsFocused: want true")
		}
		if ti.Text() != "" {
			t.Errorf("Text: want empty (label floats due to focus alone)")
		}

	case "textinput-type-password":
		if ti.Type != theme.TextInputTypePassword {
			t.Errorf("Type: want Password")
		}

	case "textinput-variant-password":
		if ti.Type != theme.TextInputTypePassword || !ti.RevealToggle {
			t.Errorf("Type/RevealToggle: want Password + true")
		}
		if ti.EndAdornment == nil {
			t.Errorf("EndAdornment: want the reveal toggle")
		}

	case "textinput-type-number":
		if ti.Type != theme.TextInputTypeNumber {
			t.Errorf("Type: want Number")
		}

	case "textinput-type-email":
		if ti.Type != theme.TextInputTypeEmail {
			t.Errorf("Type: want Email")
		}

	case "textinput-helper":
		if !strings.Contains(ti.HelperText(), "characters") {
			t.Errorf("HelperText: want a characters message, got %q", ti.HelperText())
		}
		if ti.Error() {
			t.Errorf("Error: want false (HelperText path, not ErrorText)")
		}

	case "textinput-error":
		if !ti.Error() {
			t.Errorf("Error: want true")
		}
		if ti.ErrorText() != "" {
			t.Errorf("ErrorText: want empty, got %q", ti.ErrorText())
		}

	case "textinput-error-text":
		if !ti.Error() {
			t.Errorf("Error: want true")
		}
		if !strings.Contains(ti.ErrorText(), "valid email") {
			t.Errorf("ErrorText: want a 'valid email' message, got %q", ti.ErrorText())
		}

	case "textinput-counter":
		if ti.MaxLength != 20 {
			t.Errorf("MaxLength: want 20, got %d", ti.MaxLength)
		}
		if !ti.ShowCounter {
			t.Errorf("ShowCounter: want true")
		}

	case "textinput-start-adornment":
		if ti.StartAdornment == nil {
			t.Errorf("StartAdornment: want non-nil")
		}
		if ti.EndAdornment != nil {
			t.Errorf("EndAdornment: want nil")
		}

	case "textinput-end-adornment":
		if ti.EndAdornment == nil {
			t.Errorf("EndAdornment: want non-nil")
		}
		if ti.StartAdornment != nil {
			t.Errorf("StartAdornment: want nil")
		}

	case "textinput-both-adornments":
		if ti.StartAdornment == nil {
			t.Errorf("StartAdornment: want non-nil")
		}
		if ti.EndAdornment == nil {
			t.Errorf("EndAdornment: want non-nil")
		}

	case "textinput-disabled":
		if ti.Enabled {
			t.Errorf("Enabled: want false (disabled state)")
		}

	case "textinput-readonly":
		if !ti.ReadOnly {
			t.Errorf("ReadOnly: want true")
		}
		if !ti.Enabled {
			t.Errorf("Enabled: want true (ReadOnly keeps chrome enabled)")
		}

	case "textinput-focused":
		if !ti.IsFocused() {
			t.Errorf("IsFocused: want true")
		}

	case "textinput-multiline":
		if !ti.Multiline {
			t.Errorf("Multiline: want true")
		}
		if !strings.Contains(ti.Text(), "\n") {
			t.Errorf("Text: want a newline, got %q", ti.Text())
		}

	case "textinput-multiline-minrows":
		if !ti.Multiline {
			t.Errorf("Multiline: want true")
		}
		if ti.MinRows != 4 {
			t.Errorf("MinRows: want 4, got %d", ti.MinRows)
		}

	case "textinput-multiline-scrolled":
		if !ti.Multiline {
			t.Errorf("Multiline: want true")
		}
		if ti.MaxRows != 3 {
			t.Errorf("MaxRows: want 3, got %d", ti.MaxRows)
		}
		if lines := strings.Count(ti.Text(), "\n") + 1; lines <= ti.MaxRows {
			t.Errorf("Text line count (%d) must exceed MaxRows (%d) to demonstrate scrolling", lines, ti.MaxRows)
		}

	case "textinput-multiline-resizable":
		if !ti.Multiline {
			t.Errorf("Multiline: want true")
		}
		if !ti.Resizable {
			t.Errorf("Resizable: want true (SE-corner handle should paint)")
		}

	default:
		t.Fatalf("no state check defined for shot %q — add one when introducing a new variant", name)
	}
}

// TestTextInputPasswordVariant: the built-in Password variant pins the masked
// shape (Type + RevealToggle) and the toggle appears with text. No widget-shots
// factory exists for it (that package is outside this change's surface).
func TestTextInputPasswordVariant(t *testing.T) {
	ti := inputs.NewTextInput("pw")
	if err := catalog.ApplyVariant(ti, "TextInput", "Password"); err != nil {
		t.Fatalf("ApplyVariant: %v", err)
	}
	ti.SetText("hunter2")
	ti.Layout(render.Rect{W: 320, H: 130})
	checkTextInputVariantState(t, "textinput-variant-password", ti)
}
