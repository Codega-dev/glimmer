package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestCtrlKOpensLinkDialog pins the markdown Ctrl+K binding: with a caret in
// linkable text the chord opens the dialog on the selection and consumes the
// event, so the platform never types a "k" into the document.
func TestCtrlKOpensLinkDialog(t *testing.T) {
	e := newLinkDialogEditor(t, "see [a](u) here", nil)
	leaf := LeavesInOrder(e.Doc)[0]
	p := Position{NodeID: leaf.NodeID(), Offset: 1}
	e.Selection = Range{Anchor: p, Focus: p}

	ev := &core.KeyEvent{Key: core.KeyK, Modifiers: core.ModCtrl}
	e.OnKeyDown(ev)

	if !ev.Handled {
		t.Error("Ctrl+K event not marked Handled: the key would type a character")
	}
	if e.linkDialog == nil {
		t.Fatal("Ctrl+K left linkDialog nil")
	}
	if !e.linkDialog.Dialog.IsOpen() {
		t.Error("Ctrl+K opened a dialog that is not open")
	}
}

// TestCtrlKOnTableDoesNothing pins the refusal path: Ctrl+K over a table
// embed consumes the key (so no "k" is typed) but opens no dialog and
// changes nothing.
func TestCtrlKOnTableDoesNothing(t *testing.T) {
	e := newLinkDialogEditor(t, "| h |\n| --- |\n| c |", nil)
	eb := firstEmbedLeaf(t, e)
	e.Selection = collapseAt(eb, 0)
	before := e.Source()

	ev := &core.KeyEvent{Key: core.KeyK, Modifiers: core.ModCtrl}
	e.OnKeyDown(ev)

	if !ev.Handled {
		t.Error("Ctrl+K event not marked Handled on a table: the key would type a character")
	}
	if e.linkDialog != nil {
		t.Error("Ctrl+K opened a dialog over a table embed, which CanLink refuses")
	}
	if got := e.Source(); got != before {
		t.Errorf("source changed from %q to %q", before, got)
	}
}

// TestLinkCommandDisabledInCode pins the toolbar Link button's IsEnabled
// hook: CanLink refuses a caret in inline code and accepts plain text, and
// the toolbar polls IsEnabled to grey the button out on the refusal.
func TestLinkCommandDisabledInCode(t *testing.T) {
	var link *Command
	for _, c := range (MarkdownFlavor{}).Commands() {
		if c.Label == "Link" {
			c := c
			link = &c
		}
	}
	if link == nil {
		t.Fatal("no Link command in MarkdownFlavor.Commands()")
	}
	if link.IsEnabled == nil {
		t.Fatal("Link command has no IsEnabled hook")
	}

	e := newLinkDialogEditor(t, "plain `code` text", nil)
	var codeLeaf, plainLeaf Node
	for _, l := range LeavesInOrder(e.Doc) {
		if v, _ := l.Attr("code").(bool); v && codeLeaf == nil {
			codeLeaf = l
		}
	}
	// The plain leaf must come after the code leaf: an earlier run's
	// offset is still inside the code run's parent range check otherwise.
	for _, l := range LeavesInOrder(e.Doc) {
		if codeLeaf != nil && l != codeLeaf {
			if v, _ := l.Attr("code").(bool); !v {
				plainLeaf = l
				break
			}
		}
	}
	if codeLeaf == nil || plainLeaf == nil {
		t.Fatal("fixture needs a code-marked leaf and a plain text leaf")
	}
	codePos := Position{NodeID: codeLeaf.NodeID(), Offset: 1}
	plainPos := Position{NodeID: plainLeaf.NodeID(), Offset: 1}

	e.Selection = Range{Anchor: codePos, Focus: codePos}
	if link.IsEnabled(e) {
		t.Error("Link IsEnabled true with the caret in inline code")
	}
	e.Selection = Range{Anchor: plainPos, Focus: plainPos}
	if !link.IsEnabled(e) {
		t.Error("Link IsEnabled false with the caret in plain text")
	}
}

// TestLinkCommandOpensDialog pins the toolbar button's Apply: over a
// selection it opens the dialog pre-filled with the selection's plain text.
func TestLinkCommandOpensDialog(t *testing.T) {
	var link *Command
	for _, c := range (MarkdownFlavor{}).Commands() {
		if c.Label == "Link" {
			c := c
			link = &c
		}
	}
	if link == nil {
		t.Fatal("no Link command in MarkdownFlavor.Commands()")
	}
	e := newLinkDialogEditor(t, "the word word alone", nil)
	// One leaf carries "the word word" (" alone" is a second leaf): select
	// the second "word" by rune offset inside it.
	leaf := LeavesInOrder(e.Doc)[0]
	if leaf.Text() != "the word word" {
		t.Fatalf("fixture leaf = %q, want %q", leaf.Text(), "the word word")
	}
	start := Position{NodeID: leaf.NodeID(), Offset: 9}
	end := Position{NodeID: leaf.NodeID(), Offset: 13}
	e.Selection = Range{Anchor: start, Focus: end}

	link.Apply(e)

	if e.linkDialog == nil {
		t.Fatal("Link Apply left linkDialog nil")
	}
	if !e.linkDialog.Dialog.IsOpen() {
		t.Error("Link Apply opened a dialog that is not open")
	}
	if got := e.linkDialog.text.Text(); got != "word" {
		t.Errorf("dialog text field = %q, want %q (the selection's plain text)", got, "word")
	}
}
