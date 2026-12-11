package dock

import "github.com/ricochet2200/glimmer/catalog"

// DockArea ships Standard only. The area paints nothing of its own (its Draw
// hands off to the root group or splitter), and the tab strip a Dense variant
// would tighten is the fixed dockTabHeight inside DockGroup's Layout and Draw,
// which no field reaches; a Dense variant needs that height to become a field
// first, so it is not registered here.
//
// Registered from this file so the base in catalog_register.go is Get-able
// first (init() runs in file-name order).
func init() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DockArea",
		Name:    "Standard",
		Summary: "Tabbed groups split by draggable sashes, with panels that tear off into floating frames (the resting look).",
	})
}
