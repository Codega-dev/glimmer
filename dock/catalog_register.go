package dock

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "DockArea",
		Summary:         "Splitter-based docking area with detachable floating frames.",
		Category:        "containers",
		Constructor:     "NewDockArea",
		Qualifier:       "dock",
		AcceptsChildren: true,
		New:             func(id string) core.Widget { return NewDockArea(id) },
		Example: func(w core.Widget) {
			a := w.(*DockArea)
			if a.Root() != nil {
				return
			}
			a.AddPanel(NewDockPanel(a.ID()+"-one", "One", inputs.NewLabel(a.ID()+"-one-label", "Panel one")))
			a.AddPanel(NewDockPanel(a.ID()+"-two", "Two", inputs.NewLabel(a.ID()+"-two-label", "Panel two")))
		},
	})
	registerDockVariants()
}

// registerDockVariants registers DockArea's built-in variants. Called from the
// init above, right after the base registers, so base and variants are one
// registration order in one function and never depend on file-name order.
//
// DockArea ships Standard only. The area paints nothing of its own (its Draw
// hands off to the root group or splitter), and the tab strip a Dense variant
// would tighten is the fixed dockTabHeight inside DockGroup's Layout and Draw,
// which no field reaches; a Dense variant needs that height to become a field
// first, so it is not registered here.
func registerDockVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DockArea",
		Name:    "Standard",
		Summary: "Tabbed groups split by draggable sashes, with panels that tear off into floating frames (the resting look).",
	})
}
