package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

func layoutEditor(e *Editor) {
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})
}

// withDispatcher swaps in a fresh dispatcher so dispatch.SetFocus and
// dispatch.Focused — which the find bar uses to track which TextInput
// owns the keyboard — are live during the test. Restores the previous
// dispatcher on cleanup.
func withDispatcher(t *testing.T) {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
}

func TestFind_OpenAndMatch(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "foo bar\nfoo baz\nqux", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)

	e.OpenFind()
	if e.find == nil {
		t.Fatal("OpenFind should create find state")
	}
	e.findUpdateQuery("foo")
	if got := len(e.find.Matches); got != 2 {
		t.Fatalf("expected 2 matches for `foo`, got %d", got)
	}
	if e.find.Current != 0 {
		t.Fatalf("expected current match 0 after query, got %d", e.find.Current)
	}
	if e.Selection.Anchor.Offset != 0 || e.Selection.Focus.Offset != 3 {
		t.Fatalf("selection should cover first match [0,3], got [%d,%d]",
			e.Selection.Anchor.Offset, e.Selection.Focus.Offset)
	}
}

func TestFind_NextPrevWrap(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "a x\nb x\nc x", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)

	e.OpenFind()
	e.findUpdateQuery("x")
	if len(e.find.Matches) != 3 {
		t.Fatalf("expected 3 matches, got %d", len(e.find.Matches))
	}
	e.findNext()
	if e.find.Current != 1 {
		t.Fatalf("findNext: expected current 1, got %d", e.find.Current)
	}
	e.findNext()
	e.findNext()
	if e.find.Current != 0 {
		t.Fatalf("findNext wrap: expected current 0, got %d", e.find.Current)
	}
	e.findPrev()
	if e.find.Current != 2 {
		t.Fatalf("findPrev wrap: expected current 2, got %d", e.find.Current)
	}
}

func TestFind_CaseInsensitive(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "Hello HELLO hello", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)

	e.OpenFind()
	e.findUpdateQuery("hello")
	if got := len(e.find.Matches); got != 3 {
		t.Fatalf("expected 3 case-insensitive matches, got %d", got)
	}
}

func TestFind_NoMatches(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "abc def", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)

	e.OpenFind()
	e.findUpdateQuery("zzz")
	if len(e.find.Matches) != 0 {
		t.Fatalf("expected 0 matches, got %d", len(e.find.Matches))
	}
	if e.find.Current != -1 {
		t.Fatalf("expected current -1 with no matches, got %d", e.find.Current)
	}
	e.findNext()
	e.findPrev()
}

func TestFind_CtrlFOpensViaKey(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "needle in haystack", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)

	ev := &core.KeyEvent{Key: core.KeyF, Modifiers: core.ModCtrl}
	if !e.handleFindKey(ev) {
		t.Fatal("Ctrl+F should be consumed by handleFindKey")
	}
	if e.find == nil {
		t.Fatal("Ctrl+F should open the find bar")
	}
	if !e.handleFindKey(&core.KeyEvent{Key: core.KeyEscape}) {
		t.Fatal("Esc should be consumed while find bar is open")
	}
	if e.find != nil {
		t.Fatal("Esc should close the find bar")
	}
}

func TestFind_SeedsFromSelection(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "alpha beta alpha", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 10},
	}
	e.OpenFind()
	if e.find.Query != "beta" {
		t.Fatalf("OpenFind should seed query from selection, got %q", e.find.Query)
	}
	if e.find.queryInput.Text() != "beta" {
		t.Fatalf("query TextInput should mirror seeded query, got %q", e.find.queryInput.Text())
	}
	if len(e.find.Matches) != 1 {
		t.Fatalf("expected 1 match for `beta`, got %d", len(e.find.Matches))
	}
}

// TestFind_TextInputEditsQuery drives the query field through its
// TextInput — SetText publishes Changed, which wires through to
// findUpdateQuery. This is the only path a real keystroke takes now
// that the field is a real widget.
func TestFind_TextInputEditsQuery(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "cat car cab", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)

	e.OpenFind()
	e.find.queryInput.SetText("ca")
	if e.find.Query != "ca" {
		t.Fatalf("query should be `ca`, got %q", e.find.Query)
	}
	if len(e.find.Matches) != 3 {
		t.Fatalf("expected 3 matches for `ca`, got %d", len(e.find.Matches))
	}
	// Deleting a char via SetText fires Changed too — the query mirror
	// shrinks and matches recompute.
	e.find.queryInput.SetText("c")
	if e.find.Query != "c" {
		t.Fatalf("query should be `c` after shrink, got %q", e.find.Query)
	}
}

