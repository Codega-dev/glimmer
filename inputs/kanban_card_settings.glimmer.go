package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the Cards tab's fixed part: a Plain column holding the
// groups row (<cards>.groups), a Plain row of three groups Space(3) apart,
// aligned on one top edge, with Space(1) of left padding so the captions
// land on the same x as the settings title.
//
// Each group is a Plain column, Space(1) apart, of a Subtitle caption over
// its control:
//   - <cards>.fieldsgroup: "Fields" (<cards>.fieldslabel) over a Checkbox
//     group (<cards>.fields), one option per declared field;
//   - <cards>.colorgroup: "Colour by" (<cards>.colorlabel) over a
//     single-select ComboBox (<cards>.colorby) whose options keep the order
//     they are given: "None", then each declared field;
//   - <cards>.densitygroup: "Density" (<cards>.densitylabel) over a
//     Segmented ButtonGroup (<cards>.density) of "Comfortable" and
//     "Compact".
//
// The field options mirror the board's card-field vocabulary, so sync fills
// them in Go (kanban_card_settings.go).
func (kanbanCardSettings *kanbanCardSettings) Build() {
	catalog.ApplyVariant(kanbanCardSettings, "Container", "Plain")
	kanbanCardSettings.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_groups := NewContainer(kanbanCardSettings.ID() + ".groups")
	catalog.ApplyVariant(_groups, "Container", "Plain")
	_groups.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitLoose)))
	_groups.SetLayoutCrossAlign(core.AlignStart)
	_groups.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(1)}})
	_fieldsgroup := NewContainer(kanbanCardSettings.ID() + ".fieldsgroup")
	catalog.ApplyVariant(_fieldsgroup, "Container", "Plain")
	_fieldsgroup.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_fieldslabel := NewLabel(kanbanCardSettings.ID()+".fieldslabel", "Fields")
	_fieldslabel.Typography = theme.UITextStyleSubtitle
	_fieldsgroup.AddChild(_fieldslabel)
	_fields := NewCheckbox(kanbanCardSettings.ID()+".fields", []string{})
	_fieldsgroup.AddChild(_fields)
	_groups.AddChild(_fieldsgroup)
	_colorgroup := NewContainer(kanbanCardSettings.ID() + ".colorgroup")
	catalog.ApplyVariant(_colorgroup, "Container", "Plain")
	_colorgroup.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_colorlabel := NewLabel(kanbanCardSettings.ID()+".colorlabel", "Colour by")
	_colorlabel.Typography = theme.UITextStyleSubtitle
	_colorgroup.AddChild(_colorlabel)
	_colorby := NewComboBox(kanbanCardSettings.ID()+".colorby", []string{})
	_colorby.SortOptions = false
	_colorgroup.AddChild(_colorby)
	_groups.AddChild(_colorgroup)
	_densitygroup := NewContainer(kanbanCardSettings.ID() + ".densitygroup")
	catalog.ApplyVariant(_densitygroup, "Container", "Plain")
	_densitygroup.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_densitylabel := NewLabel(kanbanCardSettings.ID()+".densitylabel", "Density")
	_densitylabel.Typography = theme.UITextStyleSubtitle
	_densitygroup.AddChild(_densitylabel)
	density := NewSegmentedGroup(kanbanCardSettings.ID()+".density", "Comfortable", "Compact")
	_densitygroup.AddChild(density)
	_groups.AddChild(_densitygroup)
	kanbanCardSettings.AddChild(_groups)
}
