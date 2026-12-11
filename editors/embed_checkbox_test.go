package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestCheckboxTaskList_ParseAndSerialize covers GFM task lists in the
// nested model: "- [ ] / - [x]" parse to one ListNode of ListItemNodes
// carrying a "task" attr (unchecked / checked), and round-trip exactly.
// (The standalone CheckboxEmbedRenderer remains for the toolbar's
// Insert-Checkbox affordance; parsing produces task items, not embeds.)
func TestCheckboxTaskList_ParseAndSerialize(t *testing.T) {
	src := "- [ ] unchecked\n- [x] checked"
	f := MarkdownFlavor{}
	doc := f.Parse(src)

	children := doc.Children()
	if len(children) != 1 {
		t.Fatalf("expected one ListNode block, got %d", len(children))
	}
	list, ok := children[0].(*ListNode)
	if !ok {
		t.Fatalf("expected *ListNode, got %T", children[0])
	}
	items := list.Children()
	if len(items) != 2 {
		t.Fatalf("expected 2 task items, got %d", len(items))
	}
	if got := items[0].(*ListItemNode).Task(); got != "unchecked" {
		t.Errorf("item 0 task = %q, want unchecked", got)
	}
	if got := items[1].(*ListItemNode).Task(); got != "checked" {
		t.Errorf("item 1 task = %q, want checked", got)
	}

	if serialized := f.Serialize(doc); serialized != src {
		t.Errorf("serialization mismatch:\nexpected: %q\ngot:      %q", src, serialized)
	}
}

func TestCheckboxEmbedRenderer_Toggle(t *testing.T) {
	cbr := NewCheckboxEmbedRenderer()
	if cbr.checked {
		t.Error("new checkbox should be unchecked")
	}

	// Simulate toggle via OnToggle callback
	var toggled bool
	cbr.OnToggle = func(v bool) {
		toggled = v
	}
	cbr.OnToggle(!cbr.checked)

	if !toggled {
		t.Error("toggle should have fired with true")
	}
}

func TestCheckboxEmbedRenderer_Measure(t *testing.T) {
	cbr := NewCheckboxEmbedRenderer()
	sz := cbr.Measure()
	if sz.W != checkboxEmbedW {
		t.Errorf("width mismatch: expected %d, got %d", checkboxEmbedW, sz.W)
	}
}

func TestCheckboxEmbedRenderer_Kind(t *testing.T) {
	cbr := NewCheckboxEmbedRenderer()
	if cbr.Kind() != "checkbox" {
		t.Errorf("kind mismatch: expected 'checkbox', got %q", cbr.Kind())
	}
}

// TestPaintCheckboxIndicator_BoxNotCircle pins the task-list/inline
// checkbox shape: a fixed 2px corner like the standalone Checkbox cell.
// The Soft role (fixed 8px, clamped to half the 12px box) painted a 6px
// radius — a circle, i.e. the radio shape — instead of a checkbox.
func TestPaintCheckboxIndicator_BoxNotCircle(t *testing.T) {
	if checkboxIndicatorRadius != 2 {
		t.Errorf("indicator radius = %d, want 2 (Soft clamps to a circle at 12px)", checkboxIndicatorRadius)
	}
	// Smoke both states onto CPU surfaces: must paint without panicking.
	for _, checked := range []bool{false, true} {
		s := canvas.NewCPUSurface(32, 32)
		paintCheckboxIndicator(s, render.Rect{X: 10, Y: 10, W: checkboxBoxSize, H: checkboxBoxSize}, checked)
	}
}

// firstTextLeaf returns the first TextRunNode child of block, or nil.
func firstTextLeaf(block Node) *TextRunNode {
	for _, ch := range block.Children() {
		if tr, ok := ch.(*TextRunNode); ok {
			return tr
		}
	}
	return nil
}

func TestCheckbox_EnterContinuesChecklist(t *testing.T) {
	e := NewEditorFromSource("e", "- [ ] task", MarkdownFlavor{})
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	// One ListNode with one unchecked task item.
	list, ok := e.Doc.Children()[0].(*ListNode)
	if !ok {
		t.Fatalf("expected ListNode, got %T", e.Doc.Children()[0])
	}
	textRun := firstTextLeaf(list.Children()[0].Children()[0])
	if textRun == nil {
		t.Fatal("task item paragraph has no text run")
	}
	// Caret at end of "task"; Enter continues the checklist with a fresh
	// unchecked item.
	end := textRun.RuneCount()
	e.Selection = Range{
		Anchor: Position{NodeID: textRun.NodeID(), Offset: end},
		Focus:  Position{NodeID: textRun.NodeID(), Offset: end},
	}
	li, item, idx, _ := e.listItemContext(e.Selection.Focus)
	if li == nil {
		t.Fatal("caret not recognised as inside a list item")
	}
	e.splitListItem(li, item, idx, e.Selection.Focus)

	if got := e.Source(); got != "- [ ] task\n- [ ] " {
		t.Errorf("after Enter source = %q, want %q", got, "- [ ] task\n- [ ] ")
	}
	if n := len(list.Children()); n != 2 {
		t.Fatalf("list should have 2 items after Enter, got %d", n)
	}
	if got := list.Children()[1].(*ListItemNode).Task(); got != "unchecked" {
		t.Errorf("continued item task = %q, want unchecked", got)
	}
}

// TestInsertCheckboxBlock_IsTaskItemAndExitsWhenEmpty guards the toolbar
// Checkbox affordance: it must produce a task LIST ITEM (not a standalone
// embed), so the empty-item-Enter-exit gesture works the same as for
// bullet / ordered lists. This is the regression the unified list model
// fixed — toolbar checkboxes used to be flat embed paragraphs that the
// list-exit logic never saw.
func TestInsertCheckboxBlock_IsTaskItemAndExitsWhenEmpty(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true

	// Toolbar Checkbox → the empty block becomes an unchecked task item.
	e.InsertCheckboxBlock()
	if got := e.Source(); got != "- [ ] " {
		t.Fatalf("after InsertCheckboxBlock, Source = %q, want %q", got, "- [ ] ")
	}
	if _, item, _, _ := e.listItemContext(e.Selection.Focus); item == nil || item.Task() != "unchecked" {
		t.Fatalf("InsertCheckboxBlock should make a task list item")
	}

	// Enter on the empty checkbox item exits the list (the reported bug).
	e.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if got := e.Source(); got != "" {
		t.Fatalf("Enter on empty checkbox should exit the list; Source = %q", got)
	}
}
