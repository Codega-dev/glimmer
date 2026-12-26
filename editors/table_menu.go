package editors

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// structureMenuItems builds the row/column/table actions for the cell at
// (row, col) — row is a body row index or -1 for the header, matching the
// Tree's cell cursor and CellAt. Inserting above the header is impossible in
// GFM, so that one item is dimmed rather than omitted: its siblings still
// apply to the header and hiding one row would shift the rest.
func (r *tableEmbedRenderer) structureMenuItems(row, col int) []menus.MenuItem {
	return []menus.MenuItem{
		{Label: "Insert row above", Disabled: row == -1,
			OnClick: func() { r.insertRow(row, col, false) }},
		{Label: "Insert row below",
			OnClick: func() { r.insertRow(row, col, true) }},
		{Label: "Delete row",
			OnClick: func() { r.deleteRow(row, col) }},
		{},
		{Label: "Insert column left",
			OnClick: func() { r.insertColumn(row, col, false) }},
		{Label: "Insert column right",
			OnClick: func() { r.insertColumn(row, col, true) }},
		{Label: "Delete column",
			OnClick: func() { r.deleteColumn(row, col) }},
		{},
		{Label: "Delete table",
			OnClick: func() { r.deleteTable() }},
	}
}

// openStructureMenu shows the structure menu at at. Read-only editors keep
// the actions reachable in the code (tests, hosts) but show no menu, so a
// display surface never offers an edit affordance. The menu is reused across
// opens, replacing its Items so each open carries the row/col it landed on.
func (r *tableEmbedRenderer) openStructureMenu(row, col int, at render.Point) {
	if r.canEdit == nil || !r.canEdit() {
		return
	}
	items := r.structureMenuItems(row, col)
	if r.structureMenu == nil {
		r.structureMenu = inputs.NewMenu(r.table.ID()+"-structure-menu", items)
	} else {
		r.structureMenu.Items = items
	}
	r.structureMenu.Show(at)
}

// installStructureMenuHandlers replaces the Tree's context-menu and key
// handlers with the embed's structure-menu entry points. The embed has no row
// actions or column menu of its own, so the replaced handlers have nothing
// else to offer; non-menu keys still go to the Tree's handler.
func (r *tableEmbedRenderer) installStructureMenuHandlers() {
	r.table.OnContextMenu = func(ev *core.MouseEvent) {
		row, col := r.table.CellAt(ev.Pos)
		if col < 0 {
			return
		}
		// A body click moves the grid cursor so the cell that was acted on
		// is visible and any in-progress edit commits first; the header is
		// chrome and has no cursor position.
		if row >= 0 {
			r.table.SetCellCursor(row, col)
		}
		r.openStructureMenu(row, col, ev.Pos)
		if r.structureMenu != nil && r.structureMenu.IsOpen() {
			ev.Handled = true
		}
	}

	baseKey := r.table.OnKeyDown
	r.table.OnKeyDown = func(ev *core.KeyEvent) {
		if ev.Key == core.KeyF10 && ev.Modifiers == core.ModShift {
			if row, col := r.table.CellCursor(); row >= 0 && col >= 0 {
				rect := r.table.CellRect(row, col)
				// Open just below the cell's left edge so the menu does
				// not cover the cell the shortcut acted on.
				r.openStructureMenu(row, col, render.Point{X: rect.X, Y: rect.Y + rect.H})
				if r.structureMenu != nil && r.structureMenu.IsOpen() {
					ev.Handled = true
				}
				return
			}
		}
		// Enter opens the cell's link for a reader, Primary+Enter for a writer.
		if ev.Key == core.KeyEnter && (r.reading() || ev.Modifiers.Primary()) && r.openCursorLink() {
			ev.Handled = true
			return
		}
		if baseKey != nil {
			baseKey(ev)
		}
	}
}
