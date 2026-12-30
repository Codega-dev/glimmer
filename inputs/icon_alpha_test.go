package inputs_test

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// strongestPixel lays w out at 96x48, draws it on ground and returns how far the
// pixel most unlike ground is from it, 0 to 255.
func strongestPixel(w core.Widget, ground color.RGBA) int {
	w.Layout(render.Rect{W: 96, H: 48})
	s := canvas.NewCPUSurface(96, 48)
	s.FillRect(s.Bounds(), ground)
	w.Draw(s)
	img, most := s.Image(), 0
	for y := range 48 {
		for x := range 96 {
			c := img.RGBAAt(x, y)
			for _, d := range []int{int(c.R) - int(ground.R), int(c.G) - int(ground.G), int(c.B) - int(ground.B)} {
				most = max(most, d, -d)
			}
		}
	}
	return most
}

// eachTheme runs f under the light and the dark theme.
func eachTheme(t *testing.T, f func(t *testing.T, tok theme.Tokens)) {
	for name, th := range map[string]*theme.Theme{"light": themes.Light(), "dark": themes.Dark()} {
		t.Run(name, func(t *testing.T) {
			prev := theme.Active()
			t.Cleanup(func() { theme.SetTheme(prev) })
			theme.SetTheme(th)
			f(t, th.Tokens)
		})
	}
}

// TestIcon_IsAsTranslucentAsItsColour: an icon takes the alpha of its colour, as
// the text beside it does, in every place that tints one.
func TestIcon_IsAsTranslucentAsItsColour(t *testing.T) {
	label := func(set func(*inputs.Label)) func(color.RGBA) core.Widget {
		return func(c color.RGBA) core.Widget {
			l := inputs.NewLabel("l", "")
			l.SetTextColor(c)
			set(l)
			return l
		}
	}
	white := &render.Style{BackgroundColor: &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}}
	for name, build := range map[string]func(color.RGBA) core.Widget{
		"label leading":  label(func(l *inputs.Label) { l.IconName = "home" }),
		"label trailing": label(func(l *inputs.Label) { l.EndIconName = "home" }),
		"label stacked":  label(func(l *inputs.Label) { l.IconName = "home"; l.IconAbove = true }),
		"label stacked trailing": label(func(l *inputs.Label) {
			l.IconName, l.EndIconName, l.IconAbove = "add", "home", true
		}),
		"badge": func(c color.RGBA) core.Widget {
			b := inputs.NewBadge("b")
			b.Icon, b.Fill = "home", theme.LiteralColor(c)
			return b
		},
		"avatar": func(c color.RGBA) core.Widget {
			a := inputs.NewAvatar("a", "")
			a.Icon, a.TextColor = "home", theme.LiteralColor(c)
			a.SetStyle(white)
			return a
		},
		"fab": func(c color.RGBA) core.Widget {
			f := inputs.NewFAB("f", "home")
			st := *white
			st.TextColor = &c
			f.SetStyle(&st)
			return f
		},
	} {
		t.Run(name, func(t *testing.T) {
			eachTheme(t, func(t *testing.T, _ theme.Tokens) {
				ground := *white.BackgroundColor
				full := strongestPixel(build(color.RGBA{A: 0xff}), ground)
				faded := strongestPixel(build(color.RGBA{A: 0x61}), ground)
				if want := full * 0x61 / 0xff; full < 200 || faded < want-3 || faded > want+3 {
					t.Errorf("the colour at 38%% paints %d, at 100%% %d: want %d", faded, full, want)
				}
			})
		})
	}
}

// TestIconButton_DisabledLooksDisabled: an icon-only button has no text to show
// that it is disabled.
func TestIconButton_DisabledLooksDisabled(t *testing.T) {
	eachTheme(t, func(t *testing.T, tok theme.Tokens) {
		build := func(enabled bool) core.Widget {
			b := inputs.NewButton("b", "")
			b.SetVariant(theme.ButtonIcon)
			b.SetIconName("home")
			b.SetEnabled(enabled)
			return b
		}
		on, off := strongestPixel(build(true), tok.SurfaceDim), strongestPixel(build(false), tok.SurfaceDim)
		if off == 0 || off*2 > on {
			t.Errorf("the disabled icon stands off the page by %d, the enabled one by %d", off, on)
		}
	})
}

// TestChip_DisabledDeleteFadesOnce: the delete mark of a disabled chip is as
// faint as the chip's text.
func TestChip_DisabledDeleteFadesOnce(t *testing.T) {
	for name, v := range map[string]inputs.ChipVariant{"filled": inputs.ChipFilled, "outlined": inputs.ChipOutlined, "soft": inputs.ChipSoft, "label": inputs.ChipLabel} {
		t.Run(name, func(t *testing.T) {
			eachTheme(t, func(t *testing.T, tok theme.Tokens) {
				c := inputs.NewChip("c", "")
				c.ChipVariant = v
				c.Deletable = true
				c.SetEnabled(false)
				st := c.Button.EffectiveStyle()
				if st == nil || st.TextColor == nil {
					t.Fatal("no text colour")
				}
				if a, want := float64(st.TextColor.A), 255*render.DisabledContentOpacity; a > want+2 || a < want-2 {
					t.Errorf("a disabled chip's text and delete mark have alpha %.0f, want about %.0f", a, want)
				}
			})
		})
	}
}
