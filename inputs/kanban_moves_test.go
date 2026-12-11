package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

// guideStub is a KanbanMoveGuide for tests: MoveTargets serves the table,
// MoveCard records and answers allow.
type guideStub struct {
	targets map[data.Key][]KanbanMoveTarget
	calls   []guideCall
	allow   bool
}

type guideCall struct {
	card   data.Key
	target KanbanMoveTarget
	index  int
}

func newGuideStub(targets map[data.Key][]KanbanMoveTarget) *guideStub {
	return &guideStub{targets: targets, allow: true}
}

func (g *guideStub) MoveCard(card data.Key, target KanbanMoveTarget, index int, done func(bool)) {
	g.calls = append(g.calls, guideCall{card, target, index})
	done(g.allow)
}

func (g *guideStub) MoveTargets(card data.Key) []KanbanMoveTarget {
	return append([]KanbanMoveTarget(nil), g.targets[card]...)
}

// movesBoard is a board with lanes that collect several values: queued
// collects q, working collects w1 and w2 (capped at 2), needs collects n,
// done collects d.
func movesBoard() *Kanban {
	kb := NewKanban("moves")
	kb.SetColumns([]KanbanColumn{
		{Key: "queued", Title: "Queued", Values: []data.Key{"q"}},
		{Key: "working", Title: "Working", WipLimit: 2, Values: []data.Key{"w1", "w2"}},
		{Key: "needs", Title: "Needs", Values: []data.Key{"n"}},
		{Key: "done", Title: "Done", Values: []data.Key{"d"}},
	})
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "q", Title: "First"},
		{Key: "b", Column: "q", Title: "Second"},
		{Key: "c", Column: "w1", Title: "Third"},
	})
	return kb
}

func layoutMovesBoard(kb *Kanban) {
	kb.Layout(render.Rect{X: 0, Y: 0, W: 900, H: 500})
}

// countZones counts the drop target rows across all lanes.
func countZones(kb *Kanban) int {
	n := 0
	for _, lane := range kb.lanes() {
		n += len(kb.zonesOf(lane))
	}
	return n
}

// zoneLabels returns every zone's label text in lane, body order.
func zoneLabels(kb *Kanban) []string {
	var out []string
	for _, lane := range kb.lanes() {
		for _, z := range kb.zonesOf(lane) {
			out = append(out, z.label.Text)
		}
	}
	return out
}

// kanbanDragOverAt feeds one OnDragOver for card at pos and returns acceptance.
func kanbanDragOverAt(kb *Kanban, card data.Key, pos render.Point) bool {
	ev := &core.DragEvent{PayloadType: KanbanCardPayloadType, Payload: KanbanCardDrag{Source: kb, Key: card}, Pos: pos}
	kb.OnDragOver(ev)
	return ev.Accept
}

