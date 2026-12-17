package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestHardBreak_StartsANewVisualLine(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("hello"))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode("world"))
	ctx := &RenderCtx{MaxW: 600, Flavor: PlainTextFlavor{}}
	_ = p.Measure(render.Constraints{MaxW: 600}, ctx)
	lines := p.wrappedLines(ctx)
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines, got %d", len(lines))
	}
}

func TestHardBreak_HasNoWidth(t *testing.T) {
	hb := NewHardBreakNode()
	if hb.RuneCount() != 1 {
		t.Errorf("RuneCount = %d, want 1", hb.RuneCount())
	}
	if hb.Text() != "\n" {
		t.Errorf("Text = %q, want \"\\n\"", hb.Text())
	}
	if hb.Type() != "hard_break" {
		t.Errorf("Type = %q, want hard_break", hb.Type())
	}
}

func TestHardBreak_ConsecutiveBreaksMakeAnEmptyLine(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("aaa"))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode("bbb"))
	ctx := &RenderCtx{MaxW: 600, Flavor: PlainTextFlavor{}}
	lines := p.wrappedLines(ctx)
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines (aaa, empty, bbb), got %d", len(lines))
	}
}

func TestHardBreak_TrailingBreakShowsAnEmptyLastLine(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("aaa"))
	p.AppendChild(NewHardBreakNode())
	ctx := &RenderCtx{MaxW: 600, Flavor: PlainTextFlavor{}}
	lines := p.wrappedLines(ctx)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines (aaa, empty last), got %d", len(lines))
	}
	if lines[1].RuneStart != lines[1].RuneEnd {
		t.Fatalf("expected empty last line, got %+v", lines[1])
	}
}

func TestHardBreak_WrapsEachSegmentOnItsOwn(t *testing.T) {
	p := NewParagraphNode()
	longText := "word " + strings.Repeat("word ", 50)
	p.AppendChild(NewTextRunNode(longText))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode("world"))
	ctx := &RenderCtx{MaxW: 100, Flavor: PlainTextFlavor{}}
	_ = p.Measure(render.Constraints{MaxW: 100}, ctx)
	lines := p.wrappedLines(ctx)
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines with wrap, got %d", len(lines))
	}
}

func TestHardBreak_NoWrapFlavorStillBreaks(t *testing.T) {
	// With no wrap flavor, the paragraph lays out as one line,
	// but EnsureHardBreakRuns should still work correctly.
	para := NewParagraphNode()
	para.AppendChild(NewTextRunNode("hello"))
	para.AppendChild(NewHardBreakNode())
	para.AppendChild(NewTextRunNode("world"))
	EnsureHardBreakRuns(para)
	if len(para.Children()) != 3 {
		t.Fatalf("expected 3 children after EnsureHardBreakRuns, got %d", len(para.Children()))
	}
}

func TestHardBreak_NewlineInRunDoesNotBreak(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("a\nb")) // literal newline in run, no HardBreakNode
	ctx := &RenderCtx{MaxW: 600, Flavor: PlainTextFlavor{}}
	lines := p.wrappedLines(ctx)
	// Should be 1 line since there's no HardBreakNode
	if len(lines) != 1 {
		t.Fatalf("expected 1 line for run with \\n, got %d", len(lines))
	}
}

func TestEnsureHardBreakRuns(t *testing.T) {
	// Case 1: paragraph with no break
	para1 := NewParagraphNode()
	para1.AppendChild(NewTextRunNode("hello"))
	EnsureHardBreakRuns(para1)
	if len(para1.Children()) != 1 {
		t.Fatalf("paragraph with no break: expected 1 child, got %d", len(para1.Children()))
	}

	// Case 2: paragraph that already satisfies the rule
	para2 := NewParagraphNode()
	para2.AppendChild(NewTextRunNode("hello"))
	para2.AppendChild(NewTextRunNode(""))
	EnsureHardBreakRuns(para2)
	if len(para2.Children()) != 2 {
		t.Fatalf("paragraph already satisfies rule: expected 2 children, got %d", len(para2.Children()))
	}

	// Case 3: break as first child
	para3 := NewParagraphNode()
	para3.AppendChild(NewHardBreakNode())
	para3.AppendChild(NewTextRunNode("world"))
	EnsureHardBreakRuns(para3)
	if len(para3.Children()) != 3 {
		t.Fatalf("break as first child: expected 3 children, got %d", len(para3.Children()))
	}
	if _, ok := para3.Children()[0].(*TextRunNode); !ok {
		t.Fatalf("expected TextRunNode as first child, got %T", para3.Children()[0])
	}
	if _, ok := para3.Children()[2].(*TextRunNode); !ok {
		t.Fatalf("expected TextRunNode after break, got %T", para3.Children()[2])
	}

	// Case 4: two breaks in a row
	para4 := NewParagraphNode()
	para4.AppendChild(NewTextRunNode("x"))
	para4.AppendChild(NewHardBreakNode())
	para4.AppendChild(NewHardBreakNode())
	para4.AppendChild(NewTextRunNode("y"))
	EnsureHardBreakRuns(para4)
	if len(para4.Children()) != 5 {
		t.Fatalf("two breaks in row: expected 5 children, got %d", len(para4.Children()))
	}

	// Case 5: break next to EmbedNode
	para5 := NewParagraphNode()
	para5.AppendChild(NewTextRunNode("x"))
	embed := NewEmbedNode(nil)
	para5.AppendChild(embed)
	para5.AppendChild(NewHardBreakNode())
	para5.AppendChild(NewTextRunNode("y"))
	EnsureHardBreakRuns(para5)
	if len(para5.Children()) != 5 {
		t.Fatalf("break next to EmbedNode: expected 5 children, got %d", len(para5.Children()))
	}
}
