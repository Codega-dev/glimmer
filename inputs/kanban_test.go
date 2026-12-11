package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

func testBoard() *Kanban {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{
		{Key: "todo", Title: "To Do"},
		{Key: "doing", Title: "Doing", WipLimit: 2},
		{Key: "done", Title: "Done"},
	})
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "First", Badge: "P1", Labels: []string{"bug"}, Assignees: []string{"Ada Lovelace"}},
		{Key: "b", Column: "todo", Title: "Second"},
		{Key: "c", Column: "doing", Title: "Third"},
	})
	return kb
}

func TestKanbanLanesAndTiles(t *testing.T) {
	kb := testBoard()
	if len(kb.lanes()) != 3 {
		t.Fatalf("lanes = %d, want 3", len(kb.lanes()))
	}
	if got := kb.WipCount("todo"); got != 2 {
		t.Fatalf("WipCount(todo) = %d, want 2", got)
	}
	if got := len(kb.ColumnCards("doing")); got != 1 {
		t.Fatalf("ColumnCards(doing) = %d, want 1", got)
	}
	// The WIP lane's count chip reads count / limit.
	lane := kb.lanes()[1]
	if lane.title.Text != "Doing" || lane.count.Text != "1 / 2" {
		t.Fatalf("header = %q / %q, want %q / %q", lane.title.Text, lane.count.Text, "Doing", "1 / 2")
	}
}

func TestKanbanSelection(t *testing.T) {
	kb := testBoard()
	var got string
	unsub := kb.SubscribeSelectedChanged(func(k string) { got = k })
	defer unsub()
	kb.selectCard("b")
	if kb.SelectedCardKey() != "b" || got != "b" {
		t.Fatalf("selected = %q/%q, want b/b", kb.SelectedCardKey(), got)
	}
	// Tile rings follow.
	for tile, key := range kb.tileKeys {
		if (key == "b") != tile.Selected() {
			t.Fatalf("tile %q selected ring = %v, want %v", key, tile.Selected(), key == "b")
		}
	}
}

func TestKanbanLocalMove(t *testing.T) {
	kb := testBoard()
	kb.requestMove("a", KanbanMoveTarget{Value: "doing"}, 1)
	got := kb.Cards()
	if len(got) != 3 || got[0].Key != "b" || got[1].Key != "c" || got[2].Key != "a" {
		t.Fatalf("after move: cards = %+v, want [b c a]", got)
	}
	doing := kb.ColumnCards("doing")
	if len(doing) != 2 || doing[0].Key != "c" || doing[1].Key != "a" {
		t.Fatalf("doing lane = %+v, want [c a]", doing)
	}
}

func TestKanbanFireAndReconcile(t *testing.T) {
	kb := testBoard()
	var called bool
	var dkey data.Key
	var dtarget KanbanMoveTarget
	var didx int
	kb.SetMoveSource(moveSourceFunc(func(key data.Key, target KanbanMoveTarget, idx int, done func(bool)) {
		called = true
		dkey, dtarget, didx = key, target, idx
		done(true) // accepted — but the echo hasn't arrived
	}))
	kb.requestMove("a", KanbanMoveTarget{ID: "m1", Value: "done", Label: "Send to Done"}, 0)
	if !called || dkey != "a" || dtarget.Value != "done" || dtarget.ID != "m1" || didx != 0 {
		t.Fatalf("move source got %v/%+v/%d", dkey, dtarget, didx)
	}
	if got := kb.Cards()[0].Column; got != "todo" {
		t.Fatalf("card moved locally despite move source: column = %q", got)
	}
	// The echo arrives through the card model.
	cards := kb.Cards()
	cards[0].Column = "done"
	kb.SetCards(cards)
	if got := kb.ColumnCards("done"); len(got) != 1 || got[0].Key != "a" {
		t.Fatalf("done lane after echo = %+v", got)
	}
}

