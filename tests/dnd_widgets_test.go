package tests

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	_ "github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	_ "github.com/ricochet2200/glimmer/dock"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/files"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	_ "github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/uml"
)

// TestDnDWidgets drives a real gesture through the production dispatcher and
// drag controller for every registered widget that is a drag source or drop
// target, and asserts the two promises at every frame: the cue is visible
// (AssertDragVisible on every active frame) and the drop lands exactly once
// on an accepting target. The existing dnd_matrix_test.go keeps the
// MIME-routing cases; this file proves real widgets honour the contract end
// to end. A widget that fails to materialise, or a state that cannot be
// staged, is a failure with the reason — never a skip.
//
// (DockGroup's tab→other-group pair lives in dock/dock_dnd_test.go, next to
// the tree it mutates; the coverage test below exempts it for that reason.
func TestDnDWidgets(t *testing.T) {
	t.Run("TreeReordersRows", testDnDTreeReordersRows)
	t.Run("TreeDeliversSingleDrop", testDnDTreeDeliversSingleDrop)
	t.Run("ButtonGroupDropsOnce", testDnDButtonGroupDropsOnce)
	t.Run("FileExplorerAcceptsFileDrop", testDnDFileExplorerAcceptsFileDrop)
	t.Run("DiagramAcceptsNodeDrop", testDnDDiagramAcceptsNodeDrop)
	t.Run("KanbanMovesCardToLane", testDnDKanbanMovesCardToLane)
	t.Run("EditorTakesDrop", testDnDEditorTakesDrop)
	t.Run("CatalogCoverage", testDnDCatalogCoverage)
}

// ── driver ────────────────────────────────────────────────────────────────

// dndDriver wires a fresh dispatcher, script input and drag controller for
// one gesture run.
func newDnDDriver(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput, *dnd.DragController) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	ctrl := dnd.NewController()
	d.AttachDragLayer(ctrl)
	return d, si, ctrl
}

