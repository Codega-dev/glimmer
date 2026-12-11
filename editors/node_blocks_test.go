package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// blockTestCtx is a minimal proportional RenderCtx for measuring the new
// block nodes — wide enough that nested-list indent never clamps to the
// floor.
func blockTestCtx() *RenderCtx {
	return &RenderCtx{MaxW: 600, Flavor: MarkdownFlavor{}}
}

func TestCodeBlockNode_Basics(t *testing.T) {
	cb := NewCodeBlockNode("line one\nline two", "go")
	if cb.Type() != "code_block" {
		t.Errorf("Type = %q, want code_block", cb.Type())
	}
	if cb.Info() != "go" {
		t.Errorf("Info = %q, want go", cb.Info())
	}
	if cb.CodeText() != "line one\nline two" {
		t.Errorf("CodeText = %q", cb.CodeText())
	}
	// The code lives in a single child TextRunNode so the caret model sees
	// it through LeavesInOrder — the whole point of the single-run design.
	leaves := LeavesInOrder(cb)
	if len(leaves) != 1 {
		t.Fatalf("expected 1 leaf under a code block, got %d", len(leaves))
	}
	if leaves[0].Text() != "line one\nline two" {
		t.Errorf("leaf text = %q", leaves[0].Text())
	}
	// Two lines → height strictly greater than a one-line block, and
	// padding makes width exceed the bare text width.
	two := cb.Measure(render.Constraints{MaxW: 600}, blockTestCtx())
	one := NewCodeBlockNode("x", "").Measure(render.Constraints{MaxW: 600}, blockTestCtx())
	if two.H <= one.H {
		t.Errorf("two-line block (H=%d) should be taller than one-line (H=%d)", two.H, one.H)
	}
	if two.W <= render.MeasureTextWidth("line one") {
		t.Errorf("width %d should exceed bare text width (padding)", two.W)
	}
}

func TestCodeBlockNode_CloneRoundTrip(t *testing.T) {
	cb := NewCodeBlockNode("code", "rust")
	cl := cb.Clone().(*CodeBlockNode)
	if cl.NodeID() != cb.NodeID() {
		t.Errorf("Clone must preserve NodeID: %s vs %s", cl.NodeID(), cb.NodeID())
	}
	if cl.Info() != "rust" || cl.CodeText() != "code" {
		t.Errorf("Clone lost content: info=%q text=%q", cl.Info(), cl.CodeText())
	}
	fresh := cb.CloneFresh().(*CodeBlockNode)
	if fresh.NodeID() == cb.NodeID() {
		t.Error("CloneFresh must mint a new NodeID")
	}
	if fresh.CodeText() != "code" {
		t.Errorf("CloneFresh lost text: %q", fresh.CodeText())
	}
	// Child run must also be deep-copied, not shared.
	if LeavesInOrder(fresh)[0].NodeID() == LeavesInOrder(cb)[0].NodeID() {
		t.Error("CloneFresh should give the child run a fresh ID too")
	}
}

func TestListNode_DefaultsAndAccessors(t *testing.T) {
	ul := NewListNode(false)
	if ul.Ordered() {
		t.Error("NewListNode(false) should be a bullet list")
	}
	if ul.Start() != 1 {
		t.Errorf("default Start = %d, want 1", ul.Start())
	}
	if !ul.Tight() {
		t.Error("default Tight should be true")
	}
	ol := NewListNode(true)
	if !ol.Ordered() {
		t.Error("NewListNode(true) should be ordered")
	}
	ol.SetAttr("start", 5)
	if ol.Start() != 5 {
		t.Errorf("Start after override = %d, want 5", ol.Start())
	}
}

func TestListNode_OrderedMarkersCountFromStart(t *testing.T) {
	ol := NewListNode(true)
	ol.SetAttr("start", 3)
	for i := 0; i < 3; i++ {
		it := NewListItemNode()
		it.AppendChild(NewParagraphNode())
		ol.AppendChild(it)
	}
	// Markers are derived (Start + index), not stored — so insert/remove
	// renumbers automatically. Verify the derived sequence.
	want := []string{"3.", "4.", "5."}
	for i, ch := range ol.Children() {
		if got := ol.markerFor(i, ch); got != want[i] {
			t.Errorf("item %d marker = %q, want %q", i, got, want[i])
		}
	}
}

