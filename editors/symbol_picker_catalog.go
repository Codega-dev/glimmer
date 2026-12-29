package editors

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// SymbolPicker is grouped under inputs by role, as LinkDialog is. It has no
// fields: the icon sets, the colour and the picks are a host's code.
func init() {
	catalog.Register(catalog.Widget{
		Name:        "SymbolPicker",
		Category:    "inputs",
		Qualifier:   "editors",
		Constructor: "NewSymbolPicker",
		Summary:     "Panel to pick an emoji or an icon from: a search, a tab per emoji group and icon set, a grid, and the theme's colours for icons. Opened over an editor by Editor.OpenSymbolPicker.",
		New:         func(id string) core.Widget { return NewSymbolPicker(id) },
	})

	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "SymbolPicker",
		Name:    "Panel",
		Summary: "The one look: the body of a popover, with no surface of its own.",
	})
}
