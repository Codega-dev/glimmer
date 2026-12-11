package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestParagraph_Measure_WrapsWhenFlavorOptsIn(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("hello world this is a long paragraph"))
	ctx := &RenderCtx{MaxW: 7 * 10, Flavor: PlainTextFlavor{}}
	sz := p.Measure(render.Constraints{MaxW: 7 * 10}, ctx)
	if sz.H <= render.BasicTextHeight {
		t.Fatalf("expected wrap to produce >1 line, got H=%d", sz.H)
	}
}

func TestParagraph_Measure_NoWrapForCodeFlavor(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("abcdefghijklmnop"))
	ctx := &RenderCtx{MaxW: 7 * 5, Flavor: noWrapFlavor{}}
	sz := p.Measure(render.Constraints{MaxW: 7 * 5}, ctx)
	if sz.H != render.BasicTextHeight {
		t.Errorf("expected single line for non-wrapping flavor, got H=%d", sz.H)
	}
}

func TestEditor_CaretFromPoint_WrappedParagraph(t *testing.T) {
	e := NewEditorFromSource("e", "hello world", PlainTextFlavor{})
	defer e.Close()
	// Force a width that triggers wrap.
	// 8 cols of text plus the editor's own inset, so the wrap width is the
	// content width the assertions below reason about.
	pad := theme.EditorPadding(theme.Active().Tokens)
	e.Layout(render.Rect{X: 0, Y: 0, W: 7*8 + 12 + pad.Left + pad.Right, H: 200 + pad.Top + pad.Bottom})
	// Click somewhere in the second visual line.
	pos := e.caretFromPoint(render.Point{X: pad.Left + 14, Y: pad.Top + render.BasicTextHeight + 5})
	leaf := LeavesInOrder(e.Doc)[0]
	if pos.NodeID != leaf.NodeID() {
		t.Fatalf("caret should land on leaf %q, got %q", leaf.NodeID(), pos.NodeID)
	}
	// Second line starts at offset 6 ("world"), so a click 2 cols in
	// should give offset ≈ 8.
	if pos.Offset < 6 || pos.Offset > 11 {
		t.Errorf("caret offset out of expected range: %d", pos.Offset)
	}
}

// noWrapFlavor is a test-only flavor that returns SoftWrap=false.
type noWrapFlavor struct{ BaseFlavor }

func (noWrapFlavor) Name() string               { return "nowrap" }
func (noWrapFlavor) Parse(src string) Node      { return PlainTextFlavor{}.Parse(src) }
func (noWrapFlavor) Serialize(root Node) string { return PlainTextFlavor{}.Serialize(root) }
func (noWrapFlavor) SoftWrap() bool             { return false }
