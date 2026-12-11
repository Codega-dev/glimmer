package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// strongTestTheme installs a theme with the Body and Strong roles populated
// (Body size, Strong bold), so Typography Strong resolves to a face.
func strongTestTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	tok := theme.Tokens{
		OnSurface:        color.RGBA{A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x60, G: 0x60, B: 0x60, A: 0xff},
		Surface:          color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SpacingBase:      4,
		BaseFontSize:     18,
	}
	tok.UITextStyles[theme.UITextStyleBody] = theme.TextStyle{Rem: 0.875, FontSize: 16, LineHeight: 20}
	tok.UITextStyles[theme.UITextStyleStrong] = theme.TextStyle{Rem: 0.875, FontSize: 16, LineHeight: 20, Weight: 700}
	tok.UITextStyles[theme.UITextStyleLabel] = theme.TextStyle{Rem: 0.8125, FontSize: 15, LineHeight: 19}
	tok.UITextStyles[theme.UITextStyleCaption] = theme.TextStyle{Rem: 0.75, FontSize: 14, LineHeight: 18}
	theme.SetTheme(&theme.Theme{Tokens: tok})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestStrongLabelsUseStrongRole pins that every label that used to fake bold
// Body text with SetFontWeight now reads the Strong role.
func TestStrongLabelsUseStrongRole(t *testing.T) {
	strongTestTheme(t)

	if e := NewEmptyState("strong-es"); e.title.Typography != theme.UITextStyleStrong {
		t.Errorf("EmptyState title Typography = %d, want Strong (%d)", e.title.Typography, theme.UITextStyleStrong)
	}

	if n := NewNotice("strong-n", "body"); n.titleLabel.Typography != theme.UITextStyleStrong {
		t.Errorf("Notice title Typography = %d, want Strong (%d)", n.titleLabel.Typography, theme.UITextStyleStrong)
	}

	strong := NewLabel("strong-run", "Quarterly report")
	styleRun(strong, TextPartStrong)
	if strong.Typography != theme.UITextStyleStrong {
		t.Errorf("styleRun Strong Typography = %d, want Strong (%d)", strong.Typography, theme.UITextStyleStrong)
	}

	tt := NewTree("strong-tt")
	part := NewLabel("strong-part", "Quarterly report")
	tt.styleTextPartRun(part, TextPartStrong)
	if part.Typography != theme.UITextStyleStrong {
		t.Errorf("text-parts Strong Typography = %d, want Strong (%d)", part.Typography, theme.UITextStyleStrong)
	}

	totals := NewTree("strong-totals")
	if l := totals.newTotalsLabel("strong-totals-l"); l.Typography != theme.UITextStyleStrong {
		t.Errorf("totals label Typography = %d, want Strong (%d)", l.Typography, theme.UITextStyleStrong)
	}
}

// TestTreeCellRestyledStrongThenBodyPaintsBody pins the restyle contract the
// text-parts cell relies on: the same Label styled Strong and then Body reads
// exactly as Body — Inherit typography, the default (Body) face, and the same
// measure as a Body label.
func TestTreeCellRestyledStrongThenBodyPaintsBody(t *testing.T) {
	strongTestTheme(t)
	tt := NewTree("strong-restyle")

	lbl := NewLabel("strong-restyle-l", "Quarterly report")
	tt.styleTextPartRun(lbl, TextPartStrong)
	if lbl.Typography != theme.UITextStyleStrong {
		t.Fatalf("Strong Typography = %d, want Strong (%d)", lbl.Typography, theme.UITextStyleStrong)
	}
	strongAttr := lbl.effectiveAttr()
	if strongAttr == nil {
		t.Fatal("Strong effectiveAttr = nil, want the Strong face")
	}
	bodySize := theme.Active().Tokens.UITextStyles[theme.UITextStyleBody].FontSize
	if strongAttr.FontSize != bodySize {
		t.Errorf("Strong FontSize = %d, want Body's %d", strongAttr.FontSize, bodySize)
	}
	if strongAttr.Weight != render.WeightBold {
		t.Errorf("Strong Weight = %d, want bold (%d)", strongAttr.Weight, render.WeightBold)
	}

	tt.styleTextPartRun(lbl, TextPartBody)
	if lbl.Typography != theme.UITextStyleInherit {
		t.Errorf("restyled Body Typography = %d, want Inherit (%d)", lbl.Typography, theme.UITextStyleInherit)
	}
	if attr := lbl.effectiveAttr(); attr != nil {
		t.Errorf("restyled Body effectiveAttr = %+v, want nil (the default Body face)", *attr)
	}

	plain := NewLabel("strong-restyle-plain", "Quarterly report")
	if got, want := lbl.Measure(render.Constraints{}), plain.Measure(render.Constraints{}); got != want {
		t.Errorf("restyled Body measure = %v, want the Body label's %v", got, want)
	}
}