func TestListNode_TaskMarkers(t *testing.T) {
	ul := NewListNode(false)
	checked := NewListItemNode()
	checked.SetAttr("task", "checked")
	checked.AppendChild(NewParagraphNode())
	unchecked := NewListItemNode()
	unchecked.SetAttr("task", "unchecked")
	unchecked.AppendChild(NewParagraphNode())
	ul.AppendChild(checked)
	ul.AppendChild(unchecked)
	// Task state is read off the item; the checkbox indicator is painted
	// directly (see ListNode.Paint), so markerFor no longer emits a glyph —
	// the bundled faces don't carry U+2610/U+2611. markerFor falls through to
	// the bullet for task items, which Paint suppresses in favour of the box.
	if checked.Task() != "checked" || unchecked.Task() != "unchecked" {
		t.Fatalf("task state: got %q / %q", checked.Task(), unchecked.Task())
	}
	for i, ch := range ul.Children() {
		if got := ul.markerFor(i, ch); got == "☑" || got == "☐" {
			t.Errorf("item %d still returns a ballot-box glyph %q; should be painted as an indicator", i, got)
		}
	}
}

func TestListItemNode_Basics(t *testing.T) {
	it := NewListItemNode()
	if it.Type() != "list_item" {
		t.Errorf("Type = %q", it.Type())
	}
	if it.Task() != "" {
		t.Errorf("plain item Task = %q, want empty", it.Task())
	}
	it.SetAttr("task", "checked")
	if it.Task() != "checked" {
		t.Errorf("Task = %q", it.Task())
	}
}

// TestNestedList_CaretTraversalAndMeasure builds a 2-level list and
// checks (a) all text leaves are reachable in document order — proving
// caret movement works through the nested containers with no special
// casing — and (b) the nested list measures wider-indented than a flat
// one-item list.
func TestNestedList_CaretTraversalAndMeasure(t *testing.T) {
	// - outer
	//   - inner
	inner := NewListNode(false)
	innerItem := NewListItemNode()
	innerPara := NewParagraphNode()
	innerPara.AppendChild(NewTextRunNode("inner"))
	innerItem.AppendChild(innerPara)
	inner.AppendChild(innerItem)

	outer := NewListNode(false)
	outerItem := NewListItemNode()
	outerPara := NewParagraphNode()
	outerPara.AppendChild(NewTextRunNode("outer"))
	outerItem.AppendChild(outerPara)
	outerItem.AppendChild(inner) // nested list is a sibling block in the item
	outer.AppendChild(outerItem)

	leaves := LeavesInOrder(outer)
	if len(leaves) != 2 {
		t.Fatalf("expected 2 text leaves in the nested list, got %d", len(leaves))
	}
	if leaves[0].Text() != "outer" || leaves[1].Text() != "inner" {
		t.Errorf("leaf order = [%q,%q], want [outer,inner]", leaves[0].Text(), leaves[1].Text())
	}

	// Caret round-trips across the nesting boundary: from end of "outer"
	// NextPosition should land at start of "inner".
	doc := NewDocNode()
	doc.AppendChild(outer)
	endOuter := Position{NodeID: leaves[0].NodeID(), Offset: leaves[0].RuneCount()}
	next := NextPosition(doc, endOuter)
	if next.NodeID != leaves[1].NodeID() || next.Offset != 0 {
		t.Errorf("NextPosition across nesting = {%s,%d}, want start of inner leaf",
			next.NodeID, next.Offset)
	}

	// BlockOf for a caret in the inner paragraph resolves to that
	// paragraph (nearest block), not the list — so edits target the line.
	if b := BlockOf(doc, leaves[1].NodeID()); b.NodeID() != innerPara.NodeID() {
		t.Errorf("BlockOf(inner leaf) = %s, want inner paragraph %s", b.NodeID(), innerPara.NodeID())
	}

	// Indent: the nested list measures with extra width from its indent
	// step vs the bare inner text.
	mctx := blockTestCtx()
	sz := outer.Measure(render.Constraints{MaxW: 600}, mctx)
	if sz.W <= render.MeasureTextWidth("inner") {
		t.Errorf("nested list width %d should exceed bare inner text (two indent steps)", sz.W)
	}
}

func TestListNode_CloneDeepCopies(t *testing.T) {
	ul := NewListNode(true)
	it := NewListItemNode()
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("x"))
	it.AppendChild(p)
	ul.AppendChild(it)

	fresh := ul.CloneFresh().(*ListNode)
	if fresh.NodeID() == ul.NodeID() {
		t.Error("CloneFresh must mint a new list ID")
	}
	if len(fresh.Children()) != 1 {
		t.Fatalf("clone lost the item")
	}
	origLeaf := LeavesInOrder(ul)[0]
	freshLeaf := LeavesInOrder(fresh)[0]
	if origLeaf.NodeID() == freshLeaf.NodeID() {
		t.Error("CloneFresh must deep-copy nested leaves with fresh IDs")
	}
	if freshLeaf.Text() != "x" {
		t.Errorf("clone leaf text = %q", freshLeaf.Text())
	}
	// Ordered flag survives the clone (Attrs deep-copied).
	if !fresh.Ordered() {
		t.Error("CloneFresh lost the ordered flag")
	}
}