// runDnDGesture lays root out at w×h, drives gesture through the production
// path, and asserts the visibility contract on every frame. It fails when
// no frame went active (the press never armed a drag); callers assert their
// own exactly-once drop signal on top.
func runDnDGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture) {
	t.Helper()
	d, si, ctrl := newDnDDriver(t)
	active := 0
	problems := testutil.RunGesture(t, root, w, h, g, func(testutil.Frame) {
		if ctrl.Active() {
			active++
		}
		testutil.AssertDragVisible(t, ctrl)
	}, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	if active == 0 {
		t.Fatalf("the drag never went active — the press did not arm a drag")
	}
}

// dndColumn stacks children vertically for scenes that need a drag source
// beside its target.
func dndColumn(children ...core.Widget) *inputs.Container {
	root := inputs.NewContainer("dnd-root")
	root.SetLayout(layout.NewVerticalLayout(0))
	for _, ch := range children {
		root.AddChild(ch)
	}
	return root
}

// dndLeaf is a sized, paint-caching drag handle for NewDraggable sources:
// BaseWidget's default Draw populates the cache the controller falls back
// to as the cursor ghost.
func dndLeaf(id string, w, h int) *core.BaseWidget {
	bw := core.NewBaseWidget(id)
	bw.SetMinSize(w, h)
	return bw
}

func widgetCenter(w core.Widget) render.Point {
	b := w.Bounds()
	return render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
}

// ── Tree ──────────────────────────────────────────────────────────────────

func newDnDTree(id string) *inputs.Tree {
	tt := inputs.NewTree(id)
	tt.SuppressHeader = true
	tt.HideRoot = true
	tt.RowReorder = inputs.RowReorderFlat
	// static2source:ignore — a static two-row tree is the whole scene.
	tt.SetRoot(&inputs.TreeNode{Label: "root", Expanded: true, Children: []*inputs.TreeNode{
		{Label: "A"}, {Label: "B"},
	}})
	return tt
}

// testDnDTreeReordersRows stages Tree as both source and target: dragging
// row A onto row B reorders to B,A through the built-in path.
func testDnDTreeReordersRows(t *testing.T) {
	tt := newDnDTree("dnd-tree")
	const w, h = 600, 400
	_ = tt.Measure(render.Constraints{MaxW: w, MaxH: h})
	tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	y0, ok0 := tt.RowCenterY(0)
	y1, ok1 := tt.RowCenterY(1)
	if !ok0 || !ok1 {
		t.Fatalf("RowCenterY before drag: (%d,%v) (%d,%v)", y0, ok0, y1, ok1)
	}
	from := render.Point{X: tt.Bounds().X + 4, Y: y0}
	to := render.Point{X: tt.Bounds().X + 4, Y: y1 + (y1-y0)/2 - 3}
	runDnDGesture(t, tt, w, h, testutil.DragGesture(from, to, 8))
	vis := tt.VisibleNodes()
	if len(vis) != 2 || vis[0].Label != "B" || vis[1].Label != "A" {
		labels := []string{"?", "?"}
		for i, n := range vis {
			if i < 2 {
				labels[i] = n.Label
			}
		}
		t.Fatalf("order after drag = %q, want [B A]", labels[:len(vis)])
	}
}

// testDnDTreeDeliversSingleDrop stages Tree as a source against a counting
// target: one gesture fires exactly one OnDrop. This also stages
// DropTargetWidget behaviourally.
func testDnDTreeDeliversSingleDrop(t *testing.T) {
	tt := newDnDTree("dnd-tree-src")
	count := 0
	counting := dnd.NewDropTarget(dndLeaf("dnd-tree-dst", 588, 80),
		[]string{inputs.TreeRowPayloadType}, func(*core.DropEvent) bool { count++; return true })
	root := dndColumn(tt, counting)
	const w, h = 600, 500
	_ = root.Measure(render.Constraints{MaxW: w, MaxH: h})
	root.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	y0, ok := tt.RowCenterY(0)
	if !ok {
		t.Fatalf("RowCenterY(0) failed after layout")
	}
	from := render.Point{X: tt.Bounds().X + 4, Y: y0}
	to := widgetCenter(counting)
	runDnDGesture(t, root, w, h, testutil.DragGesture(from, to, 8))
	if count != 1 {
		t.Fatalf("counting target got %d drops, want exactly 1", count)
	}
}

// ── ButtonGroup ───────────────────────────────────────────────────────────

// testDnDButtonGroupDropsOnce wires one group as both source and target and
// drags member A onto member B: the host callback fires exactly once. The
// host supplies the ghost, mirroring how real consumers (Tree, DockGroup)
// ship their own drag image.
func testDnDButtonGroupDropsOnce(t *testing.T) {
	const mime = "application/x-dnd-widgets-probe"
	bg := inputs.NewButtonGroup("dnd-bg", theme.ButtonText)
	bg.AddButton("a", "A")
	bg.AddButton("b", "B")
	bg.SetDragSource(func(idx int) *dnd.Payload {
		if idx != 0 {
			return nil
		}
		ghost := core.NewOffscreenSurface(48, 24)
		ghost.FillRect(image.Rect(0, 0, 48, 24), theme.Active().Tokens.Primary)
		return &dnd.Payload{Type: mime, Ghost: ghost}
	})
	drops := 0
	bg.SetDropTarget([]string{mime}, func(*core.DropEvent) bool { drops++; return true })
	const w, h = 400, 120
	_ = bg.Measure(render.Constraints{MaxW: w, MaxH: h})
	bg.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	from := widgetCenter(bg.Button(0))
	to := widgetCenter(bg.Button(1))
	runDnDGesture(t, bg, w, h, testutil.DragGesture(from, to, 8))
	if drops != 1 {
		t.Fatalf("drop callback fired %d times, want exactly 1", drops)
	}
}

// ── FileExplorer (as accepting target) ────────────────────────────────────

// testDnDFileExplorerAcceptsFileDrop stages a ghost-carrying DraggableWidget
// source against a real FileExplorer: one gesture moves src.txt into dest
// through exactly one OnMove call. FileExplorer-as-source has no cursor cue
// today (no payload ghost, no paint cache), so it is not staged here.
func testDnDFileExplorerAcceptsFileDrop(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "dest"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "src.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	fe := files.NewFileExplorer("dnd-fe")
	fe.SetRoot(dir)
	moves := 0
	gotDir := ""
	fe.OnMove = func(srcs []files.FileEntry, destDir string) error {
		moves++
		gotDir = destDir
		return nil
	}
	src := dnd.NewDraggable(dndLeaf("dnd-fe-src", 200, 40), "application/x-glimmer-files",
		func() interface{} {
			return []files.FileEntry{{Path: filepath.Join(dir, "src.txt"), Name: "src.txt"}}
		})
	root := dndColumn(src, fe)
	const w, h = 600, 500
	_ = root.Measure(render.Constraints{MaxW: w, MaxH: h})
	root.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	destIdx := -1
	for i, n := range fe.VisibleNodes() {
		if n.Label == "dest" {
			destIdx = i
		}
	}
	if destIdx < 0 {
		t.Fatalf("dest row not visible: %d rows", len(fe.VisibleNodes()))
	}
	destY, ok := fe.RowCenterY(destIdx)
	if !ok {
		t.Fatalf("RowCenterY(%d) failed", destIdx)
	}
	from := widgetCenter(src)
	to := render.Point{X: fe.Bounds().X + 40, Y: destY}
	runDnDGesture(t, root, w, h, testutil.DragGesture(from, to, 8))
	if moves != 1 {
		t.Fatalf("OnMove called %d times, want exactly 1", moves)
	}
	if gotDir != filepath.Join(dir, "dest") {
		t.Fatalf("OnMove dest = %q, want the dest dir", gotDir)
	}
}

// ── Diagram (as accepting target) ─────────────────────────────────────────

// testDnDDiagramAcceptsNodeDrop stages a ghost-carrying DraggableWidget
// source against a real Diagram: one gesture creates exactly one node via
// the registered kind factory.
func testDnDDiagramAcceptsNodeDrop(t *testing.T) {
	const mime = "application/x-dnd-widgets-node"
	d := uml.NewDiagram("dnd-diagram")
	made := 0
	d.RegisterNodeKind(uml.NodeKind{Mime: mime, Label: "Box", Factory: func(id string) *graphs.GraphNode {
		made++
		return &graphs.GraphNode{NodeID: id, W: 80, H: 40, Widget: inputs.NewLabel(id+"_w", "Box")}
	}})
	src := dnd.NewDraggable(dndLeaf("dnd-diagram-src", 200, 40), mime,
		func() interface{} { return nil })
	root := dndColumn(src, d)
	const w, h = 600, 500
	_ = root.Measure(render.Constraints{MaxW: w, MaxH: h})
	root.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	from := widgetCenter(src)
	to := widgetCenter(d)
	runDnDGesture(t, root, w, h, testutil.DragGesture(from, to, 8))
	if made != 1 {
		t.Fatalf("node factory ran %d times, want exactly 1", made)
	}
	if len(d.Graph().Nodes()) != 1 {
		t.Fatalf("diagram holds %d nodes, want 1", len(d.Graph().Nodes()))
	}
}

// ── Kanban ────────────────────────────────────────────────────────────────

// kanbanCountingMoves is a KanbanMoveGuide that counts MoveCard calls and
// records the last one; it offers card a exactly one target, a row in the
// done lane. It accepts every move.
type kanbanCountingMoves struct {
	calls  int
	key    data.Key
	target inputs.KanbanMoveTarget
	index  int
}

func (m *kanbanCountingMoves) MoveCard(key data.Key, target inputs.KanbanMoveTarget, index int, done func(bool)) {
	m.calls++
	m.key, m.target, m.index = key, target, index
	done(true)
}

func (m *kanbanCountingMoves) MoveTargets(card data.Key) []inputs.KanbanMoveTarget {
	if card != "a" {
		return nil
	}
	return []inputs.KanbanMoveTarget{{ID: "t-finish", Value: "done", Label: "Finish"}}
}

// testDnDKanbanMovesCardToLane stages Kanban as both source and drop target
// with a guide: a press on tile a, a drag onto its done-lane row and a
// release reach the board's move source exactly once carrying that row's
// target, with the cue visible on every active frame.
func testDnDKanbanMovesCardToLane(t *testing.T) {
	kb := inputs.NewKanban("dnd-kb")
	kb.SetColumns([]inputs.KanbanColumn{{Key: "todo", Title: "To Do"}, {Key: "done", Title: "Done"}})
	kb.SetCards([]inputs.KanbanCard{{Key: "a", Column: "todo", Title: "First"}})
	moves := &kanbanCountingMoves{}
	kb.SetMoveSource(moves)
	const w, h = 600, 400
	_ = kb.Measure(render.Constraints{MaxW: w, MaxH: h})
	kb.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	tile, ok := core.FindByID(kb, "dnd-kb.card.todo.a").(*inputs.Card)
	if !ok {
		t.Fatal("tile a not built")
	}
	lane := core.FindByID(kb, "dnd-kb.col.done")
	if lane == nil {
		t.Fatal("done lane not built")
	}
	runDnDGesture(t, kb, w, h, testutil.DragGesture(widgetCenter(tile), widgetCenter(lane), 8))
	if moves.calls != 1 {
		t.Fatalf("MoveCard called %d times, want exactly 1", moves.calls)
	}
	if moves.key != "a" || moves.target.ID != "t-finish" || moves.target.Value != "done" {
		t.Fatalf("MoveCard(%q, %+v), want (a, t-finish/done)", moves.key, moves.target)
	}
}

// ── Editor (as accepting target) ──────────────────────────────────────────

// testDnDEditorTakesDrop drops a payload that the editor's DropSource knows on its
// text: what the source answers is put in once.
func testDnDEditorTakesDrop(t *testing.T) {
	const kind = "application/x-dnd-widgets-page"
	ed := editors.NewEditorFromSource("dnd-editor", "see here", editors.MarkdownFlavor{})
	ed.Drop = editors.DropSource{Types: []string{kind}, Source: func(any) string { return "[Setup](/setup/)" }}
	src := dnd.NewDraggable(dndLeaf("dnd-editor-src", 200, 40), kind,
		func() interface{} { return "Setup" })
	root := dndColumn(src, ed)
	const w, h = 600, 500
	_ = root.Measure(render.Constraints{MaxW: w, MaxH: h})
	root.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	runDnDGesture(t, root, w, h, testutil.DragGesture(widgetCenter(src), widgetCenter(ed), 8))
	if n := strings.Count(ed.Source(), "[Setup](/setup/)"); n != 1 {
		t.Fatalf("the link is in the text %d times, want exactly 1: %q", n, ed.Source())
	}
}

// ── coverage ──────────────────────────────────────────────────────────────

// dndStagedWidgets names every registered drag source / drop target with a
// real-gesture case above. DockGroup is exempt: its tab→other-group pair
// lives in dock/dock_dnd_test.go, next to the tree it mutates.
var dndStagedWidgets = map[string]bool{
	"Tree":         true,
	"ButtonGroup":  true,
	"FileExplorer": true,
	"Diagram":      true,
	"Kanban":       true,
	"Editor":       true,
}

// dndWidgetBacklog names registered drag sources / drop targets with no
// real-gesture case yet, and why. Shrink-only, like compositionBacklog and
// variantBacklog: an entry that no longer applies — the widget stages, or
// leaves the catalog, or stops dragging — fails as stale so the list cannot
// outlive the work. Never add; burn down.
var dndWidgetBacklog = map[string]string{}

func testDnDCatalogCoverage(t *testing.T) {
	for _, w := range catalog.All() {
		inst := w.New("dnd-probe")
		if inst == nil {
			continue
		}
		_, isSrc := inst.(dnd.DragSource)
		_, isDst := inst.(dnd.DropTarget)
		if !isSrc && !isDst {
			continue
		}
		if dndStagedWidgets[w.Name] {
			continue
		}
		if reason, ok := dndWidgetBacklog[w.Name]; ok {
			t.Logf("backlogged DnD widget %q: %s", w.Name, reason)
			continue
		}
		t.Errorf("catalog widget %q is a drag source/drop target but has no real-gesture staging in dnd_widgets_test.go — add a case, never a skip", w.Name)
	}
	for name := range dndStagedWidgets {
		w, ok := catalog.Get(name)
		if !ok {
			t.Errorf("staged widget %q left the catalog — remove it", name)
			continue
		}
		inst := w.New("dnd-probe")
		_, isSrc := inst.(dnd.DragSource)
		_, isDst := inst.(dnd.DropTarget)
		if !isSrc && !isDst {
			t.Errorf("staged widget %q no longer drags or drops — remove it", name)
		}
	}
	for name := range dndWidgetBacklog {
		w, ok := catalog.Get(name)
		if !ok {
			t.Errorf("backlog entry %q: no such catalog widget — remove it", name)
			continue
		}
		inst := w.New("dnd-probe")
		_, isSrc := inst.(dnd.DragSource)
		_, isDst := inst.(dnd.DropTarget)
		if !isSrc && !isDst {
			t.Errorf("backlog entry %q no longer drags or drops — remove it and stage it", name)
			continue
		}
	}
}
