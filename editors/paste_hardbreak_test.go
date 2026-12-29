package editors

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

type pasteHBClipboard struct {
	text string
}

func (c *pasteHBClipboard) Get() (string, error) { return c.text, nil }
func (c *pasteHBClipboard) Set(s string) error {
	c.text = s
	return nil
}

func installPasteHBClipboard(t *testing.T, text string) *pasteHBClipboard {
	t.Helper()
	c := &pasteHBClipboard{text: text}
	lastCopied = "" // the text is another program's
	clipboard.SetClipboardAPI(c)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	return c
}

func newPasteHBEditor(t *testing.T, flavor Flavor, src string) *Editor {
	t.Helper()
	e := NewEditorFromSource("e", src, flavor)
	t.Cleanup(e.Close)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	return e
}

func pasteHBCtrlKey(e *Editor, key core.Key) {
	e.OnKeyDown(&core.KeyEvent{Key: key, Modifiers: core.ModCtrl})
}

func pasteHBBlockText(n Node) string {
	var b strings.Builder
	for _, leaf := range LeavesInOrder(n) {
		b.WriteString(leaf.Text())
	}
	return b.String()
}

func pasteHBChildDesc(n Node) string {
	parts := make([]string, 0, len(n.Children()))
	for _, ch := range n.Children() {
		if isHardBreak(ch) {
			parts = append(parts, "<br>")
		} else {
			parts = append(parts, fmt.Sprintf("%s(%q)", ch.Type(), ch.Text()))
		}
	}
	return strings.Join(parts, " ")
}

func assertPasteHBSingleBreakParagraph(t *testing.T, doc Node, head, tail string) {
	t.Helper()
	blocks := doc.Children()
	if len(blocks) != 1 {
		t.Fatalf("top-level blocks = %d, want 1", len(blocks))
	}
	kids := blocks[0].Children()
	if len(kids) != 3 ||
		!isTextRun(kids[0]) || kids[0].Text() != head ||
		!isHardBreak(kids[1]) ||
		!isTextRun(kids[2]) || kids[2].Text() != tail {
		t.Fatalf("paragraph children = %s, want %q <br> %q", pasteHBChildDesc(blocks[0]), head, tail)
	}
}

// assertPasteHBInvariants pins the HardBreakNode paragraph invariant and the
// no-double-empty-runs rule for every node in doc.
func assertPasteHBInvariants(t *testing.T, doc Node) {
	t.Helper()
	var walk func(Node)
	walk = func(n Node) {
		kids := n.Children()
		for i, kid := range kids {
			if isHardBreak(kid) {
				if i == 0 || i+1 >= len(kids) || !isTextRun(kids[i-1]) || !isTextRun(kids[i+1]) {
					t.Errorf("hard break at child %d of %T lacks a direct TextRunNode neighbour", i, n)
				}
			}
			if i+1 < len(kids) &&
				isTextRun(kid) && isTextRun(kids[i+1]) &&
				kid.Text() == "" && kids[i+1].Text() == "" {
				t.Errorf("adjacent empty text runs at children %d and %d of %T", i, i+1, n)
			}
		}
		for _, kid := range kids {
			if len(kid.Children()) > 0 {
				walk(kid)
			}
		}
	}
	walk(doc)
}

func TestCopyPasteKeepsHardBreak(t *testing.T) {
	clip := installPasteHBClipboard(t, "")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "a\\\nb")
	leaves := LeavesInOrder(e.Doc)
	last := leaves[len(leaves)-1]
	e.Selection = Range{
		Anchor: Position{NodeID: leaves[0].NodeID(), Offset: 0},
		Focus:  Position{NodeID: last.NodeID(), Offset: last.RuneCount()},
	}
	pasteHBCtrlKey(e, core.KeyC)
	if clip.text != "a\\\nb" {
		t.Fatalf("copied text = %q, want %q", clip.text, "a\\\nb")
	}
	e.SetSource("")
	pasteHBCtrlKey(e, core.KeyV)
	if got := e.Source(); got != "a\\\nb" {
		t.Fatalf("pasted Source = %q, want %q", got, "a\\\nb")
	}
	assertPasteHBSingleBreakParagraph(t, e.Doc, "a", "b")
	assertPasteHBInvariants(t, e.Doc)
}

