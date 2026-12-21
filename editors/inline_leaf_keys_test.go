package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

func newInlineLeafEditor(t *testing.T, blocks ...Node) *Editor {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	e := NewEditor("e", MarkdownFlavor{})
	t.Cleanup(e.Close)
	doc := NewDocNode()
	for _, b := range blocks {
		doc.AppendChild(b)
	}
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	first := FirstPosition(doc)
	e.Selection = Range{Anchor: first, Focus: first}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.MarkSaved()
	return e
}

func inlinePara(kids ...Node) *ParagraphNode {
	p := NewParagraphNode()
	for _, ch := range kids {
		p.AppendChild(ch)
	}
	return p
}

func inlineCaret(e *Editor, node Node, offset int) {
	pos := Position{NodeID: node.NodeID(), Offset: offset}
	e.Selection = Range{Anchor: pos, Focus: pos}
}

func inlineEmbed() *EmbedNode {
	return NewEmbedNode(&fakeEmbedRenderer{kind: "inline-test", size: render.Size{W: 20, H: 16}})
}

func assertInlineLeafInvariants(t *testing.T, e *Editor) {
	t.Helper()
	walkNodes(e.Doc, func(n Node) bool {
		kids := n.Children()
		for i, ch := range kids {
			if isHardBreak(ch) {
				if i == 0 || !isTextRun(kids[i-1]) {
					t.Errorf("hard break at %d in %s has no text run before", i, n.Type())
				}
				if i+1 >= len(kids) || !isTextRun(kids[i+1]) {
					t.Errorf("hard break at %d in %s has no text run after", i, n.Type())
				}
			}
			if i+1 < len(kids) &&
				isTextRun(ch) && ch.RuneCount() == 0 &&
				isTextRun(kids[i+1]) && kids[i+1].RuneCount() == 0 {
				t.Errorf("adjacent empty text runs at %d,%d in %s", i, i+1, n.Type())
			}
		}
		return true
	})
}

func TestBackspaceAtRunStartDeletesPreviousRune(t *testing.T) {
	bold := NewTextRunNode("ab")
	bold.SetAttr("bold", true)
	plain := NewTextRunNode("cd")
	p := inlinePara(bold, plain)
	e := newInlineLeafEditor(t, p)
	inlineCaret(e, plain, 0)

	pressKey(e, core.KeyBackspace, 0)

	if got := bold.Text(); got != "a" {
		t.Errorf("bold run text = %q, want %q", got, "a")
	}
	if v, _ := bold.Attr("bold").(bool); !v {
		t.Error("bold run lost its bold mark")
	}
	if got := plain.Text(); got != "cd" {
		t.Errorf("plain run text = %q, want %q", got, "cd")
	}
	if v, _ := plain.Attr("bold").(bool); v {
		t.Error("plain run gained the bold mark")
	}
	if len(p.Children()) != 2 {
		t.Fatalf("paragraph has %d children, want 2 runs", len(p.Children()))
	}
	if e.Selection.Focus.NodeID != bold.NodeID() || e.Selection.Focus.Offset != 1 {
		t.Errorf("caret = %+v, want end of bold run", e.Selection.Focus)
	}
	assertInlineLeafInvariants(t, e)
}

func TestDeleteAtRunEndDeletesNextRune(t *testing.T) {
	first := NewTextRunNode("ab")
	second := NewTextRunNode("cd")
	second.SetAttr("bold", true)
	p := inlinePara(first, second)
	e := newInlineLeafEditor(t, p)
	inlineCaret(e, first, 2)

	pressKey(e, core.KeyDelete, 0)

	if got := first.Text(); got != "ab" {
		t.Errorf("first run text = %q, want %q", got, "ab")
	}
	if got := second.Text(); got != "d" {
		t.Errorf("second run text = %q, want %q", got, "d")
	}
	if v, _ := second.Attr("bold").(bool); !v {
		t.Error("second run lost its bold mark")
	}
	if len(p.Children()) != 2 {
		t.Fatalf("paragraph has %d children, want 2 runs", len(p.Children()))
	}
	if !sameCaret(e, e.Selection.Focus, Position{NodeID: first.NodeID(), Offset: 2}) {
		t.Errorf("caret = %+v, want the boundary after the first run", e.Selection.Focus)
	}
	assertInlineLeafInvariants(t, e)
}

