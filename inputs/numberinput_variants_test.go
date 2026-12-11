package inputs_test

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/cmd/widget-shots/numberinputshots"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestNumberInputVariants exercises every NumberInput shot factory from
// cmd/widget-shots/numberinputshots and asserts the widget's observable
// state matches the variant's intent. Mirrors the Tree-side
// tree_variants_test.go layered approach: cheap state assertions in the
// fast loop, visual verification via the widget-shots binary + the
// docs/numberinput-verification.md reviewer doc.
//
// The shot factories are shared with the widget-shots binary so this
// suite stays in lockstep with what reviewers see in docs/shots/
// numberinput-*.png.
func TestNumberInputVariants(t *testing.T) {
	for _, shot := range numberinputshots.All() {
		shot := shot
		t.Run(shot.Name, func(t *testing.T) {
			n := shot.Make()
			n.Layout(render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H})
			checkVariantState(t, shot.Name, n)
		})
	}
}

func checkVariantState(t *testing.T, name string, n *inputs.NumberInput) {
	t.Helper()
	switch name {
	case "numberinput-default":
		if n.Value() != 0 {
			t.Errorf("Value: want 0, got %v", n.Value())
		}
		if n.Step != 1 {
			t.Errorf("Step: want 1 (default), got %v", n.Step)
		}
		if n.Digits != 3 {
			t.Errorf("Digits: want 3 (default), got %d", n.Digits)
		}
		if n.Decimals != -1 {
			t.Errorf("Decimals: want -1 (integer-render default), got %d", n.Decimals)
		}
		if got := n.Label(); got != "Number" {
			t.Errorf("Label: want %q, got %q", "Number", got)
		}
		assertInputText(t, n, "0")

	case "numberinput-positive":
		if n.Value() != 42 {
			t.Errorf("Value: want 42, got %v", n.Value())
		}
		assertInputText(t, n, "42")

	case "numberinput-negative":
		if n.Value() != -7 {
			t.Errorf("Value: want -7, got %v", n.Value())
		}
		assertInputText(t, n, "-7")

	case "numberinput-with-min-max":
		if n.Min != 0 || n.Max != 100 {
			t.Errorf("range: want [0,100], got [%v,%v]", n.Min, n.Max)
		}
		if n.Value() != 50 {
			t.Errorf("Value: want 50, got %v", n.Value())
		}
		assertInputText(t, n, "50")

	case "numberinput-at-min":
		if n.Value() != 0 {
			t.Errorf("Value: want 0, got %v", n.Value())
		}
		assertInputText(t, n, "0")

	case "numberinput-at-max":
		if n.Value() != 100 {
			t.Errorf("Value: want 100, got %v", n.Value())
		}
		assertInputText(t, n, "100")

	case "numberinput-with-step":
		if n.Step != 5 {
			t.Errorf("Step: want 5, got %v", n.Step)
		}
		if n.Value() != 15 {
			t.Errorf("Value: want 15, got %v", n.Value())
		}

	case "numberinput-decimals":
		if n.Decimals != 2 {
			t.Errorf("Decimals: want 2, got %d", n.Decimals)
		}
		assertInputText(t, n, "3.14")

	case "numberinput-digits-narrow":
		if n.Digits != 1 {
			t.Errorf("Digits: want 1, got %d", n.Digits)
		}

	case "numberinput-digits-wide":
		if n.Digits != 8 {
			t.Errorf("Digits: want 8, got %d", n.Digits)
		}
		assertInputText(t, n, "12345678")

	case "numberinput-error":
		if !n.Error() {
			t.Errorf("Error: want true")
		}
		if got := n.HelperText(); got != "" {
			t.Errorf("HelperText: want empty, got %q", got)
		}
		if got := n.ErrorText(); got != "" {
			t.Errorf("ErrorText: want empty, got %q", got)
		}

	case "numberinput-error-custom-text":
		if !n.Error() {
			t.Errorf("Error: want true")
		}
		if n.ErrorText() != "Required for shipping calculation" {
			t.Errorf("ErrorText: want %q, got %q",
				"Required for shipping calculation", n.ErrorText())
		}

	case "numberinput-error-derived-text":
		if !n.Error() {
			t.Errorf("Error: want true")
		}
		if n.ErrorText() != "" {
			t.Errorf("ErrorText: want empty (rely on derived), got %q", n.ErrorText())
		}
		// Effective error text must come from the bounds.
		if n.Min != 0 || n.Max != 10 {
			t.Errorf("range: want [0,10], got [%v,%v]", n.Min, n.Max)
		}

	case "numberinput-with-helper":
		if n.Error() {
			t.Errorf("Error: want false")
		}
		if !strings.Contains(n.HelperText(), "Pick a value") {
			t.Errorf("HelperText: want a 'Pick a value...' message, got %q", n.HelperText())
		}

	case "numberinput-adornment-style":
		if n.SpinnerStyle != inputs.NumberInputAdornment {
			t.Errorf("SpinnerStyle: want NumberInputAdornment, got %v", n.SpinnerStyle)
		}
		if n.Value() != 5 {
			t.Errorf("Value: want 5, got %v", n.Value())
		}

	case "numberinput-spinner-style":
		if n.SpinnerStyle != inputs.NumberInputSpinner {
			t.Errorf("SpinnerStyle: want NumberInputSpinner, got %v", n.SpinnerStyle)
		}
		if n.Value() != 5 {
			t.Errorf("Value: want 5, got %v", n.Value())
		}

	case "numberinput-spinner-style-at-max":
		if n.SpinnerStyle != inputs.NumberInputSpinner {
			t.Errorf("SpinnerStyle: want NumberInputSpinner, got %v", n.SpinnerStyle)
		}
		if n.Value() != 10 || n.Max != 10 {
			t.Errorf("want Value=10 Max=10, got Value=%v Max=%v", n.Value(), n.Max)
		}

	case "numberinput-with-label":
		if got := n.Label(); got != "Quantity" {
			t.Errorf("Label: want %q, got %q", "Quantity", got)
		}
		if n.Value() != 3 {
			t.Errorf("Value: want 3, got %v", n.Value())
		}

	case "numberinput-with-label-required":
		if got := n.Label(); got != "Age" {
			t.Errorf("Label: want %q, got %q", "Age", got)
		}
		if !n.Input().Required {
			t.Errorf("Required: want true (propagated to embedded TextInput)")
		}

	case "numberinput-disabled":
		if n.Enabled() {
			t.Errorf("Enabled: want false")
		}
		if n.Input().Enabled {
			t.Errorf("Input().Enabled: want false (propagated)")
		}
		if n.Value() != 42 {
			t.Errorf("Value: want 42, got %v", n.Value())
		}

	case "numberinput-readonly":
		if !n.ReadOnly() {
			t.Errorf("ReadOnly: want true")
		}
		if !n.Input().ReadOnly {
			t.Errorf("Input().ReadOnly: want true (propagated)")
		}
		if !n.Input().Enabled {
			t.Errorf("Input().Enabled: want true (ReadOnly keeps the chrome enabled)")
		}
		if n.Value() != 7 {
			t.Errorf("Value: want 7, got %v", n.Value())
		}

	case "numberinput-size-small":
		if n.Input().Size() != theme.TextInputSizeSmall {
			t.Errorf("Size: want Small")
		}
		if n.Value() != 5 {
			t.Errorf("Value: want 5, got %v", n.Value())
		}

	case "numberinput-variant-outlined":
		if n.Variant() != theme.TextInputOutlined {
			t.Errorf("Variant: want Outlined")
		}
		if got := n.Label(); got != "Quantity" {
			t.Errorf("Label: want %q, got %q", "Quantity", got)
		}
		if n.Value() != 17 {
			t.Errorf("Value: want 17, got %v", n.Value())
		}

	case "numberinput-with-prefix":
		if n.Input().StartAdornment == nil {
			t.Errorf("StartAdornment: want non-nil (prefix installed)")
		}
		if n.Value() != 199 {
			t.Errorf("Value: want 199, got %v", n.Value())
		}

	default:
		t.Fatalf("no state check defined for shot %q — add one when introducing a new variant", name)
	}
}

// assertInputText verifies the embedded TextInput reflects want. The
// TextInput's Text field is the rendered representation produced by
// refreshText(), so this also confirms Decimals / sign formatting work.
func assertInputText(t *testing.T, n *inputs.NumberInput, want string) {
	t.Helper()
	if got := n.Input().Text(); got != want {
		t.Errorf("input text: want %q, got %q", want, got)
	}
}
