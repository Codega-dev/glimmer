package editors

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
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
	catalog.ApplyVariant(metaPanel, "Container", "Outlined")
	metaPanel.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	metaPanel.SetStretch(1, 0)
	head := inputs.NewContainer(metaPanel.ID() + "-head")
	catalog.ApplyVariant(head, "Container", "Plain")
	head.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	head.SetLayoutCrossAlign(core.AlignCenter)
	head.SetStretch(1, 0)
	chevron := inputs.NewButton(metaPanel.ID()+"-chevron", "")
	catalog.ApplyVariant(chevron, "Button", "Icon")
	chevron.SetIconName("chevron_right")
	chevron.SetSize(theme.ButtonSizeSmall)
	head.AddChild(chevron)
	title := inputs.NewLabel(metaPanel.ID()+"-title", "")
	title.TextColor = theme.ColorValue{Token: "OnSurface"}
	title.Typography = theme.UITextStyleStrong
	head.AddChild(title)
	add := inputs.NewChip(metaPanel.ID()+"-add", "")
	add.SetVisible(false)
	add.SetChipVariant(inputs.ChipOutlined)
	add.Clickable = true
	add.Icon = "add"
	head.AddChild(add)
	summary := inputs.NewLabel(metaPanel.ID()+"-summary", "")
	summary.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	summary.Typography = theme.UITextStyleBody
	summary.Truncate = inputs.TruncateEllipsis
	summary.SetStretch(1, 0)
	summary.SetMinSize(0, 0)
	head.AddChild(summary)
	toggle := inputs.NewButton(metaPanel.ID()+"-toggle", "")
	toggle.SetVisible(false)
	toggle.SetSize(theme.ButtonSizeSmall)
	head.AddChild(toggle)
	metaPanel.AddChild(head)
	message := inputs.NewLabel(metaPanel.ID()+"-message", "")
	message.SetVisible(false)
	message.TextColor = theme.ColorValue{Token: "Error"}
	message.Typography = theme.UITextStyleBody
	message.Wrap = true
	metaPanel.AddChild(message)
	yaml := inputs.NewTextInput(metaPanel.ID() + "-yaml")
	yaml.SetVisible(false)
	yaml.Multiline = true
	yaml.MinRows = 3
	yaml.MaxRows = 14
	metaPanel.AddChild(yaml)
	rows := inputs.NewContainer(metaPanel.ID() + "-rows")
	catalog.ApplyVariant(rows, "Container", "Plain")
	rows.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	rows.SetVisible(false)
	rows.SetStretch(1, 0)
	metaPanel.AddChild(rows)
}
