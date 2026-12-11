package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// TestAccordion_VariantDefaultsToRounded pins the zero value: existing
// callers that never touch Variant keep the legacy soft-cornered chrome.
func TestAccordion_VariantDefaultsToRounded(t *testing.T) {
	c := NewAccordion("c", "Section")
	if c.variant != AccordionRounded {
		t.Errorf("new Accordion Variant should be AccordionRounded, got %d", c.variant)
	}
	if got := c.Variant(); got != AccordionRounded {
		t.Errorf("Variant should be AccordionRounded, got %d", got)
	}
}

// TestAccordion_SetVariantSwitchesChrome covers the setter.
func TestAccordion_SetVariantSwitchesChrome(t *testing.T) {
	c := NewAccordion("c", "Section")
	c.SetVariant(AccordionRounded)
	if got := c.Variant(); got != AccordionRounded {
		t.Errorf("Variant should be AccordionRounded after SetVariant, got %d", got)
	}
	c.SetVariant(AccordionSquare)
	if got := c.Variant(); got != AccordionSquare {
		t.Errorf("Variant should be AccordionSquare after SetVariant, got %d", got)
	}
}

// TestAccordionVariantsAreRegistered pins the Accordion's named chrome
// variants. Until they existed the widget had none at all, so the designer's
// inspector had nothing to filter against and offered the raw field set with
// no variant provenance — and no variant picker.
func TestAccordionVariantsAreRegistered(t *testing.T) {
	got := map[string]bool{}
	for _, name := range catalog.Variants("Accordion") {
		got[name] = true
	}
	for _, want := range []string{"Rounded", "Square"} {
		if !got[want] {
			t.Errorf("Accordion is missing the %q variant (registered: %v)", want, catalog.Variants("Accordion"))
		}
	}
	for _, vi := range catalog.VariantsInfo("Accordion") {
		if !vi.BuiltIn {
			t.Errorf("Accordion variant %q should be BuiltIn", vi.Name)
		}
	}
}

// TestAccordionVariantsApplyAndFilter checks both halves of a variant: the
// field override really configures the widget (through SetVariant), and the
// inspector allow-list leaves out what the variant already decides.
func TestAccordionVariantsApplyAndFilter(t *testing.T) {
	cases := []struct {
		variant string
		want    AccordionVariant
	}{
		{"Rounded", AccordionRounded},
		{"Square", AccordionSquare},
	}
	for _, tc := range cases {
		t.Run(tc.variant, func(t *testing.T) {
			v, ok := catalog.LookupVariant("Accordion", tc.variant)
			if !ok {
				t.Fatalf("no %q variant", tc.variant)
			}
			a := NewAccordion("a", "Section")
			if err := catalog.ApplyVariant(a, "Accordion", tc.variant); err != nil {
				t.Fatalf("ApplyVariant %s: %v", tc.variant, err)
			}
			if got := a.Variant(); got != tc.want {
				t.Errorf("Variant = %v, want %v", got, tc.want)
			}

			shown := map[string]bool{}
			for _, f := range v.InspectorFields {
				shown[f] = true
			}
			for _, f := range []string{"Title", "IconName", "IconPosition", "Expanded",
				"Fill", "TextColor", "BorderColor", "BorderWidth"} {
				if !shown[f] {
					t.Errorf("%q should leave %s for the designer to set", tc.variant, f)
				}
			}
			for _, f := range []string{"Variant"} {
				if shown[f] {
					t.Errorf("%q surfaces %s, which the variant already decides", tc.variant, f)
				}
			}
		})
	}
}

// TestAccordionStyleDefaultsFollowTheme pins the default look: with no style
// overrides every eff* accessor resolves to the same token Draw painted
// before the slots existed, so existing accordions render pixel-identical.
func TestAccordionStyleDefaultsFollowTheme(t *testing.T) {
	a := NewAccordion("a", "Section")
	tok := theme.Active().Tokens
	if got := a.effFill(); got != theme.ColorValueForColor(tok.SurfaceDim) {
		t.Errorf("effFill default = %v, want SurfaceDim", got)
	}
	wantText := theme.ColorValueForColor(tok.OnSurface)
	if tc := tok.UITextStyles[theme.UITextStyleTitle].Color; tc.A > 0 {
		wantText = theme.ColorValueForColor(tc)
	}
	if got := a.effText(); got != wantText {
		t.Errorf("effText default = %v, want %v", got, wantText)
	}
	if got := a.effBorderColor(); got != theme.ColorValueForColor(tok.OutlineVariant) {
		t.Errorf("effBorderColor default = %v, want OutlineVariant", got)
	}
	if got := a.effBorderWidth(); got != (theme.DimValue{Literal: 1}) {
		t.Errorf("effBorderWidth default = %v, want {Literal: 1}", got)
	}
}

// TestAccordionStyleOverridesRoundTrip covers the inspector path: a style
// value written through the catalog FieldSpec Set reads back through Get and
// through the eff* accessor Draw paints with.
func TestAccordionStyleOverridesRoundTrip(t *testing.T) {
	w, ok := catalog.Get("Accordion")
	if !ok {
		t.Fatal("Accordion not in catalog")
	}
	byName := map[string]catalog.FieldSpec{}
	for _, f := range w.AllFields() {
		byName[f.Name] = f
	}
	for _, name := range []string{"Fill", "TextColor", "BorderColor"} {
		fs, ok := byName[name]
		if !ok {
			t.Fatalf("Accordion catalog has no Style field %q", name)
		}
		if fs.Type != catalog.FieldColor {
			t.Errorf("%s should be a FieldColor, got %v", name, fs.Type)
		}
	}
	if fs, ok := byName["BorderWidth"]; !ok || fs.Type != catalog.FieldDim {
		t.Fatalf("Accordion catalog has no FieldDim BorderWidth")
	}

	a := NewAccordion("a", "Section")
	want := color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	byName["Fill"].Set(a, theme.ColorValueForColor(want))
	if got := a.effFill(); got != theme.ColorValueForColor(want) {
		t.Errorf("effFill override = %v, want %v", got, theme.ColorValueForColor(want))
	}
	if got := byName["Fill"].Get(a); got != theme.ColorValueForColor(want) {
		t.Errorf("Fill Get = %v, want %v", got, theme.ColorValueForColor(want))
	}
	byName["BorderWidth"].Set(a, theme.DimValue{Literal: 3})
	if got := a.effBorderWidth(); got != (theme.DimValue{Literal: 3}) {
		t.Errorf("effBorderWidth override = %v, want {Literal: 3}", got)
	}
	// A zero DimValue is the unset sentinel framework-wide (see
	// DimValue.IsZero), so it reads back as the derived width, not as 0.
	byName["BorderWidth"].Set(a, theme.DimValue{})
	if got := a.effBorderWidth(); got != (theme.DimValue{Literal: 1}) {
		t.Errorf("effBorderWidth zero = %v, want derived {Literal: 1}", got)
	}
}
