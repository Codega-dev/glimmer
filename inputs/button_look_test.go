package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Look-theme notes. This file must stay in package inputs (it asserts on
// buttonStylesForVariant, scCheckedFill, tv.group and stepNode internals),
// so it cannot import the themes package — themes blank-imports inputs for
// catalog registration, which would close an import cycle. Instead the two
// themes below carry the exact Light/Dark token recipes from
// themes.LightTokens/DarkTokens (copied values, same roles) with the
// material icon set buildTheme installs, normalised the way
// normalizeTokens does (Shape Soft; SpacingBase 4 is authored in both).

func lookLightTokens() theme.Tokens {
	return theme.Tokens{
		SpacingBase: 4,
		Shape:       render.Soft,
		Primary:     color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
		OnPrimary:   color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Error:       color.RGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff},
		OnError:     color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		SurfaceDim: color.RGBA{R: 0xde, G: 0xd8, B: 0xe0, A: 0xff},
		OnSurface:  color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},

		SurfaceVariant:   color.RGBA{R: 0xd6, G: 0xd0, B: 0xd8, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		SurfaceLow:       color.RGBA{R: 0xe6, G: 0xe0, B: 0xe8, A: 0xff},
		Surface:          color.RGBA{R: 0xee, G: 0xe8, B: 0xf0, A: 0xff},
		SurfaceHigh:      color.RGBA{R: 0xf6, G: 0xf0, B: 0xf8, A: 0xff},
		SurfaceHighest:   color.RGBA{R: 0xfe, G: 0xf8, B: 0xff, A: 0xff},

		Outline:        color.RGBA{R: 0x79, G: 0x74, B: 0x7e, A: 0xff},
		OutlineVariant: color.RGBA{R: 0xca, G: 0xc4, B: 0xd0, A: 0xff},

		InverseSurface:   color.RGBA{R: 0x32, G: 0x2f, B: 0x35, A: 0xff},
		InverseOnSurface: color.RGBA{R: 0xf5, G: 0xef, B: 0xf7, A: 0xff},

		Scrim:  color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		Shadow: color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},

		Warning: color.RGBA{R: 0x98, G: 0x6a, B: 0x00, A: 0xff},
		Success: color.RGBA{R: 0x2e, G: 0x88, B: 0x4f, A: 0xff},
		Info:    color.RGBA{R: 0x21, G: 0x6e, B: 0xdb, A: 0xff},
		OnInfo:  color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
	}
}

func lookDarkTokens() theme.Tokens {
	return theme.Tokens{
		SpacingBase: 4,
		Shape:       render.Soft,
		Primary:     color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
		OnPrimary:   color.RGBA{R: 0x38, G: 0x1e, B: 0x72, A: 0xff},
		Error:       color.RGBA{R: 0xf2, G: 0xb8, B: 0xb5, A: 0xff},
		OnError:     color.RGBA{R: 0x60, G: 0x14, B: 0x10, A: 0xff},

		SurfaceDim: color.RGBA{R: 0x14, G: 0x12, B: 0x18, A: 0xff},
		OnSurface:  color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},

		SurfaceVariant:   color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0xca, G: 0xc4, B: 0xd0, A: 0xff},
		SurfaceLow:       color.RGBA{R: 0x1c, G: 0x1a, B: 0x20, A: 0xff},
		Surface:          color.RGBA{R: 0x24, G: 0x22, B: 0x28, A: 0xff},
		SurfaceHigh:      color.RGBA{R: 0x2c, G: 0x2a, B: 0x30, A: 0xff},
		SurfaceHighest:   color.RGBA{R: 0x34, G: 0x32, B: 0x38, A: 0xff},

		Outline:        color.RGBA{R: 0x93, G: 0x8f, B: 0x99, A: 0xff},
		OutlineVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},

		InverseSurface:   color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		InverseOnSurface: color.RGBA{R: 0x32, G: 0x2f, B: 0x35, A: 0xff},

		Scrim:  color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		Shadow: color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},

		Warning: color.RGBA{R: 0xf2, G: 0xd5, B: 0x8a, A: 0xff},
		Success: color.RGBA{R: 0x94, G: 0xd9, B: 0xa4, A: 0xff},
		Info:    color.RGBA{R: 0x9e, G: 0xca, B: 0xff, A: 0xff},
		OnInfo:  color.RGBA{R: 0x00, G: 0x33, B: 0x5b, A: 0xff},
	}
}

