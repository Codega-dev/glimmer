//go:build !js

package golang

import (
	"context"
	"github.com/ricochet2200/glimmer/editors"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// insertGoLines pastes text that may contain '\n', splitting blocks at
// each newline — the same multiline path Ctrl+V uses. Local to the leaf
// tests; the base package carries its own copy for its paste paths.
func insertGoLines(e *editors.Editor, text string) {
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		if i > 0 {
			e.SplitNode(e.Selection.Focus)
		}
		if line != "" {
			e.InsertText(e.Selection.Focus, line)
		}
	}
}

func TestGoFlavor_Roundtrip(t *testing.T) {
	flavor := GoFlavor{}
	src := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hi\")\n}"
	doc := flavor.Parse(src)
	if got := flavor.Serialize(doc); got != src {
		t.Fatalf("roundtrip:\n got %q\nwant %q", got, src)
	}
}

func TestGoFlavor_TokenizesKeywords(t *testing.T) {
	flavor := GoFlavor{}
	doc := flavor.Parse("package main\nfunc f() int { return 42 }")
	leaves := editors.LeavesInOrder(doc)
	if len(leaves) != 2 {
		t.Fatalf("expected 2 line leaves, got %d", len(leaves))
	}
	spans, ok := leaves[1].Attr("spans").([]editors.HighlightSpan)
	if !ok {
		t.Fatalf("expected spans attr on second line, got %T", leaves[1].Attr("spans"))
	}
	gotKeyword := false
	gotNumber := false
	for _, s := range spans {
		if s.Kind == "keyword" {
			gotKeyword = true
		}
		if s.Kind == "number" {
			gotNumber = true
		}
	}
	if !gotKeyword {
		t.Errorf("expected at least one keyword span; got %+v", spans)
	}
	if !gotNumber {
		t.Errorf("expected a number span (42); got %+v", spans)
	}
}

func TestGoFlavor_ValidateOK(t *testing.T) {
	flavor := GoFlavor{}
	doc := flavor.Parse("package main\n\nfunc f() int { return 1 }")
	if d := flavor.Validate(context.Background(), doc); len(d) != 0 {
		t.Fatalf("clean code should validate; got %+v", d)
	}
}

func TestGoFlavor_ValidateReportsParseError(t *testing.T) {
	flavor := GoFlavor{}
	// Missing closing brace on the function.
	doc := flavor.Parse("package main\n\nfunc f() int { return 1\n")
	d := flavor.Validate(context.Background(), doc)
	if len(d) == 0 {
		t.Fatalf("malformed code should produce diagnostics")
	}
	gotError := false
	for _, diag := range d {
		if diag.Severity == editors.SeverityError && diag.Source == "go" {
			gotError = true
		}
	}
	if !gotError {
		t.Fatalf("expected at least one Go error diagnostic; got %+v", d)
	}
}

// TestGoFlavor_RehighlightAfterPaste guards the bug "pasting Go code
// loses syntax highlighting" — Parse stamps spans once, so any later
// edit (paste, type) drops the new runes into unstyled leaves unless
// RegisterValidators wires the post-change rehighlight pass.
func TestGoFlavor_RehighlightAfterPaste(t *testing.T) {
	flavor := GoFlavor{}
	e := editors.NewEditorFromSource("e", "package main\n", flavor)
	defer e.Close()
	flavor.RegisterValidators(e)

	// Park the caret at the end of the doc and paste a real Go snippet
	// through the same multiline path Ctrl+V uses. After the paste, the
	// `func` keyword must carry a "keyword" span — not the bare runes
	// the unrehighlighted paste would leave behind.
	last := editors.LeavesInOrder(e.Doc)
	end := editors.Position{NodeID: last[len(last)-1].NodeID(), Offset: last[len(last)-1].RuneCount()}
	e.Selection = editors.Range{Anchor: end, Focus: end}
	insertGoLines(e, "func f() int { return 42 }")

	// Find the leaf containing "func" and check its spans.
	var target editors.Node
	for _, leaf := range editors.LeavesInOrder(e.Doc) {
		if leaf.Text() == "func f() int { return 42 }" {
			target = leaf
			break
		}
	}
	if target == nil {
		t.Fatalf("could not find pasted leaf in %q", e.Source())
	}
	spans, ok := target.Attr("spans").([]editors.HighlightSpan)
	if !ok || len(spans) == 0 {
		t.Fatalf("pasted line has no spans; got %T %v", target.Attr("spans"), target.Attr("spans"))
	}
	keyword := false
	number := false
	for _, s := range spans {
		if s.Kind == "keyword" {
			keyword = true
		}
		if s.Kind == "number" {
			number = true
		}
	}
	if !keyword {
		t.Errorf("expected 'keyword' span on pasted 'func'; got %+v", spans)
	}
	if !number {
		t.Errorf("expected 'number' span on pasted '42'; got %+v", spans)
	}
}

