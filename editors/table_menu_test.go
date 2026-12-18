package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// tableMenuSrc is the two-by-two grid the structure-menu tests act on.
const tableMenuSrc = "| a | b |\n| --- | --- |\n| 1 | 2 |\n| 3 | 4 |"

// hideTableMenu closes any structure menu the test opened, so a popup left
// on the popup layer cannot affect later tests.
func hideTableMenu(t *testing.T, r *tableEmbedRenderer) {
	t.Helper()
	t.Cleanup(func() {
		if r.structureMenu != nil {
			r.structureMenu.Hide()
		}
	})
}

// menuRectCentre returns the centre of rect in the Tree's coordinate space,
// the point a gesture on that cell lands on.
func menuRectCentre(rect render.Rect) render.Point {
	return render.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
}

func TestTableMenu_BodyItems(t *testing.T) {
	_, r := cellTable(t, tableMenuSrc)
	want := []string{
		"Insert row above",
		"Insert row below",
		"Delete row",
		"",
		"Insert column left",
		"Insert column right",
		"Delete column",
		"",
		"Delete table",
	}
	items := r.structureMenuItems(0, 1)
	if len(items) != len(want) {
		t.Fatalf("body menu has %d items, want %d", len(items), len(want))
	}
	for i, label := range want {
		if items[i].Label != label {
			t.Errorf("item %d label = %q, want %q", i, items[i].Label, label)
		}
		if items[i].Disabled {
			t.Errorf("item %d (%q) is Disabled, want enabled", i, label)
		}
	}
}

func TestTableMenu_HeaderItems(t *testing.T) {
	_, r := cellTable(t, tableMenuSrc)
	items := r.structureMenuItems(-1, 0)
	if len(items) != 9 {
		t.Fatalf("header menu has %d items, want 9", len(items))
	}
	if items[0].Label != "Insert row above" || !items[0].Disabled {
		t.Errorf("first header item = %q disabled=%v, want %q disabled",
			items[0].Label, items[0].Disabled, "Insert row above")
	}
	for i := 1; i < len(items); i++ {
		if items[i].Disabled {
			t.Errorf("item %d (%q) is Disabled, want enabled", i, items[i].Label)
		}
	}
}

func TestTableMenu_RightClickBodyCell(t *testing.T) {
	_, r := cellTable(t, tableMenuSrc)
	hideTableMenu(t, r)

	ev := &core.MouseEvent{Pos: menuRectCentre(r.table.CellRect(1, 1))}
	r.table.OnContextMenu(ev)

	if row, col := r.table.CellCursor(); row != 1 || col != 1 {
		t.Errorf("CellCursor after right-click = (%d, %d), want (1, 1)", row, col)
	}
	if r.structureMenu == nil || !r.structureMenu.IsOpen() {
		t.Fatal("right-click on a body cell should open the structure menu")
	}
	if !ev.Handled {
		t.Error("right-click that opened the structure menu should be handled")
	}
}

func TestTableMenu_RightClickHeaderCell(t *testing.T) {
	_, r := cellTable(t, tableMenuSrc)
	hideTableMenu(t, r)

	if row, col := r.table.CellCursor(); row != -1 || col != -1 {
		t.Fatalf("precondition: CellCursor = (%d, %d), want unset (-1, -1)", row, col)
	}
	ev := &core.MouseEvent{Pos: menuRectCentre(r.table.CellRect(-1, 0))}
	r.table.OnContextMenu(ev)

	if row, col := r.table.CellCursor(); row != -1 || col != -1 {
		t.Errorf("CellCursor after header right-click = (%d, %d), want unset (-1, -1)", row, col)
	}
	if r.structureMenu == nil || !r.structureMenu.IsOpen() {
		t.Fatal("right-click on a header cell should open the structure menu")
	}
	if !ev.Handled {
		t.Error("header right-click that opened the structure menu should be handled")
	}
}

func TestTableMenu_ShiftF10OpensAtCursor(t *testing.T) {
	_, r := cellTable(t, tableMenuSrc)
	hideTableMenu(t, r)

	r.table.SetCellCursor(0, 1)
	ev := &core.KeyEvent{Key: core.KeyF10, Modifiers: core.ModShift}
	r.table.OnKeyDown(ev)

	if !ev.Handled {
		t.Error("Shift+F10 with a cell cursor should be handled")
	}
	if r.structureMenu == nil || !r.structureMenu.IsOpen() {
		t.Fatal("Shift+F10 at the cell cursor should open the structure menu")
	}
}

func TestTableMenu_ReadOnlyOpensNothing(t *testing.T) {
	e, r := cellTable(t, tableMenuSrc)
	hideTableMenu(t, r)
	e.SetEditable(false)
	r.table.SetCellCursor(0, 1)

	click := &core.MouseEvent{Pos: menuRectCentre(r.table.CellRect(1, 1))}
	r.table.OnContextMenu(click)
	if click.Handled {
		t.Error("read-only editor handled a body right-click")
	}
	if r.structureMenu != nil && r.structureMenu.IsOpen() {
		t.Error("read-only editor opened the structure menu on right-click")
	}

	r.table.SetCellCursor(0, 1)
	key := &core.KeyEvent{Key: core.KeyF10, Modifiers: core.ModShift}
	r.table.OnKeyDown(key)
	if key.Handled {
		t.Error("read-only editor handled Shift+F10")
	}
	if r.structureMenu != nil && r.structureMenu.IsOpen() {
		t.Error("read-only editor opened the structure menu on Shift+F10")
	}
}

func TestTableMenu_ItemRunsOperation(t *testing.T) {
	e, r := cellTable(t, tableMenuSrc)

	ran := false
	for _, item := range r.structureMenuItems(0, 0) {
		if item.Label == "Insert row below" {
			item.OnClick()
			ran = true
			break
		}
	}
	if !ran {
		t.Fatal("structureMenuItems(0, 0) has no \"Insert row below\" item")
	}

	if got := len(tableRows(r)); got != 3 {
		t.Fatalf("body rows after Insert row below = %d, want 3", got)
	}
	if !e.Undo() {
		t.Fatal("undo reported nothing to undo")
	}
	if got := len(tableRows(r)); got != 2 {
		t.Errorf("body rows after undo = %d, want 2", got)
	}
}
