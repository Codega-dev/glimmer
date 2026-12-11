package themes

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// populateDefaultWidgetSet fills th.WidgetSet with every entry currently in
// the catalog. Overlays stay constructible but hidden from host palettes
// by default — they are configured via a trigger's properties, not placed.
//
// Intended to be called from buildTheme after the rest of the theme has been
// populated.
func populateDefaultWidgetSet(th *theme.Theme, all []catalog.Widget) {
	entries := make(map[string]theme.WidgetSetEntry, len(all))
	for _, w := range all {
		// Overlay/portal widgets (Menu, Dialog, Tooltip, …) can't be placed
		// inline, so they're hidden from host palettes by default; they
		// stay constructible and are configured via a trigger's properties.
		entries[w.Name] = theme.WidgetSetEntry{Hidden: w.Overlay}
	}
	th.WidgetSet = theme.WidgetSet{Entries: entries}
}
