package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// muiLikeTokens returns tokens whose key roles all differ, so a test can tell two
// button variants apart by colour. Hand-populated (the themes package can't be
// imported here — it would close an import cycle through inputs) with every token
// buttonStylesForVariant reads.
func muiLikeTokens() theme.Tokens {
	return theme.Tokens{
		SpacingBase:      4,
		Primary:          color.RGBA{R: 0x65, G: 0x55, B: 0xf0, A: 0xff},
		OnPrimary:        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Surface:          color.RGBA{R: 0xf3, G: 0xef, B: 0xf7, A: 0xff},
		SurfaceLow:       color.RGBA{R: 0xf7, G: 0xf2, B: 0xfa, A: 0xff},
		SurfaceHighest:   color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		OnSurface:        color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		Outline:          color.RGBA{R: 0x79, G: 0x74, B: 0x80, A: 0xff},
	}
}

func eqColor(a, b *color.RGBA) bool {
	switch {
	case a == nil && b == nil:
		return true
	case a == nil || b == nil:
		return false
	default:
		return *a == *b
	}
}

// TestButtonVariantsAreDistinct guards against variants collapsing to identical
// styling: each variant's resting background must differ from the others
// (Outlined/Text are transparent — distinguished by border/no-border, checked
// separately). Exercises buttonStylesForVariant, which owns the base styling
// since the per-variant theme table was deleted.
func TestButtonVariantsAreDistinct(t *testing.T) {
	tok := muiLikeTokens()

	for _, vi := range []struct {
		name string
		v    theme.ButtonVariant
	}{
		{"Filled", theme.ButtonFilled},
		{"Outlined", theme.ButtonOutlined},
		{"Elevated", theme.ButtonElevated},
		{"Text", theme.ButtonText},
	} {
		if buttonStylesForVariant(tok, vi.v).Normal == nil {
			t.Fatalf("%s: Normal style is nil", vi.name)
		}
	}

	filled := buttonStylesForVariant(tok, theme.ButtonFilled).Normal
	elevated := buttonStylesForVariant(tok, theme.ButtonElevated).Normal
	outlined := buttonStylesForVariant(tok, theme.ButtonOutlined).Normal
	text := buttonStylesForVariant(tok, theme.ButtonText).Normal

	if eqColor(filled.BackgroundColor, elevated.BackgroundColor) {
		t.Error("Filled and Elevated have the same background — they should not")
	}
	if elevated.Elevation <= 0 {
		t.Errorf("Elevated variant Normal.Elevation = %d, want > 0", elevated.Elevation)
	}
	if filled.Elevation != 0 {
		t.Errorf("Filled variant Normal.Elevation = %d, want 0", filled.Elevation)
	}
	if outlined.BorderWidth == 0 {
		t.Error("Outlined variant Normal has no border")
	}
	if text.BorderWidth != 0 {
		t.Errorf("Text variant Normal has a border (width %d), want none", text.BorderWidth)
	}
}

// TestButtonCheckedStateDefined guards the toggle/checkable affordance: every
// interactive variant defines a Checked style that differs from its Normal style.
func TestButtonCheckedStateDefined(t *testing.T) {
	tok := muiLikeTokens()
	for _, vi := range []struct {
		name string
		v    theme.ButtonVariant
	}{
		{"Filled", theme.ButtonFilled},
		{"Outlined", theme.ButtonOutlined},
		{"Elevated", theme.ButtonElevated},
		{"Text", theme.ButtonText},
	} {
		bs := buttonStylesForVariant(tok, vi.v)
		if bs.Checked == nil {
			t.Errorf("%s: Checked style is nil — checkable buttons won't show a toggled state", vi.name)
			continue
		}
		if bs.CheckedHover == nil || bs.CheckedPressed == nil {
			t.Errorf("%s: CheckedHover/CheckedPressed not both defined", vi.name)
		}
		if eqColor(bs.Checked.BackgroundColor, bs.Normal.BackgroundColor) &&
			eqColor(bs.Checked.TextColor, bs.Normal.TextColor) {
			t.Errorf("%s: Checked style is indistinguishable from Normal", vi.name)
		}
	}
}

