package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func setHardBreakCaret(e *Editor, leaf Node, offset int) {
	p := Position{NodeID: leaf.NodeID(), Offset: offset}
	e.Selection = Range{Anchor: p, Focus: p}
}

func hardBreakLeafCount(doc Node) int {
	n := 0
	for _, leaf := range LeavesInOrder(doc) {
		if isHardBreak(leaf) {
			n++
		}
	}
	return n
}

func assertHardBreakEditInvariants(t *testing.T, doc Node) {
	t.Helper()
	var check func(Node)
	check = func(n Node) {
		kids := n.Children()
		for _, kid := range kids {
			if !kid.IsLeaf() {
				check(kid)
			}
		}
		for i, kid := range kids {
			if isHardBreak(kid) {
				if i == 0 || i+1 >= len(kids) || !isTextRun(kids[i-1]) || !isTextRun(kids[i+1]) {
					t.Errorf("hard break at child %d of %T lacks direct text-run neighbours", i, n)
				}
			}
			if i+1 < len(kids) && isTextRun(kid) && isTextRun(kids[i+1]) && kid.Text() == "" && kids[i+1].Text() == "" {
				t.Errorf("adjacent empty text runs at children %d and %d of %T", i, i+1, n)
			}
		}
	}
	check(doc)
}

