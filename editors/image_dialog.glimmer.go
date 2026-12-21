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
func (d *ImageDialog) Build() {
	d.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_notice := inputs.NewNotice(d.ID()+".notice", "")
	_notice.SetSeverity(inputs.NoticeWarning)
	_notice.SetVisible(false)
	d.AddChild(_notice)
	_address := inputs.NewLabel(d.ID()+".address", "")
	d.AddChild(_address)
	_alt := inputs.NewTextInput(d.ID() + ".alt")
	_alt.SetLabel("Alt text")
	d.AddChild(_alt)
	_name := inputs.NewTextInput(d.ID() + ".name")
	_name.SetLabel("File name")
	d.AddChild(_name)
	_folder := inputs.NewComboBox(d.ID()+".folder", []string{})
	_folder.SetLabel("Location")
	d.AddChild(_folder)
	_width := inputs.NewTextInput(d.ID() + ".width")
	_width.SetLabel("Width (px)")
	d.AddChild(_width)

	// The action row is dialog chrome: the spacer leads so Cancel and Apply
	// sit right, the confirming pair in the order a dialog footer reads.
	_actions := inputs.NewContainer(d.ID() + ".actions")
	catalog.ApplyVariant(_actions, "Container", "Plain")
	_actions.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_spacer := inputs.NewSpacer(d.ID() + ".spacer")
	_actions.AddChild(_spacer)
	_cancel := inputs.NewButton(d.ID()+".cancel", "Cancel")
	catalog.ApplyVariant(_cancel, "Button", "Outlined")
	_actions.AddChild(_cancel)
	_apply := inputs.NewButton(d.ID()+".apply", "Apply")
	catalog.ApplyVariant(_apply, "Button", "Filled")
	_actions.AddChild(_apply)
	d.AddChild(_actions)
}
