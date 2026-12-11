package inputs

import (
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/theme"
)

// tilesByKey snapshots the board's tile pointers.
func tilesByKey(kb *Kanban) map[data.Key]*Card {
	out := map[data.Key]*Card{}
	for k, v := range kb.tileByKey {
		out[k] = v
	}
	return out
}

// kanbanTitleLabelOf returns the head row's title label of key's tile.
func kanbanTitleLabelOf(kb *Kanban, key data.Key) *Label {
	lbl, ok := core.FindByID(kb, kb.ID()+".title."+string(key)).(*Label)
	if !ok {
		return nil
	}
	return lbl
}

// kanbanIconLabelOf returns the head row's icon label of key's tile, or nil.
func kanbanIconLabelOf(kb *Kanban, key data.Key) *Label {
	lbl, ok := core.FindByID(kb, kb.ID()+".icon."+string(key)).(*Label)
	if !ok {
		return nil
	}
	return lbl
}

func TestKanbanReconcileKeepsUnchangedTiles(t *testing.T) {
	kb := testBoard()
	before := tilesByKey(kb)
	cards := kb.Cards()
	cards[1].Title = "Second, renamed"
	kb.SetCards(cards)
	for k, tile := range before {
		if kb.tileByKey[k] != tile {
			t.Fatalf("tile %q was rebuilt by an update of another card", k)
		}
	}
	if got := kanbanTitleLabelOf(kb, "b"); got == nil || got.Text != "Second, renamed" {
		t.Fatalf("updated tile title = %+v, want the renamed title label", got)
	}
}

// TestKanbanReconcileTitleChangeKeepsTitleLabel pins the head-row update
// seam: a bare title change edits the kept title label's text in place —
// the tile and its label stay the same widgets.
func TestKanbanReconcileTitleChangeKeepsTitleLabel(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{{Key: "a", Column: "todo", Title: "First", Icon: theme.IconFilter, IconLabel: "Bug"}})
	tile, title, icon := kb.tileByKey["a"], kanbanTitleLabelOf(kb, "a"), kanbanIconLabelOf(kb, "a")
	if title == nil || icon == nil {
		t.Fatal("tile a has no head-row title or icon label")
	}
	cards := kb.Cards()
	cards[0].Title = "First, renamed"
	kb.SetCards(cards)
	if kb.tileByKey["a"] != tile {
		t.Fatal("a title change rebuilt the tile")
	}
	if got := kanbanTitleLabelOf(kb, "a"); got != title {
		t.Fatal("a title change rebuilt the title label instead of editing it")
	}
	if title.Text != "First, renamed" {
		t.Fatalf("title label text = %q, want the renamed title", title.Text)
	}
	if got := kanbanIconLabelOf(kb, "a"); got != icon {
		t.Fatal("a title change rebuilt the icon label")
	}
}

// TestKanbanReconcileIconChangeKeepsTile pins the other half of the seam:
// an icon or icon-label change rebuilds the head row but keeps the tile.
func TestKanbanReconcileIconChangeKeepsTile(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{{Key: "a", Column: "todo", Title: "First", Icon: theme.IconFilter, IconLabel: "Bug"}})
	tile := kb.tileByKey["a"]
	cards := kb.Cards()
	cards[0].Icon, cards[0].IconLabel = "build", "Feature"
	kb.SetCards(cards)
	if kb.tileByKey["a"] != tile {
		t.Fatal("an icon change rebuilt the tile")
	}
	icon := kanbanIconLabelOf(kb, "a")
	if icon == nil || icon.IconName != "build" {
		t.Fatalf("rebuilt head icon = %+v, want IconName build", icon)
	}
	if icon.TextColor != theme.TokenColor(theme.ColorPrimary) {
		t.Fatalf("rebuilt icon TextColor = %+v, want the ColorPrimary token", icon.TextColor)
	}
	var tip *ToolTip
	for _, ch := range icon.Children() {
		if tt, ok := ch.(*ToolTip); ok {
			tip = tt
		}
	}
	if tip == nil || tip.Text != "Feature" {
		t.Fatalf("rebuilt icon tooltip = %+v, want the new IconLabel", tip)
	}
	if got := kanbanTitleLabelOf(kb, "a"); got == nil || got.Text != "First" {
		t.Fatalf("rebuilt head title = %+v, want the kept title", got)
	}
}

