package editors

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build declares this picker's fixed chrome: the search field over the tab
// strip. The tabs come from the emoji list and the icon sets. wire()
// (symbol_picker.go) adds the colour choices below them, whose colours come from
// the theme, and attaches the clicks and keys.
func (symbolPicker *SymbolPicker) Build() {
	catalog.ApplyVariant(symbolPicker, "Container", "Plain")
	symbolPicker.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	symbolPicker.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	_search := inputs.NewTextInput(symbolPicker.ID() + ".search")
	_search.SetLeadingIcon("search")
	symbolPicker.AddChild(_search)
	_tabs := inputs.NewTabView(symbolPicker.ID() + ".tabs")
	catalog.ApplyVariant(_tabs, "TabView", "Inline")
	_tabs.SetStretch(1, 1)
	symbolPicker.AddChild(_tabs)
}
