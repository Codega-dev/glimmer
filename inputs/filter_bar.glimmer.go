package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// filterBarMinHeightUnits is the bar's height floor in Space units: the height
// of the Tree band's Small text-button selection actions. Build floors the
// bar's height at it so selecting rows, which shows those actions, never moves
// the header. wire() sizes the icon controls to this same height through
// styleBarIconButton, so they fill the band.
const filterBarMinHeightUnits = 8

// Build lays out this widget's initial child tree. It declares structure
// only — chips mirror the live target filters (rebuild with the add button
// followed by one chip per active filter), so membership stays data-driven
// in Go (rebuild in filter_bar.go). Build establishes the wrap shell and the
// static leading add button; subscriptions live in wire() (filter_bar.go).
func (filterBar *FilterBar) Build() {
	filterBar.SetLayout(layout.NewWrapLayout(theme.Active().Tokens.Space(theme.GapUnitTight), theme.Active().Tokens.Space(theme.GapUnitTight)))
	filterBar.SetStretch(1, 0)
	filterBar.SetMinSize(0, theme.Active().Tokens.Space(filterBarMinHeightUnits))
	add := NewButton(filterBar.ID()+"-add", "")
	catalog.ApplyVariant(add, "Button", "Icon")
	add.SetIconName("filter_list")
	add.SetSize(theme.ButtonSizeSmall)
	filterBar.AddChild(add)
}
