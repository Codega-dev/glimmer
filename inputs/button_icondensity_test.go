package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestButtonIconVariant_DensityScalesGlyphAndPadding verifies the reusability
// goal: one Icon variant + the Size (density) enum yields the dense tree-"+"
// look (small glyph, no padding, container below the 40dp button floor) and the
// comfortable nav-rail look (bigger glyph, padding) — with no bespoke styling.
func TestButtonIconVariant_DensityScalesGlyphAndPadding(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	tok := theme.Active().Tokens
	cases := []struct {
		name  string
		size  theme.ButtonSize
		glyph int
		pad   int
	}{
		{"small/dense", theme.ButtonSizeSmall, tok.Space(theme.IconUnitSm), 0},
		{"medium", theme.ButtonSizeMedium, tok.Space(theme.IconUnitMd), tok.Space(2)},
		{"large/comfortable", theme.ButtonSizeLarge, tok.Space(theme.IconUnitLg), tok.Space(3)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := inputs.NewButton("ib", "")
			b.SetVariant(theme.ButtonIcon)
			b.SetSize(tc.size)

			wantSide := tc.glyph + 2*tc.pad
			sz := b.Measure(render.Constraints{MaxW: 200, MaxH: 200})
			if sz.W != wantSide || sz.H != wantSide {
				t.Errorf("container = %dx%d, want square %d (glyph %d + 2*pad %d)",
					sz.W, sz.H, wantSide, tc.glyph, tc.pad)
			}
			if st := b.EffectiveStyle(); st == nil || st.Padding.Left != tc.pad ||
				st.Padding.Top != tc.pad || st.Padding.Right != tc.pad || st.Padding.Bottom != tc.pad {
				t.Errorf("padding = %+v, want %d on all sides", st.Padding, tc.pad)
			}
		})
	}

	// The dense small container must drop below the 40dp button floor — that's
	// the whole point of the tree-"+" case.
	b := inputs.NewButton("ib", "")
	b.SetVariant(theme.ButtonIcon)
	b.SetSize(theme.ButtonSizeSmall)
	if sz := b.Measure(render.Constraints{MaxW: 200, MaxH: 200}); sz.H >= 40 {
		t.Errorf("dense small icon button height=%d, want < 40 (not floored by ButtonH)", sz.H)
	}
}

// TestButtonIconVariant_LeavingVariantRestoresButtonMin confirms the min-size
// bookkeeping: switching an Icon button back to a text variant restores the
// standard 40dp floor rather than leaving it stuck at the dense container size.
func TestButtonIconVariant_LeavingVariantRestoresButtonMin(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := inputs.NewButton("ib", "Label")
	b.SetVariant(theme.ButtonIcon)
	b.SetSize(theme.ButtonSizeSmall) // shrinks the min to the dense container
	b.SetVariant(theme.ButtonFilled) // back to a text variant

	sz := b.Measure(render.Constraints{MaxW: 400, MaxH: 200})
	// The restored floor is the button's intrinsic min height: 10 grid units (40dp).
	if h := theme.Active().Tokens.Space(10); sz.H < h {
		t.Errorf("after leaving Icon variant, height=%d, want restored floor >= %d", sz.H, h)
	}
}
