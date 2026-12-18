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
func (d *LinkDialog) Build() {
	_body := inputs.NewContainer(d.ID() + ".body")
	catalog.ApplyVariant(_body, "Container", "Plain")
	_body.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_notice := inputs.NewNotice(d.ID()+".notice", "")
	_notice.SetSeverity(inputs.NoticeWarning)
	_notice.SetVisible(false)
	_body.AddChild(_notice)
	_text := inputs.NewTextInput(d.ID() + ".text")
	_text.SetLabel("Text")
	_body.AddChild(_text)
	_target := inputs.NewComboBox(d.ID()+".target", []string{})
	_target.SetComboVariant(inputs.ComboFreeSolo)
	_target.SetLabel("Link to")
	_body.AddChild(_target)
	d.SetContent(_body)

	// The action row is dialog chrome: Remove and Open act on the old link,
	// Cancel and Apply on the fields. The spacer leads so the destructive and
	// navigational buttons sit left and the confirming pair right.
	_actions := inputs.NewContainer(d.ID() + ".actions")
	catalog.ApplyVariant(_actions, "Container", "Plain")
	_actions.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_spacer := inputs.NewSpacer(d.ID() + ".spacer")
	_actions.AddChild(_spacer)
	_remove := inputs.NewButton(d.ID()+".remove", "Remove")
	catalog.ApplyVariant(_remove, "Button", "Text")
	_actions.AddChild(_remove)
	_open := inputs.NewButton(d.ID()+".open", "Open")
	catalog.ApplyVariant(_open, "Button", "Text")
	_actions.AddChild(_open)
	_cancel := inputs.NewButton(d.ID()+".cancel", "Cancel")
	catalog.ApplyVariant(_cancel, "Button", "Outlined")
	_actions.AddChild(_cancel)
	_apply := inputs.NewButton(d.ID()+".apply", "Apply")
	catalog.ApplyVariant(_apply, "Button", "Filled")
	_actions.AddChild(_apply)
	d.AddAction(_actions)
}
