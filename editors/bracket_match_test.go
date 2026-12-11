package editors

import "testing"

func TestFindBracketAtCaret_PrefersLeft(t *testing.T) {
	doc := PlainTextFlavor{}.Parse("a)b")
	leaf := LeavesInOrder(doc)[0]
	// Caret immediately after `)`.
	r, pos, ok := findBracketAtCaret(doc, Position{NodeID: leaf.NodeID(), Offset: 2})
	if !ok || r != ')' {
		t.Fatalf("want `)` to the left; got r=%q ok=%v", r, ok)
	}
	if pos.Offset != 1 {
		t.Errorf("pos offset = %d want 1", pos.Offset)
	}
}

func TestFindBracketAtCaret_FallsBackToRight(t *testing.T) {
	doc := PlainTextFlavor{}.Parse("a(b")
	leaf := LeavesInOrder(doc)[0]
	r, pos, ok := findBracketAtCaret(doc, Position{NodeID: leaf.NodeID(), Offset: 1})
	if !ok || r != '(' {
		t.Fatalf("want `(` to the right; got r=%q ok=%v", r, ok)
	}
	if pos.Offset != 1 {
		t.Errorf("pos offset = %d want 1", pos.Offset)
	}
}

func TestFindBracketAtCaret_NoBracket(t *testing.T) {
	doc := PlainTextFlavor{}.Parse("abc")
	leaf := LeavesInOrder(doc)[0]
	if _, _, ok := findBracketAtCaret(doc, Position{NodeID: leaf.NodeID(), Offset: 1}); ok {
		t.Fatalf("expected no bracket; got one")
	}
}

func TestFindMatchingBracket_SameLineForward(t *testing.T) {
	doc := PlainTextFlavor{}.Parse("foo(bar)baz")
	leaf := LeavesInOrder(doc)[0]
	open := Position{NodeID: leaf.NodeID(), Offset: 3}
	got, ok := findMatchingBracket(doc, open, '(')
	if !ok {
		t.Fatal("expected match")
	}
	if got.Offset != 7 {
		t.Errorf("close offset = %d want 7", got.Offset)
	}
}

func TestFindMatchingBracket_SameLineBackward(t *testing.T) {
	doc := PlainTextFlavor{}.Parse("foo(bar)baz")
	leaf := LeavesInOrder(doc)[0]
	close := Position{NodeID: leaf.NodeID(), Offset: 7}
	got, ok := findMatchingBracket(doc, close, ')')
	if !ok {
		t.Fatal("expected match")
	}
	if got.Offset != 3 {
		t.Errorf("open offset = %d want 3", got.Offset)
	}
}

func TestFindMatchingBracket_NestedRespected(t *testing.T) {
	// Outer `{...}` with an inner `()`. Match for outer `{` at offset 0
	// must find `}` at offset 9, not `}` of the inner pair (which doesn't
	// exist — the test confirms nesting still increments depth correctly).
	doc := PlainTextFlavor{}.Parse("{a(b)c{d}}")
	leaf := LeavesInOrder(doc)[0]
	open := Position{NodeID: leaf.NodeID(), Offset: 0}
	got, ok := findMatchingBracket(doc, open, '{')
	if !ok {
		t.Fatal("expected match")
	}
	if got.Offset != 9 {
		t.Errorf("close offset = %d want 9 (outer `}`)", got.Offset)
	}
}

func TestFindMatchingBracket_AcrossLines(t *testing.T) {
	doc := PlainTextFlavor{}.Parse("func main() {\n\tfoo()\n}")
	leaves := LeavesInOrder(doc)
	// Position of `{` at end of first line.
	openLeaf := leaves[0]
	openOff := len([]rune(openLeaf.Text())) - 1 // `{` is the last char
	if r := []rune(openLeaf.Text())[openOff]; r != '{' {
		t.Fatalf("setup: expected `{` at offset %d, got %q", openOff, r)
	}
	open := Position{NodeID: openLeaf.NodeID(), Offset: openOff}
	got, ok := findMatchingBracket(doc, open, '{')
	if !ok {
		t.Fatal("expected match")
	}
	closeLeaf := leaves[2]
	if got.NodeID != closeLeaf.NodeID() || got.Offset != 0 {
		t.Errorf("got %+v, want leaf2 offset 0", got)
	}
}

func TestFindMatchingBracket_Unbalanced(t *testing.T) {
	doc := PlainTextFlavor{}.Parse("foo(bar")
	leaf := LeavesInOrder(doc)[0]
	open := Position{NodeID: leaf.NodeID(), Offset: 3}
	if _, ok := findMatchingBracket(doc, open, '('); ok {
		t.Fatal("unbalanced source should not return a match")
	}
}
