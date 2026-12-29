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
func (linkDialog *LinkDialog) Build() {
	linkDialog.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_notice := inputs.NewNotice(linkDialog.ID()+".notice", "")
	_notice.SetVisible(false)
	_notice.SetSeverity(inputs.NoticeWarning)
	linkDialog.AddChild(_notice)
	_text := inputs.NewTextInput(linkDialog.ID() + ".text")
	_text.SetLabel("Text")
	linkDialog.AddChild(_text)
	// the buttons below stay in reach while suggestions show
	_target := inputs.NewComboBox(linkDialog.ID()+".target", []string{})
	_target.OpenAbove = true
	_target.SetComboVariant(inputs.ComboFreeSolo)
	_target.SetLabel("Link to")
	linkDialog.AddChild(_target)
	// The action row is dialog chrome: Remove and Open act on the old link,
	// Cancel and Apply on the fields. The spacer leads so the destructive and
	// navigational buttons sit left and the confirming pair right.
	_actions := inputs.NewContainer(linkDialog.ID() + ".actions")
	catalog.ApplyVariant(_actions, "Container", "Plain")
	_actions.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_spacer := inputs.NewSpacer(linkDialog.ID() + ".spacer")
	_actions.AddChild(_spacer)
	_remove := inputs.NewButton(linkDialog.ID()+".remove", "Remove")
	catalog.ApplyVariant(_remove, "Button", "Text")
	_actions.AddChild(_remove)
	_open := inputs.NewButton(linkDialog.ID()+".open", "Open")
	catalog.ApplyVariant(_open, "Button", "Text")
	_actions.AddChild(_open)
	_cancel := inputs.NewButton(linkDialog.ID()+".cancel", "Cancel")
	catalog.ApplyVariant(_cancel, "Button", "Text")
	_actions.AddChild(_cancel)
	_apply := inputs.NewButton(linkDialog.ID()+".apply", "Apply")
	catalog.ApplyVariant(_apply, "Button", "Filled")
	_actions.AddChild(_apply)
	linkDialog.AddChild(_actions)
}
