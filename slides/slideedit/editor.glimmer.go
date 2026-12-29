package slideedit

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Sizes of the parts, in grid units.
const (
	stripUnits     = 52
	inspectorUnits = 80
	textUnits      = 46
	barUnits       = 12
	inspectorMin   = 30 // its height under the stage
)

// Build declares the three columns: the filmstrip with the buttons for the
// slide selected in it, the stage between its bar and the text field, and the
// inspector. wire() in editor.go puts the filmstrip and the stage in their panes and
// gives the parts their behaviour; Layout there places the columns.
func (deckEditor *DeckEditor) Build() {
	_strip_pane := inputs.NewContainer(deckEditor.ID() + ".strip-pane")
	catalog.ApplyVariant(_strip_pane, "Container", "Plain")
	_strip_pane.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_strip_pane.SetShape(render.Sharp)
	_strip_pane.Fill = theme.ColorValue{Token: "Surface"}
	_strip_pane.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	_deck := inputs.NewButton(deckEditor.ID()+".deck", "Deck settings")
	catalog.ApplyVariant(_deck, "Button", "Text")
	_deck.SetIconName("tune")
	_deck.SetSize(theme.ButtonSizeSmall)
	_deck.SetStretch(1, 0)
	_strip_pane.AddChild(_deck)
	_slide_bar := core.NewBaseWidget(deckEditor.ID() + ".slide-bar")
	_slide_bar.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_up := inputs.NewButton(deckEditor.ID()+".up", "")
	catalog.ApplyVariant(_up, "Button", "Icon")
	_up.SetIconName("arrow_upward")
	_up.SetSize(theme.ButtonSizeSmall)
	_up.SetTooltip("Move the slide up")
	_slide_bar.AddChild(_up)
	_down := inputs.NewButton(deckEditor.ID()+".down", "")
	catalog.ApplyVariant(_down, "Button", "Icon")
	_down.SetIconName("arrow_downward")
	_down.SetSize(theme.ButtonSizeSmall)
	_down.SetTooltip("Move the slide down")
	_slide_bar.AddChild(_down)
	_duplicate := inputs.NewButton(deckEditor.ID()+".duplicate", "")
	catalog.ApplyVariant(_duplicate, "Button", "Icon")
	_duplicate.SetIconName("content_copy")
	_duplicate.SetSize(theme.ButtonSizeSmall)
	_duplicate.SetTooltip("Duplicate the slide")
	_slide_bar.AddChild(_duplicate)
	_delete := inputs.NewButton(deckEditor.ID()+".delete", "")
	catalog.ApplyVariant(_delete, "Button", "Icon")
	_delete.SetIconName("delete")
	_delete.SetSize(theme.ButtonSizeSmall)
	_delete.SetTooltip("Delete the slide")
	_slide_bar.AddChild(_delete)
	_strip_pane.AddChild(_slide_bar)
	_film := inputs.NewContainer(deckEditor.ID() + ".film")
	catalog.ApplyVariant(_film, "Container", "Plain")
	_film.SetLayout(layout.NewVerticalLayout(0))
	_film.OverflowY = inputs.OverflowAuto
	_film.SetStretch(1, 1)
	_strip_pane.AddChild(_film)
	deckEditor.AddChild(_strip_pane)
	_main := core.NewBaseWidget(deckEditor.ID() + ".main")
	_main.SetLayout(layout.NewVerticalLayout(0))
	_bar := inputs.NewContainer(deckEditor.ID() + ".bar")
	catalog.ApplyVariant(_bar, "Container", "Plain")
	_bar.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_bar.SetLayoutCrossAlign(core.AlignCenter)
	_bar.SetShape(render.Sharp)
	_bar.Fill = theme.ColorValue{Token: "Surface"}
	_bar.SetFixedSize(0, theme.Active().Tokens.Space(barUnits))
	_add := inputs.NewButton(deckEditor.ID()+".add", "Add")
	catalog.ApplyVariant(_add, "Button", "Text")
	_add.SetIconName("add")
	_add.SetSize(theme.ButtonSizeSmall)
	_bar.AddChild(_add)
	_steps := inputs.NewComboBox(deckEditor.ID()+".steps", []string{})
	_steps.SetSize(theme.TextInputSizeSmall)
	_steps.SetFixedSize(theme.Active().Tokens.Space(36), 0)
	_bar.AddChild(_steps)
	_bar_space := inputs.NewSpacer(deckEditor.ID() + ".bar-space")
	_bar.AddChild(_bar_space)
	_pager := core.NewBaseWidget(deckEditor.ID() + ".pager")
	_pager.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_pager.SetLayoutCrossAlign(core.AlignCenter)
	_pager.SetVisible(false)
	_previous := inputs.NewButton(deckEditor.ID()+".previous", "")
	catalog.ApplyVariant(_previous, "Button", "Icon")
	_previous.SetIconName("chevron_left")
	_previous.SetSize(theme.ButtonSizeSmall)
	_previous.SetTooltip("Previous slide")
	_pager.AddChild(_previous)
	_position := inputs.NewLabel(deckEditor.ID()+".position", "")
	_position.Typography = theme.UITextStyleCaption
	_pager.AddChild(_position)
	_next := inputs.NewButton(deckEditor.ID()+".next", "")
	catalog.ApplyVariant(_next, "Button", "Icon")
	_next.SetIconName("chevron_right")
	_next.SetSize(theme.ButtonSizeSmall)
	_next.SetTooltip("Next slide")
	_pager.AddChild(_next)
	_bar.AddChild(_pager)
	_main.AddChild(_bar)
	_stage_pane := core.NewBaseWidget(deckEditor.ID() + ".stage-pane")
	_stage_pane.SetLayout(layout.NewVerticalLayout(0))
	_stage_pane.SetStretch(1, 1)
	_main.AddChild(_stage_pane)
	_text_pane := inputs.NewContainer(deckEditor.ID() + ".text-pane")
	catalog.ApplyVariant(_text_pane, "Container", "Plain")
	_text_pane.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_text_pane.SetShape(render.Sharp)
	_text_pane.Fill = theme.ColorValue{Token: "Surface"}
	_text_pane.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	_text_pane.SetFixedSize(0, theme.Active().Tokens.Space(textUnits))
	_text_name := inputs.NewLabel(deckEditor.ID()+".text-name", "")
	_text_name.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	_text_name.Typography = theme.UITextStyleLabel
	_text_pane.AddChild(_text_name)
	_text := editors.NewEditor(deckEditor.ID()+".text", nil)
	catalog.ApplyVariant(_text, "Editor", "Plain")
	_text.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	_text.SetStretch(1, 1)
	_text_pane.AddChild(_text)
	_main.AddChild(_text_pane)
	deckEditor.AddChild(_main)
	_inspector := inputs.NewContainer(deckEditor.ID() + ".inspector")
	catalog.ApplyVariant(_inspector, "Container", "Plain")
	_inspector.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_inspector.SetShape(render.Sharp)
	_inspector.Fill = theme.ColorValue{Token: "Surface"}
	_inspector.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	_head := inputs.NewLabel(deckEditor.ID()+".head", "")
	_head.Typography = theme.UITextStyleStrong
	_inspector.AddChild(_head)
	_grid := inputs.NewPropertyGrid(deckEditor.ID() + ".grid")
	_grid.SetValueWidthMult(28)
	_grid.SetNameMinMult(20)
	_grid.SetStretch(1, 1)
	_inspector.AddChild(_grid)
	deckEditor.AddChild(_inspector)
}
