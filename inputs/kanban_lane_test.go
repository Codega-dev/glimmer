package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// layoutBoard measures and lays kb out at w×h.
func layoutBoard(kb *Kanban, w, h int) {
	_ = kb.Measure(render.Constraints{MaxW: w, MaxH: h})
	kb.Layout(render.Rect{W: w, H: h})
}

// boardWithLanes builds a board of n empty lanes c0..c(n-1).
func boardWithLanes(n int) *Kanban {
	kb := NewKanban("kb")
	var cols []KanbanColumn
	for i := 0; i < n; i++ {
		cols = append(cols, KanbanColumn{Key: data.Key(fmt.Sprint("c", i)), Title: fmt.Sprint("Lane ", i)})
	}
	kb.SetColumns(cols)
	return kb
}

// laneCards makes n cards k0..k(n-1) in column col.
func laneCards(col data.Key, n int) []KanbanCard {
	out := make([]KanbanCard, n)
	for i := range out {
		out[i] = KanbanCard{Key: data.Key(fmt.Sprint("k", i)), Column: col, Title: fmt.Sprint("Card ", i), Badge: "P1"}
	}
	return out
}

func TestKanbanTilePressReachesBoard(t *testing.T) {
	kb := testBoard()
	layoutBoard(kb, 600, 400)
	b := kb.tileByKey["a"].Bounds()
	hit := dispatch.HitTest(kb, render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if hit == nil {
		t.Fatal("nothing hit at the tile's centre")
	}
	for w := hit; w != nil; w = w.Parent() {
		if w == core.Widget(kb) {
			return
		}
	}
	t.Fatal("a tile press does not reach the *Kanban through the parent chain")
}

func TestKanbanTreeShape(t *testing.T) {
	kb := testBoard()
	layoutBoard(kb, 600, 400)
	kids := kb.Children()
	if len(kids) != 2 || kids[0] != core.Widget(kb.band) || kids[1] != core.Widget(kb.lanesRow) {
		t.Fatalf("board children = %v, want [band lanes]", kids)
	}
	if kb.band.ID() != "kb.band" || kb.lead.ID() != "kb.band.lead" || kb.trail.ID() != "kb.band.trail" || kb.lanesRow.ID() != "kb.lanes" {
		t.Fatal("band / lanes ids changed")
	}
	if got := kb.band.Bounds(); got.W != 0 || got.H != 0 {
		t.Fatalf("empty band bounds = %v, want zero", got)
	}
	todo := kb.laneByKey["todo"]
	if todo.ID() != "kb.col.todo" || kb.tileByKey["a"].ID() != "kb.card.todo.a" {
		t.Fatalf("lane / tile ids = %q / %q", todo.ID(), kb.tileByKey["a"].ID())
	}
	if todo.Variant() != theme.ContainerFilled || todo.Shape() != render.Soft {
		t.Fatal("a lane is not a Filled container with the Soft shape")
	}
	if lk := todo.Children(); len(lk) != 3 || lk[0] != core.Widget(todo.accent) || lk[1] != core.Widget(todo.head) || lk[2] != core.Widget(todo.body) {
		t.Fatalf("lane children = %v, want [accent head body]", lk)
	}
	if todo.head.ID() != "kb.col.todo.colhead" || todo.title.ID() != "kb.col.todo.coltitle" || todo.count.ID() != "kb.col.todo.colcount" || todo.body.ID() != "kb.col.todo.colbody" {
		t.Fatal("lane part ids changed")
	}
	done := kb.laneByKey["done"]
	if lk := done.Children(); len(lk) != 4 || lk[3] != core.Widget(done.empty) {
		t.Fatalf("empty lane children = %v, want [accent head body empty]", lk)
	}
	if done.empty.Text != "No cards" || done.empty.ID() != "kb.col.done.colempty" {
		t.Fatalf("empty label = %q (%s)", done.empty.Text, done.empty.ID())
	}
	kb.SetCards(append(kb.Cards(), KanbanCard{Key: "d", Column: "done", Title: "Fourth"}))
	if len(done.Children()) != 3 || done.empty != nil {
		t.Fatal("the empty label stayed after the lane got a card")
	}
}

func TestKanbanLanesRowScrollsSideways(t *testing.T) {
	kb := boardWithLanes(6)
	layoutBoard(kb, 600, 400)
	minW := theme.Active().Tokens.Space(kanbanLaneMinWidthUnits)
	for _, lane := range kb.lanes() {
		if lane.Bounds().W < minW {
			t.Fatalf("lane %s width %d < minimum %d", lane.ID(), lane.Bounds().W, minW)
		}
	}
	vp := kb.lanesRow.scroll.viewport
	if kb.lanesRow.lastContent.W <= vp.W {
		t.Fatalf("lanes content width %d fits viewport %d; want overflow", kb.lanesRow.lastContent.W, vp.W)
	}
	kb.lanesRow.ScrollTo(100, 0)
	if x, _ := kb.lanesRow.ScrollOffset(); x != 100 {
		t.Fatalf("lanes row scroll x = %d, want 100", x)
	}

	wide := boardWithLanes(3)
	wide.SetCards([]KanbanCard{{Key: "a", Column: "c0", Title: "A rather longer title than the rest", Labels: []string{"bug", "ui"}}})
	layoutBoard(wide, 2000, 400)
	ls := wide.lanes()
	for _, lane := range ls[1:] {
		if d := lane.Bounds().W - ls[0].Bounds().W; d < -1 || d > 1 {
			t.Fatalf("lane widths differ: %d vs %d", lane.Bounds().W, ls[0].Bounds().W)
		}
	}
	if ls[0].Bounds().W <= minW {
		t.Fatalf("a wide board left lanes at their minimum (%d)", ls[0].Bounds().W)
	}
}

func TestKanbanLaneBodyScrollsUnderFixedHeader(t *testing.T) {
	kb := boardWithLanes(2)
	kb.SetLaneLimit(0)
	kb.SetCards(laneCards("c0", 40))
	layoutBoard(kb, 600, 400)
	lane := kb.laneByKey["c0"]
	if got := len(lane.tiles()); got != 40 {
		t.Fatalf("tiles = %d, want 40 with no limit", got)
	}
	if lane.body.lastContent.H <= lane.body.Bounds().H {
		t.Fatalf("body content %d fits body %d; want overflow", lane.body.lastContent.H, lane.body.Bounds().H)
	}
	head := lane.head.Bounds()
	lane.body.ScrollTo(0, 200)
	if _, y := lane.body.ScrollOffset(); y != 200 {
		t.Fatalf("body scroll y = %d, want 200", y)
	}
	layoutBoard(kb, 600, 400)
	if lane.head.Bounds() != head {
		t.Fatalf("header moved with the body: %v → %v", head, lane.head.Bounds())
	}
}

func TestKanbanLaneLimitShowMore(t *testing.T) {
	kb := boardWithLanes(1)
	kb.SetLaneLimit(20)
	kb.SetCards(laneCards("c0", 132))
	lane := kb.laneByKey["c0"]
	if got := len(lane.tiles()); got != 20 {
		t.Fatalf("tiles = %d, want 20", got)
	}
	if lane.more == nil || lane.more.Text != "Show 112 more" || lane.more.ID() != "kb.col.c0.colmore" {
		t.Fatalf("show-more button = %+v", lane.more)
	}
	if body := lane.body.Children(); body[len(body)-1] != core.Widget(lane.more) {
		t.Fatal("show-more button is not under the tiles")
	}
	if lane.count.Text != "132" {
		t.Fatalf("count = %q, want 132", lane.count.Text)
	}
	lane.more.TriggerClick()
	if got := len(lane.tiles()); got != 132 {
		t.Fatalf("tiles after show more = %d, want 132", got)
	}
	if lane.more != nil || len(lane.body.Children()) != 132 {
		t.Fatal("show-more button stayed after expanding")
	}
	if lane.count.Text != "132" {
		t.Fatalf("count after expanding = %q, want 132", lane.count.Text)
	}
	kb.SetCards(laneCards("c0", 132))
	if got := len(lane.tiles()); got != 20 {
		t.Fatalf("SetCards did not re-apply the limit: %d tiles", got)
	}
}

func TestKanbanSelectingHiddenCardExpandsLane(t *testing.T) {
	kb := boardWithLanes(1)
	kb.SetLaneLimit(5)
	kb.SetCards(laneCards("c0", 10))
	kb.selectCard("k8")
	tile := kb.tileByKey["k8"]
	if tile == nil || !tile.Selected() {
		t.Fatal("selecting a held-back card did not expand its lane and ring its tile")
	}
}

func TestKanbanWipCountChip(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "doing", Title: "Doing", WipLimit: 5}, {Key: "done", Title: "Done"}})
	kb.SetCards(laneCards("doing", 6))
	lane := kb.laneByKey["doing"]
	if lane.count.Text != "6 / 5" {
		t.Fatalf("count = %q, want 6 / 5", lane.count.Text)
	}
	if lane.count.Color != WidgetColorError {
		t.Fatal("an over-limit count does not take the Error role")
	}
	if kb.laneByKey["done"].count.Color != WidgetColorDefault || kb.laneByKey["done"].count.Text != "0" {
		t.Fatal("an uncapped lane's count is not neutral")
	}
	kb.SetCards(append(laneCards("doing", 5), KanbanCard{Key: "x", Column: "done", Title: "X"}))
	if lane.count.Text != "5 / 5" || lane.count.Color != WidgetColorDefault {
		t.Fatalf("at-limit count = %q, colour %v", lane.count.Text, lane.count.Color)
	}
	kb.requestMove("x", KanbanMoveTarget{Value: "doing"}, 0)
	if got := kb.WipCount("doing"); got != 5 {
		t.Fatalf("an over-limit drop was accepted: doing has %d", got)
	}
}

