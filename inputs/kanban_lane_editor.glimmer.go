package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the Lanes tab's fixed part: a Plain vertical stack, Space(2)
// apart, of the head (<editor>.head) and the row (<editor>.row). Board
// settings (kanban_settings.glimmer.go) holds it and supplies the title,
// the padding and Done.
//
// The head is a Plain column holding one line of help (<editor>.help), with
// Space(1) of left padding so it lands on the same x as the settings title
// and the first column's outline.
//
// The row is a Plain row of columns Space(2) apart, with Space(1) of padding
// on every side so the drop ring has room, that scrolls sideways: the "Not on the board" pool
// (<editor>.pool) first and the "Add lane" Text button (<editor>.add) last.
// The lane columns between them mirror the board's lanes, so they are kept by
// lane key in Go (kanban_lane_editor.go).
func (kanbanLaneEditor *kanbanLaneEditor) Build() {
	catalog.ApplyVariant(kanbanLaneEditor, "Container", "Plain")
	kanbanLaneEditor.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_head := NewContainer(kanbanLaneEditor.ID() + ".head")
	catalog.ApplyVariant(_head, "Container", "Plain")
	_head.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_head.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(1)}})
	_help := NewLabel(kanbanLaneEditor.ID()+".help", "Drag a value into the lane it should show in.")
	_help.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	_help.Typography = theme.UITextStyleBody
	_head.AddChild(_help)
	kanbanLaneEditor.AddChild(_head)
	_row := NewContainer(kanbanLaneEditor.ID() + ".row")
	catalog.ApplyVariant(_row, "Container", "Plain")
	_row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_row.OverflowX = OverflowAuto
	_row.OverflowY = OverflowAuto
	_row.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(1), Top: theme.Active().Tokens.Space(1), Right: theme.Active().Tokens.Space(1), Bottom: theme.Active().Tokens.Space(1)}})
	_row.SetStretch(1, 1)
	pool := newKanbanValueColumn(kanbanLaneEditor.ID() + ".pool")
	_row.AddChild(pool)
	_add := NewButton(kanbanLaneEditor.ID()+".add", "Add lane")
	catalog.ApplyVariant(_add, "Button", "Text")
	_add.SetIconName("add")
	_row.AddChild(_add)
	kanbanLaneEditor.AddChild(_row)
}
