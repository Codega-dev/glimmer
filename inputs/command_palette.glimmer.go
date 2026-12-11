package inputs

import (
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. It declares structure
// only — every closure and subscription lives in wire()
// (commandpalette.go), which resolves these widgets by their fixed ids.
// Rows mirror the live item list, so membership stays data-driven in Go.
// Ids are prefixed with the palette's own id so multiple palettes coexist.
func (commandPalette *CommandPalette) Build() {
	commandPalette.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_filter := NewTextInput(commandPalette.ID() + ".filter")
	_filter.SetStretch(1, 0)
	commandPalette.AddChild(_filter)
	_list := NewSelectableList(commandPalette.ID()+".list", nil)
	_list.Indicator = SelectableIndicatorCard
	commandPalette.AddChild(_list)
}