// TestKanbanMoveTargetsTable pins which targets a drag gets: none while the
// board is not movable, one per lane with no source or a non-guide source,
// the guide's own list with a guide — minus targets no lane collects and
// arrivals into a lane at its limit.
func TestKanbanMoveTargetsTable(t *testing.T) {
	t.Run("immovable starts nothing and accepts nothing", func(t *testing.T) {
		kb := movesBoard()
		layoutMovesBoard(kb)
		kb.SetMovable(false)
		tile := kb.tileByKey["a"]
		b := tile.Bounds()
		if p := kb.StartDrag(render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}); p != nil {
			t.Fatalf("StartDrag while immovable = %+v, want nil", p)
		}
		targets, _ := kb.targetsFor("a")
		if len(targets) != 0 {
			t.Fatalf("targets while immovable = %+v, want none", targets)
		}
		lane := kb.laneByKey["done"]
		lb := lane.Bounds()
		if kanbanDragOverAt(kb, "a", render.Point{X: lb.X + lb.W/2, Y: lb.Y + lb.H/2}) {
			t.Fatal("an immovable board accepted a card drag")
		}
		if got := countZones(kb); got != 0 {
			t.Fatalf("zones while immovable = %d, want 0", got)
		}
	})
	t.Run("no source gives one target per lane", func(t *testing.T) {
		kb := movesBoard()
		targets, guide := kb.targetsFor("a")
		if guide {
			t.Fatal("no source must not report a guide")
		}
		if len(targets) != 4 {
			t.Fatalf("targets = %+v, want one per lane", targets)
		}
		for i, col := range kb.columns {
			want := collectedValues(col)[0]
			if targets[i].Value != want || targets[i].Label != "" || targets[i].ID != "" {
				t.Fatalf("targets[%d] = %+v, want value %q and no label", i, targets[i], want)
			}
		}
	})
	t.Run("non-guide source gives one target per lane", func(t *testing.T) {
		kb := movesBoard()
		var got []KanbanMoveTarget
		kb.SetMoveSource(moveSourceFunc(func(key data.Key, target KanbanMoveTarget, idx int, done func(bool)) {
			got = append(got, target)
			done(true)
		}))
		targets, guide := kb.targetsFor("a")
		if guide {
			t.Fatal("a plain move source must not report a guide")
		}
		if len(targets) != 4 {
			t.Fatalf("targets = %+v, want one per lane", targets)
		}
	})
	t.Run("guide gives its own list in order", func(t *testing.T) {
		kb := movesBoard()
		want := []KanbanMoveTarget{
			{ID: "t1", Value: "w2", Label: "Send to review"},
			{ID: "t2", Value: "n", Label: "Send back"},
		}
		kb.SetMoveSource(newGuideStub(map[data.Key][]KanbanMoveTarget{"a": want}))
		targets, guide := kb.targetsFor("a")
		if !guide {
			t.Fatal("a guide source must report a guide")
		}
		if len(targets) != len(want) {
			t.Fatalf("targets = %+v, want %+v", targets, want)
		}
		for i := range want {
			if targets[i] != want[i] {
				t.Fatalf("targets[%d] = %+v, want %+v", i, targets[i], want[i])
			}
		}
	})
	t.Run("a target no lane collects is dropped", func(t *testing.T) {
		kb := movesBoard()
		kb.SetMoveSource(newGuideStub(map[data.Key][]KanbanMoveTarget{
			"a": {{ID: "t1", Value: "gone", Label: "Withdraw"}},
		}))
		targets, _ := kb.targetsFor("a")
		if len(targets) != 0 {
			t.Fatalf("targets = %+v, want none", targets)
		}
		layoutMovesBoard(kb)
		kb.showDragTargets("a", false)
		if got := countZones(kb); got != 0 {
			t.Fatalf("zones = %d, want 0", got)
		}
	})
	t.Run("a target into a full lane is dropped unless the card is in it", func(t *testing.T) {
		kb := movesBoard()
		// working holds c and caps at 2: one arrival fits, two do not.
		kb.SetCards(append(kb.Cards(), KanbanCard{Key: "d", Column: "w2", Title: "Fourth"}))
		kb.SetMoveSource(newGuideStub(map[data.Key][]KanbanMoveTarget{
			"a": {{ID: "t1", Value: "w2", Label: "Send to review"}},
			"c": {{ID: "t2", Value: "w1", Label: "Shuffle"}},
		}))
		if targets, _ := kb.targetsFor("a"); len(targets) != 0 {
			t.Fatalf("targets for an arrival into a full lane = %+v, want none", targets)
		}
		if targets, _ := kb.targetsFor("c"); len(targets) != 1 {
			t.Fatalf("targets for a card already in the lane = %+v, want one", targets)
		}
	})
}

