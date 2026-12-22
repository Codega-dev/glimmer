package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestRichTextFlavor_ParsePlainText(t *testing.T) {
	doc := RichTextFlavor{}.Parse("hello\nworld")
	leaves := LeavesInOrder(doc)
	if len(leaves) != 2 {
		t.Fatalf("expected 2 leaves, got %d", len(leaves))
	}
	if leaves[0].Text() != "hello" || leaves[1].Text() != "world" {
		t.Errorf("leaf texts: %q / %q", leaves[0].Text(), leaves[1].Text())
	}
}

func TestRichTextFlavor_ToggleBold_Intra(t *testing.T) {
	e := NewEditorFromSource("e", "hello world", RichTextFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	// Select "world".
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 11},
	}
	e.ToggleMark("bold")
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) != 2 {
		t.Fatalf("expected leaf split into 2, got %d", len(leaves))
	}
	// The first chunk should be unbolded "hello "; the second "world" bold.
	if v, _ := leaves[0].Attr("bold").(bool); v {
		t.Errorf("leaf[0] should not be bold")
	}
	if v, _ := leaves[1].Attr("bold").(bool); !v {
		t.Errorf("leaf[1] should be bold")
	}
	if leaves[0].Text() != "hello " || leaves[1].Text() != "world" {
		t.Errorf("split texts: %q / %q", leaves[0].Text(), leaves[1].Text())
	}
}

func TestRichTextFlavor_ToggleHeader(t *testing.T) {
	e := NewEditorFromSource("e", "title", RichTextFlavor{})
	defer e.Close()
	e.ToggleHeader(1)
	if hl, _ := e.Doc.Children()[0].Attr("headerLevel").(int); hl != 1 {
		t.Fatalf("expected headerLevel=1, got %v", hl)
	}
	e.ToggleHeader(1) // toggle off
	if hl, _ := e.Doc.Children()[0].Attr("headerLevel").(int); hl != 0 {
		t.Fatalf("expected headerLevel cleared, got %v", hl)
	}
}

func TestRichTextFlavor_ToggleListType(t *testing.T) {
	e := NewEditorFromSource("e", "item", RichTextFlavor{})
	defer e.Close()
	// Toggling on wraps the paragraph in a ListNode (the nested model);
	// toggling the same kind off unwraps it back to a plain paragraph.
	e.ToggleListType("bullet")
	ln, ok := e.Doc.Children()[0].(*ListNode)
	if !ok {
		t.Fatalf("expected a ListNode after toggle, got %T", e.Doc.Children()[0])
	}
	if ln.Ordered() {
		t.Fatalf("expected a bullet list, got ordered")
	}
	if got := len(ln.Children()); got != 1 {
		t.Fatalf("expected 1 list item, got %d", got)
	}
	e.ToggleListType("bullet")
	if _, ok := e.Doc.Children()[0].(*ParagraphNode); !ok {
		t.Fatalf("expected a plain paragraph after toggling off, got %T", e.Doc.Children()[0])
	}
}

func TestRichTextFlavor_SerializeMarkdownish(t *testing.T) {
	e := NewEditorFromSource("e", "hello world", RichTextFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 11},
	}
	e.ToggleMark("bold")
	got := e.Source()
	if got != "hello **world**" {
		t.Fatalf("serialize: %q", got)
	}
}

// Boundary whitespace peels outside the delimiters here too: the dump
// is export-quality markdown for markdown-consuming hosts, so `**`
// must hug the word. (RichTextFlavor.Parse still reads plain text —
// the tree is the truth — so this tightens exports, not round-trips.)
func TestRichTextFlavor_SerializeTightensBoundaryWhitespace(t *testing.T) {
	e := NewEditorFromSource("e", "hello world here", RichTextFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 5},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 12},
	}
	e.ToggleMark("bold")
	if got := e.Source(); got != "hello **world** here" {
		t.Fatalf("serialize: %q", got)
	}
}

// TestRichTextFlavor_SerializeDropsUnsupportedMarks pins the documented
// lossy contract: marks with no markdown spelling (underline, colors,
// sizes, families) leave the dump, but their text always survives.
func TestRichTextFlavor_SerializeDropsUnsupportedMarks(t *testing.T) {
	doc := NewDocNode()
	para := NewParagraphNode()
	bold := NewTextRunNode("bold")
	bold.SetAttr("bold", true)
	para.AppendChild(bold)
	para.AppendChild(NewTextRunNode(" "))
	styled := NewTextRunNode("styled")
	styled.SetAttr("underline", true)
	styled.SetAttr("colorKey", "Primary")
	styled.SetAttr("bgColorKey", "Surface")
	styled.SetAttr("fontSize", 24)
	styled.SetAttr("fontFamily", "Serif")
	para.AppendChild(styled)
	doc.AppendChild(para)
	if got, want := (RichTextFlavor{}).Serialize(doc), "**bold** styled"; got != want {
		t.Fatalf("serialize: got %q want %q", got, want)
	}
}

func TestEditorToolbar_Smoke(t *testing.T) {
	e := NewEditorFromSource("e", "x", RichTextFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)
	smokeTest(t, "EditorToolbar", tb)
}

func TestEditorToolbar_ButtonClickAppliesCommand(t *testing.T) {
	e := NewEditorFromSource("e", "abc", RichTextFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)
	tb.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 24})
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 3},
	}
	// Click the Bold button. Refresh prepends editor-wide Undo/Redo
	// commands ahead of the flavor's, so "first button" is no longer
	// stable — look up Bold by label instead.
	boldIdx := -1
	for i, c := range tb.cmds {
		if c.Label == "Bold" {
			boldIdx = i
			break
		}
	}
	if boldIdx < 0 {
		t.Fatal("no Bold button in toolbar commands")
	}
	// Toolbar buttons are now real Button children (Icon variant for icon-only
	// actions) — fire the click publisher directly instead of routing through a synthetic
	// mouse event on the toolbar shell.
	clicker, ok := tb.btns[boldIdx].(interface{ TriggerClick() })
	if !ok {
		t.Fatalf("Bold button does not expose TriggerClick: %T", tb.btns[boldIdx])
	}
	clicker.TriggerClick()
	leaves := LeavesInOrder(e.Doc)
	gotBold := false
	for _, l := range leaves {
		if v, _ := l.Attr("bold").(bool); v {
			gotBold = true
		}
	}
	if !gotBold {
		t.Fatalf("expected at least one bold run after toolbar click")
	}
}