// lightTokensForButtonStyles mirrors themes.LightTokens() for the fields
// buttonStylesForVariant reads (the themes package can't be imported here —
// it blank-imports inputs, which would close an import cycle through the
// internal test package). Only the SurfaceLow / Primary values matter.
func lightTokensForButtonStyles() theme.Tokens {
	return theme.Tokens{
		Primary:          color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
		OnPrimary:        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SurfaceLow:       color.RGBA{R: 0xe6, G: 0xe0, B: 0xe8, A: 0xff},
		OnSurface:        color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		Outline:          color.RGBA{R: 0x79, G: 0x74, B: 0x7e, A: 0xff},
		SpacingBase:      4,
	}
}

// darkTokensForButtonStyles mirrors themes.DarkTokens() for the fields
// buttonStylesForVariant reads. See lightTokensForButtonStyles.
func darkTokensForButtonStyles() theme.Tokens {
	return theme.Tokens{
		Primary:          color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
		OnPrimary:        color.RGBA{R: 0x38, G: 0x1e, B: 0x72, A: 0xff},
		SurfaceLow:       color.RGBA{R: 0x1c, G: 0x1a, B: 0x20, A: 0xff},
		OnSurface:        color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0xca, G: 0xc4, B: 0xd0, A: 0xff},
		Outline:          color.RGBA{R: 0x93, G: 0x8f, B: 0x99, A: 0xff},
		SpacingBase:      4,
	}
}

func maxChannelDiff(a, b *color.RGBA) int {
	if a == nil || b == nil {
		return -1
	}
	d := 0
	for _, p := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
		v := int(p[0]) - int(p[1])
		if v < 0 {
			v = -v
		}
		if v > d {
			d = v
		}
	}
	return d
}

// TestElevatedPressedVisible pins the deep-pressed cue: SurfaceLow sits near
// a luminance extreme, so the Elevated pressed fill must differ clearly from
// both rest and hover in either theme, where PressedColor would barely move.
func TestElevatedPressedVisible(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"light", lightTokensForButtonStyles()},
		{"dark", darkTokensForButtonStyles()},
	} {
		bs := buttonStylesForVariant(tc.tok, theme.ButtonElevated)
		if bs.Normal == nil || bs.Hover == nil || bs.Pressed == nil {
			t.Fatalf("%s: Elevated Normal/Hover/Pressed not all defined", tc.name)
		}
		if d := maxChannelDiff(bs.Pressed.BackgroundColor, bs.Normal.BackgroundColor); d < 12 {
			t.Errorf("%s: Elevated pressed vs normal differs by %d levels, want >= 12 (pressed=%+v normal=%+v)",
				tc.name, d, bs.Pressed.BackgroundColor, bs.Normal.BackgroundColor)
		}
		if d := maxChannelDiff(bs.Pressed.BackgroundColor, bs.Hover.BackgroundColor); d < 12 {
			t.Errorf("%s: Elevated pressed vs hover differs by %d levels, want >= 12 (pressed=%+v hover=%+v)",
				tc.name, d, bs.Pressed.BackgroundColor, bs.Hover.BackgroundColor)
		}
	}
}

// TestFilledPressedUnchanged pins that the Filled variant still derives its
// pressed fill from PressedColor: the deep-pressed cue is Elevated-only.
func TestFilledPressedUnchanged(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"light", lightTokensForButtonStyles()},
		{"dark", darkTokensForButtonStyles()},
	} {
		bs := buttonStylesForVariant(tc.tok, theme.ButtonFilled)
		if bs.Pressed == nil || bs.Pressed.BackgroundColor == nil {
			t.Fatalf("%s: Filled Pressed background not defined", tc.name)
		}
		if want := render.PressedColor(tc.tok.Primary); *bs.Pressed.BackgroundColor != want {
			t.Errorf("%s: Filled pressed = %+v, want PressedColor(Primary) %+v", tc.name, *bs.Pressed.BackgroundColor, want)
		}
	}
}

