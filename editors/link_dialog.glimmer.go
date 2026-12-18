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
	d.notice = inputs.NewNotice(d.ID()+".notice", "")
	d.notice.SetSeverity(inputs.NoticeWarning)
	d.notice.SetVisible(false)
	_body.AddChild(d.notice)
	d.text = inputs.NewTextInput(d.ID() + ".text")
	d.text.SetLabel("Text")
	_body.AddChild(d.text)
	d.target = inputs.NewComboBox(d.ID()+".target", []string{})
	d.target.SetComboVariant(inputs.ComboFreeSolo)
	d.target.SetLabel("Link to")
	_body.AddChild(d.target)
	d.SetContent(_body)

	// The action row is dialog chrome: Remove and Open act on the old link,
	// Cancel and Apply on the fields. The spacer leads so the destructive and
	// navigational buttons sit left and the confirming pair right.
	_actions := inputs.NewContainer(d.ID() + ".actions")
	catalog.ApplyVariant(_actions, "Container", "Plain")
	_actions.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_spacer := inputs.NewSpacer(d.ID() + ".spacer")
	_actions.AddChild(_spacer)
	d.remove = inputs.NewButton(d.ID()+".remove", "Remove")
	catalog.ApplyVariant(d.remove, "Button", "Text")
	_actions.AddChild(d.remove)
	d.open = inputs.NewButton(d.ID()+".open", "Open")
	catalog.ApplyVariant(d.open, "Button", "Text")
	_actions.AddChild(d.open)
	d.cancel = inputs.NewButton(d.ID()+".cancel", "Cancel")
	catalog.ApplyVariant(d.cancel, "Button", "Outlined")
	_actions.AddChild(d.cancel)
	d.apply = inputs.NewButton(d.ID()+".apply", "Apply")
	catalog.ApplyVariant(d.apply, "Button", "Filled")
	_actions.AddChild(d.apply)
	d.AddAction(_actions)
}
