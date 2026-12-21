package editors

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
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

// findPaintTheme installs the light high-contrast test theme and swaps
// FindMatch for an opaque marker, so pixels painted by paintFindMatches can
// be counted by exact colour. (An internal test cannot import themes,
// because themes imports editors.)
func findPaintTheme(t *testing.T) color.RGBA {
	t.Helper()
	hardBreakTestTheme(t)
	marker := color.RGBA{R: 0, G: 255, B: 0, A: 255}
	theme.Active().Editor.FindMatch = marker
	return marker
}

// findTintInRect counts marker pixels inside r and returns the leftmost x.
func findTintInRect(img *image.RGBA, x0, x1, y0, y1 int, marker color.RGBA) (count, minX int) {
	minX = -1
	b := img.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != marker {
				continue
			}
			count++
			if minX < 0 || x < minX {
				minX = x
			}
		}
	}
	return count, minX
}

func TestFindHighlightsMatchOnSecondLine(t *testing.T) {
	marker := findPaintTheme(t)
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditorRect(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 400, H: 200}, runA, hb, runB)
	e.OpenFind()
	e.findUpdateQuery("bbb")
	if len(e.find.Matches) != 1 {
		t.Fatalf("expected 1 match for `bbb`, got %d", len(e.find.Matches))
	}
	first := FirstPosition(e.Doc)
	e.Selection = Range{Anchor: first, Focus: first}

	surf := canvas.NewCPUSurface(400, 200)
	surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.paintFindMatches(surf)
	img := surf.Image()

	lo := e.layoutCache[p.NodeID()]
	heights := hardBreakHeights(e, p)
	top := lo.Origin.Y - e.offsetY
	firstCount, _ := findTintInRect(img, 0, 400, top, top+heights[0], marker)
	secondCount, _ := findTintInRect(img, 0, 400, top+heights[0], top+heights[0]+heights[1], marker)
	if firstCount != 0 {
		t.Errorf("first line row band has %d find-highlight pixels, want 0", firstCount)
	}
	if secondCount == 0 {
		t.Error("second line row band has no find-highlight pixels")
	}
}

func TestFindHighlightsMatchAcrossSoftWrap(t *testing.T) {
	marker := findPaintTheme(t)
	withDispatcher(t)
	e := NewEditorFromSource("e",
		"a range that spans two wrapped lines of proportional text",
		MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 200})
	block := e.Doc.Children()[0]
	blo, ok := e.layoutCache[block.NodeID()]
	if !ok {
		t.Fatal("paragraph was not laid out")
	}
	if len(blo.Wraps) < 2 {
		t.Fatalf("expected the paragraph to soft-wrap into at least 2 lines, got %d", len(blo.Wraps))
	}
	leaf := LeavesInOrder(e.Doc)[0]
	runes := []rune(leaf.Text())
	line0, line1 := blo.Wraps[0], blo.Wraps[1]
	start := line0.RuneEnd - 2
	if start < line0.RuneStart {
		start = line0.RuneStart
	}
	end := line1.RuneStart + 3
	if end > line1.RuneEnd {
		end = line1.RuneEnd
	}
	if end <= line0.RuneEnd {
		t.Fatalf("could not build a match crossing the wrap: start=%d end=%d line0=[%d,%d) line1=[%d,%d)",
			start, end, line0.RuneStart, line0.RuneEnd, line1.RuneStart, line1.RuneEnd)
	}
	query := string(runes[start:end])
	e.OpenFind()
	e.findUpdateQuery(query)
	if len(e.find.Matches) == 0 {
		t.Fatalf("query %q produced no matches", query)
	}
	first := FirstPosition(e.Doc)
	e.Selection = Range{Anchor: first, Focus: first}

	surf := canvas.NewCPUSurface(220, 200)
	surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.paintFindMatches(surf)
	img := surf.Image()

	scale := e.blockRenderScale(block)
	heights, _ := e.paragraphLineGeometry(block, scale, blo.Wraps)
	top := blo.Origin.Y - e.offsetY
	for i := 0; i < 2; i++ {
		y0 := top
		for j := 0; j < i; j++ {
			y0 += heights[j]
		}
		c, _ := findTintInRect(img, 0, 220, y0, y0+heights[i], marker)
		if c == 0 {
			t.Errorf("wrap line %d row band has no find-highlight pixels", i)
		}
	}
}

