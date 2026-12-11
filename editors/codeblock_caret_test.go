package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestCodeBlock_ClickLastLineLandsOnThatLine is the regression for "clicking
// a word on the bottom row of a code block moves the caret to the right
// column but the wrong line." A code block carries no Wraps/RuneOffsets, so
// caretFromPoint must resolve it against the same monospace geometry
// CodeBlockNode.Paint uses (pad inset + one hard line per "\n"), not the
// single-line fallback that maps by X alone.
func TestCodeBlock_ClickLastLineLandsOnThatLine(t *testing.T) {
	src := "```\nline one\nline two\nlast line here\n```"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})

	cb, ok := e.Doc.Children()[0].(*CodeBlockNode)
	if !ok {
		t.Fatalf("first block is %T, want *CodeBlockNode", e.Doc.Children()[0])
	}
	lines := strings.Split(cb.CodeText(), "\n")
	if len(lines) != 3 {
		t.Fatalf("code lines = %d (%q), want 3", len(lines), cb.CodeText())
	}
	lastStart := len([]rune(lines[0])) + 1 + len([]rune(lines[1])) + 1 // start offset of "last line here"
	lastEnd := lastStart + len([]rune(lines[2]))

	lo := e.layoutCache[cb.NodeID()]
	pad, _ := themedCodeBlockGeom()
	lineH, _, attr := codeBlockLine(metricsFor(e.Flavor))
	adv := render.MeasureRichText("x", attr)

	// Click roughly over "specific"-like column 5 on the LAST (3rd) line.
	col := 5
	pt := render.Point{
		X: lo.Origin.X + pad + col*adv + 1, // just inside cell `col`, before its midpoint
		Y: lo.Origin.Y + pad + 2*lineH + lineH/2,
	}
	got := e.caretFromPoint(pt)

	if got.Offset < lastStart || got.Offset > lastEnd {
		t.Fatalf("click on last line landed at offset %d, want within [%d,%d] (the last line)",
			got.Offset, lastStart, lastEnd)
	}
	if want := lastStart + col; got.Offset != want {
		t.Errorf("column mapping off: got offset %d, want %d (col %d of last line)", got.Offset, want, col)
	}
}
