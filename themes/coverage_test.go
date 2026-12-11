package themes_test

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestTokenCoverage_AllThemes verifies that every theme populates all design
// tokens. Missing tokens appear as zero-value color.RGBA{}, zero int
// dimensions, or empty TextStyle — all of which cause invisible widgets
// or broken layouts.
func TestTokenCoverage_AllThemes(t *testing.T) {
	pairs := []struct {
		name string
		th   *theme.Theme
	}{
		{"Light", themes.Light()},
		{"Dark", themes.Dark()},
	}

	for _, pair := range pairs {
		pair := pair
		t.Run(pair.name, func(t *testing.T) {
			checkColors(t, pair.th.Tokens)
			checkSizingTokens(t, pair.th.Tokens)
			checkTextStyle(t, pair.th.Tokens)
		})
	}
}

// colorAllowlist contains Tokens field names that may legitimately be zero in
// some or all themes. Expand when a token is confirmed intentionally absent.
var colorAllowlist = map[string]bool{
	// TooltipLeaveDelay is 0 by default ("immediate dismiss") — valid.
	// (This is an int field, not a color, but listed for documentation.)
}

func checkColors(t *testing.T, tok theme.Tokens) {
	t.Helper()
	rv := reflect.ValueOf(tok)
	rt := rv.Type()
	zeroColor := color.RGBA{}
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		val := rv.Field(i)
		if val.Type() != reflect.TypeOf(zeroColor) {
			continue
		}
		if colorAllowlist[field.Name] {
			continue
		}
		c := val.Interface().(color.RGBA)
		if c == zeroColor {
			t.Errorf("Tokens.%s is zero (never assigned in this theme)", field.Name)
		}
	}
}

func checkSizingTokens(t *testing.T, tok theme.Tokens) {
	t.Helper()
	type check struct {
		name string
		val  int
	}
	checks := []check{
		{"SpacingXS", tok.Space(1)},
		{"SpacingSm", tok.Space(2)},
		{"SpacingMd", tok.Space(3)},
		{"SpacingLg", tok.Space(4)},
		{"SpacingXL", tok.Space(6)},
		{"SpacingCompact", tok.Space(0.5)},
		{"TooltipMaxWidth", tok.TooltipMaxWidth},
		{"TooltipRichMaxWidth", tok.TooltipRichMaxWidth},
		{"TooltipArrowSize", tok.TooltipArrowSize},
		{"TooltipAnchorGap", tok.TooltipAnchorGap},
		{"MotionDurationShort", tok.MotionDurationShort},
		{"MotionDurationMedium", tok.MotionDurationMedium},
		{"MotionDurationLong", tok.MotionDurationLong},
		{"UndoCoalesceWindow", tok.UndoCoalesceWindow},
	}
	for _, c := range checks {
		if c.val <= 0 {
			t.Errorf("Tokens.%s = %d (not set)", c.name, c.val)
		}
	}
}

// checkTextStyle verifies every non-Inherit UI and Editor text style variant
// has a positive FontSize. Index 0 (Inherit) of each scale is intentionally empty.
func checkTextStyle(t *testing.T, tok theme.Tokens) {
	t.Helper()
	for i, style := range tok.UITextStyles[1:] {
		if style.FontSize <= 0 {
			t.Errorf("UITextStyles[%d] FontSize=%d (not populated)", i+1, style.FontSize)
		}
	}
	for i, style := range tok.EditorTextStyles[1:] {
		if style.FontSize <= 0 {
			t.Errorf("EditorTextStyles[%d] FontSize=%d (not populated)", i+1, style.FontSize)
		}
	}
}