func TestBackspaceAfterInlineEmbedRemovesIt(t *testing.T) {
	a := NewTextRunNode("a")
	emb := inlineEmbed()
	b := NewTextRunNode("b")
	p := inlinePara(a, emb, b)
	e := newInlineLeafEditor(t, p)
	inlineCaret(e, b, 0)

	pressKey(e, core.KeyBackspace, 0)

	if FindNode(e.Doc, emb.NodeID()) != nil {
		t.Error("inline embed was not removed")
	}
	kids := p.Children()
	if len(kids) != 2 || kids[0].NodeID() != a.NodeID() || kids[1].NodeID() != b.NodeID() {
		t.Fatalf("paragraph children = %v, want the two untouched runs", kids)
	}
	if a.Text() != "a" || b.Text() != "b" {
		t.Errorf("runs = %q, %q, want %q, %q", a.Text(), b.Text(), "a", "b")
	}
	if e.Selection.Focus.NodeID != a.NodeID() || e.Selection.Focus.Offset != 1 {
		t.Errorf("caret = %+v, want end of the run before the embed", e.Selection.Focus)
	}
	assertInlineLeafInvariants(t, e)
}

func TestDeleteBeforeInlineEmbedRemovesIt(t *testing.T) {
	a := NewTextRunNode("a")
	emb := inlineEmbed()
	b := NewTextRunNode("b")
	p := inlinePara(a, emb, b)
	e := newInlineLeafEditor(t, p)
	inlineCaret(e, a, 1)

	pressKey(e, core.KeyDelete, 0)

	if FindNode(e.Doc, emb.NodeID()) != nil {
		t.Error("inline embed was not removed")
	}
	kids := p.Children()
	if len(kids) != 2 || kids[0].NodeID() != a.NodeID() || kids[1].NodeID() != b.NodeID() {
		t.Fatalf("paragraph children = %v, want the two untouched runs", kids)
	}
	if e.Selection.Focus.NodeID != a.NodeID() || e.Selection.Focus.Offset != 1 {
		t.Errorf("caret = %+v, want end of the run before the embed", e.Selection.Focus)
	}
	assertInlineLeafInvariants(t, e)
}

func TestBackspaceAfterHardBreakJoinsTheLines(t *testing.T) {
	a := NewTextRunNode("a")
	br := NewHardBreakNode()
	b := NewTextRunNode("b")
	p := inlinePara(a, br, b)
	e := newInlineLeafEditor(t, p)
	inlineCaret(e, b, 0)

	pressKey(e, core.KeyBackspace, 0)

	if FindNode(e.Doc, br.NodeID()) != nil {
		t.Error("hard break was not removed")
	}
	kids := p.Children()
	if len(kids) != 2 || kids[0].NodeID() != a.NodeID() || kids[1].NodeID() != b.NodeID() {
		t.Fatalf("paragraph children = %v, want the two runs joined on one line", kids)
	}
	if got := e.Source(); got != "ab" {
		t.Errorf("Source() = %q, want %q", got, "ab")
	}
	if e.Selection.Focus.NodeID != a.NodeID() || e.Selection.Focus.Offset != 1 {
		t.Errorf("caret = %+v, want end of the first line", e.Selection.Focus)
	}
	assertInlineLeafInvariants(t, e)
}

func TestDeleteBeforeHardBreakJoinsTheLines(t *testing.T) {
	a := NewTextRunNode("a")
	br := NewHardBreakNode()
	b := NewTextRunNode("b")
	p := inlinePara(a, br, b)
	e := newInlineLeafEditor(t, p)
	inlineCaret(e, a, 1)

	pressKey(e, core.KeyDelete, 0)

	if FindNode(e.Doc, br.NodeID()) != nil {
		t.Error("hard break was not removed")
	}
	kids := p.Children()
	if len(kids) != 2 || kids[0].NodeID() != a.NodeID() || kids[1].NodeID() != b.NodeID() {
		t.Fatalf("paragraph children = %v, want the two runs joined on one line", kids)
	}
	if got := e.Source(); got != "ab" {
		t.Errorf("Source() = %q, want %q", got, "ab")
	}
	if e.Selection.Focus.NodeID != a.NodeID() || e.Selection.Focus.Offset != 1 {
		t.Errorf("caret = %+v, want end of the first line", e.Selection.Focus)
	}
	assertInlineLeafInvariants(t, e)
}

