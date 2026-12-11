package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/render"

	"github.com/hajimehoshi/ebiten/v2"
)

// reorderTree builds a laid-out flat reorderable tree with the given labels.
func reorderTree(mode RowReorderMode, labels ...string) *Tree {
	tt := rrFlatTree(labels...)
	tt.RowReorder = mode
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 600})
	return tt
}

// gutterPt returns a point in the drag-handle gutter at the vertical middle
// of visible row.
func gutterPt(tt *Tree, row int) render.Point {
	return render.Point{X: tt.Bounds().X + 4, Y: tt.bodyTop() + tt.rowYOf(row) + tt.rowHOf(row)/2}
}

func TestRowDrag_HandlePressStashesNode(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B", "C")
	b := tt.Root().Children[1]
	ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: gutterPt(tt, 1)}
	tt.OnMouseDown(ev)
	if tt.pressHandleNode != b {
		t.Fatalf("handle press did not stash row B")
	}
	if !ev.Handled {
		t.Fatalf("handle press should mark the event handled (no row select)")
	}
	if len(tt.selected) != 0 {
		t.Fatalf("handle press must not select the row")
	}
}

// bodyPt returns a point in the row's body (past the handle gutter) at the
// vertical middle of visible row.
func bodyPt(tt *Tree, row int) render.Point {
	return render.Point{X: tt.Bounds().X + tt.rowHandleGutter() + 20, Y: tt.bodyTop() + tt.rowYOf(row) + tt.rowHOf(row)/2}
}

// TestRowDrag_DragAlwaysArmsFromBody: with RowDragAlways, a press on the row
// body (not the narrow handle gutter) arms the drag AND still selects the row.
func TestRowDrag_DragAlwaysArmsFromBody(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B", "C")
	tt.RowDragAlways = true
	b := tt.Root().Children[1]
	ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: bodyPt(tt, 1)}
	tt.OnMouseDown(ev)
	if tt.pressHandleNode != b {
		t.Fatalf("RowDragAlways body press did not arm the drag on row B")
	}
	if !tt.selected[b] {
		t.Errorf("a body press should still select (a click that may become a drag)")
	}
	if p := tt.StartDrag(render.Point{}); p == nil {
		t.Errorf("StartDrag after a body press should produce a payload")
	}
}

// TestRowDrag_BodyPressNoDragByDefault: without RowDragAlways, a body press
// selects but does not arm a drag — only the handle gutter does.
func TestRowDrag_BodyPressNoDragByDefault(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B")
	ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: bodyPt(tt, 0)}
	tt.OnMouseDown(ev)
	if tt.pressHandleNode != nil {
		t.Fatalf("default tree must not arm a drag from a body press")
	}
}

func TestRowDrag_HandleGutterHiddenWhenOff(t *testing.T) {
	tt := rrFlatTree("A", "B")
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	if tt.rowHandleGutter() != 0 {
		t.Fatalf("gutter reserved with RowReorder off")
	}
	// A press in the leading area is a normal row interaction, not a handle.
	if _, ok := tt.rowHandleAt(render.Point{X: 2, Y: tt.bodyTop() + 5}); ok {
		t.Fatalf("rowHandleAt reported a handle with reordering off")
	}
}

func TestRowDrag_StartDragBuiltinPayload(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B", "C")
	tt.pressHandleNode = tt.Root().Children[0]
	p := tt.StartDrag(render.Point{})
	if p == nil || p.Type != TreeRowPayloadType {
		t.Fatalf("StartDrag payload = %+v, want type %s", p, TreeRowPayloadType)
	}
	drag, ok := p.Data.(TreeRowDrag)
	if !ok || drag.Source != tt || len(drag.Nodes) != 1 || drag.Nodes[0] != tt.Root().Children[0] {
		t.Fatalf("StartDrag Data = %+v, want TreeRowDrag{tt,[A]}", p.Data)
	}
	if tt.pressHandleNode != nil {
		t.Fatalf("StartDrag should consume the stashed node")
	}
}

func TestRowDrag_StartDragConsumerPayload(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B")
	tt.RowPayload = func(nodes []*TreeNode) *dnd.Payload {
		return &dnd.Payload{Type: "application/x-foo", Data: len(nodes)}
	}
	tt.pressHandleNode = tt.Root().Children[0]
	p := tt.StartDrag(render.Point{})
	if p == nil || p.Type != "application/x-foo" || p.Data.(int) != 1 {
		t.Fatalf("consumer RowPayload not used: %+v", p)
	}
}

func TestRowDrag_FullGestureViaController(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B", "C", "D")
	a := tt.Root().Children[0]

	// Simulate the dispatcher: the Tree's own OnMouseDown stashes the row,
	// and the drag layer arms the Tree as the source.
	press := gutterPt(tt, 0)
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: press})
	if tt.pressHandleNode != a {
		t.Fatalf("stash failed")
	}

	c := dnd.NewController()
	c.OnMouseDown(tt, press)
	// Move to the lower half of row 2 (after C), well past the drag threshold.
	drop := render.Point{X: tt.Bounds().X + 4, Y: tt.bodyTop() + tt.rowYOf(2) + tt.rowHOf(2) - 3}
	c.OnMouseMove(tt, drop, time.Now())
	if !c.Active() {
		t.Fatalf("drag did not become active after crossing threshold")
	}
	c.OnMouseUp(drop, time.Now())

	if got := childLabels(tt.Root()); got != "B,C,A,D" {
		t.Fatalf("after drag A→after C: got %q, want B,C,A,D", got)
	}
}