// TestButtonNavVariant_PillTokens verifies the ButtonNav variant carries the M3
// nav-rail palette: transparent at rest, a neutral selected-surface full-radius
// pill on select, OnSurfaceVariant glyph.
func TestButtonNavVariant_PillTokens(t *testing.T) {
	tok := muiLikeTokens()
	bs := buttonStylesForVariant(tok, theme.ButtonNav)

	if bs.Normal == nil || bs.Checked == nil {
		t.Fatal("ButtonNav variant is unpopulated (Normal/Checked nil)")
	}
	if bs.Normal.BackgroundColor == nil || bs.Normal.BackgroundColor.A != 0 {
		t.Errorf("ButtonNav rest background = %+v, want transparent", bs.Normal.BackgroundColor)
	}
	wantPill := scCheckedFill(tok)
	if bs.Checked.BackgroundColor == nil || *bs.Checked.BackgroundColor != wantPill {
		t.Errorf("ButtonNav selected pill = %+v, want neutral selected surface %+v", bs.Checked.BackgroundColor, wantPill)
	}
	if bs.Checked.BorderRadius != iconBtnRadius {
		t.Errorf("ButtonNav pill radius = %d, want iconBtnRadius %d", bs.Checked.BorderRadius, iconBtnRadius)
	}
	if bs.Normal.TextColor == nil || *bs.Normal.TextColor != tok.OnSurfaceVariant {
		t.Errorf("ButtonNav rest glyph = %+v, want OnSurfaceVariant %+v", bs.Normal.TextColor, tok.OnSurfaceVariant)
	}
}