// TestFind_DoubleClickWordSelect is the regression guard for the bug
// the find-bar rewrite fixes: double-clicking a word in the query
// field must select that word, exactly as it would in any other
// TextInput. Drives the OnDoubleClick handler the TextInput installs
// internally.
func TestFind_DoubleClickWordSelect(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "anything", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)

	e.OpenFind()
	e.find.queryInput.SetText("hello world")
	// Trigger Children() to drive the TextInput's bounds-sync — needed
	// so OnDoubleClick's hit-test resolves a position inside the text.
	_ = e.Children()
	q := e.find.queryInput
	// Click the middle of "hello" (rune offset ~2). pointForCaret-style
	// math isn't exposed; using the field's bounds + a small inset gets
	// us into the first word reliably for this fixed-width font.
	b := q.Bounds()
	pt := render.Point{X: b.X + 12, Y: b.Y + b.H/2}
	q.OnDoubleClick(&core.MouseEvent{Pos: pt, Button: core.MouseButtonLeft})
	if sel := q.SelectedText(); sel != "hello" {
		t.Fatalf("double-click should select the word under cursor, got %q", sel)
	}
}

func TestFind_DefocusOnEditorClick(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "abc xyz", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)
	e.OpenFind()
	if !e.findFieldFocused() {
		t.Fatal("OpenFind should focus the query field")
	}
	e.find.queryInput.SetText("x")
	if e.find.Query != "x" {
		t.Fatalf("query: got %q want %q", e.find.Query, "x")
	}
	// Click in the editor body — the editor's OnMouseDown forwards via
	// the dispatcher, but in the unit-test we drive OnMouseDown
	// directly and then manually move focus the way the dispatcher
	// would, so findFieldFocused flips back to false.
	leaf := LeavesInOrder(e.Doc)[0]
	pt := e.pointForPosition(Position{NodeID: leaf.NodeID(), Offset: 0})
	e.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: e.Bounds().X + pt.X, Y: e.Bounds().Y + pt.Y},
	})
	dispatch.SetFocus(e)
	if e.find == nil {
		t.Fatal("clicking in the editor should NOT close the find bar")
	}
	if e.findFieldFocused() {
		t.Fatal("clicking the editor body should defocus the find bar")
	}
}

func TestFind_TabCyclesFocus(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)
	e.OpenFind()
	if dispatch.Focused() != e.find.queryInput {
		t.Fatal("initial focus should be on the query field")
	}
	if !e.handleFindKey(&core.KeyEvent{Key: core.KeyTab}) {
		t.Fatal("Tab should be consumed while a find field is focused")
	}
	if dispatch.Focused() != e.find.replaceInput {
		t.Fatal("after first Tab focus should be on the replace field")
	}
	e.handleFindKey(&core.KeyEvent{Key: core.KeyTab})
	if dispatch.Focused() != e.find.queryInput {
		t.Fatal("after second Tab focus should wrap back to the query field")
	}
}

func TestFind_ReplaceTextInputAndReplaceCurrent(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "foo bar foo baz", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)
	e.OpenFind()
	e.findUpdateQuery("foo")
	if len(e.find.Matches) != 2 {
		t.Fatalf("expected 2 matches for `foo`, got %d", len(e.find.Matches))
	}
	e.handleFindKey(&core.KeyEvent{Key: core.KeyTab})
	if dispatch.Focused() != e.find.replaceInput {
		t.Fatal("expected replace focus after Tab")
	}
	e.find.replaceInput.SetText("FOO")
	if e.find.Replace != "FOO" {
		t.Fatalf("replace: got %q want %q", e.find.Replace, "FOO")
	}
	e.replaceCurrent()
	got := e.Flavor.Serialize(e.Doc)
	if got != "FOO bar foo baz" {
		t.Fatalf("after replaceCurrent: got %q want %q", got, "FOO bar foo baz")
	}
}

func TestFind_ReplaceAll(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "foo bar\nfoo baz\nfoo qux", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)
	e.OpenFind()
	e.findUpdateQuery("foo")
	e.find.Replace = "ZED"
	if len(e.find.Matches) != 3 {
		t.Fatalf("expected 3 matches, got %d", len(e.find.Matches))
	}
	e.replaceAll()
	got := e.Flavor.Serialize(e.Doc)
	want := "ZED bar\nZED baz\nZED qux"
	if got != want {
		t.Fatalf("after replaceAll: got %q want %q", got, want)
	}
	if len(e.find.Matches) != 0 {
		t.Fatalf("after replaceAll, matches for `foo` should be 0, got %d", len(e.find.Matches))
	}
}

func TestFind_ReplaceAcrossLines(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "ab ab ab\nxx ab", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)
	e.OpenFind()
	e.findUpdateQuery("ab")
	e.find.Replace = "CDE"
	if len(e.find.Matches) != 4 {
		t.Fatalf("expected 4 matches, got %d", len(e.find.Matches))
	}
	e.replaceAll()
	got := e.Flavor.Serialize(e.Doc)
	want := "CDE CDE CDE\nxx CDE"
	if got != want {
		t.Fatalf("after replaceAll: got %q want %q", got, want)
	}
}