func TestFindHighlightAlignsWithGlyphs(t *testing.T) {
	marker := findPaintTheme(t)
	withDispatcher(t)
	e := NewEditorFromSource("e", "alpha beta gamma", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	e.OpenFind()
	e.findUpdateQuery("beta")
	if len(e.find.Matches) != 1 {
		t.Fatalf("expected 1 match for `beta`, got %d", len(e.find.Matches))
	}
	first := FirstPosition(e.Doc)
	e.Selection = Range{Anchor: first, Focus: first}

	surf := canvas.NewCPUSurface(400, 100)
	surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.paintFindMatches(surf)
	img := surf.Image()

	leaf := LeavesInOrder(e.Doc)[0]
	block := e.Doc.Children()[0]
	blo := e.layoutCache[block.NodeID()]
	wraps := blo.Wraps
	if len(wraps) == 0 {
		wraps = []render.WrapLine{{RuneStart: 0, RuneEnd: blockRuneCount(block)}}
	}
	line := wraps[0]
	startIdx := blockRuneIndex(block, leaf.NodeID(), 6)
	if startIdx < 0 {
		t.Fatal("beta's start did not map into the paragraph stream")
	}
	scale := e.blockRenderScale(block)
	bulletW := e.blockBulletPrefixWidth(block, scale)
	wantX := runeXOnLine(blo, bulletW, 0, line, startIdx)
	heights, _ := e.paragraphLineGeometry(block, scale, wraps)
	top := blo.Origin.Y - e.offsetY
	n, minX := findTintInRect(img, 0, 400, top, top+heights[0], marker)
	if n == 0 {
		t.Fatal("no find-highlight pixels painted for `beta`")
	}
	if minX != wantX {
		t.Errorf("find band starts at x=%d, want runeXOnLine start x=%d", minX, wantX)
	}
}

// TestFindSeedStopsAtHardBreak: selecting "aa", a hard break, and "bb"
// seeds the query with only "aa" — the single-line query field must not
// inherit the '\n' that selectedText inserts for the break.
func TestFindSeedStopsAtHardBreak(t *testing.T) {
	withDispatcher(t)
	runA := NewTextRunNode("aa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bb")
	e, _ := newHardBreakEditorRect(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 400, H: 200}, runA, hb, runB)
	layoutEditor(e)
	e.Selection = Range{
		Anchor: Position{NodeID: runA.NodeID(), Offset: 0},
		Focus:  Position{NodeID: runB.NodeID(), Offset: 2},
	}
	e.OpenFind()
	if got := e.find.Query; got != "aa" {
		t.Fatalf("query should be seeded with %q up to the hard break, got %q", "aa", got)
	}
	if got := e.find.queryInput.Text(); got != "aa" {
		t.Fatalf("query TextInput should mirror the cut seed, got %q", got)
	}
}

// TestFindSeedStopsAtBlockBoundary: selecting across two blocks seeds the
// query with only the text before the block-boundary '\n'.
func TestFindSeedStopsAtBlockBoundary(t *testing.T) {
	withDispatcher(t)
	e := NewEditorFromSource("e", "alpha\nbeta", PlainTextFlavor{})
	defer e.Close()
	layoutEditor(e)
	blocks := e.Doc.Children()
	startLeaf := LeavesInOrder(blocks[0])[0]
	endLeaf := LeavesInOrder(blocks[1])[0]
	e.Selection = Range{
		Anchor: Position{NodeID: startLeaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: endLeaf.NodeID(), Offset: 4},
	}
	e.OpenFind()
	if got := e.find.Query; got != "alpha" {
		t.Fatalf("query should be seeded with %q up to the block boundary, got %q", "alpha", got)
	}
	if got := e.find.queryInput.Text(); got != "alpha" {
		t.Fatalf("query TextInput should mirror the cut seed, got %q", got)
	}
}

// TestFindSeedStartingAtBreakIsEmpty: a selection whose text starts at a
// hard break cuts to "" — the query starts empty and nothing is matched,
// the same as a collapsed selection.
func TestFindSeedStartingAtBreakIsEmpty(t *testing.T) {
	withDispatcher(t)
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bb")
	e, _ := newHardBreakEditorRect(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 400, H: 200}, hb, runB)
	layoutEditor(e)
	e.Selection = Range{
		Anchor: Position{NodeID: hb.NodeID(), Offset: 0},
		Focus:  Position{NodeID: runB.NodeID(), Offset: 2},
	}
	e.OpenFind()
	if got := e.find.Query; got != "" {
		t.Fatalf("query should start empty when the seed starts at a break, got %q", got)
	}
	if len(e.find.Matches) != 0 {
		t.Fatalf("an empty query should match nothing, got %d matches", len(e.find.Matches))
	}
}

// TestFindNeverMatchesHardBreak: the query "\n" must not match the
// HardBreakNode leaf whose text is '\n'.
func TestFindNeverMatchesHardBreak(t *testing.T) {
	withDispatcher(t)
	runA := NewTextRunNode("aa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bb")
	e, _ := newHardBreakEditorRect(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 400, H: 200}, runA, hb, runB)
	layoutEditor(e)
	e.OpenFind()
	e.findUpdateQuery("\n")
	if len(e.find.Matches) != 0 {
		t.Fatalf("query %q should not match a hard break, got %d matches", "\n", len(e.find.Matches))
	}
}