// TestGoFlavor_RehighlightAfterTyping covers the typing path (same
// bug, different gesture): typed runes must also pick up spans.
func TestGoFlavor_RehighlightAfterTyping(t *testing.T) {
	flavor := GoFlavor{}
	e := editors.NewEditorFromSource("e", "package main\n", flavor)
	defer e.Close()
	flavor.RegisterValidators(e)

	leaves := editors.LeavesInOrder(e.Doc)
	end := editors.Position{NodeID: leaves[len(leaves)-1].NodeID(), Offset: leaves[len(leaves)-1].RuneCount()}
	e.Selection = editors.Range{Anchor: end, Focus: end}
	e.InsertText(e.Selection.Focus, "var x int")

	var target editors.Node
	for _, leaf := range editors.LeavesInOrder(e.Doc) {
		if leaf.Text() == "var x int" {
			target = leaf
			break
		}
	}
	if target == nil {
		t.Fatalf("did not find typed leaf in %q", e.Source())
	}
	spans, _ := target.Attr("spans").([]editors.HighlightSpan)
	if len(spans) == 0 {
		t.Fatalf("typed text 'var x int' has no spans")
	}
	keyword := false
	for _, s := range spans {
		if s.Kind == "keyword" {
			keyword = true
		}
	}
	if !keyword {
		t.Errorf("expected 'keyword' span on typed 'var'; got %+v", spans)
	}
}

func TestGoFlavor_ByteOffsetAttrSet(t *testing.T) {
	flavor := GoFlavor{}
	doc := flavor.Parse("a\nbb\nccc")
	leaves := editors.LeavesInOrder(doc)
	expected := []int{0, 2, 5}
	for i, leaf := range leaves {
		got, _ := leaf.Attr("byteOffset").(int)
		if got != expected[i] {
			t.Errorf("leaf %d: byteOffset=%d want %d", i, got, expected[i])
		}
	}
}

func TestGoPositionFromOffset(t *testing.T) {
	doc := GoFlavor{}.Parse("abc\nde\nfgh")
	leaves := editors.LeavesInOrder(doc)
	// Offset 4 = 'd' (after the first '\n' at offset 3).
	p := goPositionFromOffset(doc, 4)
	if p.NodeID != leaves[1].NodeID() || p.Offset != 0 {
		t.Errorf("offset 4 → %+v want leaf1 offset 0", p)
	}
	// Offset 6 = '\n' at end of "de"; goes to end of leaf 1 (offset 2).
	p = goPositionFromOffset(doc, 6)
	if p.NodeID != leaves[1].NodeID() || p.Offset != 2 {
		t.Errorf("offset 6 → %+v want leaf1 offset 2", p)
	}
}

func TestGoFlavor_EnterAutoIndent_PreservesIndent(t *testing.T) {
	e := editors.NewEditorFromSource("e", "func main() {\n\tfoo()", GoFlavor{})
	defer e.Close()
	leaves := editors.LeavesInOrder(e.Doc)
	// Caret at end of "\tfoo()" line.
	end := editors.Position{NodeID: leaves[1].NodeID(), Offset: leaves[1].RuneCount()}
	e.Selection = editors.Range{Anchor: end, Focus: end}
	if !goEnterAutoIndent(e) {
		t.Fatal("handler should report handled")
	}
	got := e.Source()
	want := "func main() {\n\tfoo()\n\t"
	if got != want {
		t.Fatalf("after Enter:\n got %q\nwant %q", got, want)
	}
}

func TestGoFlavor_EnterAutoIndent_AddsExtraAfterOpenBrace(t *testing.T) {
	e := editors.NewEditorFromSource("e", "func main() {", GoFlavor{})
	defer e.Close()
	leaves := editors.LeavesInOrder(e.Doc)
	end := editors.Position{NodeID: leaves[0].NodeID(), Offset: leaves[0].RuneCount()}
	e.Selection = editors.Range{Anchor: end, Focus: end}
	goEnterAutoIndent(e)
	got := e.Source()
	want := "func main() {\n\t"
	if got != want {
		t.Fatalf("after Enter at open brace:\n got %q\nwant %q", got, want)
	}
}