func TestPasteBackslashLineEndIsBreak(t *testing.T) {
	installPasteHBClipboard(t, "a\\\nb")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "")
	pasteHBCtrlKey(e, core.KeyV)
	if got := e.Source(); got != "a\\\nb" {
		t.Fatalf("Source = %q, want %q", got, "a\\\nb")
	}
	assertPasteHBSingleBreakParagraph(t, e.Doc, "a", "b")
	assertPasteHBInvariants(t, e.Doc)
}

func TestPasteCRLFBackslashLineEndIsBreak(t *testing.T) {
	installPasteHBClipboard(t, "a\\\r\nb")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "")
	pasteHBCtrlKey(e, core.KeyV)
	if got := e.Source(); got != "a\\\nb" {
		t.Fatalf("Source = %q, want %q", got, "a\\\nb")
	}
	assertPasteHBSingleBreakParagraph(t, e.Doc, "a", "b")
	assertPasteHBInvariants(t, e.Doc)
}

func TestPasteTwoSpaceLineEndIsBreak(t *testing.T) {
	installPasteHBClipboard(t, "a  \nb")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "")
	pasteHBCtrlKey(e, core.KeyV)
	if got := e.Source(); got != "a\\\nb" {
		t.Fatalf("Source = %q, want %q", got, "a\\\nb")
	}
	assertPasteHBSingleBreakParagraph(t, e.Doc, "a", "b")
	assertPasteHBInvariants(t, e.Doc)
}

func TestPasteEvenBackslashesSplits(t *testing.T) {
	installPasteHBClipboard(t, "a\\\\\nb")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "")
	pasteHBCtrlKey(e, core.KeyV)
	blocks := e.Doc.Children()
	if len(blocks) != 2 {
		t.Fatalf("top-level blocks = %d, want 2", len(blocks))
	}
	if got := pasteHBBlockText(blocks[0]); got != "a\\\\" {
		t.Fatalf("first block text = %q, want %q", got, "a\\\\")
	}
	if got := pasteHBBlockText(blocks[1]); got != "b" {
		t.Fatalf("second block text = %q, want %q", got, "b")
	}
	if n := hardBreakCount(e.Doc); n != 0 {
		t.Fatalf("hard breaks = %d, want 0", n)
	}
}

func TestPasteBackslashBeforeEmptyLineSplits(t *testing.T) {
	installPasteHBClipboard(t, "a\\\n\nb")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "")
	pasteHBCtrlKey(e, core.KeyV)
	blocks := e.Doc.Children()
	if len(blocks) != 3 {
		t.Fatalf("top-level blocks = %d, want 3", len(blocks))
	}
	want := []string{"a\\", "", "b"}
	for i, w := range want {
		if got := pasteHBBlockText(blocks[i]); got != w {
			t.Errorf("block %d text = %q, want %q", i, got, w)
		}
	}
	if n := hardBreakCount(e.Doc); n != 0 {
		t.Fatalf("hard breaks = %d, want 0", n)
	}
}

func TestPastePlainNewlineStillSplits(t *testing.T) {
	installPasteHBClipboard(t, "a\nb")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "")
	pasteHBCtrlKey(e, core.KeyV)
	blocks := e.Doc.Children()
	if len(blocks) != 2 {
		t.Fatalf("top-level blocks = %d, want 2", len(blocks))
	}
	if got := pasteHBBlockText(blocks[0]); got != "a" {
		t.Errorf("first block text = %q, want %q", got, "a")
	}
	if got := pasteHBBlockText(blocks[1]); got != "b" {
		t.Errorf("second block text = %q, want %q", got, "b")
	}
	if n := hardBreakCount(e.Doc); n != 0 {
		t.Fatalf("hard breaks = %d, want 0", n)
	}
}

