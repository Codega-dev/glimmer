// Package containershots renders Container variants to PNGs so the tonal-
// elevation model (Filled's fill tone + shadow both tracking the Elevation
// field), the flat Outlined hairline, and the chrome-free Plain host are all
// visible at a glance. Reference: https://m3.material.io/styles/elevation.
package containershots

import (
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
	}
}
