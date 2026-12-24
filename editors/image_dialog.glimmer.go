package editors

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. Garnish reads and
// rewrites this method in place — anything else in the file (the struct
// definition, helpers, comments, imports you've added) is preserved.
func (imageDialog *ImageDialog) Build() {
	imageDialog.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_notice := inputs.NewNotice(imageDialog.ID()+".notice", "")
	_notice.SetVisible(false)
	_notice.SetSeverity(inputs.NoticeWarning)
	imageDialog.AddChild(_notice)
	_address := inputs.NewLabel(imageDialog.ID()+".address", "")
	imageDialog.AddChild(_address)
	_alt := inputs.NewTextInput(imageDialog.ID() + ".alt")
	_alt.SetLabel("Alt text")
	imageDialog.AddChild(_alt)
	_name := inputs.NewTextInput(imageDialog.ID() + ".name")
	_name.SetLabel("File name")
	imageDialog.AddChild(_name)
	_folder := inputs.NewComboBox(imageDialog.ID()+".folder", []string{})
	_folder.SetLabel("Location")
	imageDialog.AddChild(_folder)
	_width := inputs.NewTextInput(imageDialog.ID() + ".width")
	_width.SetLabel("Width (px)")
	imageDialog.AddChild(_width)
	// The action row is dialog chrome: the spacer leads so Cancel and Apply
	// sit right, the confirming pair in the order a dialog footer reads.
	_actions := inputs.NewContainer(imageDialog.ID() + ".actions")
	catalog.ApplyVariant(_actions, "Container", "Plain")
	_actions.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_spacer := inputs.NewSpacer(imageDialog.ID() + ".spacer")
	_actions.AddChild(_spacer)
	_cancel := inputs.NewButton(imageDialog.ID()+".cancel", "Cancel")
	catalog.ApplyVariant(_cancel, "Button", "Outlined")
	_actions.AddChild(_cancel)
	_apply := inputs.NewButton(imageDialog.ID()+".apply", "Apply")
	catalog.ApplyVariant(_apply, "Button", "Filled")
	_actions.AddChild(_apply)
	imageDialog.AddChild(_actions)
}
