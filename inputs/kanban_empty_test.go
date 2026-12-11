package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// kanbanEmptyState returns the board's owned EmptyState (nil before it was
// first needed) and whether Children lists it now.
func kanbanEmptyState(kb *Kanban) (*EmptyState, bool) {
	e, _ := core.FindByID(kb, kb.ID()+"-empty").(*EmptyState)
	if e == nil {
		return nil, false
	}
	for _, ch := range kb.Children() {
		if ch == core.Widget(e) {
			return e, true
		}
	}
	return e, false
}

// setKanbanEmpty gives the board an empty state to show.
func setKanbanEmpty(kb *Kanban) {
	kb.EmptyTitle = "No cards yet"
	kb.EmptyHint = "Cards you add will show up here"
	kb.EmptyAction = "Add card"
}

// TestKanbanEmptyHiddenByDefault pins today's look: with EmptyTitle empty an
// empty board shows no empty state and every empty lane keeps its own
// "No cards" label.
func TestKanbanEmptyHiddenByDefault(t *testing.T) {
	kb := boardWithLanes(2)
	layoutBoard(kb, 600, 400)
	if kb.emptyStateShown() {
		t.Fatal("emptyStateShown = true with EmptyTitle empty")
	}
	if e, listed := kanbanEmptyState(kb); e != nil || listed {
		t.Fatalf("empty state built=%v listed=%v, want neither with EmptyTitle empty", e != nil, listed)
	}
	kids := kb.Children()
	if len(kids) != 2 || kids[0] != core.Widget(kb.band) || kids[1] != core.Widget(kb.lanesRow) {
		t.Fatalf("board children = %v, want [band lanes]", kids)
	}
	for _, lane := range kb.lanes() {
		if lane.empty == nil || lane.empty.Text != "No cards" {
			t.Fatalf("lane %s keeps no \"No cards\" label with EmptyTitle empty", lane.ID())
		}
	}
}