func TestBackspaceOnEmptyLineBetweenBreaks(t *testing.T) {
	a := NewTextRunNode("a")
	br1 := NewHardBreakNode()
	empty := NewTextRunNode("")
	br2 := NewHardBreakNode()
	b := NewTextRunNode("b")
	p := inlinePara(a, br1, empty, br2, b)
	e := newInlineLeafEditor(t, p)
	inlineCaret(e, empty, 0)

	pressKey(e, core.KeyBackspace, 0)

	if FindNode(e.Doc, br1.NodeID()) != nil {
		t.Error("break before the empty line was not removed")
	}
	if FindNode(e.Doc, empty.NodeID()) != nil {
		t.Error("empty run of the removed line was left behind")
	}
	kids := p.Children()
	if len(kids) != 3 ||
		kids[0].NodeID() != a.NodeID() ||
		kids[1].NodeID() != br2.NodeID() ||
		kids[2].NodeID() != b.NodeID() {
		t.Fatalf("paragraph children = %v, want a, break, b", kids)
	}
	if got := e.Source(); got != "a\\\nb" {
		t.Errorf("Source() = %q, want %q", got, "a\\\nb")
	}
	if e.Selection.Focus.NodeID != a.NodeID() || e.Selection.Focus.Offset != 1 {
		t.Errorf("caret = %+v, want end of %q", e.Selection.Focus, "a")
	}
	assertInlineLeafInvariants(t, e)
}

func TestBackspaceAtFirstLeafStillJoinsBlocks(t *testing.T) {
	left := NewTextRunNode("first")
	right := NewTextRunNode("second")
	p1 := inlinePara(left)
	p2 := inlinePara(right)
	e := newInlineLeafEditor(t, p1, p2)
	inlineCaret(e, right, 0)

	pressKey(e, core.KeyBackspace, 0)

	blocks := e.Doc.Children()
	if len(blocks) != 1 || blocks[0].NodeID() != p1.NodeID() {
		t.Fatalf("top-level blocks = %v, want the two paragraphs joined", blocks)
	}
	if got := left.Text(); got != "firstsecond" {
		t.Errorf("joined run text = %q, want %q", got, "firstsecond")
	}
	if e.Selection.Focus.NodeID != left.NodeID() || e.Selection.Focus.Offset != 5 {
		t.Errorf("caret = %+v, want end of %q", e.Selection.Focus, "first")
	}
	assertInlineLeafInvariants(t, e)
}

func TestBackspaceInSuggestingModeRemovesBreakDirectly(t *testing.T) {
	a := NewTextRunNode("a")
	br := NewHardBreakNode()
	b := NewTextRunNode("b")
	p := inlinePara(a, br, b)
	e := newInlineLeafEditor(t, p)
	e.Suggesting = true
	inlineCaret(e, b, 0)

	pressKey(e, core.KeyBackspace, 0)

	if FindNode(e.Doc, br.NodeID()) != nil {
		t.Error("hard break was not removed in suggesting mode")
	}
	if got := e.Source(); got != "ab" {
		t.Errorf("Source() = %q, want %q", got, "ab")
	}
	for _, l := range LeavesInOrder(p) {
		if v, _ := l.Attr(suggestAttr).(string); v != "" {
			t.Errorf("leaf %q got suggestion mark %q; removing a break applies directly", l.Text(), v)
		}
	}
	if e.Selection.Focus.NodeID != a.NodeID() || e.Selection.Focus.Offset != 1 {
		t.Errorf("caret = %+v, want end of the first line", e.Selection.Focus)
	}
	assertInlineLeafInvariants(t, e)
}