func TestKanbanDeniedMoveStays(t *testing.T) {
	kb := testBoard()
	kb.SetMoveSource(moveSourceFunc(func(key data.Key, target KanbanMoveTarget, idx int, done func(bool)) {
		done(false) // refused
	}))
	kb.requestMove("a", KanbanMoveTarget{Value: "done"}, 0)
	if got := kb.Cards()[0].Column; got != "todo" {
		t.Fatalf("denied move permuted the model: column = %q", got)
	}
}

// TestKanbanWipRefusesOverLimitDrop: the widget owns the WIP cap — a drop
// into a full lane is refused before any move action runs. Reorders within
// the full lane still work (staying never breaches), and uncapped lanes
// accept freely.
func TestKanbanWipRefusesOverLimitDrop(t *testing.T) {
	kb := testBoard()
	kb.requestMove("b", KanbanMoveTarget{Value: "doing"}, 1) // doing has c, cap 2 → fills it
	if got := kb.WipCount("doing"); got != 2 {
		t.Fatalf("WipCount(doing) = %d, want 2", got)
	}
	var called bool
	kb.SetMoveSource(moveSourceFunc(func(key data.Key, target KanbanMoveTarget, idx int, done func(bool)) {
		called = true
		done(true)
	}))
	kb.requestMove("a", KanbanMoveTarget{Value: "doing"}, 2) // full lane → refused, action never runs
	if called {
		t.Fatal("over-cap drop reached the move action")
	}
	if got := kb.Cards()[0].Column; got != "todo" {
		t.Fatalf("over-cap drop permuted the model: column = %q", got)
	}
	kb.SetMoveSource(nil)
	kb.requestMove("c", KanbanMoveTarget{Value: "doing"}, 0) // reorder inside the full lane → allowed
	if got := kb.ColumnCards("doing"); len(got) != 2 || got[0].Key != "c" || got[1].Key != "b" {
		t.Fatalf("in-lane reorder = %+v, want [c b]", got)
	}
	kb.requestMove("a", KanbanMoveTarget{Value: "done"}, 0) // uncapped lane → allowed
	if got := kb.ColumnCards("done"); len(got) != 1 || got[0].Key != "a" {
		t.Fatalf("uncapped drop refused: done = %+v", got)
	}
}

func TestKanbanDragNeedsLayout(t *testing.T) {
	kb := testBoard()
	if p := kb.StartDrag(render.Point{X: 5, Y: 5}); p != nil {
		t.Fatal("StartDrag before Layout should cancel (zero bounds)")
	}
	kb.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	// Press the centre of tile a's bounds.
	var tile *Card
	for cand, key := range kb.tileKeys {
		if key == "a" {
			tile = cand
		}
	}
	if tile == nil {
		t.Fatal("tile a not built")
	}
	b := tile.Bounds()
	at := render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	p := kb.StartDrag(at)
	if p == nil || p.Type != KanbanCardPayloadType {
		t.Fatalf("StartDrag on tile = %+v, want card payload", p)
	}
	drag, ok := p.Data.(KanbanCardDrag)
	if !ok || drag.Key != "a" || drag.Source != kb {
		t.Fatalf("payload = %+v, want drag of card a", p.Data)
	}
	// Drop past the last tile of the done lane appends there.
	doneLane := kb.lanes()[2]
	db := doneLane.Bounds()
	ev := &core.DropEvent{PayloadType: KanbanCardPayloadType, Payload: p.Data,
		Pos: render.Point{X: db.X + db.W/2, Y: db.Y + db.H - 2}}
	if !kb.OnDrop(ev) {
		t.Fatal("OnDrop on the done lane declined")
	}
	if got := kb.Cards(); got[len(got)-1].Key != "a" || got[len(got)-1].Column != "done" {
		t.Fatalf("after drop: last card = %+v", got[len(got)-1])
	}
}

