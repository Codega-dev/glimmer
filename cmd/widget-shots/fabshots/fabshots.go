// Package fabshots provides FAB (MUI Fab / M3 Floating Action Button) shot
// factories shared by the widget-shots binary and the inputs
// state-assertion tests.
package fabshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one FAB variant screenshot.
type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.FAB
	Desc   string
	Expect string
}

// MakeWidget returns the shot's FAB as a core.Widget for the widget-shots render path.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every FAB shot in stable order.
func All() []Shot {
	return []Shot{
		shotSurface(),
		shotPrimary(),
		shotSmall(),
		shotLarge(),
		shotExtended(),
		shotExtendedPrimary(),
	}
}

func shotSurface() Shot {
	return Shot{
		Name: "fab-surface", W: 240, H: 160,
		Desc:   "FABSurface (default): SurfaceHigh background, Primary icon. FABSizeMedium (56dp). RadiusLg (16dp) corners.",
		Expect: "A 56×56dp rounded-square button centered in the canvas. SurfaceHigh fill with a subtle drop shadow (elevation 3). Primary-toned 'add' icon centered inside.",
		Make: func() *inputs.FAB {
			return inputs.NewFAB("fab-surface", theme.IconAdd)
		},
	}
}

func shotPrimary() Shot {
	return Shot{
		Name: "fab-primary", W: 240, H: 160,
		Desc:   "FABPrimary: solid Primary background, OnPrimary icon. FABSizeMedium (56dp).",
		Expect: "Same shape as fab-surface. Solid Primary fill (purple in the default theme), OnPrimary icon (white). Elevation shadow visible.",
		Make: func() *inputs.FAB {
			f := inputs.NewFAB("fab-primary", theme.IconAdd)
			f.SetFABVariant(theme.FABPrimary)
			return f
		},
	}
}

func shotSmall() Shot {
	return Shot{
		Name: "fab-small", W: 240, H: 160,
		Desc:   "FABSizeSmall (40dp): SurfaceHigh bg, RadiusMd (12dp) corners. Smaller than the standard 56dp FAB.",
		Expect: "A 40×40dp rounded button. Same SurfaceHigh surface and Primary icon as fab-surface, visibly smaller. Corner radius is tighter (12dp vs 16dp).",
		Make: func() *inputs.FAB {
			f := inputs.NewFAB("fab-small", theme.IconAdd)
			f.SetFABSize(theme.FABSizeSmall)
			return f
		},
	}
}

func shotLarge() Shot {
	return Shot{
		Name: "fab-large", W: 240, H: 160,
		Desc:   "FABSizeLarge (96dp): SurfaceHigh bg, RadiusXL (28dp) corners, 36dp icon. Visibly larger than the standard FAB.",
		Expect: "A 96×96dp rounded button with noticeably larger corners (28dp). The centered icon is 36dp (larger than the 24dp used by small/medium). Elevation shadow scales with the larger surface.",
		Make: func() *inputs.FAB {
			f := inputs.NewFAB("fab-large", theme.IconAdd)
			f.SetFABSize(theme.FABSizeLarge)
			return f
		},
	}
}

func shotExtended() Shot {
	return Shot{
		Name: "fab-extended", W: 240, H: 160,
		Desc:   "Extended FAB (Surface variant): pill shape (RadiusFull), 'add' icon on the leading edge, 'New document' label on the trailing. Fixed 56dp height.",
		Expect: "A horizontal pill 56dp tall. SurfaceHigh fill, elevation shadow. Leading 'add' icon (Primary tint, 24dp) followed by 12dp gap then 'New document' label text. 16dp leading inset, 20dp trailing inset.",
		Make: func() *inputs.FAB {
			f := inputs.NewFAB("fab-extended", theme.IconAdd)
			f.SetLabel("New document")
			return f
		},
	}
}

func shotExtendedPrimary() Shot {
	return Shot{
		Name: "fab-extended-primary", W: 240, H: 160,
		Desc:   "Extended FAB in Primary variant: solid Primary pill, 'edit' icon, 'Compose' label.",
		Expect: "Same pill shape as fab-extended. Solid Primary fill. OnPrimary icon and label text. Elevation shadow.",
		Make: func() *inputs.FAB {
			f := inputs.NewFAB("fab-ext-primary", theme.IconEdit)
			f.SetFABVariant(theme.FABPrimary)
			f.SetLabel("Compose")
			return f
		},
	}
}