func TestKanbanLaneAgeCaption(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{
		{Key: "doing", Title: "Doing", MaxAgeDays: 14},
		{Key: "one", Title: "One", MaxAgeDays: 1},
		{Key: "plain", Title: "Plain"},
	})
	// No age-scoped source: every caption stays hidden.
	for _, key := range []data.Key{"doing", "one", "plain"} {
		if lane := kb.laneByKey[key]; lane.age.IsVisible() {
			t.Fatalf("lane %q shows the age caption with no age-scoped source", key)
		}
	}
	// Bind one: 14 reads "last 14 days", 1 reads "last day", 0 stays hidden.
	kb.SetSource(&ageScopedSource{KanbanSliceSource: NewKanbanSliceSource()})
	if lane := kb.laneByKey["doing"]; !lane.age.IsVisible() || lane.age.Text != "last 14 days" {
		t.Fatalf("doing caption = %q visible=%v, want last 14 days shown", lane.age.Text, lane.age.IsVisible())
	}
	if lane := kb.laneByKey["one"]; !lane.age.IsVisible() || lane.age.Text != "last day" {
		t.Fatalf("one caption = %q visible=%v, want last day shown", lane.age.Text, lane.age.IsVisible())
	}
	if lane := kb.laneByKey["plain"]; lane.age.IsVisible() {
		t.Fatal("an uncapped lane shows the age caption")
	}
}
