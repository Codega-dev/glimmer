package inputs

import (
	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/core"
)

// hasRequiredParam reports whether the action needs a value the menu and
// palette surfaces cannot supply: those rows only fire argument-free runs,
// so such actions never appear there.
func hasRequiredParam(a action.Action) bool {
	for _, p := range a.Params {
		if p.Required {
			return true
		}
	}
	return false
}

// ActionPaletteItems returns one PaletteItem per action available from
// widget from: the action's Label with the bound chord's text as the Hint,
// in declaration order. Actions that need a required parameter never
// appear (a palette row fires with no arguments), and neither do actions
// with no enabled handler from here (Available already skips those, so a
// sealed scope hides application-wide actions here too). A nil registry
// yields no rows.
//
// The CommandPalette itself is unchanged and still takes whatever items it
// is given: the caller filters or re-sorts these rows (recent-first, fuzzy
// ranking) and runs the picked id through the registry.
func ActionPaletteItems(reg *action.Registry, from core.Widget) []PaletteItem {
	if reg == nil {
		return nil
	}
	var out []PaletteItem
	for _, a := range reg.Available(from) {
		if hasRequiredParam(a) {
			continue
		}
		item := PaletteItem{ID: a.ID, Label: a.Label}
		if c, ok := reg.ChordFor(a.ID); ok {
			item.Hint = c.String()
		}
		out = append(out, item)
	}
	return out
}