func TestKanbanSourceSeam(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	src := NewKanbanSliceSource(KanbanCard{Key: "a", Column: "todo", Title: "First"})
	kb.SetSource(src)
	if kb.WipCount("todo") != 1 {
		t.Fatalf("WipCount after bind = %d, want 1", kb.WipCount("todo"))
	}
	src.Append(KanbanCard{Key: "b", Column: "todo", Title: "Second"})
	if kb.WipCount("todo") != 2 {
		t.Fatal("source append did not reach the board")
	}
	src.Remove("a")
	if kb.WipCount("todo") != 1 || kb.ColumnCards("todo")[0].Key != "b" {
		t.Fatalf("after remove: %+v", kb.ColumnCards("todo"))
	}
	kb.SetSource(nil)
	src.Append(KanbanCard{Key: "c", Column: "todo", Title: "Third"})
	if kb.WipCount("todo") != 1 {
		t.Fatal("detached board must not follow the source")
	}
}

// moveSourceFunc adapts a closure to KanbanMoveSource.
type moveSourceFunc func(key data.Key, target KanbanMoveTarget, idx int, done func(bool))

func (f moveSourceFunc) MoveCard(key data.Key, target KanbanMoveTarget, idx int, done func(bool)) {
	f(key, target, idx, done)
}

// TestKanbanRebuildReplacesLanes guards the live-slice rebuild: repeated
// SetColumns/SetCards must replace lanes, never accumulate them.
func TestKanbanRebuildReplacesLanes(t *testing.T) {
	kb := testBoard()
	kb.SetCards(append(kb.Cards(), KanbanCard{Key: "d", Column: "done", Title: "Fourth"}))
	kb.SetColumns(kb.Columns())
	if len(kb.lanes()) != 3 {
		t.Fatalf("lanes after re-set = %d, want 3", len(kb.lanes()))
	}
	if got := kb.WipCount("done"); got != 1 {
		t.Fatalf("WipCount(done) = %d, want 1", got)
	}
}

// TestKanbanDeclaresBoardShape pins the catalog data shape: boards declare
// DataShapeBoard, never DataShapeRows.
func TestKanbanDeclaresBoardShape(t *testing.T) {
	w, ok := catalog.Get("Kanban")
	if !ok {
		t.Fatal("Kanban not in the catalog")
	}
	if w.DataShape != catalog.DataShapeBoard {
		t.Fatalf("Kanban DataShape = %v, want Board", w.DataShape)
	}
	if got := catalog.DataShapeBoard.String(); got != "board" {
		t.Fatalf("DataShapeBoard.String() = %q, want board", got)
	}
	if catalog.ParseDataShape("board") != catalog.DataShapeBoard {
		t.Fatal("ParseDataShape(board) did not round-trip")
	}
}

// TestKanbanCatalogSignalMatchesSubscribeMethod pins the regression: the
// Kanban catalog entry's selection signal is SelectedChanged (matching
// SubscribeSelectedChanged and its own Outputs entry), never
// SelectionChanged.
func TestKanbanCatalogSignalMatchesSubscribeMethod(t *testing.T) {
	w, ok := catalog.Get("Kanban")
	if !ok {
		t.Fatal("Kanban not in the catalog")
	}
	foundSelected := false
	for _, s := range w.Signals {
		if s.Name == "SelectionChanged" {
			t.Errorf("Kanban catalog still lists the phantom SelectionChanged signal")
		}
		if s.Name == "SelectedChanged" {
			foundSelected = true
			if s.ParamType != "string" {
				t.Errorf("SelectedChanged ParamType = %q, want string", s.ParamType)
			}
		}
	}
	if !foundSelected {
		t.Error("Kanban catalog has no SelectedChanged signal")
	}
	if !reflect.ValueOf(NewKanban("k")).MethodByName("SubscribeSelectedChanged").IsValid() {
		t.Error("Kanban has no method SubscribeSelectedChanged")
	}
}

// TestKanbanCardMappingRoundTrip pins the file-level mapping config a
// Build() literal declares.
func TestKanbanCardMappingRoundTrip(t *testing.T) {
	kb := testBoard()
	m := KanbanCardMapping{
		TitleField:     "title",
		BadgeField:     "priority",
		LabelsField:    "labels",
		AssigneesField: "assignee.name",
		ColumnField:    "stateId",
	}
	kb.SetCardMapping(m)
	if got := kb.CardMapping(); got != m {
		t.Fatalf("CardMapping() = %+v, want %+v", got, m)
	}
}