// TestKanbanGuideTwoRowsInOneLane stages a guide with two targets in one
// lane and one in another: three rows, two at the top of the first lane in
// order with the tiles below them. The lane with none has no row and refuses
// a drag over it; a point in the two-row lane outside both rows is refused;
// a point anywhere in the one-row lane is accepted.
func TestKanbanGuideTwoRowsInOneLane(t *testing.T) {
	kb := movesBoard()
	kb.SetMoveSource(newGuideStub(map[data.Key][]KanbanMoveTarget{
		"a": {
			{ID: "t1", Value: "w1", Label: "Rework here"},
			{ID: "t2", Value: "w2", Label: "Send to review"},
			{ID: "t3", Value: "n", Label: "Send back"},
		},
	}))
	layoutMovesBoard(kb)
	kb.showDragTargets("a", false)
	if got := countZones(kb); got != 3 {
		t.Fatalf("zones = %d, want 3", got)
	}
	working := kb.laneByKey["working"]
	kids := working.body.Children()
	if len(kids) < 3 {
		t.Fatalf("working body holds %d children, want rows plus the tile", len(kids))
	}
	z0, ok0 := kids[0].(*kanbanDropZone)
	z1, ok1 := kids[1].(*kanbanDropZone)
	if !ok0 || !ok1 {
		t.Fatalf("working body's first children are %T, %T, want two rows", kids[0], kids[1])
	}
	if z0.target.ID != "t1" || z1.target.ID != "t2" {
		t.Fatalf("row order = %q, %q, want t1, t2", z0.target.ID, z1.target.ID)
	}
	if _, ok := kids[2].(*Card); !ok {
		t.Fatalf("working body's third child is %T, want the tile below the rows", kids[2])
	}
	needs := kb.laneByKey["needs"]
	nkids := needs.body.Children()
	if len(nkids) == 0 {
		t.Fatal("needs body is empty")
	}
	if _, ok := nkids[0].(*kanbanDropZone); !ok {
		t.Fatalf("needs body's first child is %T, want the row", nkids[0])
	}
	if got := len(kb.zonesOf(kb.laneByKey["done"])); got != 0 {
		t.Fatalf("done holds %d rows, want none", got)
	}
	// A point in the lane with no row is refused.
	done := kb.laneByKey["done"]
	db := done.Bounds()
	if kanbanDragOverAt(kb, "a", render.Point{X: db.X + db.W/2, Y: db.Y + db.H/2}) {
		t.Fatal("a lane with no row accepted the drag")
	}
	// A point in the two-row lane outside both rows is refused: on its tile.
	tile := kb.tileByKey["c"]
	tb := tile.Bounds()
	if kanbanDragOverAt(kb, "a", render.Point{X: tb.X + tb.W/2, Y: tb.Y + tb.H/2}) {
		t.Fatal("a point in the two-row lane outside both rows was accepted")
	}
	// A point anywhere in the one-row lane is accepted, including on a tile.
	// needs has no tiles, so use its body centre; working's tile above shows
	// the two-row refusal instead.
	nb := needs.Bounds()
	if !kanbanDragOverAt(kb, "a", render.Point{X: nb.X + nb.W/2, Y: nb.Y + nb.H/2}) {
		t.Fatal("a point in the one-row lane was refused")
	}
	if kb.hoveredZone == nil || kb.hoveredZone.target.ID != "t3" {
		t.Fatalf("hovered = %+v, want the needs row", kb.hoveredZone)
	}
}