// installLookTheme installs a light or dark look theme (see above) and
// restores the previous theme on cleanup.
func installLookTheme(t *testing.T, dark bool) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	tok := lookLightTokens()
	if dark {
		tok = lookDarkTokens()
	}
	theme.SetTheme(&theme.Theme{Tokens: tok, Icons: material.Set})
	t.Cleanup(func() { theme.SetTheme(prev) })
	return tok
}

// lookCompositeOver blends a translucent wash over an opaque base the way the
// CPU surface composites it (source-over), for pixel assertions.
func lookCompositeOver(wash, base color.RGBA) color.RGBA {
	a := float64(wash.A) / 255
	mix := func(s, d uint8) uint8 { return uint8(float64(s)*a + float64(d)*(1-a) + 0.5) }
	return color.RGBA{R: mix(wash.R, base.R), G: mix(wash.G, base.G), B: mix(wash.B, base.B), A: 0xff}
}

// lookChannelDiff sums per-channel absolute distance (alpha ignored).
func lookChannelDiff(a, b color.RGBA) int {
	dr := int(a.R) - int(b.R)
	dg := int(a.G) - int(b.G)
	db := int(a.B) - int(b.B)
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	return dr + dg + db
}

// lookFirstInkCol scans rows [top, bottom) for the leftmost pixel that reads
// as ink over bg (any channel differing by more than thresh). It returns -1
// when the band is clean.
func lookFirstInkCol(s *canvas.CPUSurface, x0, x1, top, bottom int, bg color.RGBA, thresh int) int {
	img := s.Image()
	for x := x0; x < x1; x++ {
		for y := top; y < bottom; y++ {
			px := img.RGBAAt(x, y)
			dr := int(px.R) - int(bg.R)
			dg := int(px.G) - int(bg.G)
			db := int(px.B) - int(bg.B)
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			if dr > thresh || dg > thresh || db > thresh {
				return x
			}
		}
	}
	return -1
}

