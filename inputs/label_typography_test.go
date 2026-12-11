package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installTextStyleTheme stages a minimal theme with the Title and Overline UI
// presets populated so the Label.Variant path resolves against real
// TextStyle values without pulling in the full themes package.
func installTextStyleTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	tk := theme.Tokens{OnSurface: color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff}}
	tk.UITextStyles[theme.UITextStyleBody] = theme.TextStyle{FontSize: 13}
	tk.UITextStyles[theme.UITextStyleTitle] = theme.TextStyle{FontSize: 56}
	tk.UITextStyles[theme.UITextStyleOverline] = theme.TextStyle{FontSize: 11, UpperCase: true}
	theme.SetTheme(&theme.Theme{
		Tokens: tk,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func TestLabel_VariantTitleScalesHeight(t *testing.T) {
	installTextStyleTheme(t)
	bare := NewLabel("l", "Hello")
	bareH := bare.Measure(render.Constraints{}).H
	big := NewLabel("l", "Hello")
	big.Typography = theme.UITextStyleTitle
	bigH := big.Measure(render.Constraints{}).H
	if bigH <= bareH {
		t.Errorf("Title variant should grow height, bare=%d title=%d", bareH, bigH)
	}
}

func TestLabel_OverlineUpperCasesText(t *testing.T) {
	installTextStyleTheme(t)
	l := NewLabel("l", "hello")
	l.Typography = theme.UITextStyleOverline
	if got := l.displayText(); got != "HELLO" {
		t.Errorf("Overline should uppercase text, got %q", got)
	}
}

func TestLabel_InheritVariantNoUpperCaseNoScale(t *testing.T) {
	installTextStyleTheme(t)
	l := NewLabel("l", "hello")
	if got := l.displayText(); got != "hello" {
		t.Errorf("Inherit variant should leave text untouched, got %q", got)
	}
	if attr := l.effectiveAttr(); attr != nil {
		t.Errorf("Inherit variant should produce no TextAttr, got %+v", attr)
	}
}

// TestLabel_MeasureMatchesProportionalDrawWidth guards the cross-component
// contract between Label.Measure and Label.Draw for attr-styled text: Measure
// must reserve at least the width Draw actually paints. The regression it locks
// down is Measure sizing proportional (variant/Button-typography) text with the
// monospace MeasureTextWidthScaled, which under-measures wide uppercase glyphs —
// so a chip's Button-typography label ("PEERS") sized too narrow and its text
// ran into the trailing padding.
func TestLabel_MeasureMatchesProportionalDrawWidth(t *testing.T) {
	installTextStyleTheme(t)
	l := NewLabel("l", "wwwwww") // uppercased to WWWWWW: proportional ≫ monospace estimate
	l.Typography = theme.UITextStyleOverline
	drawn := render.MeasureRichText(l.displayText(), render.EnsureAttrDefaults(*l.effectiveAttr()))
	got := l.Measure(render.Constraints{}).W
	if got < drawn {
		t.Errorf("Measure width %d under-measures proportional draw width %d; trailing padding would be eaten", got, drawn)
	}
}

func TestLabel_ExplicitTextAttrOverridesVariant(t *testing.T) {
	installTextStyleTheme(t)
	l := NewLabel("l", "hello")
	l.Typography = theme.UITextStyleTitle // would normally produce 56pt
	custom := render.TextAttr{FontSize: 20}
	l.TextAttr = &custom
	attr := l.effectiveAttr()
	if attr == nil || attr.FontSize != 20 {
		t.Errorf("explicit TextAttr should win over Variant, got %+v", attr)
	}
}
