package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
)

func TestSelectedText_Collapsed(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	defer e.Close()
	if got := e.selectedText(); got != "" {
		t.Fatalf("collapsed selection should produce empty text, got %q", got)
	}
}

func TestSelectedText_SingleLine(t *testing.T) {
	e := NewEditorFromSource("e", "abcdef", PlainTextFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 1},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 4},
	}
	if got := e.selectedText(); got != "bcd" {
		t.Fatalf("single-line selection: got %q want %q", got, "bcd")
	}
}

func TestSelectedText_MultiLine(t *testing.T) {
	e := NewEditorFromSource("e", "one\ntwo\nthree", PlainTextFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()
	startLeaf := LeavesInOrder(blocks[0])[0] // "one"
	endLeaf := LeavesInOrder(blocks[2])[0]   // "three"

	// Select from offset 1 of "one" through offset 4 of "three":
	// expected: "ne\ntwo\nthre"
	e.Selection = Range{
		Anchor: Position{NodeID: startLeaf.NodeID(), Offset: 1},
		Focus:  Position{NodeID: endLeaf.NodeID(), Offset: 4},
	}
	if got := e.selectedText(); got != "ne\ntwo\nthre" {
		t.Fatalf("multi-line selection: got %q want %q", got, "ne\ntwo\nthre")
	}

	// Reverse (Focus before Anchor) should produce the same result.
	e.Selection = Range{
		Anchor: Position{NodeID: endLeaf.NodeID(), Offset: 4},
		Focus:  Position{NodeID: startLeaf.NodeID(), Offset: 1},
	}
	if got := e.selectedText(); got != "ne\ntwo\nthre" {
		t.Fatalf("reverse-direction selection: got %q want %q", got, "ne\ntwo\nthre")
	}
}

func TestSelectedText_WholeBlocks(t *testing.T) {
	e := NewEditorFromSource("e", "alpha\nbeta\ngamma", PlainTextFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()
	startLeaf := LeavesInOrder(blocks[0])[0]
	endLeaf := LeavesInOrder(blocks[2])[0]

	// Select entire document.
	e.Selection = Range{
		Anchor: Position{NodeID: startLeaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: endLeaf.NodeID(), Offset: endLeaf.RuneCount()},
	}
	if got := e.selectedText(); got != "alpha\nbeta\ngamma" {
		t.Fatalf("whole-doc selection: got %q want %q", got, "alpha\nbeta\ngamma")
	}
}

func TestSelectedSerialized_MarkdownImageRoundtrips(t *testing.T) {
	// "before ![alt](foo.png) after" — selecting the whole line should
	// produce the source back, including the ![]() syntax instead of
	// U+FFFC.
	flavor := MarkdownFlavor{}
	e := NewEditor("e", flavor)
	defer e.Close()
	doc := flavor.Parse("before ![alt](foo.png) after")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	first := FirstPosition(doc)
	last := LastPosition(doc)
	e.Selection = Range{Anchor: first, Focus: last}

	got := e.SelectedSerialized()
	want := "before ![alt](foo.png) after"
	if got != want {
		t.Fatalf("copy with embed: got %q want %q", got, want)
	}
}

func TestSelectedSerialized_MultiLinePreservesBlockAttrs(t *testing.T) {
	// Selecting from a heading line through a paragraph line should
	// preserve heading-level on the first line in the fragment.
	flavor := MarkdownFlavor{}
	e := NewEditor("e", flavor)
	defer e.Close()
	doc := flavor.Parse("# title\nbody")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Selection = Range{Anchor: FirstPosition(doc), Focus: LastPosition(doc)}

	got := e.SelectedSerialized()
	want := "# title\n\nbody" // blank-line separated (CommonMark)
	if got != want {
		t.Fatalf("copy multi-line with heading: got %q want %q", got, want)
	}
}

func TestSelectedSerialized_MultiLine(t *testing.T) {
	// SelectedSerialized is what Ctrl+C uses; this must work for the
	// common case of grabbing several lines of Go source.
	e := NewEditorFromSource("e", "one\ntwo\nthree", PlainTextFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()
	startLeaf := LeavesInOrder(blocks[0])[0]
	endLeaf := LeavesInOrder(blocks[2])[0]
	e.Selection = Range{
		Anchor: Position{NodeID: startLeaf.NodeID(), Offset: 1},
		Focus:  Position{NodeID: endLeaf.NodeID(), Offset: 4},
	}
	if got := e.SelectedSerialized(); got != "ne\ntwo\nthre" {
		t.Fatalf("multi-line SelectedSerialized: got %q want %q", got, "ne\ntwo\nthre")
	}
}

func TestSelectedSerialized_WholeBlocks(t *testing.T) {
	e := NewEditorFromSource("e", "alpha\nbeta\ngamma", PlainTextFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()
	startLeaf := LeavesInOrder(blocks[0])[0]
	endLeaf := LeavesInOrder(blocks[2])[0]
	e.Selection = Range{
		Anchor: Position{NodeID: startLeaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: endLeaf.NodeID(), Offset: endLeaf.RuneCount()},
	}
	if got := e.SelectedSerialized(); got != "alpha\nbeta\ngamma" {
		t.Fatalf("whole-doc SelectedSerialized: got %q want %q", got, "alpha\nbeta\ngamma")
	}
}

// TestCtrlC_MultiLineWritesClipboard regresses the full Ctrl+C path —
// keymap dispatch → SelectedSerialized → clipboard.SetClipboard — for a
// multi-line selection. Garnish was shipping without a clipboard adapter,
// so the stub fallback "succeeded" silently while the OS clipboard stayed
// empty. This test verifies the byte-stream a real adapter would receive.
func TestCtrlC_MultiLineWritesClipboard(t *testing.T) {
	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	defer clipboard.SetClipboardAPI(nil)

	e := NewEditorFromSource("e", "one\ntwo\nthree", PlainTextFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()
	startLeaf := LeavesInOrder(blocks[0])[0]
	endLeaf := LeavesInOrder(blocks[2])[0]
	e.Selection = Range{
		Anchor: Position{NodeID: startLeaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: endLeaf.NodeID(), Offset: endLeaf.RuneCount()},
	}

	// Drive Ctrl+C through the dispatcher's OnKeyDown closure exactly as
	// the focused-widget keypath would.
	ev := &core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl}
	e.OnKeyDown(ev)
	if !ev.Handled {
		t.Fatal("Ctrl+C: keymap did not handle the event")
	}
	got, err := stub.Get()
	if err != nil {
		t.Fatalf("clipboard.Get: %v", err)
	}
	if want := "one\ntwo\nthree"; got != want {
		t.Fatalf("multi-line Ctrl+C clipboard: got %q want %q", got, want)
	}
}

func TestSelectedText_AcrossBlankLine(t *testing.T) {
	// Blank middle block must still emit its '\n' separator on both sides.
	e := NewEditorFromSource("e", "one\n\nthree", PlainTextFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()
	startLeaf := LeavesInOrder(blocks[0])[0]
	endLeaf := LeavesInOrder(blocks[2])[0]
	e.Selection = Range{
		Anchor: Position{NodeID: startLeaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: endLeaf.NodeID(), Offset: endLeaf.RuneCount()},
	}
	if got := e.selectedText(); got != "one\n\nthree" {
		t.Fatalf("selection over blank line: got %q want %q", got, "one\n\nthree")
	}
}
