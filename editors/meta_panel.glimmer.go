package editors

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build declares this panel's fixed chrome, top to bottom: the header row
// (chevron, title, summary line, the "Add page settings" chip and the view
// toggle), the message line above a fallback view, the YAML text and the
// rows host. It declares structure only: text, visibility and the rows'
// membership come from the bound editor and are applied by sync(), and
// subscriptions and the key routing are attached in wire() (meta_panel.go),
// which resolves the parts by their fixed ids.
//
// The rows host is the form area: until the schema-driven form fills it, it
// lists keys as read-only label and value rows. Per-field controls are
// built in a loop over the schema there, the data-driven part a glimmer file
// cannot declare. Ids are prefixed with the panel's own id so several
// panels coexist.
func (metaPanel *MetaPanel) Build() {
	metaPanel.SetVariant(theme.ContainerOutlined)
	metaPanel.SetStretch(1, 0)
	metaPanel.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))

	head := inputs.NewContainer(metaPanel.ID() + "-head")
	head.SetVariant(theme.ContainerPlain)
	row := layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault))
	head.SetLayout(row)
	head.SetStretch(1, 0)
	metaPanel.AddChild(head)

	chevron := inputs.NewButton(metaPanel.ID()+"-chevron", "")
	catalog.ApplyVariant(chevron, "Button", "Icon")
	chevron.SetIconName(theme.IconChevronRight)
	chevron.SetSize(theme.ButtonSizeSmall)
	head.AddChild(chevron)

	title := inputs.NewLabel(metaPanel.ID()+"-title", "")
	title.Typography = theme.UITextStyleStrong
	title.TextColor = theme.ColorValue{Token: "OnSurface"}
	head.AddChild(title)

	add := inputs.NewChip(metaPanel.ID()+"-add", "")
	add.SetChipVariant(inputs.ChipOutlined)
	add.Clickable = true
	add.Icon = theme.IconAdd
	add.SetVisible(false)
	head.AddChild(add)

	summary := inputs.NewLabel(metaPanel.ID()+"-summary", "")
	summary.Typography = theme.UITextStyleBody
	summary.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	summary.Truncate = inputs.TruncateEllipsis
	summary.SetStretch(1, 0)
	summary.SetMinSize(0, 0)
	head.AddChild(summary)

	toggle := inputs.NewButton(metaPanel.ID()+"-toggle", "")
	toggle.SetSize(theme.ButtonSizeSmall)
	toggle.SetVisible(false)
	head.AddChild(toggle)

	message := inputs.NewLabel(metaPanel.ID()+"-message", "")
	message.Typography = theme.UITextStyleBody
	message.TextColor = theme.ColorValue{Token: "Error"}
	message.Wrap = true
	message.SetVisible(false)
	metaPanel.AddChild(message)

	yaml := inputs.NewTextInput(metaPanel.ID() + "-yaml")
	yaml.Multiline = true
	yaml.MinRows = 3
	yaml.MaxRows = 14
	yaml.SetVisible(false)
	metaPanel.AddChild(yaml)

	rows := inputs.NewContainer(metaPanel.ID() + "-rows")
	rows.SetVariant(theme.ContainerPlain)
	rows.SetStretch(1, 0)
	rows.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	rows.SetVisible(false)
	metaPanel.AddChild(rows)
}