func TestGoFlavor_TabIndent_InsertsTabAtCaret(t *testing.T) {
	e := editors.NewEditorFromSource("e", "abc", GoFlavor{})
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	mid := editors.Position{NodeID: leaf.NodeID(), Offset: 1}
	e.Selection = editors.Range{Anchor: mid, Focus: mid}
	goTabIndent(e)
	if got := e.Source(); got != "a\tbc" {
		t.Fatalf("tab insert: got %q want %q", got, "a\tbc")
	}
}

func TestGoFlavor_TabIndent_IndentsSelectedLines(t *testing.T) {
	e := editors.NewEditorFromSource("e", "one\ntwo\nthree", GoFlavor{})
	defer e.Close()
	leaves := editors.LeavesInOrder(e.Doc)
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaves[0].NodeID(), Offset: 0},
		Focus:  editors.Position{NodeID: leaves[2].NodeID(), Offset: 1},
	}
	goTabIndent(e)
	want := "\tone\n\ttwo\n\tthree"
	if got := e.Source(); got != want {
		t.Fatalf("multi-line tab:\n got %q\nwant %q", got, want)
	}
}

func TestGoFlavor_ShiftTabOutdent_StripsTab(t *testing.T) {
	e := editors.NewEditorFromSource("e", "\tone\n\ttwo", GoFlavor{})
	defer e.Close()
	leaves := editors.LeavesInOrder(e.Doc)
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaves[0].NodeID(), Offset: 0},
		Focus:  editors.Position{NodeID: leaves[1].NodeID(), Offset: 1},
	}
	goShiftTabOutdent(e)
	if got := e.Source(); got != "one\ntwo" {
		t.Fatalf("shift+tab outdent: got %q want %q", got, "one\ntwo")
	}
}

func TestGoFlavor_CommentToggle_AddsComments(t *testing.T) {
	e := editors.NewEditorFromSource("e", "foo()\nbar()", GoFlavor{})
	defer e.Close()
	leaves := editors.LeavesInOrder(e.Doc)
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaves[0].NodeID(), Offset: 0},
		Focus:  editors.Position{NodeID: leaves[1].NodeID(), Offset: 1},
	}
	goCommentToggle(e)
	want := "// foo()\n// bar()"
	if got := e.Source(); got != want {
		t.Fatalf("toggle on:\n got %q\nwant %q", got, want)
	}
	// Toggling again should remove them.
	leaves = editors.LeavesInOrder(e.Doc)
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaves[0].NodeID(), Offset: 0},
		Focus:  editors.Position{NodeID: leaves[1].NodeID(), Offset: 1},
	}
	goCommentToggle(e)
	if got := e.Source(); got != "foo()\nbar()" {
		t.Fatalf("toggle off: got %q want %q", got, "foo()\nbar()")
	}
}

func TestNewGoEditor_RegistersAnalyzers(t *testing.T) {
	e := NewGoEditor("g")
	defer e.Close()
	if got := len(e.Validators); got != len(DefaultGoAnalyzers()) {
		t.Fatalf("expected %d validators, got %d", len(DefaultGoAnalyzers()), got)
	}
}

func TestGoFlavor_HighlightsBuiltinAsFunction(t *testing.T) {
	doc := GoFlavor{}.Parse("len(x)")
	leaf := editors.LeavesInOrder(doc)[0]
	spans, _ := leaf.Attr("spans").([]editors.HighlightSpan)
	got := false
	for _, s := range spans {
		if s.Kind == "function" && s.Start == 0 && s.End == 3 {
			got = true
		}
	}
	if !got {
		t.Fatalf("expected `len` span tagged as function; got %+v", spans)
	}
}

func TestGoFlavor_HighlightsPredeclaredTypeAsType(t *testing.T) {
	doc := GoFlavor{}.Parse("var x int")
	leaf := editors.LeavesInOrder(doc)[0]
	spans, _ := leaf.Attr("spans").([]editors.HighlightSpan)
	got := false
	for _, s := range spans {
		if s.Kind == "type" && s.Start == 6 && s.End == 9 {
			got = true
		}
	}
	if !got {
		t.Fatalf("expected `int` span tagged as type; got %+v", spans)
	}
}

func TestGoFlavor_HighlightsNilAsKeyword(t *testing.T) {
	doc := GoFlavor{}.Parse("x := nil")
	leaf := editors.LeavesInOrder(doc)[0]
	spans, _ := leaf.Attr("spans").([]editors.HighlightSpan)
	got := false
	for _, s := range spans {
		if s.Kind == "keyword" && s.Start == 5 && s.End == 8 {
			got = true
		}
	}
	if !got {
		t.Fatalf("expected `nil` span tagged as keyword; got %+v", spans)
	}
}

