package slides

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the presenter: a bar, room for the slide with the list of slides
// beside it, and the speaker notes. It declares structure only; wire() in presenter.go
// puts the slide in and gives the parts their behaviour and hides the ones there is nothing for.
//
// The bar (.bar) holds, left to right: where the presentation is (.progress),
// the keys there are (.hints, which takes what room is left), and the buttons
// for the list, the notes, reading aloud and leaving. The list (.list) scrolls a
// Filmstrip. The notes (.notes) scroll their text.
//
// This file controls the insets and gaps of the bar and the notes, and the
// width of the list.
func (presenter *Presenter) Build() {
	presenter.SetLayout(layout.NewVerticalLayout(0))
	_bar := inputs.NewContainer(presenter.ID() + ".bar")
	catalog.ApplyVariant(_bar, "Container", "Filled")
	_bar.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_bar.SetLayoutCrossAlign(core.AlignCenter)
	_bar.SetShape(render.Sharp)
	_progress := inputs.NewLabel(presenter.ID()+".progress", "")
	_progress.Typography = theme.UITextStyleStrong
	_bar.AddChild(_progress)
	_hints := inputs.NewLabel(presenter.ID()+".hints", "")
	_hints.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	_hints.Typography = theme.UITextStyleCaption
	_hints.SetStretch(1, 0)
	_bar.AddChild(_hints)
	_list_button := inputs.NewButton(presenter.ID()+".list-button", "")
	catalog.ApplyVariant(_list_button, "Button", "Icon")
	_list_button.SetIconName("view_list")
	_list_button.SetTooltip("Slide list")
	_bar.AddChild(_list_button)
	_notes_button := inputs.NewButton(presenter.ID()+".notes-button", "")
	catalog.ApplyVariant(_notes_button, "Button", "Icon")
	_notes_button.SetIconName("notes")
	_notes_button.SetTooltip("Speaker notes (S)")
	_bar.AddChild(_notes_button)
	_read := inputs.NewButton(presenter.ID()+".read", "")
	catalog.ApplyVariant(_read, "Button", "Icon")
	_read.SetIconName("volume_up")
	_read.SetTooltip("Read all slides aloud")
	_bar.AddChild(_read)
	_exit := inputs.NewButton(presenter.ID()+".exit", "")
	catalog.ApplyVariant(_exit, "Button", "Icon")
	_exit.SetIconName("close")
	_exit.SetTooltip("Leave (Esc)")
	_bar.AddChild(_exit)
	presenter.AddChild(_bar)
	_body := core.NewBaseWidget(presenter.ID() + ".body")
	_body.SetLayout(layout.NewHorizontalLayout(0))
	_body.SetStretch(1, 1)
	_list := inputs.NewContainer(presenter.ID() + ".list")
	catalog.ApplyVariant(_list, "Container", "Filled")
	_list.SetShape(render.Sharp)
	_list.OverflowY = inputs.OverflowAuto
	_list.SetStretch(0, 1)
	_list.SetFixedSize(theme.Active().Tokens.Space(52), 0)
	_body.AddChild(_list)
	_stage_pane := core.NewBaseWidget(presenter.ID() + ".stage-pane")
	_stage_pane.SetLayout(layout.NewVerticalLayout(0))
	_stage_pane.SetStretch(1, 1)
	_body.AddChild(_stage_pane)
	presenter.AddChild(_body)
	_notes := inputs.NewContainer(presenter.ID() + ".notes")
	catalog.ApplyVariant(_notes, "Container", "Filled")
	_notes.SetShape(render.Sharp)
	_notes.OverflowY = inputs.OverflowAuto
	_notes.SetFixedSize(0, theme.Active().Tokens.Space(36))
	_notes_text := inputs.NewLabel(presenter.ID()+".notes-text", "")
	_notes_text.SetSelectable(true)
	_notes_text.Wrap = true
	_notes.AddChild(_notes_text)
	presenter.AddChild(_notes)
}
