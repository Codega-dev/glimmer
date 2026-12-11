package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. Garnish reads and
// rewrites this method in place — anything else in the file (the struct
// definition, helpers, comments, imports you've added) is preserved.
func (colorPickerDialog *ColorPickerDialog) Build() {
	colorPickerDialog.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	colorpicker_previewrow := core.NewBaseWidget("colorpicker-previewrow")
	colorpicker_previewrow.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	colorpicker_preview := NewColorPreview("colorpicker-preview")
	colorpicker_previewrow.AddChild(colorpicker_preview)
	colorpicker_readout := NewLabel("colorpicker-readout", "")
	colorpicker_previewrow.AddChild(colorpicker_readout)
	colorPickerDialog.AddChild(colorpicker_previewrow)
	colorpicker_tabview := NewTabView("colorpicker-tabview")
	colorpicker_chooser := NewColorWheelChooser("colorpicker-chooser")
	colorpicker_chooser.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	colorpicker_tabview.AddTab("Custom", colorpicker_chooser)
	colorpicker_themes := core.NewBaseWidget("colorpicker-themes")
	colorpicker_themes.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	colorpicker_themes.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	colorpicker_status := NewLabel("colorpicker-status", "")
	colorpicker_themes.AddChild(colorpicker_status)
	colorpicker_contrast := NewLabel("colorpicker-contrast", "")
	colorpicker_themes.AddChild(colorpicker_contrast)
	colorpicker_swatches := NewSwatchPicker("colorpicker-swatches")
	colorpicker_swatches.SetShowNames(true)
	colorpicker_themes.AddChild(colorpicker_swatches)
	colorpicker_tabview.AddTab("Themes", colorpicker_themes)
	colorPickerDialog.AddChild(colorpicker_tabview)
}
