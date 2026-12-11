package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestEditor_HomeEndOnFlatLine(t *testing.T) {
	e := NewEditor("e", PlainTextFlavor{})
	defer e.Close()
	doc := PlainTextFlavor{}.Parse("hello world")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	e.Draw(core.NewOffscreenSurface(400, 200))

	leaf := LeavesInOrder(doc)[0]
	e.Selection = collapsedAt(leaf.NodeID(), 5) // mid-line

	if got := e.lineBoundary(e.Selection.Focus, false); got.Offset != 0 {
		t.Errorf("Home: offset %d, want 0", got.Offset)
	}
	if got := e.lineBoundary(e.Selection.Focus, true); got.Offset != leaf.RuneCount() {
		t.Errorf("End: offset %d, want %d (end of line)", got.Offset, leaf.RuneCount())
	}
}

func TestEditor_HomeEndOnWrappedLine(t *testing.T) {
	e := NewEditor("e", MarkdownFlavor{})
	defer e.Close()
	doc := MarkdownFlavor{}.Parse("the quick brown fox jumps over the lazy dog again and again")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 160, H: 400}) // narrow → soft-wraps
	e.Draw(core.NewOffscreenSurface(160, 400))

	leaf := LeavesInOrder(doc)[0]
	wraps := e.layoutCache[doc.Children()[0].NodeID()].Wraps
	if len(wraps) < 2 {
		t.Skip("paragraph did not wrap at this width")
	}
	// Caret on the second visual line — Home/End must land on that line's
	// bounds, not the whole paragraph's.
	second := wraps[1]
	e.Selection = collapsedAt(leaf.NodeID(), (second.RuneStart+second.RuneEnd)/2)

	if got := e.lineBoundary(e.Selection.Focus, false); got.Offset != second.RuneStart {
		t.Errorf("Home on wrap line 2: offset %d, want %d", got.Offset, second.RuneStart)
	}
	if got := e.lineBoundary(e.Selection.Focus, true); got.Offset != second.RuneEnd {
		t.Errorf("End on wrap line 2: offset %d, want %d", got.Offset, second.RuneEnd)
	}
}