func TestPasteTrailingNewlineUnchanged(t *testing.T) {
	installPasteHBClipboard(t, "a\\\n")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "")
	pasteHBCtrlKey(e, core.KeyV)
	blocks := e.Doc.Children()
	if len(blocks) != 2 {
		t.Fatalf("top-level blocks = %d, want 2", len(blocks))
	}
	if got := pasteHBBlockText(blocks[0]); got != "a\\" {
		t.Errorf("first block text = %q, want %q", got, "a\\")
	}
	if got := pasteHBBlockText(blocks[1]); got != "" {
		t.Errorf("second block text = %q, want empty", got)
	}
	if n := hardBreakCount(e.Doc); n != 0 {
		t.Fatalf("hard breaks = %d, want 0", n)
	}
}

func TestPasteInPlainTextFlavorUnchanged(t *testing.T) {
	installPasteHBClipboard(t, "a\\\nb  \nc")
	e := newPasteHBEditor(t, PlainTextFlavor{}, "")
	pasteHBCtrlKey(e, core.KeyV)
	blocks := e.Doc.Children()
	if len(blocks) != 3 {
		t.Fatalf("top-level blocks = %d, want 3", len(blocks))
	}
	want := []string{"a\\", "b  ", "c"}
	for i, w := range want {
		if got := pasteHBBlockText(blocks[i]); got != w {
			t.Errorf("block %d text = %q, want %q", i, got, w)
		}
	}
	if n := hardBreakCount(e.Doc); n != 0 {
		t.Fatalf("hard breaks = %d, want 0", n)
	}
}

func TestPasteIntoDeepHeadingSplits(t *testing.T) {
	installPasteHBClipboard(t, "a\\\nb")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "### x")
	leaf := LeavesInOrder(e.Doc)[0]
	end := leaf.RuneCount()
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: end},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: end},
	}
	pasteHBCtrlKey(e, core.KeyV)
	blocks := e.Doc.Children()
	if len(blocks) != 2 {
		t.Fatalf("top-level blocks = %d, want 2", len(blocks))
	}
	if lvl, _ := blocks[0].Attr("headerLevel").(int); lvl != 3 {
		t.Fatalf("first block headerLevel = %d, want 3", lvl)
	}
	if got := pasteHBBlockText(blocks[0]); got != "xa\\" {
		t.Errorf("first block text = %q, want %q", got, "xa\\")
	}
	if got := pasteHBBlockText(blocks[1]); got != "b" {
		t.Errorf("second block text = %q, want %q", got, "b")
	}
	if n := hardBreakCount(e.Doc); n != 0 {
		t.Fatalf("hard breaks = %d, want 0", n)
	}
}

func TestPasteWithBreaksUndoesInOneStep(t *testing.T) {
	installPasteHBClipboard(t, "a  \nb\\\nc")
	e := newPasteHBEditor(t, MarkdownFlavor{}, "")
	pasteHBCtrlKey(e, core.KeyV)
	if got := e.Source(); got != "a\\\nb\\\nc" {
		t.Fatalf("Source = %q, want %q", got, "a\\\nb\\\nc")
	}
	assertPasteHBInvariants(t, e.Doc)
	if n := len(e.History.undos[e.Author]); n != 1 {
		t.Fatalf("paste should be ONE undo entry, got %d", n)
	}
	e.Undo()
	if got := e.Source(); got != "" {
		t.Fatalf("one Undo should revert the whole paste; Source = %q", got)
	}
	if n := hardBreakCount(e.Doc); n != 0 {
		t.Fatalf("hard breaks after undo = %d, want 0", n)
	}
}