// TestTextButtonPadding12 pins the Material 3 text-button padding: a Text
// button pads its label 12px (Space(3)) on each side — the container variants
// pad 24px — and a start icon does not trim it.
func TestTextButtonPadding12(t *testing.T) {
	for _, dark := range []bool{false, true} {
		dark := dark
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			tok := installLookTheme(t, dark)
			pad3 := tok.Space(3)
			pad6 := tok.Space(6)
			pad4 := tok.Space(4)

			mk := func(variant theme.ButtonVariant, icon string) *Button {
				b := NewButton("t", "Share")
				b.SetVariant(variant)
				if icon != "" {
					b.SetStartIcon(icon)
				}
				return b
			}

			text := mk(theme.ButtonText, "")
			tst := text.EffectiveStyle()
			if tst == nil {
				t.Fatal("Text EffectiveStyle is nil")
			}
			if tst.Padding.Left != pad3 || tst.Padding.Right != pad3 {
				t.Errorf("Text padding L/R = %d/%d, want %d (Space(3))", tst.Padding.Left, tst.Padding.Right, pad3)
			}
			textW := text.Measure(render.Constraints{}).W
			filled := mk(theme.ButtonFilled, "")
			fst := filled.EffectiveStyle()
			if fst.Padding.Left != pad6 || fst.Padding.Right != pad6 {
				t.Errorf("Filled padding L/R = %d/%d, want %d (Space(6))", fst.Padding.Left, fst.Padding.Right, pad6)
			}
			filledW := filled.Measure(render.Constraints{}).W
			if got := filledW - textW; got != 2*(pad6-pad3) {
				t.Errorf("Filled-Text width delta = %d, want %d (24px narrower Text)", got, 2*(pad6-pad3))
			}
			if ct, cf := textW-tst.Padding.Left-tst.Padding.Right, filledW-fst.Padding.Left-fst.Padding.Right; ct != cf {
				t.Errorf("label content width differs: Text %d vs Filled %d", ct, cf)
			}

			// Text ink starts Space(3) after the bounds' left edge (±1 for
			// glyph rasterisation).
			sz := text.Measure(render.Constraints{})
			bnds := render.Rect{X: 8, Y: 8, W: sz.W, H: sz.H}
			surf := canvas.NewCPUSurface(bnds.X+bnds.W+8, bnds.Y+bnds.H+8)
			surf.FillRect(surf.Bounds(), tok.Surface)
			text.Layout(bnds)
			text.Draw(surf)
			ink := lookFirstInkCol(surf, bnds.X, bnds.X+bnds.W, bnds.Y, bnds.Y+bnds.H, tok.Surface, 10)
			if ink < 0 {
				t.Fatal("no text ink found in Text button")
			}
			if d := ink - (bnds.X + pad3); d < -1 || d > 1 {
				t.Errorf("text ink starts at x=%d, want bounds.X+Space(3)=%d (±1)", ink, bnds.X+pad3)
			}

			// With a start icon the icon starts Space(3) after the left
			// edge: no trim on Text.
			itext := mk(theme.ButtonText, theme.IconAdd)
			ist := itext.EffectiveStyle()
			if ist.Padding.Left != pad3 || ist.Padding.Right != pad3 {
				t.Errorf("Text+icon padding L/R = %d/%d, want %d (no trim)", ist.Padding.Left, ist.Padding.Right, pad3)
			}
			sz = itext.Measure(render.Constraints{})
			bnds = render.Rect{X: 8, Y: 8, W: sz.W, H: sz.H}
			surf = canvas.NewCPUSurface(bnds.X+bnds.W+8, bnds.Y+bnds.H+8)
			surf.FillRect(surf.Bounds(), tok.Surface)
			itext.Layout(bnds)
			itext.Draw(surf)
			ink = lookFirstInkCol(surf, bnds.X, bnds.X+bnds.W, bnds.Y, bnds.Y+bnds.H, tok.Surface, 10)
			if ink < 0 {
				t.Fatal("no icon ink found in Text button with start icon")
			}
			if d := ink - (bnds.X + pad3); d < -1 || d > 4 {
				t.Errorf("icon ink starts at x=%d, want bounds.X+Space(3)=%d (no trim)", ink, bnds.X+pad3)
			}

			// Filled and Outlined keep 24px and trim to 16px on the icon side.
			for _, v := range []theme.ButtonVariant{theme.ButtonFilled, theme.ButtonOutlined} {
				b := mk(v, theme.IconAdd)
				st := b.EffectiveStyle()
				if st.Padding.Left != pad4 {
					t.Errorf("%v+icon left padding = %d, want %d (Space(4) trimmed)", v, st.Padding.Left, pad4)
				}
				if st.Padding.Right != pad6 {
					t.Errorf("%v+icon right padding = %d, want %d (Space(6))", v, st.Padding.Right, pad6)
				}
			}
		})
	}
}

// TestButtonLargeIs48 pins the density floors: Small 32 / Medium 40 / Large
// 48px tall at the default grid, for the text-button variants.
func TestButtonLargeIs48(t *testing.T) {
	for _, dark := range []bool{false, true} {
		dark := dark
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			tok := installLookTheme(t, dark)
			want := map[theme.ButtonSize]int{
				theme.ButtonSizeSmall:  tok.Space(buttonSmallHeightUnits),
				theme.ButtonSizeMedium: tok.Space(buttonMinHeightUnits),
				theme.ButtonSizeLarge:  tok.Space(buttonLargeHeightUnits),
			}
			if want[theme.ButtonSizeSmall] != 32 || want[theme.ButtonSizeMedium] != 40 || want[theme.ButtonSizeLarge] != 48 {
				t.Fatalf("density floors = %v, want 32/40/48", want)
			}
			for _, v := range []theme.ButtonVariant{theme.ButtonFilled, theme.ButtonOutlined, theme.ButtonText} {
				for size, h := range want {
					b := NewButton("b", "Share")
					b.SetVariant(v)
					b.SetSize(size)
					if got := b.Measure(render.Constraints{}).H; got != h {
						t.Errorf("variant %v size %v height = %d, want %d", v, size, got, h)
					}
				}
			}
			// SetSize moves a Button-owned min between the floors.
			b := NewButton("b", "Share")
			b.SetVariant(theme.ButtonFilled)
			b.SetSize(theme.ButtonSizeLarge)
			if got := b.Measure(render.Constraints{}).H; got != 48 {
				t.Fatalf("Large height = %d, want 48", got)
			}
			b.SetSize(theme.ButtonSizeMedium)
			if got := b.Measure(render.Constraints{}).H; got != 40 {
				t.Errorf("Medium-after-Large height = %d, want 40", got)
			}
			// An explicit max height below 48 still caps the floor.
			c := NewButton("c", "Share")
			c.SetVariant(theme.ButtonFilled)
			c.SetSize(theme.ButtonSizeLarge)
			c.SetMaxSize(500, 40)
			if got := c.Measure(render.Constraints{}).H; got != 40 {
				t.Errorf("Large with max height 40 measures %d, want 40", got)
			}
		})
	}
}