func TestShiftEnterInsertsHardBreak(t *testing.T) {
	e := NewEditorFromSource("e", "helloworld", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	para := BlockOf(e.Doc, orig.NodeID())
	setHardBreakCaret(e, orig, 5)

	pressKey(e, core.KeyEnter, core.ModShift)

	kids := para.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if kids[0].NodeID() != orig.NodeID() || kids[0].Text() != "hello" {
		t.Errorf("head = %q (id %s), want %q keeping %s", kids[0].Text(), kids[0].NodeID(), "hello", orig.NodeID())
	}
	if _, ok := kids[1].(*HardBreakNode); !ok {
		t.Fatalf("middle child = %T, want *HardBreakNode", kids[1])
	}
	tail, ok := kids[2].(*TextRunNode)
	if !ok || tail.Text() != "world" {
		t.Fatalf("tail = %T %q, want *TextRunNode %q", kids[2], kids[2].Text(), "world")
	}
	want := Position{NodeID: tail.NodeID(), Offset: 0}
	if e.Selection.Focus != want || e.Selection.Anchor != want {
		t.Errorf("caret = %+v, want collapsed at %+v", e.Selection, want)
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterAtRunStart(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	para := BlockOf(e.Doc, orig.NodeID())
	setHardBreakCaret(e, orig, 0)

	pressKey(e, core.KeyEnter, core.ModShift)

	kids := para.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if kids[0].NodeID() != orig.NodeID() || kids[0].Text() != "" {
		t.Errorf("head = %q (id %s), want empty run keeping %s", kids[0].Text(), kids[0].NodeID(), orig.NodeID())
	}
	if _, ok := kids[1].(*HardBreakNode); !ok {
		t.Fatalf("middle child = %T, want *HardBreakNode", kids[1])
	}
	tail, ok := kids[2].(*TextRunNode)
	if !ok || tail.Text() != "hello" {
		t.Fatalf("tail = %T %q, want *TextRunNode %q", kids[2], kids[2].Text(), "hello")
	}
	if e.Selection.Focus.NodeID != tail.NodeID() || e.Selection.Focus.Offset != 0 {
		t.Errorf("caret = %+v, want (%s, 0)", e.Selection.Focus, tail.NodeID())
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterReplacesSelection(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	para := BlockOf(e.Doc, orig.NodeID())
	e.Selection = Range{
		Anchor: Position{NodeID: orig.NodeID(), Offset: 2},
		Focus:  Position{NodeID: orig.NodeID(), Offset: 4},
	}

	pressKey(e, core.KeyEnter, core.ModShift)

	kids := para.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if kids[0].Text() != "he" || kids[2].Text() != "o" {
		t.Errorf("split = %q / %q, want %q / %q", kids[0].Text(), kids[2].Text(), "he", "o")
	}
	if _, ok := kids[1].(*HardBreakNode); !ok {
		t.Fatalf("middle child = %T, want *HardBreakNode", kids[1])
	}
	if got := e.Source(); got != "he\\\no" {
		t.Errorf("Source() = %q, want %q", got, "he\\\no")
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterUndoesInOneStep(t *testing.T) {
	e := NewEditorFromSource("e", "helloworld", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	para := BlockOf(e.Doc, orig.NodeID())
	setHardBreakCaret(e, orig, 5)

	pressKey(e, core.KeyEnter, core.ModShift)
	assertHardBreakEditInvariants(t, e.Doc)

	if !e.Undo() {
		t.Fatal("Undo() = false, want true")
	}
	kids := para.Children()
	if len(kids) != 1 {
		t.Fatalf("after undo paragraph has %d children, want 1", len(kids))
	}
	if kids[0].NodeID() != orig.NodeID() || kids[0].Text() != "helloworld" {
		t.Errorf("after undo = %q (id %s), want %q keeping %s", kids[0].Text(), kids[0].NodeID(), "helloworld", orig.NodeID())
	}
	if e.History.CanUndo(e.Author) {
		t.Error("a second undo entry was recorded; one Shift+Enter must be one undo step")
	}
}

func TestShiftEnterInListItemStaysInItem(t *testing.T) {
	e := NewEditorFromSource("e", "- item", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	setHardBreakCaret(e, orig, 2)

	pressKey(e, core.KeyEnter, core.ModShift)

	if len(e.Doc.Children()) != 1 {
		t.Fatalf("doc has %d children, want 1 list", len(e.Doc.Children()))
	}
	list, ok := e.Doc.Children()[0].(*ListNode)
	if !ok {
		t.Fatalf("doc child = %T, want *ListNode", e.Doc.Children()[0])
	}
	if len(list.Children()) != 1 {
		t.Fatalf("list has %d items, want 1", len(list.Children()))
	}
	item, ok := list.Children()[0].(*ListItemNode)
	if !ok {
		t.Fatalf("list child = %T, want *ListItemNode", list.Children()[0])
	}
	if len(item.Children()) != 1 {
		t.Fatalf("item has %d blocks, want 1 paragraph", len(item.Children()))
	}
	para := item.Children()[0]
	kids := para.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if _, ok := kids[1].(*HardBreakNode); !ok {
		t.Fatalf("middle child = %T, want *HardBreakNode", kids[1])
	}
	if src := e.Source(); !strings.HasPrefix(src, "- ") || !strings.Contains(src, "\\\n") {
		t.Errorf("Source() = %q, want a bullet item holding a hard break", src)
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterInBlockquote(t *testing.T) {
	e := NewEditorFromSource("e", "> quoted", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	setHardBreakCaret(e, orig, 3)

	pressKey(e, core.KeyEnter, core.ModShift)

	if len(e.Doc.Children()) != 1 {
		t.Fatalf("doc has %d children, want 1 container", len(e.Doc.Children()))
	}
	c, ok := e.Doc.Children()[0].(*ContainerNode)
	if !ok || c.ChromeKind() != "blockquote" {
		t.Fatalf("doc child = %T, want blockquote *ContainerNode", e.Doc.Children()[0])
	}
	if len(c.Children()) != 1 {
		t.Fatalf("blockquote has %d children, want 1 paragraph", len(c.Children()))
	}
	kids := c.Children()[0].Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if _, ok := kids[1].(*HardBreakNode); !ok {
		t.Fatalf("middle child = %T, want *HardBreakNode", kids[1])
	}
	if src := e.Source(); !strings.HasPrefix(src, "> ") || !strings.Contains(src, "\\\n") {
		t.Errorf("Source() = %q, want a blockquote holding a hard break", src)
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterInH2WritesSetext(t *testing.T) {
	e := NewEditorFromSource("e", "## ab", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	para := BlockOf(e.Doc, orig.NodeID())
	setHardBreakCaret(e, orig, 1)

	pressKey(e, core.KeyEnter, core.ModShift)

	if lvl, _ := para.Attr("headerLevel").(int); lvl != 2 {
		t.Errorf("headerLevel = %d, want 2", lvl)
	}
	if hardBreakLeafCount(e.Doc) != 1 {
		t.Fatalf("hard break count = %d, want 1", hardBreakLeafCount(e.Doc))
	}
	if got := e.Source(); got != "a\\\nb\n---" {
		t.Errorf("Source() = %q, want %q", got, "a\\\nb\n---")
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterInsideBoldKeepsBold(t *testing.T) {
	e := NewEditorFromSource("e", "**bold**", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	if v, _ := orig.Attr("bold").(bool); !v {
		t.Fatal("setup: parsed run is not bold")
	}
	para := BlockOf(e.Doc, orig.NodeID())
	setHardBreakCaret(e, orig, 2)

	pressKey(e, core.KeyEnter, core.ModShift)

	kids := para.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if kids[0].Text() != "bo" || kids[2].Text() != "ld" {
		t.Errorf("split = %q / %q, want %q / %q", kids[0].Text(), kids[2].Text(), "bo", "ld")
	}
	for _, i := range []int{0, 2} {
		if v, _ := kids[i].Attr("bold").(bool); !v {
			t.Errorf("child %d (%q) lost bold", i, kids[i].Text())
		}
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterInsideLinkKeepsLink(t *testing.T) {
	const url = "https://example.com"
	e := NewEditorFromSource("e", "see [docs](https://example.com) here", MarkdownFlavor{})
	defer e.Close()
	var linkLeaf Node
	for _, leaf := range LeavesInOrder(e.Doc) {
		if v, _ := leaf.Attr("linkURL").(string); v == url {
			linkLeaf = leaf
			break
		}
	}
	if linkLeaf == nil {
		t.Fatal("setup: no link run found")
	}
	para := BlockOf(e.Doc, linkLeaf.NodeID())
	setHardBreakCaret(e, linkLeaf, 2)

	pressKey(e, core.KeyEnter, core.ModShift)

	var head, tail Node
	for _, leaf := range para.Children() {
		if v, _ := leaf.Attr("linkURL").(string); v != url {
			continue
		}
		switch leaf.Text() {
		case "do":
			head = leaf
		case "cs":
			tail = leaf
		}
	}
	if head == nil || tail == nil {
		t.Fatalf("link split leaves not found: children = %v", para.Children())
	}
	if e.Selection.Focus.NodeID != tail.NodeID() || e.Selection.Focus.Offset != 0 {
		t.Errorf("caret = %+v, want (%s, 0)", e.Selection.Focus, tail.NodeID())
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterAfterCtrlBTypesBold(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	para := BlockOf(e.Doc, orig.NodeID())
	setHardBreakCaret(e, orig, 5)

	pressKey(e, core.KeyB, core.ModCtrl)
	pressKey(e, core.KeyEnter, core.ModShift)
	typeRunes(e, "x")

	kids := para.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if kids[0].Text() != "hello" {
		t.Errorf("head = %q, want %q", kids[0].Text(), "hello")
	}
	tail, ok := kids[2].(*TextRunNode)
	if !ok || tail.Text() != "x" {
		t.Fatalf("tail = %T %q, want *TextRunNode %q", kids[2], kids[2].Text(), "x")
	}
	if v, _ := tail.Attr("bold").(bool); !v {
		t.Error("typed text after Ctrl+B, Shift+Enter is not bold")
	}
	if v, _ := kids[0].Attr("bold").(bool); v {
		t.Error("existing head run became bold")
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterInCodeBlockInsertsNewline(t *testing.T) {
	e := NewEditorFromSource("e", "```\nfoo\n```", MarkdownFlavor{})
	defer e.Close()
	cb, ok := e.Doc.Children()[0].(*CodeBlockNode)
	if !ok {
		t.Fatalf("doc child = %T, want *CodeBlockNode", e.Doc.Children()[0])
	}
	leaf := cb.Children()[0]
	setHardBreakCaret(e, leaf, 3)

	pressKey(e, core.KeyEnter, core.ModShift)

	if got := cb.CodeText(); got != "foo\n" {
		t.Errorf("code text = %q, want %q", got, "foo\n")
	}
	if hardBreakLeafCount(e.Doc) != 0 {
		t.Errorf("code block got %d HardBreakNodes, want 0", hardBreakLeafCount(e.Doc))
	}
}

func TestShiftEnterInDeepHeadingDoesNothing(t *testing.T) {
	e := NewEditorFromSource("e", "### deep", MarkdownFlavor{})
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	setHardBreakCaret(e, orig, 2)
	before := e.Source()

	pressKey(e, core.KeyEnter, core.ModShift)

	if got := e.Source(); got != before {
		t.Errorf("Source() = %q, want unchanged %q", got, before)
	}
	if hardBreakLeafCount(e.Doc) != 0 {
		t.Errorf("deep heading got %d HardBreakNodes, want 0", hardBreakLeafCount(e.Doc))
	}
	if e.History.CanUndo(e.Author) {
		t.Error("refused Shift+Enter in H3 recorded an undo entry")
	}
}

func TestShiftEnterReadOnlyIsUnhandled(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)
	before := e.Source()

	handled := e.applyKeymap(&core.KeyEvent{Key: core.KeyEnter, Modifiers: core.ModShift})

	if handled {
		t.Error("Shift+Enter in a read-only editor reported handled, want false")
	}
	if got := e.Source(); got != before {
		t.Errorf("Source() = %q, want unchanged %q", got, before)
	}
	if hardBreakLeafCount(e.Doc) != 0 {
		t.Errorf("read-only editor got %d HardBreakNodes, want 0", hardBreakLeafCount(e.Doc))
	}
	if e.History.CanUndo(e.Author) {
		t.Error("declined Shift+Enter recorded an undo entry")
	}
}

func TestShiftEnterOnBlockEmbedIsUnhandled(t *testing.T) {
	e := NewEditorFromSource("e", "![alt](foo.png)", MarkdownFlavor{})
	defer e.Close()
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) != 1 {
		t.Fatalf("doc has %d leaves, want 1 embed", len(leaves))
	}
	embed, ok := leaves[0].(*EmbedNode)
	if !ok {
		t.Fatalf("leaf = %T, want *EmbedNode", leaves[0])
	}
	setHardBreakCaret(e, embed, 0)
	before := e.Source()

	handled := e.applyKeymap(&core.KeyEvent{Key: core.KeyEnter, Modifiers: core.ModShift})

	if handled {
		t.Error("Shift+Enter on a block embed reported handled, want false")
	}
	if got := e.Source(); got != before {
		t.Errorf("Source() = %q, want unchanged %q", got, before)
	}
	if hardBreakLeafCount(e.Doc) != 0 {
		t.Errorf("block embed got %d HardBreakNodes, want 0", hardBreakLeafCount(e.Doc))
	}
	if e.History.CanUndo(e.Author) {
		t.Error("declined Shift+Enter recorded an undo entry")
	}
}

func TestShiftEnterInGlimmerDocInsertsBreak(t *testing.T) {
	e := NewEditorFromSource("e", "hello", NewGlimmerDocFlavor())
	defer e.Close()
	orig := LeavesInOrder(e.Doc)[0]
	para := BlockOf(e.Doc, orig.NodeID())
	setHardBreakCaret(e, orig, 2)

	pressKey(e, core.KeyEnter, core.ModShift)

	kids := para.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if _, ok := kids[1].(*HardBreakNode); !ok {
		t.Fatalf("middle child = %T, want *HardBreakNode", kids[1])
	}
	if src := e.Source(); !strings.Contains(src, "\\\n") {
		t.Errorf("Source() = %q, want a hard break", src)
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestShiftEnterInSuggestingModeAppliesDirectly(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	e.Suggesting = true
	orig := LeavesInOrder(e.Doc)[0]
	para := BlockOf(e.Doc, orig.NodeID())
	setHardBreakCaret(e, orig, 2)

	pressKey(e, core.KeyEnter, core.ModShift)

	kids := para.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if _, ok := kids[1].(*HardBreakNode); !ok {
		t.Fatalf("middle child = %T, want *HardBreakNode", kids[1])
	}
	for _, leaf := range LeavesInOrder(e.Doc) {
		if v, _ := leaf.Attr(suggestAttr).(string); v != "" {
			t.Errorf("leaf %q got suggestion mark %q; Shift+Enter applies directly", leaf.Text(), v)
		}
	}
	if got := e.Source(); got != "he\\\nllo" {
		t.Errorf("Source() = %q, want %q", got, "he\\\nllo")
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

func TestHardBreakSurvivesSaveAndReload(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	typeRunes(e, "a")
	pressKey(e, core.KeyEnter, core.ModShift)
	typeRunes(e, "b")

	if got := e.Source(); got != "a\\\nb" {
		t.Fatalf("Source() = %q, want %q", got, "a\\\nb")
	}
	assertHardBreakEditInvariants(t, e.Doc)

	sig := func(doc Node) []string {
		var out []string
		for _, leaf := range LeavesInOrder(doc) {
			out = append(out, leaf.Type()+"\x00"+leaf.Text())
		}
		return out
	}
	got := sig(e.Doc)
	re := NewEditorFromSource("re", e.Source(), MarkdownFlavor{})
	defer re.Close()
	want := sig(re.Doc)
	if len(got) != len(want) {
		t.Fatalf("reload has %d leaves, want %d (%v vs %v)", len(want), len(got), want, got)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("leaf %d after reload = %q, want %q", i, want[i], got[i])
		}
	}
	assertHardBreakEditInvariants(t, re.Doc)
}
