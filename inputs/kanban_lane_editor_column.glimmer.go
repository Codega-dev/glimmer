package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out one column of the lane editor: the "Not on the board" pool
// or one lane. The column is a Filled surface (a new Container is Filled, so
// Build applies no variant) with the Soft shape, Space(2) of padding and a
// vertical layout Space(1) apart; its width is fixed by Measure.
//
// Its children are the header row (<col>.head, cross-aligned to the centre),
// the limit field (<col>.limit, a small NumberInput labelled "Limit"), the
// age field (<col>.age, a small NumberInput labelled "Days shown"), the tone
// picker (<col>.tone, a compact SwatchPicker of the six lane tones) and the
// values (<col>.values, a Plain wrap of chips Space(1) apart that takes the
// spare height). The header holds the pool's subtitle Label (<col>.name), the
// lane's Bare title TextInput (<col>.title) and the lane's small icon buttons
// Move left (<col>.left), Move right (<col>.right) and Remove (<col>.remove).
// Which of them show depends on whether the column is the pool or a lane and
// where the lane sits, so all of them start hidden and the editor shows them
// (kanban_lane_editor.go); the column's tone is a style field, Move left's
// icon has no theme constant and the tone palette is built from the theme's
// tokens, so wire sets all three.
func (kanbanValueColumn *kanbanValueColumn) Build() {
	kanbanValueColumn.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	kanbanValueColumn.SetShape(render.Soft)
	kanbanValueColumn.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	_head := NewContainer(kanbanValueColumn.ID() + ".head")
	catalog.ApplyVariant(_head, "Container", "Plain")
	_head.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_head.SetLayoutCrossAlign(core.AlignCenter)
	_name := NewLabel(kanbanValueColumn.ID()+".name", "")
	_name.SetVisible(false)
	_name.Typography = theme.UITextStyleSubtitle
	_name.Truncate = TruncateEllipsis
	_name.SetStretch(1, 0)
	_head.AddChild(_name)
	_title := NewTextInput(kanbanValueColumn.ID() + ".title")
	catalog.ApplyVariant(_title, "TextInput", "Bare")
	_title.SetVisible(false)
	_title.SetSize(theme.TextInputSizeSmall)
	_title.SetStretch(1, 0)
	_head.AddChild(_title)
	_left := NewButton(kanbanValueColumn.ID()+".left", "")
	catalog.ApplyVariant(_left, "Button", "Icon")
	_left.SetVisible(false)
	_left.SetSize(theme.ButtonSizeSmall)
	_head.AddChild(_left)
	_right := NewButton(kanbanValueColumn.ID()+".right", "")
	catalog.ApplyVariant(_right, "Button", "Icon")
	_right.SetVisible(false)
	_right.SetIconName("chevron_right")
	_right.SetSize(theme.ButtonSizeSmall)
	_head.AddChild(_right)
	_remove := NewButton(kanbanValueColumn.ID()+".remove", "")
	catalog.ApplyVariant(_remove, "Button", "Icon")
	_remove.SetVisible(false)
	_remove.SetIconName("close")
	_remove.SetSize(theme.ButtonSizeSmall)
	_head.AddChild(_remove)
	kanbanValueColumn.AddChild(_head)
	_limit := NewNumberInput(kanbanValueColumn.ID() + ".limit")
	_limit.SetVisible(false)
	_limit.SetLabel("Limit")
	_limit.SetSize(theme.TextInputSizeSmall)
	kanbanValueColumn.AddChild(_limit)
	_age := NewNumberInput(kanbanValueColumn.ID() + ".age")
	_age.SetVisible(false)
	_age.SetLabel("Days shown")
	_age.SetSize(theme.TextInputSizeSmall)
	kanbanValueColumn.AddChild(_age)
	tone := NewSwatchPicker(kanbanValueColumn.ID() + ".tone")
	tone.SetVisible(false)
	kanbanValueColumn.AddChild(tone)
	_values := NewContainer(kanbanValueColumn.ID() + ".values")
	catalog.ApplyVariant(_values, "Container", "Plain")
	_values.SetLayout(layout.NewWrapLayout(theme.Active().Tokens.Space(theme.GapUnitTight), theme.Active().Tokens.Space(theme.GapUnitTight)))
	_values.SetStretch(1, 1)
	kanbanValueColumn.AddChild(_values)
}