// TestFilledDisabledIsOnSurfaceWash pins the Material 3 disabled treatment:
// an on-surface 12% container wash with a 38% label.
func TestFilledDisabledIsOnSurfaceWash(t *testing.T) {
	for _, dark := range []bool{false, true} {
		dark := dark
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			tok := installLookTheme(t, dark)
			bs := buttonStylesForVariant(tok, theme.ButtonFilled)
			wantBg := render.WithOpacity(tok.OnSurface, render.DisabledContainerOpacity)
			wantFg := render.WithOpacity(tok.OnSurface, render.DisabledContentOpacity)
			if bs.Disabled.BackgroundColor == nil || *bs.Disabled.BackgroundColor != wantBg {
				t.Errorf("Filled Disabled background = %+v, want %+v", bs.Disabled.BackgroundColor, wantBg)
			}
			if bs.Disabled.TextColor == nil || *bs.Disabled.TextColor != wantFg {
				t.Errorf("Filled Disabled text = %+v, want %+v", bs.Disabled.TextColor, wantFg)
			}
			// Elevated inherits the Filled disabled wash.
			ebs := buttonStylesForVariant(tok, theme.ButtonElevated)
			if ebs.Disabled.BackgroundColor == nil || *ebs.Disabled.BackgroundColor != wantBg {
				t.Errorf("Elevated Disabled background = %+v, want %+v", ebs.Disabled.BackgroundColor, wantBg)
			}

			// Painted: the centre-row fill pixel is OnSurface at 12% over Surface.
			b := NewButton("d", "Submit")
			b.SetVariant(theme.ButtonFilled)
			b.SetEnabled(false)
			bnds := render.Rect{X: 8, Y: 8, W: 160, H: 48}
			surf := canvas.NewCPUSurface(bnds.X+bnds.W+8, bnds.Y+bnds.H+8)
			surf.FillRect(surf.Bounds(), tok.Surface)
			b.Layout(bnds)
			b.Draw(surf)
			px := surf.Image().RGBAAt(bnds.X+12, bnds.Y+bnds.H/2)
			want := lookCompositeOver(wantBg, tok.Surface)
			if lookChannelDiff(px, want) > 6 {
				t.Errorf("disabled fill pixel = %+v, want %+v (OnSurface 12%% over Surface)", px, want)
			}
			if !dark && render.Luma(px) > render.Luma(tok.Surface)+0.01 {
				t.Errorf("disabled fill is brighter than Surface in light: %+v vs %+v", px, tok.Surface)
			}
		})
	}
}

