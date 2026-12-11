package render

import "testing"

// R1 — MeasureTextWidth tab handling
// Catches CONDITIONALS_NEGATION at text_draw.go:52: inverting the `r == '\t'`
// guard would treat tabs as 1-cell characters instead of TabVisualWidth cells,
// making tabbed text measure the same as non-tabbed text.

func TestMeasureTextWidth_TabIsTabVisualWidthCells(t *testing.T) {
	tab := MeasureTextWidth("\t")
	want := TabVisualWidth * BasicGlyphAdvance
	if tab != want {
		t.Errorf("tab width: expected %d (%d*%d), got %d",
			want, TabVisualWidth, BasicGlyphAdvance, tab)
	}
}

func TestMeasureTextWidth_TabWiderThanChar(t *testing.T) {
	if MeasureTextWidth("\t") <= MeasureTextWidth("a") {
		t.Errorf("tab must measure wider than a single character")
	}
}

func TestMeasureTextWidth_MixedTabAndCharIsWider(t *testing.T) {
	// "a\tb" contains a tab; "ab" does not. The former must be wider.
	if MeasureTextWidth("a\tb") <= MeasureTextWidth("ab") {
		t.Errorf(`"a\tb" must measure wider than "ab"`)
	}
}

// R3 — BasicGlyphAdvance and text baseline guards in font.go init()
// Catches CONDITIONALS_NEGATION at font.go:273: inverting the `r > 0` guard
// means BasicGlyphAdvance is set only when adv.Round()==0, leaving it at the
// zero-value default and making all text measure as zero-width.
func TestFontInit_BasicMetricsPositive(t *testing.T) {
	if BasicGlyphAdvance <= 0 {
		t.Errorf("BasicGlyphAdvance must be >0 after init, got %d", BasicGlyphAdvance)
	}
	if BasicTextBaseline <= 0 {
		t.Errorf("BasicTextBaseline must be >0 after init, got %d", BasicTextBaseline)
	}
	if BasicTextHeight <= 0 {
		t.Errorf("BasicTextHeight must be >0 after init, got %d", BasicTextHeight)
	}
}

// R4 — UI font metric guards in font.go init()
// Catches CONDITIONALS_NEGATION at font.go:291,307,310: inverting any of the
// `a > 0` / `h > 0` guards leaves the corresponding baseline or height at
// zero, breaking UI text layout for small/standard UI elements.
func TestFontInit_UIMetricsPositive(t *testing.T) {
	if UITextBaseline <= 0 {
		t.Errorf("UITextBaseline must be >0 after init, got %d", UITextBaseline)
	}
	if UITextHeight <= 0 {
		t.Errorf("UITextHeight must be >0 after init, got %d", UITextHeight)
	}
	if UITextBaselineSmall <= 0 {
		t.Errorf("UITextBaselineSmall must be >0 after init, got %d", UITextBaselineSmall)
	}
	if UITextHeightSmall <= 0 {
		t.Errorf("UITextHeightSmall must be >0 after init, got %d", UITextHeightSmall)
	}
}