// TestKanbanLocalRowPartsTiles stages a drag with no move source: one row
// per lane, sitting at the insertion index under the cursor while the cursor
// is over that lane, with the tiles parting around it. The drop permutes
// locally with that index.
func TestKanbanLocalRowPartsTiles(t *testing.T) {
	kb := movesBoard()
	layoutMovesBoard(kb)
	kb.showDragTargets("b", false)
	if got := countZones(kb); got != 4 {
		t.Fatalf("zones = %d, want one per lane", got)
	}
	queued := kb.laneByKey["queued"]
	// At rest every lane's row sits at its end.
	qkids := queued.body.Children()
	if _, ok := qkids[len(qkids)-1].(*kanbanDropZone); !ok {
		t.Fatalf("resting row is not last: %T", qkids[len(qkids)-1])
	}
	ta, tb := kb.tileByKey["a"], kb.tileByKey["b"]
	ab := ta.Bounds()
	bb := tb.Bounds()
	if ab.Y > bb.Y {
		ta, tb, ab, bb = tb, ta, bb, ab
	}
	// Between the two tiles: the row parts them.
	if !kanbanDragOverAt(kb, "b", render.Point{X: ab.X + ab.W/2, Y: (ab.Y + ab.H + bb.Y) / 2}) {
		t.Fatal("the queued lane refused the drag")
	}
	kids := queued.body.Children()
	if len(kids) != 3 {
		t.Fatalf("queued body holds %d children, want tile, row, tile", len(kids))
	}
	if kids[0] != core.Widget(ta) {
		t.Fatalf("first child is %v, want tile a", kids[0].ID())
	}
	zone, ok := kids[1].(*kanbanDropZone)
	if !ok {
		t.Fatalf("middle child is %T, want the row between the tiles", kids[1])
	}
	if kids[2] != core.Widget(tb) {
		t.Fatalf("last child is %v, want tile b", kids[2].ID())
	}
	// Above the first tile: index 0, and the drop permutes locally there.
	if !kanbanDragOverAt(kb, "b", render.Point{X: ab.X + ab.W/2, Y: ab.Y - 4}) {
		t.Fatal("the top of the queued lane refused the drag")
	}
	drop := &core.DropEvent{PayloadType: KanbanCardPayloadType,
		Payload: KanbanCardDrag{Source: kb, Key: "b"},
		Pos:     render.Point{X: ab.X + ab.W/2, Y: ab.Y - 4}}
	if !kb.OnDrop(drop) || !drop.Handled {
		t.Fatal("OnDrop above the first tile declined")
	}
	got := kb.ColumnCards("queued")
	if len(got) != 2 || got[0].Key != "b" || got[1].Key != "a" {
		t.Fatalf("queued after drop = %+v, want [b a]", got)
	}
	_ = zone
}

// TestKanbanArmedHoveredAndCleared pins the ring state: during a drag every
// row reports armed and exactly the resolved one hovered, and after the drag
// ends no row exists.
func TestKanbanArmedHoveredAndCleared(t *testing.T) {
	kb := movesBoard()
	kb.SetMoveSource(newGuideStub(map[data.Key][]KanbanMoveTarget{
		"a": {
			{ID: "t1", Value: "w1", Label: "Rework here"},
			{ID: "t2", Value: "n", Label: "Send back"},
		},
	}))
	layoutMovesBoard(kb)
	kb.showDragTargets("a", false)
	for _, lane := range kb.lanes() {
		for _, z := range kb.zonesOf(lane) {
			if !z.Armed() {
				t.Fatalf("row %q is not armed during the drag", z.target.ID)
			}
			if z.Hovered() {
				t.Fatalf("row %q is hovered before the cursor reaches it", z.target.ID)
			}
		}
	}
	zb := kb.zonesOf(kb.laneByKey["working"])[0].Bounds()
	if !kanbanDragOverAt(kb, "a", render.Point{X: zb.X + zb.W/2, Y: zb.Y + zb.H/2}) {
		t.Fatal("the working row refused the drag")
	}
	hovered := 0
	for _, lane := range kb.lanes() {
		for _, z := range kb.zonesOf(lane) {
			if z.Hovered() {
				hovered++
				if z.target.ID != "t1" {
					t.Fatalf("hovered row = %q, want t1", z.target.ID)
				}
			}
		}
	}
	if hovered != 1 {
		t.Fatalf("hovered rows = %d, want exactly 1", hovered)
	}
	// The drag ends: Update sees no payload (no dispatcher in this test)
	// and removes the rows.
	kb.Update()
	if got := countZones(kb); got != 0 {
		t.Fatalf("zones after the drag = %d, want none", got)
	}
	if kb.hoveredZone != nil {
		t.Fatal("hover outlived the drag")
	}
}