// TestFilledCheckedIsGreyWash pins the checked Filled treatment: an
// on-surface 16% grey wash (hover +8%, pressed +10%), never a primary tint.
// Outlined, Text and Nav keep the neutral selected pill.
func TestFilledCheckedIsGreyWash(t *testing.T) {
	for _, dark := range []bool{false, true} {
		dark := dark
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			tok := installLookTheme(t, dark)
			bs := buttonStylesForVariant(tok, theme.ButtonFilled)
			want := render.WithOpacity(tok.OnSurface, render.SoftContainerOpacity)
			wantHover := render.WithOpacity(tok.OnSurface, render.SoftContainerOpacity+render.StateHoverOpacity)
			wantPressed := render.WithOpacity(tok.OnSurface, render.SoftContainerOpacity+render.StatePressedOpacity)
			if bs.Checked.BackgroundColor == nil || *bs.Checked.BackgroundColor != want {
				t.Errorf("Filled Checked background = %+v, want %+v", bs.Checked.BackgroundColor, want)
			}
			if bs.CheckedHover.BackgroundColor == nil || *bs.CheckedHover.BackgroundColor != wantHover {
				t.Errorf("Filled CheckedHover background = %+v, want %+v", bs.CheckedHover.BackgroundColor, wantHover)
			}
			if bs.CheckedPressed.BackgroundColor == nil || *bs.CheckedPressed.BackgroundColor != wantPressed {
				t.Errorf("Filled CheckedPressed background = %+v, want %+v", bs.CheckedPressed.BackgroundColor, wantPressed)
			}
			for _, st := range []*render.Style{bs.Checked, bs.CheckedHover, bs.CheckedPressed} {
				if st.TextColor == nil || *st.TextColor != tok.OnSurface {
					t.Errorf("Filled checked content = %+v, want OnSurface %+v", st.TextColor, tok.OnSurface)
				}
			}

			// Painted: the centre fill pixel is OnSurface at 16% over Surface.
			b := NewButton("c", "On")
			b.SetVariant(theme.ButtonFilled)
			b.Checkable = true
			b.SetChecked(true)
			bnds := render.Rect{X: 8, Y: 8, W: 160, H: 48}
			surf := canvas.NewCPUSurface(bnds.X+bnds.W+8, bnds.Y+bnds.H+8)
			surf.FillRect(surf.Bounds(), tok.Surface)
			b.Layout(bnds)
			b.Draw(surf)
			px := surf.Image().RGBAAt(bnds.X+12, bnds.Y+bnds.H/2)
			wantPx := lookCompositeOver(want, tok.Surface)
			if lookChannelDiff(px, wantPx) > 6 {
				t.Errorf("checked fill pixel = %+v, want %+v (OnSurface 16%% over Surface)", px, wantPx)
			}
			// No primary tint: a primary wash at the same strength must read
			// distinctly different from the painted pixel.
			tinted := lookCompositeOver(render.WithOpacity(tok.Primary, render.SoftContainerOpacity), tok.Surface)
			if lookChannelDiff(px, tinted) <= 10 {
				t.Errorf("checked fill pixel %+v is within 10 of a primary-tinted wash %+v — carries a tint", px, tinted)
			}

			// Outlined, Text and Nav checked keep the neutral selected pill.
			pill := scCheckedFill(tok)
			for _, v := range []theme.ButtonVariant{theme.ButtonOutlined, theme.ButtonText, theme.ButtonNav} {
				cs := buttonStylesForVariant(tok, v).Checked
				if cs.BackgroundColor == nil || *cs.BackgroundColor != pill {
					t.Errorf("%v Checked background = %+v, want selected pill %+v", v, cs.BackgroundColor, pill)
				}
			}
		})
	}
}

// TestTabAndStepHoverLayer pins the option-B tab hover: the on-surface 8%
// layer over the whole cell in Hover and CheckedHover, transparent otherwise.
func TestTabAndStepHoverLayer(t *testing.T) {
	for _, dark := range []bool{false, true} {
		dark := dark
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			tok := installLookTheme(t, dark)
			wantHover := render.WithOpacity(tok.OnSurface, render.StateHoverOpacity)
			for _, v := range []theme.ButtonVariant{theme.ButtonTab, theme.ButtonStep} {
				bs := buttonStylesForVariant(tok, v)
				if bs.Hover.BackgroundColor == nil || *bs.Hover.BackgroundColor != wantHover {
					t.Errorf("%v Hover background = %+v, want 8%% on-surface %+v", v, bs.Hover.BackgroundColor, wantHover)
				}
				if bs.CheckedHover.BackgroundColor == nil || *bs.CheckedHover.BackgroundColor != wantHover {
					t.Errorf("%v CheckedHover background = %+v, want 8%% on-surface %+v", v, bs.CheckedHover.BackgroundColor, wantHover)
				}
				for sn, st := range map[string]*render.Style{
					"Normal": bs.Normal, "Pressed": bs.Pressed, "Checked": bs.Checked,
					"CheckedPressed": bs.CheckedPressed, "Disabled": bs.Disabled,
				} {
					if st.BackgroundColor == nil || st.BackgroundColor.A != 0 {
						t.Errorf("%v %s background = %+v, want transparent", v, sn, st.BackgroundColor)
					}
				}
			}
		})
	}
}