// TestKanbanEmptyShownWhenEmpty pins the shown state: EmptyTitle set and no
// lane holding a card centres one EmptyState in the board's body. The lanes
// keep their headers (title and count) but their "No cards" labels hide, and
// the state stays inside the widget.
func TestKanbanEmptyShownWhenEmpty(t *testing.T) {
	kb := boardWithLanes(2)
	setKanbanEmpty(kb)
	layoutBoard(kb, 600, 400)
	if !kb.emptyStateShown() {
		t.Fatal("emptyStateShown = false on an empty board with EmptyTitle set")
	}
	e, listed := kanbanEmptyState(kb)
	if e == nil || !listed {
		t.Fatalf("empty state built=%v listed=%v, want both", e != nil, listed)
	}
	// The lanes stay, headers and all — the empty state adds a third child.
	kids := kb.Children()
	if len(kids) != 3 || kids[0] != core.Widget(kb.band) || kids[1] != core.Widget(kb.lanesRow) || kids[2] != core.Widget(e) {
		t.Fatalf("board children = %v, want [band lanes empty]", kids)
	}
	for _, lane := range kb.lanes() {
		if lane.title.Text == "" {
			t.Errorf("lane %s lost its header title while the empty state shows", lane.ID())
		}
		if lane.empty != nil {
			t.Errorf("lane %s still mounts its \"No cards\" label while the empty state shows", lane.ID())
		}
		if got := core.FindByID(kb, lane.part("colempty")); got != nil {
			t.Errorf("lane %s \"No cards\" label still reachable while the empty state shows", lane.ID())
		}
	}
	// Centred in the lanes row with room to spare, inside the board.
	body, eb := kb.lanesRow.Bounds(), e.Bounds()
	if body.W <= 0 || body.H <= 0 {
		t.Fatalf("lanes row bounds = %+v, want a laid-out body", body)
	}
	if eb.X < body.X || eb.Right() > body.Right() || eb.Y < body.Y || eb.Bottom() > body.Bottom() {
		t.Fatalf("empty state %+v escapes the body %+v", eb, body)
	}
	if above, below := eb.Y-body.Y, body.Bottom()-eb.Bottom(); above <= 0 || below <= 0 {
		t.Fatalf("empty state %+v not inside the body %+v with room to spare", eb, body)
	} else if d := above - below; d < -1 || d > 1 {
		t.Errorf("space above the empty state %d, below %d, want equal (±1)", above, below)
	} else if l, r := eb.X-body.X, body.Right()-eb.Right(); l-r < -1 || l-r > 1 {
		t.Errorf("space left of the empty state %d, right %d, want equal (±1)", l, r)
	}
	if kbB := kb.Bounds(); eb.X < kbB.X || eb.Right() > kbB.Right() || eb.Y < kbB.Y || eb.Bottom() > kbB.Bottom() {
		t.Fatalf("empty state %+v escapes the widget %+v", eb, kbB)
	}
	// Hit testing reaches the empty state through the board, and the lanes
	// still resolve under a point, so a drop can land on one.
	btn, _ := core.FindByID(e, kb.ID()+"-empty-action").(*Button)
	if btn == nil {
		t.Fatal("no empty-state action button")
	}
	bb := btn.Bounds()
	hit := dispatch.HitTest(kb, render.Point{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2})
	// The EmptyState builds its parts without SetSelf, so they parent to
	// its embedded BaseWidget: accept it on the way up too.
	reached := false
	for w := hit; w != nil; w = w.Parent() {
		if w == core.Widget(e) || w == core.Widget(e.Base()) {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatalf("a press on the empty action hits %v, not through the empty state", hit)
	}
	lane := kb.lanes()[0]
	lb := lane.Bounds()
	if _, _, ok := kb.laneAt(render.Point{X: lb.X + lb.W/2, Y: lb.Y + lb.H/2}); !ok {
		t.Fatal("no lane under the first lane's centre while the empty state shows")
	}
}

// kanbanHeldSource is a KanbanSource whose pages are answered only when the
// test releases them, so a board can be held mid-load.
type kanbanHeldSource struct {
	changes core.Publisher[data.Change[KanbanCard]]
	pending []func(data.Page[KanbanCard], error)
}

func (s *kanbanHeldSource) Changes() *core.Publisher[data.Change[KanbanCard]] {
	return &s.changes
}

func (s *kanbanHeldSource) Page(_ data.Key, _, _ int, done func(data.Page[KanbanCard], error)) {
	s.pending = append(s.pending, done)
}

// release answers every held page with an empty level.
func (s *kanbanHeldSource) release() {
	held := s.pending
	s.pending = nil
	for _, done := range held {
		done(data.Page[KanbanCard]{Total: 0}, nil)
	}
}

// TestKanbanEmptyNotWhileLoading pins the loading gate: a board whose bound
// source has not answered yet shows no empty state, and shows it once the
// empty fetch lands.
func TestKanbanEmptyNotWhileLoading(t *testing.T) {
	kb := boardWithLanes(2)
	src := &kanbanHeldSource{}
	kb.SetSource(src)
	setKanbanEmpty(kb)
	layoutBoard(kb, 600, 400)
	if len(src.pending) == 0 {
		t.Fatal("SetSource requested no first page")
	}
	if kb.emptyStateShown() {
		t.Fatal("empty state shown while the first page is still loading")
	}
	if _, listed := kanbanEmptyState(kb); listed {
		t.Fatal("empty state listed while the first page is still loading")
	}
	src.release()
	layoutBoard(kb, 600, 400)
	if !kb.emptyStateShown() {
		t.Fatal("empty state not shown once the empty fetch landed")
	}
	if _, listed := kanbanEmptyState(kb); !listed {
		t.Fatal("empty state not listed once the empty fetch landed")
	}
}

// TestKanbanEmptyNotWithContentOrFilter pins the data and filter gates: cards
// hide the empty state, and so does an active rule. Content arriving hides a
// shown state again, and clearing the rule shows it again.
func TestKanbanEmptyNotWithContentOrFilter(t *testing.T) {
	kb := boardWithLanes(2)
	setKanbanEmpty(kb)
	kb.SetCards(laneCards("c0", 2))
	layoutBoard(kb, 600, 400)
	if kb.emptyStateShown() {
		t.Fatal("empty state shown while a lane holds cards")
	}
	if _, listed := kanbanEmptyState(kb); listed {
		t.Fatal("empty state listed while a lane holds cards")
	}

	// Content arriving hides a shown state again, and the lane labels return.
	kb.SetCards(nil)
	layoutBoard(kb, 600, 400)
	if !kb.emptyStateShown() {
		t.Fatal("empty state not shown after the cards left")
	}
	kb.SetCards(laneCards("c1", 1))
	layoutBoard(kb, 600, 400)
	if kb.emptyStateShown() {
		t.Fatal("empty state still shown after content arrived")
	}
	if _, listed := kanbanEmptyState(kb); listed {
		t.Fatal("empty state still listed after content arrived")
	}
	if kb.laneByKey["c0"].empty == nil {
		t.Error("the emptied lane's \"No cards\" label did not return after content arrived elsewhere")
	}

	// An active rule hides the state even with no cards anywhere.
	kb.SetCards(nil)
	kb.SetFilterFields([]KanbanFilterField{{Ref: "title", Title: "Title", Kind: FilterKindText}})
	kb.SetColumnRule(0, filterToNode("title", ColumnFilter{Op: FilterContains, Value: "no such card"}))
	layoutBoard(kb, 600, 400)
	if kb.emptyStateShown() {
		t.Fatal("empty state shown for a filter that matches nothing")
	}
	if _, listed := kanbanEmptyState(kb); listed {
		t.Fatal("empty state listed for a filter that matches nothing")
	}
	kb.ClearColumnRule(0)
	layoutBoard(kb, 600, 400)
	if !kb.emptyStateShown() {
		t.Fatal("empty state not shown again after the rule cleared")
	}
}

// TestKanbanEmptyActionPublishes pins the signal: a click on the empty
// state's action button publishes EmptyAction, and unsubscribe stops it.
func TestKanbanEmptyActionPublishes(t *testing.T) {
	kb := boardWithLanes(1)
	setKanbanEmpty(kb)
	layoutBoard(kb, 600, 400)
	e, listed := kanbanEmptyState(kb)
	if e == nil || !listed {
		t.Fatal("empty state not shown for the action test")
	}
	btn, ok := core.FindByID(e, kb.ID()+"-empty-action").(*Button)
	if !ok {
		t.Fatal("no empty-state action button")
	}
	if !btn.IsVisible() {
		t.Fatal("action button hidden with EmptyAction set")
	}
	n := 0
	unsub := kb.SubscribeEmptyAction(func() { n++ })
	btn.TriggerClick()
	if n != 1 {
		t.Fatalf("action published %d times after one click, want 1", n)
	}
	unsub()
	btn.TriggerClick()
	if n != 1 {
		t.Errorf("action fired after unsubscribe: got %d, want 1", n)
	}
}

// TestKanbanEmptyCatalog pins the shared surface: the four fields with the
// Tree's names, labels and defaults, the EmptyAction signal, and the
// subscribe method behind it.
func TestKanbanEmptyCatalog(t *testing.T) {
	w, ok := catalog.Get("Kanban")
	if !ok {
		t.Fatal("Kanban not in the catalog")
	}
	fields, _ := kanbanEmptyCatalog()
	if len(fields) != 4 {
		t.Fatalf("empty fields = %d specs, want 4", len(fields))
	}
	type want struct {
		name, label string
		def         any
	}
	wants := []want{
		{"EmptyIcon", "Empty icon", treeEmptyIconDefault},
		{"EmptyTitle", "Empty title", ""},
		{"EmptyHint", "Empty hint", ""},
		{"EmptyAction", "Empty action", ""},
	}
	for i, wn := range wants {
		if fields[i].Name != wn.name || fields[i].Label != wn.label || fields[i].Default != wn.def {
			t.Errorf("field %d = (%q, %q, %v), want (%q, %q, %v)", i, fields[i].Name, fields[i].Label, fields[i].Default, wn.name, wn.label, wn.def)
		}
	}
	if len(w.Fields) != len(fields) {
		t.Fatalf("Kanban catalog Fields = %d specs, want the %d empty-state fields", len(w.Fields), len(fields))
	}
	for i := range fields {
		if w.Fields[i].Name != fields[i].Name || w.Fields[i].Label != fields[i].Label || w.Fields[i].Default != fields[i].Default {
			t.Errorf("catalog Fields[%d] = (%q, %q, %v), want (%q, %q, %v)", i, w.Fields[i].Name, w.Fields[i].Label, w.Fields[i].Default, fields[i].Name, fields[i].Label, fields[i].Default)
		}
	}
	foundEmpty := false
	for _, s := range w.Signals {
		if s.Name == "EmptyAction" {
			foundEmpty = true
		}
	}
	if !foundEmpty {
		t.Error("Kanban catalog has no EmptyAction signal")
	}
	if !reflect.ValueOf(NewKanban("k")).MethodByName("SubscribeEmptyAction").IsValid() {
		t.Error("Kanban has no method SubscribeEmptyAction")
	}
	// New boards carry the inbox icon and no title, so nothing shows until
	// EmptyTitle is set.
	fresh := NewKanban("fresh")
	if fresh.EmptyIcon != treeEmptyIconDefault {
		t.Errorf("EmptyIcon = %q, want the inbox default %q", fresh.EmptyIcon, treeEmptyIconDefault)
	}
	if fresh.EmptyTitle != "" || fresh.EmptyHint != "" || fresh.EmptyAction != "" {
		t.Errorf("new board Empty fields = %q/%q/%q, want empty", fresh.EmptyTitle, fresh.EmptyHint, fresh.EmptyAction)
	}
}