func TestKanbanReconcileMovesTile(t *testing.T) {
	kb := testBoard()
	tile := kb.tileByKey["a"]
	cards := kb.Cards()
	cards[0].Column = "done"
	kb.SetCards(cards)
	if kb.tileByKey["a"] != tile {
		t.Fatal("a card moved to another lane got a new tile")
	}
	if !slices.Contains(kb.laneByKey["done"].body.Children(), core.Widget(tile)) {
		t.Fatal("the moved tile is not in its new lane")
	}
	if slices.Contains(kb.laneByKey["todo"].body.Children(), core.Widget(tile)) {
		t.Fatal("the moved tile is still in its old lane")
	}
	if kb.laneByKey["done"].empty != nil {
		t.Fatal("the lane that gained a card still says No cards")
	}
}

func TestKanbanReconcileKeepsScrollOffset(t *testing.T) {
	kb := boardWithLanes(1)
	kb.SetLaneLimit(0)
	kb.SetCards(laneCards("c0", 40))
	layoutBoard(kb, 600, 400)
	lane := kb.laneByKey["c0"]
	lane.body.ScrollTo(0, 300)
	cards := kb.Cards()
	cards[5].Title = "Changed"
	kb.SetCards(cards)
	layoutBoard(kb, 600, 400)
	if kb.laneByKey["c0"] != lane {
		t.Fatal("the lane was rebuilt")
	}
	if _, y := lane.body.ScrollOffset(); y != 300 {
		t.Fatalf("lane scroll y after update = %d, want 300", y)
	}
}

func TestKanbanReconcileRenamedLaneKeepsTiles(t *testing.T) {
	kb := testBoard()
	before := tilesByKey(kb)
	lanes := slices.Clone(kb.lanes())
	cols := kb.Columns()
	cols[0].Title = "Backlog"
	kb.SetColumns(cols)
	for k, tile := range before {
		if kb.tileByKey[k] != tile {
			t.Fatalf("tile %q was rebuilt by a lane rename", k)
		}
	}
	if !slices.Equal(lanes, kb.lanes()) {
		t.Fatal("lanes were rebuilt by a rename")
	}
	if kb.laneByKey["todo"].title.Text != "Backlog" {
		t.Fatalf("title = %q, want Backlog", kb.laneByKey["todo"].title.Text)
	}
}

func TestKanbanReconcileColumnsOrderAndRemoval(t *testing.T) {
	kb := testBoard()
	done := kb.laneByKey["done"]
	kb.SetColumns([]KanbanColumn{{Key: "done", Title: "Done"}, {Key: "todo", Title: "To Do"}})
	if ls := kb.lanes(); len(ls) != 2 || ls[0] != done || ls[1].key != "todo" {
		t.Fatal("lanes not in the given order")
	}
	if kb.tileByKey["c"] != nil {
		t.Fatal("the tile of a card whose lane is gone stayed")
	}
	if len(kb.Cards()) != 3 {
		t.Fatal("a removed lane dropped cards from the model")
	}
}

func TestKanbanReconcileSourceChangesKeepTiles(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}, {Key: "done", Title: "Done"}})
	src := NewKanbanSliceSource(KanbanCard{Key: "a", Column: "todo", Title: "First"}, KanbanCard{Key: "b", Column: "todo", Title: "Second"})
	kb.SetSource(src)
	a := kb.tileByKey["a"]
	src.Append(KanbanCard{Key: "c", Column: "done", Title: "Third"})
	src.Remove("b")
	if kb.tileByKey["a"] != a {
		t.Fatal("a source change rebuilt an untouched tile")
	}
	src.SetAll([]KanbanCard{{Key: "a", Column: "done", Title: "First"}, {Key: "c", Column: "done", Title: "Third"}})
	if kb.tileByKey["a"] != a {
		t.Fatal("a reload rebuilt a kept tile")
	}
	if kb.tileByKey["b"] != nil || kb.WipCount("done") != 2 {
		t.Fatal("the reload did not reconcile the board")
	}
}