// TestTabViewHoveredTabPaintsLayer pins the strip behaviour end to end: a
// hovered tab shows the 8% layer over its cell while its neighbours do not,
// in the horizontal strip and the vertical rail.
func TestTabViewHoveredTabPaintsLayer(t *testing.T) {
	for _, dark := range []bool{false, true} {
		dark := dark
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			tok := installLookTheme(t, dark)
			for _, vertical := range []bool{false, true} {
				tv := NewTabView("tv")
				tv.Vertical = vertical
				tv.AddTab("Tab one", core.NewBaseWidget("p0"))
				tv.AddTab("Tab two", core.NewBaseWidget("p1"))
				tv.AddTab("Tab three", core.NewBaseWidget("p2"))
				bnds := render.Rect{X: 0, Y: 0, W: 400, H: 200}
				tv.Layout(bnds)

				shot := func(hovered bool) *canvas.CPUSurface {
					tv.group.Button(1).SetHovered(hovered)
					s := canvas.NewCPUSurface(bnds.W, bnds.H)
					s.FillRect(s.Bounds(), tok.Surface)
					tv.Draw(s)
					return s
				}
				plain, over := shot(false), shot(true)
				tv.group.Button(1).SetHovered(false)

				probe := func(i int) (x, y int) {
					bb := tv.group.Button(i).Bounds()
					return bb.X + 6, bb.Y + bb.H/2
				}
				hx, hy := probe(1)
				basePx := plain.Image().RGBAAt(hx, hy)
				hoverPx := over.Image().RGBAAt(hx, hy)
				wantPx := lookCompositeOver(render.WithOpacity(tok.OnSurface, render.StateHoverOpacity), basePx)
				if lookChannelDiff(hoverPx, wantPx) > 6 {
					orient := "strip"
					if vertical {
						orient = "rail"
					}
					t.Errorf("%s: hovered tab pixel = %+v, want 8%% layer over %+v = %+v", orient, hoverPx, basePx, wantPx)
				}
				if lookChannelDiff(hoverPx, basePx) == 0 {
					orient := "strip"
					if vertical {
						orient = "rail"
					}
					t.Errorf("%s: hovered tab pixel unchanged by hover", orient)
				}
				for _, i := range []int{0, 2} {
					px, py := probe(i)
					if a, b := plain.Image().RGBAAt(px, py), over.Image().RGBAAt(px, py); a != b {
						orient := "strip"
						if vertical {
							orient = "rail"
						}
						t.Errorf("%s: tab %d pixel changed without hover: %+v vs %+v", orient, i, a, b)
					}
				}
			}
		})
	}
}

// TestStepperHoverUnchanged guards the Stepper path this plan leaves alone: a
// hovered reachable step paints the 8% layer, an unreachable step none.
func TestStepperHoverUnchanged(t *testing.T) {
	for _, dark := range []bool{false, true} {
		dark := dark
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			tok := installLookTheme(t, dark)
			paintNode := func(n *stepNode, hovered bool) (px, base color.RGBA) {
				n.hovered = hovered
				r := render.Rect{X: 0, Y: 0, W: 240, H: 48}
				s := canvas.NewCPUSurface(r.W, r.H)
				s.FillRect(s.Bounds(), tok.Surface)
				n.Layout(r)
				n.Draw(s)
				return s.Image().RGBAAt(r.W-12, r.H/2), tok.Surface
			}

			// Reachable: a NonLinear stepper makes every step clickable.
			rs := NewStepper("rs")
			rs.NonLinear = true
			rs.AddStep("Alpha", core.NewBaseWidget("r0"))
			rs.AddStep("Beta", core.NewBaseWidget("r1"))
			rs.AddStep("Gamma", core.NewBaseWidget("r2"))
			rs.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 120})
			if rs.nodes[0].onActivate == nil {
				t.Fatal("NonLinear step 0 should be reachable (onActivate set)")
			}
			px, base := paintNode(rs.nodes[0], true)
			wantPx := lookCompositeOver(render.WithOpacity(tok.OnSurface, render.StateHoverOpacity), base)
			if lookChannelDiff(px, wantPx) > 6 {
				t.Errorf("hovered reachable step pixel = %+v, want 8%% layer %+v", px, wantPx)
			}

			// Unreachable: a linear stepper's future step stays inert.
			ls := NewStepper("ls")
			ls.AddStep("Alpha", core.NewBaseWidget("l0"))
			ls.AddStep("Beta", core.NewBaseWidget("l1"))
			ls.AddStep("Gamma", core.NewBaseWidget("l2"))
			ls.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 120})
			if ls.nodes[1].onActivate != nil {
				t.Fatal("linear future step 1 should be unreachable (onActivate nil)")
			}
			hpx, _ := paintNode(ls.nodes[1], true)
			upx, _ := paintNode(ls.nodes[1], false)
			if hpx != upx {
				t.Errorf("hovered unreachable step paints a layer: %+v vs unhovered %+v", hpx, upx)
			}
		})
	}
}
