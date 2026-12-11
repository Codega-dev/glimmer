package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// layoutEditorForPoint prepares e for point mapping: Measure populates
// the layout cache caretFromPoint reads, Layout gives it bounds.
func layoutEditorForPoint(e *Editor) {
	e.Measure(render.Constraints{MaxW: 600})
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
}

// TestEditor_SelectWordAtPoint is the programmatic double-click: the
// design surface owns the gesture while the editor is hit-transparent,
// then hands it a focused word selection.
func TestEditor_SelectWordAtPoint(t *testing.T) {
	e := NewEditorFromSource("e", "hello world", PlainTextFlavor{})
	defer e.Close()
	layoutEditorForPoint(e)
	if !e.SelectWordAtPoint(render.Point{X: 4, Y: 4}) {
		t.Fatal("SelectWordAtPoint resolved nothing at the first word")
	}
	leaf := FindNode(e.Doc, e.Selection.Anchor.NodeID)
	if leaf == nil || leaf.Text()[e.Selection.Anchor.Offset:e.Selection.Focus.Offset] != "hello" {
		t.Errorf("word selection = %+v, want hello", e.Selection)
	}
}

// TestEditor_CaretAtPoint is the programmatic single-click: collapse the
// caret onto the clicked position.
func TestEditor_CaretAtPoint(t *testing.T) {
	e := NewEditorFromSource("e", "hello world", PlainTextFlavor{})
	defer e.Close()
	layoutEditorForPoint(e)
	e.Selection = Range{
		Anchor: FirstPosition(e.Doc), Focus: LastPosition(e.Doc),
	}
	if !e.CaretAtPoint(render.Point{X: 4, Y: 4}) {
		t.Fatal("CaretAtPoint resolved nothing")
	}
	if !e.Selection.IsCollapsed() {
		t.Errorf("CaretAtPoint left %+v, want collapsed", e.Selection)
	}
}

// TestEditor_PointMappingEmptyDoc guards the entry edge: mapping on an
// empty document must not panic, whether or not it resolves.
func TestEditor_PointMappingEmptyDoc(t *testing.T) {
	e := NewEditor("", nil)
	defer e.Close()
	layoutEditorForPoint(e)
	_ = e.SelectWordAtPoint(render.Point{X: 4, Y: 4})
	_ = e.CaretAtPoint(render.Point{X: 4, Y: 4})
}
