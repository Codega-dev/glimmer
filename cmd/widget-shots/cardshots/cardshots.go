// Package cardshots renders the Card widget's variants and states for visual
// review: the three M3 surfaces, the slot anatomy, and the selection chrome a
// picker grid depends on.
package cardshots

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot is one Card specimen.
type Shot struct {
	Name string
	W, H int
	Make func() core.Widget
	Desc string
}

// sampleMedia stands in for a real thumbnail: a flat block in a theme tone, so
// the shot shows the media band's geometry without depending on an asset.
func sampleMedia(id string, w, h int) core.Widget {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	tint := theme.Active().Tokens.SurfaceVariant
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: 0xff})
		}
	}
	pic := inputs.NewImage(id, img)
	pic.SetFixedSize(w, h)
	return pic
}

func base(id string, v inputs.CardVariant) *inputs.Card {
	c := inputs.NewCard(id)
	c.CardVariant = v
	c.SetHeadline("List + detail")
	c.SetSupporting("A table of records beside a detail pane showing the selected row.")
	return c
}

// All returns every Card shot in stable order: the variant sweep, then the
// anatomy, then the selectable states.
func All() []Shot {
	return []Shot{
		{
			Name: "card-elevated", W: 320, H: 320,
			Desc: "M3 default: filled tone plus a shadow.",
			Make: func() core.Widget { return base("card", inputs.CardElevated) },
		},
		{
			Name: "card-filled", W: 320, H: 320,
			Desc: "Flat filled surface, no shadow.",
			Make: func() core.Widget { return base("card", inputs.CardFilled) },
		},
		{
			Name: "card-outlined", W: 320, H: 320,
			Desc: "Hairline on a flat surface.",
			Make: func() core.Widget { return base("card", inputs.CardOutlined) },
		},
		{
			Name: "card-with-media", W: 320, H: 320,
			Desc: "Full-bleed media band above the headline — the picker-card shape.",
			Make: func() core.Widget {
				c := base("card", inputs.CardElevated)
				c.SetMedia(sampleMedia("card-media", 280, 150))
				return c
			},
		},
		{
			Name: "card-with-actions", W: 320, H: 320,
			Desc: "Trailing actions row.",
			Make: func() core.Widget {
				c := base("card", inputs.CardElevated)
				open := inputs.NewButton("card-open", "Open")
				open.SetVariant(theme.ButtonFilled)
				more := inputs.NewButton("card-more", "Details")
				// SetVariant, not the field: Button re-derives its style there.
				more.SetVariant(theme.ButtonText)
				c.SetActions(open, more)
				return c
			},
		},
		{
			Name: "card-selected", W: 320, H: 320,
			Desc: "Selectable card in its chosen state: the Primary ring.",
			Make: func() core.Widget {
				c := base("card", inputs.CardElevated)
				c.SetMedia(sampleMedia("card-media", 280, 150))
				c.Selectable = true
				c.SetSelected(true)
				return c
			},
		},
		{
			Name: "card-headline-only", W: 320, H: 320,
			Desc: "Unset slots take no space — headline with no media, body, or actions.",
			Make: func() core.Widget {
				c := inputs.NewCard("card")
				c.SetHeadline("Blank page")
				return c
			},
		},
	}
}