func TestGoFlavor_DoesNotHighlightUserIdent(t *testing.T) {
	doc := GoFlavor{}.Parse("foo := 1")
	leaf := editors.LeavesInOrder(doc)[0]
	spans, _ := leaf.Attr("spans").([]editors.HighlightSpan)
	for _, s := range spans {
		if s.Start == 0 && s.End == 3 {
			t.Fatalf("user identifier `foo` should be uncolored; got kind %q", s.Kind)
		}
	}
}

// TestGoFlavor_AltIJKL_MovesCaret regresses the homerow caret navigation
// added to GoFlavor.Keymap(). Each direction must change focus
// (delegating to the same helpers ArrowLeft/Right/Up/Down use) and
// collapse the selection. The exact landing offset for I/K depends on
// the editor's layout cache (column-preserving vertical movement), so
// this test only asserts the focus block — the helper behavior is
// covered by the arrow-key tests.
func TestGoFlavor_AltIJKL_MovesCaret(t *testing.T) {
	src := "ab\ncd\nef"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()
	mid := editors.LeavesInOrder(blocks[1])[0] // "cd"
	start := editors.Position{NodeID: mid.NodeID(), Offset: 1}

	cases := []struct {
		name    string
		key     core.Key
		wantBlk int
	}{
		{"Alt+J left", core.KeyJ, 1},  // stays in "cd", offset 0
		{"Alt+L right", core.KeyL, 1}, // stays in "cd", offset 2
		{"Alt+I up", core.KeyI, 0},    // up to "ab"
		{"Alt+K down", core.KeyK, 2},  // down to "ef"
	}
	for _, tc := range cases {
		e.Selection = editors.Range{Anchor: start, Focus: start}
		ev := &core.KeyEvent{Key: tc.key, Modifiers: core.ModAlt}
		e.OnKeyDown(ev)
		if !ev.Handled {
			t.Errorf("%s: event not handled", tc.name)
			continue
		}
		wantLeaf := editors.LeavesInOrder(blocks[tc.wantBlk])[0]
		if e.Selection.Focus.NodeID != wantLeaf.NodeID() {
			t.Errorf("%s: Focus.NodeID = %v, want %v (block %d)",
				tc.name, e.Selection.Focus.NodeID, wantLeaf.NodeID(), tc.wantBlk)
		}
		if !e.Selection.IsCollapsed() {
			t.Errorf("%s: selection should collapse, got Anchor=%+v Focus=%+v",
				tc.name, e.Selection.Anchor, e.Selection.Focus)
		}
	}

	// Spot-check horizontal offsets — these don't depend on layout cache.
	e.Selection = editors.Range{Anchor: start, Focus: start}
	ev := &core.KeyEvent{Key: core.KeyJ, Modifiers: core.ModAlt}
	e.OnKeyDown(ev)
	if e.Selection.Focus.Offset != 0 {
		t.Errorf("Alt+J: Focus.Offset = %d, want 0", e.Selection.Focus.Offset)
	}
	e.Selection = editors.Range{Anchor: start, Focus: start}
	ev = &core.KeyEvent{Key: core.KeyL, Modifiers: core.ModAlt}
	e.OnKeyDown(ev)
	if e.Selection.Focus.Offset != 2 {
		t.Errorf("Alt+L: Focus.Offset = %d, want 2", e.Selection.Focus.Offset)
	}
}

func TestGoFlavor_AltIJKL_ShiftExtendsSelection(t *testing.T) {
	e := editors.NewEditorFromSource("e", "abc", GoFlavor{})
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	at := editors.Position{NodeID: leaf.NodeID(), Offset: 1}
	e.Selection = editors.Range{Anchor: at, Focus: at}
	ev := &core.KeyEvent{Key: core.KeyL, Modifiers: core.ModAlt | core.ModShift}
	e.OnKeyDown(ev)
	if !ev.Handled {
		t.Fatal("Alt+Shift+L: event not handled")
	}
	if e.Selection.Anchor != at {
		t.Errorf("Anchor moved: got %+v want %+v (sticky)", e.Selection.Anchor, at)
	}
	if e.Selection.Focus.Offset != 2 {
		t.Errorf("Focus.Offset = %d, want 2 (extended right by one)", e.Selection.Focus.Offset)
	}
}
