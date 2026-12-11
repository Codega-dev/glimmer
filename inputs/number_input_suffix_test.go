package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
)

// TestNumberInputSuffix verifies SetSuffix() installs an EndAdornment widget
// and that the numeric value is unaffected. The suffix is rendered as a
// separate widget (MUI InputAdornment style), not as text in the field.
func TestNumberInputSuffix(t *testing.T) {
	tests := []struct {
		name      string
		value     float64
		suffix    string
		decimals  int
		expectVal float64 // numeric value stored
	}{
		{
			name:      "integer with dp suffix",
			value:     42,
			suffix:    " dp",
			decimals:  -1,
			expectVal: 42,
		},
		{
			name:      "float with px suffix",
			value:     3.14,
			suffix:    " px",
			decimals:  2,
			expectVal: 3.14,
		},
		{
			name:      "motion duration with frames suffix",
			value:     300,
			suffix:    " frames",
			decimals:  -1,
			expectVal: 300,
		},
		{
			name:      "empty suffix",
			value:     100,
			suffix:    "",
			decimals:  -1,
			expectVal: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ni := NewNumberInput("test")
			ni.SetValue(tt.value)
			if tt.decimals >= 0 {
				ni.Decimals = tt.decimals
			}
			ni.SetSuffix(tt.suffix)

			// Check that the stored value is numeric only
			if ni.Value() != tt.expectVal {
				t.Errorf("expected value %v, got %v", tt.expectVal, ni.Value())
			}

			// Check that suffix was installed (or cleared if empty)
			if tt.suffix != "" {
				if ni.input.EndAdornment == nil {
					t.Errorf("expected EndAdornment to be set for suffix %q", tt.suffix)
				}
			} else {
				if ni.input.EndAdornment != nil {
					t.Errorf("expected EndAdornment to be nil when suffix is empty")
				}
			}
		})
	}
}

// TestNumberInputPrefix verifies SetPrefix() renders the prefix in the field.
func TestNumberInputPrefix(t *testing.T) {
	tests := []struct {
		name      string
		value     float64
		prefix    string
		expectVal float64 // numeric value should be unaffected
	}{
		{
			name:      "currency prefix",
			value:     99.99,
			prefix:    "$",
			expectVal: 99.99,
		},
		{
			name:      "unit prefix",
			value:     50,
			prefix:    "kg ",
			expectVal: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ni := NewNumberInput("test")
			ni.SetValue(tt.value)
			ni.SetPrefix(tt.prefix)

			// The prefix is added as a widget adornment, so the stored text value
			// should remain unchanged (no prefix in the numeric text field itself).
			// The important thing is that the numeric value is preserved.
			if ni.Value() != tt.expectVal {
				t.Errorf("expected value %v, got %v", tt.expectVal, ni.Value())
			}

			// Verify the prefix adornment was installed
			if tt.prefix != "" && ni.input.StartAdornment == nil {
				t.Errorf("expected StartAdornment to be set for prefix %q", tt.prefix)
			}
		})
	}
}

// TestNumberInputSuffixAndPrefix verifies both can be used together.
func TestNumberInputSuffixAndPrefix(t *testing.T) {
	ni := NewNumberInput("test")
	ni.Decimals = 1
	ni.SetValue(42.5)
	ni.SetPrefix("$")
	ni.SetSuffix(" USD")

	if ni.Value() != 42.5 {
		t.Errorf("expected value 42.5, got %v", ni.Value())
	}

	// The text field itself contains only the numeric value (formatted per Decimals)
	if ni.input.text != "42.5" {
		t.Errorf("expected numeric text only, got %q", ni.input.text)
	}

	// The prefix adornment should be set
	if ni.input.StartAdornment == nil {
		t.Errorf("expected StartAdornment to be set for prefix")
	}

	// The suffix adornment should be set
	if ni.input.EndAdornment == nil {
		t.Errorf("expected EndAdornment to be set for suffix")
	}
}

// TestNumberInputClearSuffixAndPrefix verifies clearing works.
func TestNumberInputClearSuffixAndPrefix(t *testing.T) {
	ni := NewNumberInput("test")
	ni.SetValue(100)
	ni.SetPrefix("$")
	ni.SetSuffix(" px")

	if ni.input.StartAdornment == nil {
		t.Error("prefix should be set initially")
	}
	if ni.input.EndAdornment == nil {
		t.Error("suffix should be set initially")
	}

	// Clear them
	ni.SetPrefix("")
	ni.SetSuffix("")

	if ni.input.StartAdornment != nil {
		t.Error("prefix should be cleared")
	}
	if ni.input.EndAdornment != nil {
		t.Error("suffix should be cleared")
	}

	if ni.input.text != "100" {
		t.Errorf("expected text %q after clearing, got %q", "100", ni.input.text)
	}
}

