package inputs

import (
	"sort"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// kanbanPolishRingOutset is how far the drop ring paints outside its column's
// bounds on every side (see dnd.DrawDropRing).
const kanbanPolishRingOutset = 2

// TestKanbanTileAvatarsHaveGap pins the avatar row: a tile with two assignees
// keeps its avatars in their own container, at least Space(1.5) apart, so the
// 20px avatars stop reading as touching.
func TestKanbanTileAvatarsHaveGap(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{{
		Key: "a", Column: "todo", Title: "Pair",
		Assignees: []string{"Ada Lovelace", "Grace Hopper"},
	}})
	layoutBoard(kb, 800, 400)
	tile := kb.tileByKey["a"]
	avatars, ok := core.FindByID(tile, "kb.avatars.a").(*Container)
	if !ok {
		t.Fatalf("tile a holds no avatars container kb.avatars.a: %v", tile.Body().Children())
	}
	var avs []*Avatar
	for _, ch := range avatars.Children() {
		if av, ok := ch.(*Avatar); ok {
			avs = append(avs, av)
		}
	}
	if len(avs) != 2 {
		t.Fatalf("avatars container holds %d avatars, want 2", len(avs))
	}
	sort.Slice(avs, func(i, j int) bool { return avs[i].Bounds().X < avs[j].Bounds().X })
	gap := avs[1].Bounds().X - (avs[0].Bounds().X + avs[0].Bounds().W)
	if want := theme.Active().Tokens.Space(1.5); gap < want {
		t.Fatalf("avatar gap = %d, want at least Space(1.5) = %d", gap, want)
	}
}

// TestKanbanShowMoreSpansTile pins the "Show N more" button to the tile width:
// while a lane holds cards back it spans the same left x and width as a tile
// above it, so its centred label sits under the tiles instead of floating at
// no edge.
func TestKanbanShowMoreSpansTile(t *testing.T) {
	kb := boardWithLanes(1)
	kb.SetLaneLimit(2)
	kb.SetCards(laneCards("c0", 5))
	layoutBoard(kb, 600, 400)
	lane := kb.laneByKey["c0"]
	if lane.more == nil {
		t.Fatal("no show-more button while the lane holds cards back")
	}
	tiles := lane.tiles()
	if len(tiles) != 2 {
		t.Fatalf("tiles = %d, want 2 under the limit", len(tiles))
	}
	mb, tb := lane.more.Bounds(), tiles[0].Bounds()
	if mb.X != tb.X || mb.W != tb.W {
		t.Fatalf("more button %v does not span its tile %v", mb, tb)
	}
}

// TestKanbanSettingsOneLeftEdge pins Board settings' single left edge on the
// Lanes tab: after OpenSettings and a layout the settings title, the help
// line and the outline of the first (pool) column start at the same x.
func TestKanbanSettingsOneLeftEdge(t *testing.T) {
	kb := editorBoard()
	layoutBoard(kb, 1400, 600)
	e := openLanes(kb)
	if e == nil {
		t.Fatal("Lanes tab not open")
	}
	st := kb.settings
	sz := st.Measure(render.Constraints{MaxW: 1400, MaxH: 600})
	st.Layout(render.Rect{W: sz.W, H: sz.H})
	title, ok := core.FindByID(st, st.part("title")).(*Label)
	if !ok {
		t.Fatal("Board settings has no title label")
	}
	help, ok := core.FindByID(e, e.part("help")).(*Label)
	if !ok {
		t.Fatal("the Lanes tab has no help label")
	}
	if x := e.pool.Bounds().X; title.Bounds().X != x || help.Bounds().X != x {
		t.Fatalf("left x: title %d, help %d, pool column %d; want one edge",
			title.Bounds().X, help.Bounds().X, x)
	}
}

// TestKanbanLaneEditorDropRingNotClipped stages a value drag onto the pool —
// the row's first column — and pins the faint ring's rect inside the row's
// clip, so the ring is not cut off at the row's left edge.
func TestKanbanLaneEditorDropRingNotClipped(t *testing.T) {
	kb := editorBoard()
	e := newKanbanLaneEditor("ed", kb)
	const w, h = 1400, 600
	_ = e.Measure(render.Constraints{MaxW: w, MaxH: h})
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	if got := e.row.Children()[0]; got != core.Widget(e.pool) {
		t.Fatalf("first row child = %v, want the pool column", got)
	}
	// Drag value "a" out of the todo lane towards the pool: while the drag is
	// active the pool accepts it and lights the faint ring.
	from, to := widgetMid(e.chips["a"]), widgetMid(e.pool)

	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	ctrl := dnd.NewController()
	d.AttachDragLayer(ctrl)

	sawActive := false
	for _, p := range testutil.RunGesture(t, e, w, h, testutil.DragGesture(from, to, 8), func(testutil.Frame) {
		e.Update()
		if !ctrl.Active() {
			return
		}
		sawActive = true
		if !e.pool.Armed() {
			t.Errorf("pool is not armed while a value drag is active")
			return
		}
		// The ring runs kanbanPolishRingOutset outside the column's bounds on
		// every side. The row must leave room for that outset: the expanded
		// rect has to fit inside the row, or the ring is cut off at the row's
		// edge — here, its left edge.
		b := e.pool.Bounds()
		ring := render.Rect{X: b.X - kanbanPolishRingOutset, Y: b.Y - kanbanPolishRingOutset, W: b.W + 2*kanbanPolishRingOutset, H: b.H + 2*kanbanPolishRingOutset}
		clip := e.row.Bounds()
		if ring.X < clip.X || ring.Y < clip.Y || ring.X+ring.W > clip.X+clip.W || ring.Y+ring.H > clip.Y+clip.H {
			t.Errorf("pool drop ring %v escapes the row %v", ring, clip)
		}
	}, d, si) {
		t.Error(p)
	}
	if !sawActive {
		t.Fatal("no frame went active: the press never armed a drag")
	}
}