// TestKanbanEchoKeepsRows stages a drag, then changes tiles through a card
// echo: the rows stay where they are.
func TestKanbanEchoKeepsRows(t *testing.T) {
	kb := movesBoard()
	kb.SetMoveSource(newGuideStub(map[data.Key][]KanbanMoveTarget{
		"a": {
			{ID: "t1", Value: "w1", Label: "Rework here"},
			{ID: "t2", Value: "n", Label: "Send back"},
		},
	}))
	layoutMovesBoard(kb)
	kb.showDragTargets("a", false)
	before := map[*kanbanDropZone]bool{}
	for _, lane := range kb.lanes() {
		for _, z := range kb.zonesOf(lane) {
			before[z] = true
		}
	}
	if len(before) != 2 {
		t.Fatalf("staged %d rows, want 2", len(before))
	}
	cards := kb.Cards()
	cards = append(cards, KanbanCard{Key: "e", Column: "q", Title: "Echoed"})
	cards[0].Title = "First, retitled"
	kb.SetCards(cards)
	after := map[*kanbanDropZone]bool{}
	for _, lane := range kb.lanes() {
		for _, z := range kb.zonesOf(lane) {
			after[z] = true
		}
	}
	if len(after) != len(before) {
		t.Fatalf("rows after the echo = %d, want %d", len(after), len(before))
	}
	for z := range before {
		if !after[z] {
			t.Fatalf("row %q left with the echo", z.target.ID)
		}
	}
	// With a guide the rows still head their lanes.
	wkids := kb.laneByKey["working"].body.Children()
	if _, ok := wkids[0].(*kanbanDropZone); !ok {
		t.Fatalf("working body's first child after the echo is %T, want the row", wkids[0])
	}
}

// TestKanbanMoveFailedPublished pins the refusal seam: done(false) publishes
// one MoveFailed carrying the card and the target, and the card has not
// moved.
func TestKanbanMoveFailedPublished(t *testing.T) {
	kb := movesBoard()
	guide := newGuideStub(map[data.Key][]KanbanMoveTarget{
		"a": {{ID: "t1", Value: "d", Label: "Finish"}},
	})
	guide.allow = false
	kb.SetMoveSource(guide)
	var failures []KanbanMoveFailure
	unsub := kb.SubscribeMoveFailed(func(f KanbanMoveFailure) { failures = append(failures, f) })
	defer unsub()
	kb.requestMove("a", KanbanMoveTarget{ID: "t1", Value: "d", Label: "Finish"}, 0)
	if len(failures) != 1 {
		t.Fatalf("failures = %+v, want exactly one", failures)
	}
	if failures[0].Card != "a" || failures[0].Target.ID != "t1" || failures[0].Target.Value != "d" {
		t.Fatalf("failure = %+v, want card a and target t1/d", failures[0])
	}
	if got := kb.Cards()[0].Column; got != "q" {
		t.Fatalf("a refused move permuted the model: column = %q", got)
	}
}

// TestKanbanImmovableRefusesForeignDrag pins the other half of Movable
// false: a card dragged from another board is refused too.
func TestKanbanImmovableRefusesForeignDrag(t *testing.T) {
	kb := movesBoard()
	other := movesBoard()
	layoutMovesBoard(kb)
	kb.SetMovable(false)
	lane := kb.laneByKey["queued"]
	lb := lane.Bounds()
	ev := &core.DragEvent{PayloadType: KanbanCardPayloadType,
		Payload: KanbanCardDrag{Source: other, Key: "a"},
		Pos:     render.Point{X: lb.X + lb.W/2, Y: lb.Y + lb.H/2}}
	kb.OnDragOver(ev)
	if ev.Accept {
		t.Fatal("an immovable board accepted a foreign card")
	}
	if ev.PreviewPainted {
		t.Fatal("a refused drag paints a destination preview")
	}
}