func TestBoundaryEditsUndoInOneStep(t *testing.T) {
	t.Run("removing a break and its empty neighbour", func(t *testing.T) {
		a := NewTextRunNode("a")
		br1 := NewHardBreakNode()
		empty := NewTextRunNode("")
		br2 := NewHardBreakNode()
		b := NewTextRunNode("b")
		p := inlinePara(a, br1, empty, br2, b)
		e := newInlineLeafEditor(t, p)
		inlineCaret(e, empty, 0)

		pressKey(e, core.KeyBackspace, 0)
		if got := len(p.Children()); got != 3 {
			t.Fatalf("after backspace paragraph has %d children, want 3", got)
		}
		if !e.Undo() {
			t.Fatal("Undo() = false, want true")
		}
		kids := p.Children()
		if len(kids) != 5 ||
			kids[0].NodeID() != a.NodeID() ||
			kids[1].NodeID() != br1.NodeID() ||
			kids[2].NodeID() != empty.NodeID() ||
			kids[3].NodeID() != br2.NodeID() ||
			kids[4].NodeID() != b.NodeID() {
			t.Fatalf("after one undo paragraph = %v, want the original five leaves", kids)
		}
		if e.History.CanUndo(e.Author) {
			t.Error("a second undo entry was recorded; one press must be one undo step")
		}
		assertInlineLeafInvariants(t, e)
	})

	t.Run("deleting a previous rune", func(t *testing.T) {
		left := NewTextRunNode("ab")
		right := NewTextRunNode("cd")
		p := inlinePara(left, right)
		e := newInlineLeafEditor(t, p)
		inlineCaret(e, right, 0)

		pressKey(e, core.KeyBackspace, 0)
		if got := left.Text(); got != "a" {
			t.Fatalf("after backspace left run = %q, want %q", got, "a")
		}
		if !e.Undo() {
			t.Fatal("Undo() = false, want true")
		}
		if got := left.Text(); got != "ab" {
			t.Errorf("after one undo left run = %q, want %q", got, "ab")
		}
		if e.History.CanUndo(e.Author) {
			t.Error("a second undo entry was recorded; one press must be one undo step")
		}
		assertInlineLeafInvariants(t, e)
	})
}

func TestBoundaryKeysWithNothingToDeleteRecordNoUndo(t *testing.T) {
	t.Run("backspace at document start", func(t *testing.T) {
		a := NewTextRunNode("a")
		p := inlinePara(a)
		e := newInlineLeafEditor(t, p)
		inlineCaret(e, a, 0)

		pressKey(e, core.KeyBackspace, 0)

		if e.History.CanUndo(e.Author) {
			t.Error("a no-op backspace recorded an undo entry")
		}
		if a.Text() != "a" || len(p.Children()) != 1 {
			t.Errorf("document changed on a no-op backspace")
		}
		if e.Selection.Focus.NodeID != a.NodeID() || e.Selection.Focus.Offset != 0 {
			t.Errorf("caret moved to %+v on a no-op backspace", e.Selection.Focus)
		}
		assertInlineLeafInvariants(t, e)
	})

	t.Run("delete at document end", func(t *testing.T) {
		a := NewTextRunNode("a")
		p := inlinePara(a)
		e := newInlineLeafEditor(t, p)
		inlineCaret(e, a, 1)

		pressKey(e, core.KeyDelete, 0)

		if e.History.CanUndo(e.Author) {
			t.Error("a no-op delete recorded an undo entry")
		}
		if a.Text() != "a" || len(p.Children()) != 1 {
			t.Errorf("document changed on a no-op delete")
		}
		if e.Selection.Focus.NodeID != a.NodeID() || e.Selection.Focus.Offset != 1 {
			t.Errorf("caret moved to %+v on a no-op delete", e.Selection.Focus)
		}
		assertInlineLeafInvariants(t, e)
	})

	t.Run("read-only", func(t *testing.T) {
		a := NewTextRunNode("a")
		emb := inlineEmbed()
		b := NewTextRunNode("b")
		p := inlinePara(a, emb, b)
		e := newInlineLeafEditor(t, p)
		e.editable = false
		inlineCaret(e, b, 0)

		pressKey(e, core.KeyBackspace, 0)

		if FindNode(e.Doc, emb.NodeID()) == nil {
			t.Error("read-only backspace removed an inline embed")
		}
		if e.Selection.Focus.NodeID != b.NodeID() || e.Selection.Focus.Offset != 0 {
			t.Errorf("caret moved to %+v on read-only backspace", e.Selection.Focus)
		}

		inlineCaret(e, a, 1)
		pressKey(e, core.KeyDelete, 0)

		if FindNode(e.Doc, emb.NodeID()) == nil {
			t.Error("read-only delete removed an inline embed")
		}
		if e.Selection.Focus.NodeID != a.NodeID() || e.Selection.Focus.Offset != 1 {
			t.Errorf("caret moved to %+v on read-only delete", e.Selection.Focus)
		}
		if e.History.CanUndo(e.Author) {
			t.Error("read-only presses recorded an undo entry")
		}
		assertInlineLeafInvariants(t, e)
	})
}