// TestOverlayButtonFields_Observed pins what overlayButtonFields does today.
//
// The expected values here were RECORDED by running the function, not
// derived from what it ought to do — so this test says "this is the
// behaviour", never "this is the right behaviour". Its worth is that it
// fails if that behaviour changes: every value below was checked against
// deliberately broken copies of the function and found to detect them.
// TestOverlayButtonFields_Observed kills 5 of 6 mutations of the function it covers.
//
// It does NOT detect these, which are either equivalent mutations or a
// gap worth closing by hand:
//
//	line 892: `>` became `>=` (boundary)
func TestOverlayButtonFields_Observed(t *testing.T) {
	// Establish the zero-value baseline for the theme.ColorValue and DimValue fields that gate the early-return path in overlayButtonFields.
	{
		b := NewButton("p0", "x")
		tok := theme.Tokens{}
		_ = overlayButtonFields(buttonStyles{}, b, tok)
		if got := b.Fill.IsZero(); got != true {
			t.Errorf("b.Fill.IsZero() = %#v, recorded true", got)
		}
		if got := b.TextColor.IsZero(); got != true {
			t.Errorf("b.TextColor.IsZero() = %#v, recorded true", got)
		}
		if got := b.BorderColor.IsZero(); got != true {
			t.Errorf("b.BorderColor.IsZero() = %#v, recorded true", got)
		}
		if got := b.BorderWidth.IsZero(); got != true {
			t.Errorf("b.BorderWidth.IsZero() = %#v, recorded true", got)
		}
		if got := b.Elevation.IsZero(); got != true {
			t.Errorf("b.Elevation.IsZero() = %#v, recorded true", got)
		}
	}

	// Discriminates the connector (&& vs ||) in the early-return guard: if any field is non-zero, the guard must be false.
	{
		tok := theme.Tokens{}
		bs := buttonStyles{}
		b := NewButton("id", "txt")
		b.Fill = theme.ColorValue{Literal: color.RGBA{R: 0xff, A: 0xff}}
		got := overlayButtonFields(bs, b, tok)
		if got := got.Normal == bs.Normal; got != false {
			t.Errorf("got.Normal == bs.Normal = %#v, recorded false", got)
		}
		if got := got.Hover == bs.Hover; got != false {
			t.Errorf("got.Hover == bs.Hover = %#v, recorded false", got)
		}
	}

	// Discriminates the connector: TextColor non-zero must also force the guard false.
	{
		tok := theme.Tokens{}
		bs := buttonStyles{}
		b := NewButton("id", "txt")
		b.TextColor = theme.ColorValue{Literal: color.RGBA{R: 0xff, A: 0xff}}
		got := overlayButtonFields(bs, b, tok)
		if got := got.Normal != nil; got != true {
			t.Errorf("got.Normal != nil = %#v, recorded true", got)
		}
		if got := got.Normal == bs.Normal; got != false {
			t.Errorf("got.Normal == bs.Normal = %#v, recorded false", got)
		}
	}

	// Discriminates the connector: BorderColor non-zero must also force the guard false.
	{
		tok := theme.Tokens{}
		bs := buttonStyles{}
		b := NewButton("id", "txt")
		b.BorderColor = theme.ColorValue{Literal: color.RGBA{R: 0xff, A: 0xff}}
		got := overlayButtonFields(bs, b, tok)
		if got := got.Normal != nil; got != true {
			t.Errorf("got.Normal != nil = %#v, recorded true", got)
		}
		if got := got.Normal == bs.Normal; got != false {
			t.Errorf("got.Normal == bs.Normal = %#v, recorded false", got)
		}
	}

	// Discriminates the connector: BorderWidth non-zero must also force the guard false.
	{
		tok := theme.Tokens{}
		bs := buttonStyles{}
		b := NewButton("id", "txt")
		b.BorderWidth = theme.DimValue{Literal: 1}
		got := overlayButtonFields(bs, b, tok)
		if got := got.Normal != nil; got != true {
			t.Errorf("got.Normal != nil = %#v, recorded true", got)
		}
		if got := got.Normal == bs.Normal; got != false {
			t.Errorf("got.Normal == bs.Normal = %#v, recorded false", got)
		}
	}

	// Discriminates the connector: Elevation non-zero must also force the guard false.
	{
		tok := theme.Tokens{}
		bs := buttonStyles{}
		b := NewButton("id", "txt")
		b.Elevation = theme.DimValue{Literal: 1}
		got := overlayButtonFields(bs, b, tok)
		if got := got.Normal != nil; got != true {
			t.Errorf("got.Normal != nil = %#v, recorded true", got)
		}
		if got := got.Normal == bs.Normal; got != false {
			t.Errorf("got.Normal == bs.Normal = %#v, recorded false", got)
		}
	}

	// Two non-zero fields (Fill + TextColor) must keep the guard false; probes both && branches simultaneously.
	{
		tok := theme.Tokens{}
		bs := buttonStyles{}
		b := NewButton("id", "txt")
		b.Fill = theme.ColorValue{Literal: color.RGBA{R: 0xff, A: 0xff}}
		b.TextColor = theme.ColorValue{Literal: color.RGBA{R: 0xff, A: 0xff}}
		got := overlayButtonFields(bs, b, tok)
		if got := got.Normal != nil; got != true {
			t.Errorf("got.Normal != nil = %#v, recorded true", got)
		}
		if got := got.Normal == bs.Normal; got != false {
			t.Errorf("got.Normal == bs.Normal = %#v, recorded false", got)
		}
	}

	// When b.Fill is non-zero, overlay() must set BackgroundColor; nil input still produces a non-nil result.
	{
		tok := theme.Tokens{}
		bs := buttonStyles{}
		b := NewButton("id", "txt")
		b.Fill = theme.ColorValue{Literal: color.RGBA{R: 0xff, A: 0xff}}
		got := overlayButtonFields(bs, b, tok)
		if got := got.Normal != nil; got != true {
			t.Errorf("got.Normal != nil = %#v, recorded true", got)
		}
	}

	// When b.TextColor is non-zero, overlay() must set TextColor; nil input still produces a non-nil result.
	{
		tok := theme.Tokens{}
		bs := buttonStyles{}
		b := NewButton("id", "txt")
		b.TextColor = theme.ColorValue{Literal: color.RGBA{R: 0xff, A: 0xff}}
		got := overlayButtonFields(bs, b, tok)
		if got := got.Normal != nil; got != true {
			t.Errorf("got.Normal != nil = %#v, recorded true", got)
		}
	}

	// When b.BorderWidth is non-zero, overlay() must set BorderWidth; nil input still produces a non-nil result.
	{
		tok := theme.Tokens{}
		bs := buttonStyles{}
		b := NewButton("id", "txt")
		b.BorderWidth = theme.DimValue{Literal: 16}
		got := overlayButtonFields(bs, b, tok)
		if got := got.Normal != nil; got != true {
			t.Errorf("got.Normal != nil = %#v, recorded true", got)
		}
	}
}