// TestKanbanGhostIsTileSized pins the cursor follower: the ghost is the
// size of the pressed tile, not of the board.
func TestKanbanGhostIsTileSized(t *testing.T) {
	kb := movesBoard()
	layoutMovesBoard(kb)
	tile := kb.tileByKey["a"]
	tb := tile.Bounds()
	ghost := kb.CardDragGhost("a")
	if ghost == nil {
		t.Fatal("no ghost for a laid-out tile")
	}
	gb := ghost.Bounds()
	if gb.Dx() != tb.W || gb.Dy() != tb.H {
		t.Fatalf("ghost is %dx%d, tile is %dx%d", gb.Dx(), gb.Dy(), tb.W, tb.H)
	}
	kbBounds := kb.Bounds()
	if gb.Dx() == kbBounds.W && gb.Dy() == kbBounds.H {
		t.Fatal("the ghost is the whole board, not the tile")
	}
	if ghost := kb.CardDragGhost("missing"); ghost != nil {
		t.Fatal("an unknown card has a ghost")
	}
}

// TestKanbanStagedDrag pins the shot seam: StageCardDrag builds the rows a
// drag of the card would get and marks the hovered one, EndStagedDrag
// removes them, and a real drag takes over from a staged one.
func TestKanbanStagedDrag(t *testing.T) {
	kb := movesBoard()
	kb.SetMoveSource(newGuideStub(map[data.Key][]KanbanMoveTarget{
		"a": {
			{ID: "t1", Value: "w1", Label: "Rework here"},
			{ID: "t2", Value: "n", Label: "Send back"},
		},
	}))
	layoutMovesBoard(kb)
	kb.StageCardDrag("a", 1)
	if got := countZones(kb); got != 2 {
		t.Fatalf("staged zones = %d, want 2", got)
	}
	if kb.hoveredZone == nil || kb.hoveredZone.target.ID != "t2" {
		t.Fatalf("staged hover = %+v, want t2", kb.hoveredZone)
	}
	// A staged drag survives frames with no live payload.
	kb.Update()
	if got := countZones(kb); got != 2 {
		t.Fatalf("staged zones after Update = %d, want 2", got)
	}
	kb.EndStagedDrag()
	if got := countZones(kb); got != 0 {
		t.Fatalf("zones after EndStagedDrag = %d, want none", got)
	}
	// A real drag takes over from a staged one.
	kb.StageCardDrag("a", 0)
	kb.showDragTargets("a", false)
	if kb.dragStaged {
		t.Fatal("a real drag did not take over the staged one")
	}
	kb.Update()
	if got := countZones(kb); got != 0 {
		t.Fatalf("zones after the real drag ended = %d, want none", got)
	}
}

// TestKanbanDropZoneLabels pins the row text: the target's label, or the
// dragged card's title while the label is empty.
func TestKanbanDropZoneLabels(t *testing.T) {
	kb := movesBoard()
	layoutMovesBoard(kb)
	kb.showDragTargets("a", false)
	if labels := zoneLabels(kb); len(labels) != 4 {
		t.Fatalf("labels = %q, want one per lane", labels)
	} else {
		for _, l := range labels {
			if l != "First" {
				t.Fatalf("labels = %q, want the dragged card's title", labels)
			}
		}
	}
	kb.EndStagedDrag()
	kb.SetMoveSource(newGuideStub(map[data.Key][]KanbanMoveTarget{
		"a": {{ID: "t1", Value: "w1", Label: "Rework here"}},
	}))
	kb.StageCardDrag("a", -1)
	if labels := zoneLabels(kb); len(labels) != 1 || labels[0] != "Rework here" {
		t.Fatalf("labels = %q, want the target's label", labels)
	}
	kb.EndStagedDrag()
}