func TestRowDrag_OverRejectsCycle(t *testing.T) {
	tt := rrFlatTree("A", "B")
	tt.RowReorder = RowReorderHierarchical
	a := tt.Root().Children[0]
	x := &TreeNode{Label: "X"}
	a.AppendChild(x)
	a.Expanded = true
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 600})

	// visible == [A, X, B]; hover the middle of X (an into band) while
	// dragging A — a cycle, which must be rejected.
	xRow := -1
	for i, n := range tt.VisibleNodes() {
		if n == x {
			xRow = i
		}
	}
	if xRow < 0 {
		t.Fatal("X not visible")
	}
	ev := &core.DragEvent{
		PayloadType: TreeRowPayloadType,
		Payload:     TreeRowDrag{Source: tt, Nodes: []*TreeNode{a}},
		Pos:         gutterPt(tt, xRow),
	}
	tt.OnDragOver(ev)
	if ev.Accept {
		t.Fatalf("dropping A into its own descendant X must be rejected")
	}
	if tt.dropTargetRow != -1 {
		t.Fatalf("rejected drop should not arm an indicator")
	}
}

func TestRowDrop_ForeignPayloadCallsHandler(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B", "C")
	tt.AcceptedRowTypes = []string{"application/x-foo"}
	var got RowDropEvent
	called := false
	tt.SubscribeRowDrop(func(ev *RowDropEvent) { got, called = *ev, true; ev.Accepted = true })

	// AcceptedTypes must now advertise the foreign type.
	if !containsStr(tt.AcceptedTypes(), "application/x-foo") {
		t.Fatalf("AcceptedTypes did not advertise the foreign type")
	}
	ev := &core.DropEvent{
		PayloadType: "application/x-foo",
		Payload:     "hi",
		Pos:         gutterPt(tt, 1),
	}
	if !tt.OnDrop(ev) {
		t.Fatalf("OnDrop returned false for a handled foreign payload")
	}
	if !called || got.Target != tt.Root().Children[1] || got.Payload.(string) != "hi" {
		t.Fatalf("OnRowDrop got %+v, want Target=B Payload=hi", got)
	}
}

func TestRowDrag_AcceptedTypesGating(t *testing.T) {
	tt := rrFlatTree("A")
	// Off: advertises nothing.
	if len(tt.AcceptedTypes()) != 0 {
		t.Fatalf("AcceptedTypes non-empty with reordering off")
	}
	// On: advertises the built-in type.
	tt.RowReorder = RowReorderFlat
	if !containsStr(tt.AcceptedTypes(), TreeRowPayloadType) {
		t.Fatalf("AcceptedTypes missing the built-in type when on")
	}
	// Foreign types only when a handler is wired (no phantom target).
	tt.AcceptedRowTypes = []string{"application/x-foo"}
	if containsStr(tt.AcceptedTypes(), "application/x-foo") {
		t.Fatalf("advertised a foreign type with no OnRowDrop handler")
	}
	tt.SubscribeRowDrop(func(*RowDropEvent) {})
	if !containsStr(tt.AcceptedTypes(), "application/x-foo") {
		t.Fatalf("did not advertise the foreign type once OnRowDrop is set")
	}
}

func TestRowDrag_KeyboardAltMove(t *testing.T) {
	tt := reorderTree(RowReorderFlat, "A", "B", "C", "D")
	tt.selectIndex(1) // B
	// Alt+Down moves B down one slot.
	tt.handleKey(&core.KeyEvent{Key: core.KeyArrowDown, Modifiers: core.ModAlt})
	if got := childLabels(tt.Root()); got != "A,C,B,D" {
		t.Fatalf("alt+down: got %q, want A,C,B,D", got)
	}
	// Selection follows the moved row; Alt+Up returns it.
	tt.handleKey(&core.KeyEvent{Key: core.KeyArrowUp, Modifiers: core.ModAlt})
	if got := childLabels(tt.Root()); got != "A,B,C,D" {
		t.Fatalf("alt+up: got %q, want A,B,C,D", got)
	}
	// Alt move is inert when reordering is off (plain selection nav instead).
	off := rrFlatTree("A", "B")
	off.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	off.selectIndex(0)
	off.handleKey(&core.KeyEvent{Key: core.KeyArrowDown, Modifiers: core.ModAlt})
	if got := childLabels(off.Root()); got != "A,B" {
		t.Fatalf("alt+down with reorder off should not move rows: got %q", got)
	}
}

func TestRowDrag_DrawChromeSmoke(t *testing.T) {
	tt := reorderTree(RowReorderHierarchical, "A", "B", "C")
	tt.hot = tt.Root().Children[1] // hover-revealed handle glyph
	img := ebiten.NewImage(300, 600)
	// Every indicator zone must paint without panicking.
	for _, z := range []RowDropZone{RowDropBefore, RowDropInto, RowDropAfter} {
		tt.dropTargetRow = 1
		tt.dropZone = z
		tt.Draw(gpu.NewEbitenSurface(img))
	}
	// No active drop: handle glyph only.
	tt.dropTargetRow = -1
	tt.Draw(gpu.NewEbitenSurface(img))
}

func containsStr(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}