// TestNumberInputUnitsRoundTrip covers the inspector path: Prefix/Suffix set
// via SetPrefix/SetSuffix read back via Prefix()/Suffix(), and the catalog
// exposes both as string data fields so the designer surfaces them
// per-instance (bindings own them; variants never pin data).
func TestNumberInputUnitsRoundTrip(t *testing.T) {
	ni := NewNumberInput("units")
	if got := ni.Prefix(); got != "" {
		t.Errorf("default Prefix: want %q, got %q", "", got)
	}
	if got := ni.Suffix(); got != "" {
		t.Errorf("default Suffix: want %q, got %q", "", got)
	}
	ni.SetPrefix("$")
	ni.SetSuffix("s")
	if got := ni.Prefix(); got != "$" {
		t.Errorf("Prefix: want %q, got %q", "$", got)
	}
	if got := ni.Suffix(); got != "s" {
		t.Errorf("Suffix: want %q, got %q", "s", got)
	}

	w, ok := catalog.Get("NumberInput")
	if !ok {
		t.Fatal("NumberInput not in catalog")
	}
	byName := map[string]catalog.FieldSpec{}
	for _, f := range w.AllFields() {
		byName[f.Name] = f
	}
	for _, name := range []string{"Prefix", "Suffix"} {
		fs, ok := byName[name]
		if !ok {
			t.Fatalf("NumberInput catalog has no field %q", name)
		}
		if fs.Type != catalog.FieldString {
			t.Errorf("%s should be a FieldString, got %v", name, fs.Type)
		}
	}
	byName["Prefix"].Set(ni, "kg")
	if got := ni.Prefix(); got != "kg" {
		t.Errorf("Prefix via catalog: want %q, got %q", "kg", got)
	}
	if got := byName["Prefix"].Get(ni); got != "kg" {
		t.Errorf("Prefix Get via catalog: want %q, got %v", "kg", got)
	}
	byName["Suffix"].Set(ni, "px")
	if got := ni.Suffix(); got != "px" {
		t.Errorf("Suffix via catalog: want %q, got %q", "px", got)
	}
	if got := byName["Suffix"].Get(ni); got != "px" {
		t.Errorf("Suffix Get via catalog: want %q, got %v", "px", got)
	}
}

// TestNumberInputUnitsAreDataNotPinnable locks in the Fields placement of
// the units adornments: Prefix/Suffix are per-instance content (like Label
// and Placeholder), so a variant override targeting Suffix is refused at
// registration — variants pin features and style, never data. The canonical
// pinnable NumberInput shape is SpinnerStyle (a Features member): a variant
// pins the stepper layout, and ApplyVariant installs it.
func TestNumberInputUnitsAreDataNotPinnable(t *testing.T) {
	w, ok := catalog.Get("NumberInput")
	if !ok {
		t.Fatal("NumberInput not in catalog")
	}
	if !w.IsDataField("Suffix") {
		t.Error("Suffix should be a Fields (data) member: a unit label is content")
	}
	if !w.IsDataField("Prefix") {
		t.Error("Prefix should be a Fields (data) member: a unit label is content")
	}
	if err := catalog.TryRegisterVariant(catalog.Variant{
		Base:           "NumberInput",
		Name:           "TestSeconds",
		Summary:        "test-only units variant",
		FieldOverrides: []catalog.FieldOverride{{Field: "Suffix", Value: "s"}},
	}); err == nil {
		t.Error("TryRegisterVariant should refuse a variant that pins Suffix (data)")
	}

	catalog.RegisterVariant(catalog.Variant{
		Base:           "NumberInput",
		Name:           "TestStepper",
		Summary:        "test-only stepper-shape variant",
		FieldOverrides: []catalog.FieldOverride{{Field: "SpinnerStyle", Value: NumberInputSpinner}},
	})
	t.Cleanup(func() { catalog.UnregisterVariant("NumberInput", "TestStepper") })

	ni := NewNumberInput("variant-stepper")
	if err := catalog.ApplyVariant(ni, "NumberInput", "TestStepper"); err != nil {
		t.Fatalf("ApplyVariant: %v", err)
	}
	if ni.SpinnerStyle != NumberInputSpinner {
		t.Errorf("SpinnerStyle after ApplyVariant: want NumberInputSpinner, got %v", ni.SpinnerStyle)
	}
	if ni.upButton == nil || ni.downButton == nil {
		t.Error("Spinner style should install the flanking +/- buttons")
	}
}

// TestNumberInputSuffixCoexistsWithAdornmentSpinner is the regression for the
// shared EndAdornment slot: setting a units suffix must not drop the
// Adornment +/- column, and switching spinner styles must not drop the
// suffix. Both present compose in a numberEndGroup; either alone occupies
// the slot directly.
func TestNumberInputSuffixCoexistsWithAdornmentSpinner(t *testing.T) {
	installNumberTheme(t)
	ni := NewNumberInput("coexist")
	ni.SetSuffix("s")
	ni.SetSpinnerStyle(NumberInputAdornment)

	if ni.input.EndAdornment == nil {
		t.Fatal("EndAdornment should be set when suffix + adornment spinner coexist")
	}
	if _, ok := ni.input.EndAdornment.(*numberEndGroup); !ok {
		t.Fatalf("EndAdornment should be a *numberEndGroup, got %T", ni.input.EndAdornment)
	}
	if !ni.input.EndAdornmentFlush {
		t.Error("EndAdornmentFlush should be true while the spinner column is present")
	}

	// Dropping back to Plain keeps the suffix as a plain text adornment.
	ni.SetSpinnerStyle(NumberInputPlain)
	if ni.Suffix() != "s" {
		t.Errorf("Suffix should survive style swap, got %q", ni.Suffix())
	}
	if ni.input.EndAdornment == nil {
		t.Fatal("EndAdornment should remain set for the suffix in Plain style")
	}
	if _, ok := ni.input.EndAdornment.(*prefixAdornment); !ok {
		t.Errorf("Plain-style suffix should be a *prefixAdornment, got %T", ni.input.EndAdornment)
	}

	// Clearing the suffix empties the slot; re-adding the spinner alone
	// restores the bare spinner adornment.
	ni.SetSuffix("")
	if ni.input.EndAdornment != nil {
		t.Error("EndAdornment should be nil after clearing the suffix in Plain style")
	}
	ni.SetSpinnerStyle(NumberInputAdornment)
	if ni.input.EndAdornment != ni.adornment {
		t.Error("Adornment-only EndAdornment should be the spinner itself")
	}

	// The composed group measures and lays out without panic.
	ni.SetSuffix("frames")
	ni.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 60})
	if ni.input.EndAdornment == nil {
		t.Error("EndAdornment should be set after layout with suffix + spinner")
	}
}
