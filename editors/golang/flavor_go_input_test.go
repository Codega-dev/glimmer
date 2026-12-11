package golang

import "testing"
import "github.com/ricochet2200/glimmer/editors"

func TestGoFlavor_AutoClose_Bracket(t *testing.T) {
	e := editors.NewEditorFromSource("e", "", GoFlavor{})
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: 0},
	}
	if handled := (GoFlavor{}).OnTextInput(e, '('); !handled {
		t.Fatalf("auto-close should report handled")
	}
	if got := e.Source(); got != "()" {
		t.Fatalf("source after `(` = %q, want %q", got, "()")
	}
	if e.Selection.Focus.Offset != 1 {
		t.Fatalf("caret should sit between brackets at offset 1, got %d", e.Selection.Focus.Offset)
	}
}

func TestGoFlavor_AutoClose_DeclinesAdjacentToIdent(t *testing.T) {
	e := editors.NewEditorFromSource("e", "foo", GoFlavor{})
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	// Caret right between `f` and `o`.
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 1},
		Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: 1},
	}
	if handled := (GoFlavor{}).OnTextInput(e, '('); handled {
		t.Fatalf("should NOT auto-close when next char is alphanumeric")
	}
	if got := e.Source(); got != "foo" {
		t.Fatalf("source unchanged when not handled, got %q", got)
	}
}

func TestGoFlavor_SkipOver_ExistingCloser(t *testing.T) {
	e := editors.NewEditorFromSource("e", "()", GoFlavor{})
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	// Caret between brackets.
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 1},
		Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: 1},
	}
	if handled := (GoFlavor{}).OnTextInput(e, ')'); !handled {
		t.Fatalf("typing `)` over existing `)` should be handled (skip-over)")
	}
	if got := e.Source(); got != "()" {
		t.Fatalf("source should be unchanged, got %q", got)
	}
	if e.Selection.Focus.Offset != 2 {
		t.Fatalf("caret should advance past closer to offset 2, got %d", e.Selection.Focus.Offset)
	}
}

func TestGoFlavor_SkipOver_DeclinesWhenNoCloser(t *testing.T) {
	e := editors.NewEditorFromSource("e", "", GoFlavor{})
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: 0},
	}
	if handled := (GoFlavor{}).OnTextInput(e, ')'); handled {
		t.Fatalf("standalone `)` with empty buffer should fall through to default insert")
	}
}

func TestGoFlavor_AutoClose_DoubleQuote(t *testing.T) {
	e := editors.NewEditorFromSource("e", "", GoFlavor{})
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: 0},
	}
	GoFlavor{}.OnTextInput(e, '"')
	if got := e.Source(); got != `""` {
		t.Fatalf(`source after `+"`\"`"+` = %q, want %q`, got, `""`)
	}
	if e.Selection.Focus.Offset != 1 {
		t.Fatalf("caret should sit between quotes, got offset %d", e.Selection.Focus.Offset)
	}
}

func TestGoFlavor_AutoClose_QuoteSkipsOverExisting(t *testing.T) {
	e := editors.NewEditorFromSource("e", `""`, GoFlavor{})
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 1},
		Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: 1},
	}
	GoFlavor{}.OnTextInput(e, '"')
	if got := e.Source(); got != `""` {
		t.Fatalf("source should not gain a third quote, got %q", got)
	}
	if e.Selection.Focus.Offset != 2 {
		t.Fatalf("caret should step past closing quote to offset 2, got %d", e.Selection.Focus.Offset)
	}
}

func TestGoFlavor_OnTextInput_PassesThroughOtherRunes(t *testing.T) {
	e := editors.NewEditorFromSource("e", "", GoFlavor{})
	defer e.Close()
	if handled := (GoFlavor{}).OnTextInput(e, 'a'); handled {
		t.Fatalf("regular letters should not be handled by the flavor")
	}
}
