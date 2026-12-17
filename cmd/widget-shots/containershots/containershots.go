// Package containershots renders Container variants to PNGs so the tonal-
// elevation model (Filled's fill tone + shadow both tracking the Elevation
// field), the flat Outlined hairline, the chrome-free Plain host, and the
// Frost backdrop blur over an image are all visible at a glance.
// Reference: https://m3.material.io/styles/elevation.
package containershots

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot is one rendered Container scene.
type Shot struct {
	Name   string
	W, H   int
	Desc   string
	Expect string
	Make   func() core.Widget
}

// filled builds a Filled container at the given elevation with a centered label
// so the fill tone and any shadow are obvious against the ground.
func filled(id string, elevation int) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetVariant(theme.ContainerFilled)
	if elevation > 0 {
		c.Elevation = theme.DimValue{Literal: elevation}
	}
	c.SetLayout(layout.NewVerticalLayout(0))
	lbl := inputs.NewLabel(id+"-lbl", "Elevation")
	c.AddChild(lbl)
	return c
}

// frostStripes builds the striped backdrop the container-frost scene frosts
// over: vertical stripes alternating two existing theme tokens (Primary and
// OnPrimary, which always contrast each other), built at render time so the
// shot follows the active theme and adds no colour of its own.
func frostStripes() image.Image {
	tok := theme.Active().Tokens
	img := image.NewRGBA(image.Rect(0, 0, 160, 90))
	for x := 0; x < 160; x++ {
		col := tok.Primary
		if (x/8)%2 == 1 {
			col = tok.OnPrimary
		}
		for y := 0; y < 90; y++ {
			img.SetRGBA(x, y, col)
		}
	}
	return img
}

// All returns every Container shot.
func All() []Shot {
	return []Shot{
		{
			Name: "container-filled-e0", W: 200, H: 120,
			Desc:   "Filled variant, Elevation 0 (default).",
			Expect: "Flat card on the resting Surface tone, no shadow, no border.",
			Make:   func() core.Widget { return filled("c-e0", 0) },
		},
		{
			Name: "container-filled-e1", W: 200, H: 120,
			Desc:   "Filled variant, Elevation 1.",
			Expect: "Fill lightens to SurfaceHigh AND a soft drop shadow appears.",
			Make:   func() core.Widget { return filled("c-e1", 1) },
		},
		{
			Name: "container-filled-e3", W: 200, H: 120,
			Desc:   "Filled variant, Elevation 3.",
			Expect: "Fill at the top SurfaceHighest tone with a deeper, wider shadow.",
			Make:   func() core.Widget { return filled("c-e3", 3) },
		},
		{
			Name: "container-outlined", W: 200, H: 120,
			Desc:   "Outlined variant.",
			Expect: "Flat Surface fill with a hairline Outline ring, no shadow.",
			Make: func() core.Widget {
				c := inputs.NewContainer("c-out")
				c.SetVariant(theme.ContainerOutlined)
				c.SetLayout(layout.NewVerticalLayout(0))
				c.AddChild(inputs.NewLabel("c-out-lbl", "Outlined"))
				return c
			},
		},
		{
			Name: "container-plain", W: 200, H: 120,
			Desc:   "Plain variant.",
			Expect: "No fill, border, or padding — the label sits on the bare ground.",
			Make: func() core.Widget {
				c := inputs.NewContainer("c-plain")
				c.SetVariant(theme.ContainerPlain)
				c.SetLayout(layout.NewVerticalLayout(0))
				c.AddChild(inputs.NewLabel("c-plain-lbl", "Plain"))
				return c
			},
		},
		{
			Name: "container-frost", W: 200, H: 120,
			Desc:   "Filled container with Frost 4 and a translucent Surface fill, centred over a striped Image in a stack.",
			Expect: "The stripes blur under the card and stay sharp outside it; the card reads as frosted glass over the photo.",
			Make: func() core.Widget {
				root := inputs.NewContainer("c-frost")
				root.SetVariant(theme.ContainerPlain)
				root.SetLayout(layout.NewStackLayout())
				img := inputs.NewImage("c-frost-img", frostStripes())
				img.SetVariant(inputs.FitCover)
				root.AddChild(img)
				tok := theme.Active().Tokens
				card := inputs.NewContainer("c-frost-card")
				card.SetVariant(theme.ContainerFilled)
				card.Fill = theme.LiteralColor(color.RGBA{R: tok.Surface.R, G: tok.Surface.G, B: tok.Surface.B, A: 0x99})
				card.Frost = 4
				card.SetLayout(layout.NewVerticalLayout(0))
				card.Base().SetStackAlignH(core.StackAlignCenter)
				card.Base().SetStackAlignV(core.StackAlignCenter)
				card.AddChild(inputs.NewLabel("c-frost-lbl", "Frost"))
				root.AddChild(card)
				return root
			},
		},
		{
			Name: "container-gradient-fill", W: 200, H: 120,
			Desc:   "Filled container with a three-stop 45 degree FillGradient bound to Primary, Surface and SurfaceHigh.",
			Expect: "A diagonal gradient through Primary, Surface and SurfaceHigh paints the whole rounded card instead of a solid Fill.",
			Make: func() core.Widget {
				c := inputs.NewContainer("c-grad")
				c.SetVariant(theme.ContainerFilled)
				c.FillGradient = theme.GradientValue{
					Angle: 45,
					Stops: []theme.GradientStopValue{
						{Offset: 0, Color: theme.TokenColor(theme.ColorPrimary)},
						{Offset: 0.5, Color: theme.TokenColor(theme.ColorSurface)},
						{Offset: 1, Color: theme.TokenColor(theme.ColorSurfaceHigh)},
					},
				}
				c.SetMinSize(168, 88)
				return c
			},
		},
		{
			Name: "container-edge-fade", W: 240, H: 140,
			Desc:   "Stack of a wrapped Label paragraph under an Inert stretched Plain Container whose FillGradient fades Surface from opaque to transparent.",
			Expect: "The paragraph's trailing edge fades into Surface; the Inert fade layer does not interrupt the text beneath it.",
			Make: func() core.Widget {
				root := inputs.NewContainer("c-fade-root")
				root.SetVariant(theme.ContainerPlain)
				root.SetLayout(layout.NewStackLayout())
				root.SetMinSize(216, 104)
				para := inputs.NewLabel("c-fade-para", "A paragraph of body text laid under a stretched fade layer: its trailing edge transitions smoothly into the surface tone while the leading text stays fully legible and the inert overlay leaves it untouched.")
				para.Wrap = true
				root.AddChild(para)
				fade := inputs.NewContainer("c-fade")
				fade.SetVariant(theme.ContainerPlain)
				fade.Base().Inert = true
				fade.FillGradient = theme.GradientValue{
					Angle: 90,
					Stops: []theme.GradientStopValue{
						{Offset: 0, Color: theme.TokenColor(theme.ColorSurface), Opacity: 1},
						{Offset: 1, Color: theme.TokenColor(theme.ColorSurface), Opacity: theme.OpacityTransparent},
					},
				}
				root.AddChild(fade)
				return root
			},
		},
	}
}
