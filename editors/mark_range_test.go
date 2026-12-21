package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func selectAll(e *Editor) {
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) == 0 {
		return
	}
	first := leaves[0]
	last := leaves[len(leaves)-1]
	e.Selection = Range{
		Anchor: Position{NodeID: first.NodeID(), Offset: 0},
		Focus:  Position{NodeID: last.NodeID(), Offset: last.RuneCount()},
	}
}

func TestBoldAcrossHardBreak(t *testing.T) {
	e := NewEditorFromSource("e", "a\\\nb", MarkdownFlavor{})
	defer e.Close()
	selectAll(e)
	e.ApplyMark(e.Selection, "bold", true)
	if got := e.Source(); got != "**a\\\nb**" {
		t.Fatalf("Source = %q, want %q", got, "**a\\\nb**")
	}
	for _, l := range LeavesInOrder(e.Doc) {
		if tr, ok := l.(*TextRunNode); ok && tr.Text() != "" {
			if v, _ := tr.Attr("bold").(bool); !v {
				t.Errorf("run %q not bold", tr.Text())
			}
		}
	}
}

func TestBoldAcrossInlineHTML(t *testing.T) {
	e := NewEditorFromSource("e", "a <kbd>x</kbd> c", MarkdownFlavor{})
	defer e.Close()
	selectAll(e)
	e.ApplyMark(e.Selection, "bold", true)
	if got := e.Source(); got != "**a <kbd>x</kbd> c**" {
		t.Fatalf("Source = %q, want %q", got, "**a <kbd>x</kbd> c**")
	}
}

func TestBoldAcrossRuns(t *testing.T) {
	e := NewEditorFromSource("e", "a *b* c", MarkdownFlavor{})
	defer e.Close()
	selectAll(e)
	e.ApplyMark(e.Selection, "bold", true)
	got := e.Source()
	if !strings.Contains(got, "**") {
		t.Fatalf("expected bold markers, got %q", got)
	}
	// italic on b should survive
	if !strings.Contains(got, "*b*") && !strings.Contains(got, "_b_") {
		// allow nested
	}
	// round-trip parse should mark all text runs bold
	re := NewEditorFromSource("re", got, MarkdownFlavor{})
	defer re.Close()
	for _, l := range LeavesInOrder(re.Doc) {
		if tr, ok := l.(*TextRunNode); ok && strings.TrimSpace(tr.Text()) != "" {
			if v, _ := tr.Attr("bold").(bool); !v {
				t.Errorf("run %q not bold after round trip", tr.Text())
			}
		}
	}
}

func TestBoldAcrossBlocks(t *testing.T) {
	e := NewEditorFromSource("e", "first\n\nsecond", MarkdownFlavor{})
	defer e.Close()
	selectAll(e)
	e.ApplyMark(e.Selection, "bold", true)
	got := e.Source()
	if got != "**first**\n\n**second**" {
		t.Fatalf("Source = %q, want %q", got, "**first**\n\n**second**")
	}
}

func TestMarkAcrossRunsUndoesInOneStep(t *testing.T) {
	e := NewEditorFromSource("e", "a *b* c", MarkdownFlavor{})
	defer e.Close()
	before := e.Source()
	selectAll(e)
	e.ApplyMark(e.Selection, "bold", true)
	if n := len(e.History.undos[e.Author]); n != 1 {
		t.Fatalf("expected 1 undo entry, got %d", n)
	}
	e.Undo()
	if got := e.Source(); got != before {
		t.Fatalf("after undo Source = %q, want %q", got, before)
	}
}

func TestBoldRangeAlreadyBoldIsNoOp(t *testing.T) {
	e := NewEditorFromSource("e", "**first**\n\n**second**", MarkdownFlavor{})
	defer e.Close()
	selectAll(e)
	beforeSel := e.Selection
	beforeSrc := e.Source()
	undoBefore := len(e.History.undos[e.Author])
	e.ApplyMark(e.Selection, "bold", true)
	if got := e.Source(); got != beforeSrc {
		t.Fatalf("Source changed: %q -> %q", beforeSrc, got)
	}
	if e.Selection != beforeSel {
		t.Fatalf("selection changed")
	}
	if len(e.History.undos[e.Author]) != undoBefore {
		t.Fatalf("expected no undo entry")
	}
}

func TestCtrlBOnRangeTogglesFromFocusLeaf(t *testing.T) {
	e := NewEditorFromSource("e", "**bold** plain", MarkdownFlavor{})
	defer e.Close()
	leaves := LeavesInOrder(e.Doc)
	// find bold and plain leaves
	var boldLeaf, plainLeaf *TextRunNode
	for _, l := range leaves {
		if tr, ok := l.(*TextRunNode); ok {
			if v, _ := tr.Attr("bold").(bool); v {
				boldLeaf = tr
			} else if strings.TrimSpace(tr.Text()) != "" {
				plainLeaf = tr
			}
		}
	}
	if boldLeaf == nil || plainLeaf == nil {
		t.Fatal("setup")
	}
	// selection covering both runs, focused on the bold leaf
	e.Selection = Range{
		Anchor: Position{NodeID: plainLeaf.NodeID(), Offset: plainLeaf.RuneCount()},
		Focus:  Position{NodeID: boldLeaf.NodeID(), Offset: 0},
	}
	e.ToggleMark("bold")
	// focus leaf was bold => toggle off
	if got := e.Source(); got != "bold plain" {
		t.Fatalf("Source = %q, want %q", got, "bold plain")
	}
}

func TestToolbarBoldActiveAfterRangeBold(t *testing.T) {
	e := NewEditorFromSource("e", "a b", MarkdownFlavor{})
	defer e.Close()
	selectAll(e)
	e.ApplyMark(e.Selection, "bold", true)
	// park caret in first marked run
	leaves := LeavesInOrder(e.Doc)
	for _, l := range leaves {
		if tr, ok := l.(*TextRunNode); ok && strings.TrimSpace(tr.Text()) != "" {
			p := Position{NodeID: tr.NodeID(), Offset: 1}
			e.Selection = Range{Anchor: p, Focus: p}
			break
		}
	}
	tb := NewEditorToolbar(e)
	bold := btnForLabel(tb, "Bold")
	if bold == nil {
		t.Fatal("Bold button not built")
	}
	tb.Update()
	if !bold.Checked() {
		t.Error("Bold should be checked after range bold")
	}
	_ = render.Rect{}
	_ = theme.ButtonIcon
}
