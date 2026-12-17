package editors

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// newHardBreakEditorAt builds an editor holding a single paragraph of the
// supplied inline leaves, lays it out, and parks the selection at its start.
func newHardBreakEditorAt(t *testing.T, fl Flavor, rect render.Rect, p *ParagraphNode) (*Editor, *ParagraphNode) {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	e := NewEditor("e", fl)
	t.Cleanup(e.Close)
	doc := NewDocNode()
	doc.AppendChild(p)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	first := FirstPosition(doc)
	e.Selection = Range{Anchor: first, Focus: first}
	e.Layout(rect)
	return e, p
}

func newHardBreakEditorRect(t *testing.T, fl Flavor, rect render.Rect, kids ...Node) (*Editor, *ParagraphNode) {
	t.Helper()
	p := NewParagraphNode()
	for _, ch := range kids {
		p.AppendChild(ch)
	}
	return newHardBreakEditorAt(t, fl, rect, p)
}

func newHardBreakEditor(t *testing.T, fl Flavor, kids ...Node) (*Editor, *ParagraphNode) {
	t.Helper()
	return newHardBreakEditorRect(t, fl, render.Rect{X: 0, Y: 0, W: 600, H: 400}, kids...)
}

func hardBreakWraps(t *testing.T, e *Editor, p *ParagraphNode) []render.WrapLine {
	t.Helper()
	lo, ok := e.layoutCache[p.NodeID()]
	if !ok {
		t.Fatalf("paragraph %q was not laid out", p.NodeID())
	}
	return lo.Wraps
}

func hardBreakHeights(e *Editor, p *ParagraphNode) []int {
	lo := e.layoutCache[p.NodeID()]
	heights, _ := e.paragraphLineGeometry(p, e.blockRenderScale(p), lo.Wraps)
	return heights
}

func hardBreakLineTopY(e *Editor, p *ParagraphNode, line int) int {
	lo := e.layoutCache[p.NodeID()]
	heights, unspaced := e.paragraphLineGeometry(p, e.blockRenderScale(p), lo.Wraps)
	return lo.Origin.Y + lineTextTop(heights, unspaced, line)
}

func assertHardBreakLine(t *testing.T, got render.WrapLine, start, end int) {
	t.Helper()
	if got.RuneStart != start || got.RuneEnd != end {
		t.Errorf("line = [%d,%d), want [%d,%d)", got.RuneStart, got.RuneEnd, start, end)
	}
}

// hardBreakTestTheme installs a high-contrast light theme with a magenta
// selection colour and 1.4 paragraph line spacing so CPU-surface scans can
// separate the two painted rows. (An internal test cannot import themes,
// because themes imports editors.)
func hardBreakTestTheme(t *testing.T) {
	t.Helper()
	prevTheme := theme.Active()
	prevScale := render.UIScale()
	render.SetUIScale(1)
	paper := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	ink := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	th := &theme.Theme{Tokens: theme.Tokens{
		SpacingBase:      4,
		OnSurface:        ink,
		OnSurfaceVariant: ink,
		SurfaceHighest:   paper,
		SurfaceHigh:      paper,
		SurfaceLow:       paper,
		SurfaceDim:       paper,
		Outline:          color.RGBA{R: 180, G: 180, B: 180, A: 255},
		OutlineVariant:   color.RGBA{R: 180, G: 180, B: 180, A: 255},
	}}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleParagraph] = theme.TextStyle{FontSize: 16, LineSpacing: 1.4}
	th.Editor.Selection = color.RGBA{R: 255, G: 0, B: 255, A: 255}
	th.Editor.Caret = ink
	theme.SetTheme(th)
	t.Cleanup(func() {
		theme.SetTheme(prevTheme)
		render.SetUIScale(prevScale)
	})
}

func TestHardBreak_StartsANewVisualLine(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	lines := hardBreakWraps(t, e, p)
	if len(lines) != 2 {
		t.Fatalf("expected 2 visual lines, got %d: %+v", len(lines), lines)
	}
	assertHardBreakLine(t, lines[0], 0, 3)
	assertHardBreakLine(t, lines[1], 4, 7)
	heights := hardBreakHeights(e, p)
	lo := e.layoutCache[p.NodeID()]
	if len(heights) != 2 || lo.Size.H != heights[0]+heights[1] {
		t.Errorf("paragraph height %d, want two line pitches %v", lo.Size.H, heights)
	}
}

func TestHardBreak_HasNoWidth(t *testing.T) {
	hb := NewHardBreakNode()
	if hb.Type() != "hard_break" {
		t.Errorf("Type = %q, want hard_break", hb.Type())
	}
	if hb.Text() != "\n" {
		t.Errorf("Text = %q, want newline", hb.Text())
	}
	if hb.RuneCount() != 1 {
		t.Errorf("RuneCount = %d, want 1", hb.RuneCount())
	}
	if !hb.IsLeaf() || hb.IsBlock() {
		t.Errorf("HardBreakNode leaf=%v block=%v, want leaf and not block", hb.IsLeaf(), hb.IsBlock())
	}
	if len(hb.Children()) != 0 {
		t.Errorf("HardBreakNode children = %d, want 0", len(hb.Children()))
	}
	if sz := hb.Measure(render.Constraints{MaxW: 100}, &RenderCtx{}); sz != (render.Size{}) {
		t.Errorf("Measure = %+v, want zero size", sz)
	}
	hb.SetText("changed")
	if hb.Text() != "\n" {
		t.Errorf("SetText changed hard break text to %q", hb.Text())
	}

	runA := NewTextRunNode("aaa")
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	lines := hardBreakWraps(t, e, p)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %+v", len(lines), lines)
	}
	offs := e.layoutCache[p.NodeID()].RuneOffsets
	if len(offs) != 8 {
		t.Fatalf("RuneOffsets len = %d, want 8", len(offs))
	}
	const breakIdx = len("aaa")
	if offs[breakIdx+1] != offs[breakIdx] {
		t.Errorf("hard break contributed width %d, want 0", offs[breakIdx+1]-offs[breakIdx])
	}
	if lines[0].Width != offs[3]-offs[0] {
		t.Errorf("line 0 width = %d, want text width %d", lines[0].Width, offs[3]-offs[0])
	}
	if lines[1].Width != offs[7]-offs[4] {
		t.Errorf("line 1 width = %d, want text width %d", lines[1].Width, offs[7]-offs[4])
	}
	if lines[0].Width <= 0 || lines[1].Width <= 0 {
		t.Errorf("line widths = %d,%d, want positive", lines[0].Width, lines[1].Width)
	}
}

func TestHardBreak_ConsecutiveBreaksMakeAnEmptyLine(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("aaa"))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode("bbb"))
	EnsureHardBreakRuns(p)
	if len(p.Children()) != 5 {
		t.Fatalf("setup: children = %d, want 5", len(p.Children()))
	}
	e, p := newHardBreakEditorAt(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 600, H: 400}, p)
	lines := hardBreakWraps(t, e, p)
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines (aaa, empty, bbb), got %d: %+v", len(lines), lines)
	}
	assertHardBreakLine(t, lines[0], 0, 3)
	if lines[1].RuneStart != lines[1].RuneEnd {
		t.Errorf("middle line = %+v, want an empty line", lines[1])
	}
	assertHardBreakLine(t, lines[2], 5, 8)
}

func TestHardBreak_TrailingBreakShowsAnEmptyLastLine(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("aaa"))
	p.AppendChild(NewHardBreakNode())
	EnsureHardBreakRuns(p)
	if len(p.Children()) != 3 {
		t.Fatalf("setup: children = %d, want 3", len(p.Children()))
	}
	e, p := newHardBreakEditorAt(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 600, H: 400}, p)
	lines := hardBreakWraps(t, e, p)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines (aaa, empty last), got %d: %+v", len(lines), lines)
	}
	assertHardBreakLine(t, lines[0], 0, 3)
	if lines[1].RuneStart != lines[1].RuneEnd {
		t.Fatalf("expected empty last line, got %+v", lines[1])
	}
	heights := hardBreakHeights(e, p)
	lo := e.layoutCache[p.NodeID()]
	if len(heights) != 2 || lo.Size.H != heights[0]+heights[1] {
		t.Errorf("trailing empty line height: height=%d heights=%v", lo.Size.H, heights)
	}
}

func TestHardBreak_WrapsEachSegmentOnItsOwn(t *testing.T) {
	const long = "alpha beta gamma delta epsilon zeta eta theta iota kappa"
	const tail = "omega"
	runA := NewTextRunNode(long)
	hb := NewHardBreakNode()
	runB := NewTextRunNode(tail)
	e, p := newHardBreakEditorRect(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 320, H: 400}, runA, hb, runB)
	lines := hardBreakWraps(t, e, p)
	ctx := e.renderCtx(e.contentWidth())
	runes, widths := p.paragraphRuneWidths(ctx)
	k := len([]rune(long))
	seg := render.WrapTextWidths(runes[:k], widths[:k], ctx.MaxW)
	if len(seg) < 2 {
		t.Fatalf("setup: first segment did not wrap at maxW=%d: %+v", ctx.MaxW, seg)
	}
	if len(lines) != len(seg)+1 {
		t.Fatalf("expected %d lines (%d wrapped segment lines + tail), got %d: %+v",
			len(seg)+1, len(seg), len(lines), lines)
	}
	for i, want := range seg {
		if lines[i] != want {
			t.Errorf("line %d = %+v, want wrapped segment line %+v", i, lines[i], want)
		}
	}
	if lines[len(seg)-1].RuneEnd != k {
		t.Errorf("last wrapped line of first segment ends at %d, want break index %d",
			lines[len(seg)-1].RuneEnd, k)
	}
	last := lines[len(lines)-1]
	if last.RuneStart != k+1 || last.RuneEnd != k+1+len([]rune(tail)) {
		t.Errorf("tail line = %+v, want [%d,%d)", last, k+1, k+1+len([]rune(tail)))
	}
	for i, wl := range lines {
		if wl.RuneStart == wl.RuneEnd {
			t.Errorf("line %d is blank, want no blank line at the break: %+v", i, wl)
		}
	}
}

func TestHardBreak_NoWrapFlavorStillBreaks(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditor(t, noWrapFlavor{}, runA, hb, runB)
	lines := hardBreakWraps(t, e, p)
	if len(lines) != 2 {
		t.Fatalf("no-wrap flavor should still split at a hard break: got %d lines %+v", len(lines), lines)
	}
	assertHardBreakLine(t, lines[0], 0, 3)
	assertHardBreakLine(t, lines[1], 4, 7)
}

func TestHardBreak_NewlineInRunDoesNotBreak(t *testing.T) {
	run := NewTextRunNode("a\nb")
	e, p := newHardBreakEditor(t, MarkdownFlavor{}, run)
	lines := hardBreakWraps(t, e, p)
	if len(lines) != 1 {
		t.Fatalf("a run holding a newline without a HardBreakNode must stay one line, got %d: %+v", len(lines), lines)
	}
	assertHardBreakLine(t, lines[0], 0, 3)
	lo := e.layoutCache[p.NodeID()]
	heights := hardBreakHeights(e, p)
	if len(heights) != 1 || lo.Size.H != heights[0] {
		t.Errorf("newline-in-run height = %d, want one line pitch %v", lo.Size.H, heights)
	}
}

func TestHardBreak_CaretBeforeBreakIsAtLineEnd(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	lines := hardBreakWraps(t, e, p)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	got := e.naturalPointForPosition(Position{NodeID: runA.NodeID(), Offset: runA.RuneCount()})
	lo := e.layoutCache[p.NodeID()]
	wantX := lo.Origin.X + lo.RuneOffsets[lines[0].RuneEnd] - lo.RuneOffsets[lines[0].RuneStart]
	if got.X != wantX {
		t.Errorf("caret before break X = %d, want line end %d", got.X, wantX)
	}
	if wantY := hardBreakLineTopY(e, p, 0); got.Y != wantY {
		t.Errorf("caret before break Y = %d, want first line top %d", got.Y, wantY)
	}
	after := e.naturalPointForPosition(Position{NodeID: runB.NodeID(), Offset: 0})
	if got.Y >= after.Y {
		t.Errorf("caret before break Y=%d must sit above next line Y=%d", got.Y, after.Y)
	}
}

func TestHardBreak_CaretAfterBreakIsAtNextLineStart(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	lines := hardBreakWraps(t, e, p)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	got := e.naturalPointForPosition(Position{NodeID: runB.NodeID(), Offset: 0})
	lo := e.layoutCache[p.NodeID()]
	if got.X != lo.Origin.X {
		t.Errorf("caret after break X = %d, want next line start %d", got.X, lo.Origin.X)
	}
	if wantY := hardBreakLineTopY(e, p, 1); got.Y != wantY {
		t.Errorf("caret after break Y = %d, want second line top %d", got.Y, wantY)
	}
	before := e.naturalPointForPosition(Position{NodeID: runA.NodeID(), Offset: runA.RuneCount()})
	if got.Y <= before.Y {
		t.Errorf("caret after break Y=%d must sit below previous line Y=%d", got.Y, before.Y)
	}
}

func TestHardBreak_ClickOnSecondLineLandsAfterBreak(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	lo := e.layoutCache[p.NodeID()]
	heights := hardBreakHeights(e, p)
	if len(heights) != 2 {
		t.Fatalf("expected 2 lines, got heights %v", heights)
	}
	click := render.Point{
		X: lo.Origin.X,
		Y: lo.Origin.Y + lineTop(heights, 1) + heights[1]/2,
	}
	got := e.caretFromPoint(click)
	want := Position{NodeID: runB.NodeID(), Offset: 0}
	if got != want {
		t.Fatalf("click on second line = %+v, want after break %+v", got, want)
	}
}

func TestHardBreak_ClickOnEmptyLine(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("aaa"))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode("bbb"))
	EnsureHardBreakRuns(p)
	if len(p.Children()) != 5 {
		t.Fatalf("setup: children = %d, want 5", len(p.Children()))
	}
	emptyRun, ok := p.Children()[2].(*TextRunNode)
	if !ok {
		t.Fatalf("middle child is %T, want empty *TextRunNode", p.Children()[2])
	}
	e, p := newHardBreakEditorAt(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 600, H: 400}, p)
	lines := hardBreakWraps(t, e, p)
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %+v", len(lines), lines)
	}
	lo := e.layoutCache[p.NodeID()]
	heights := hardBreakHeights(e, p)
	click := render.Point{
		X: lo.Origin.X + 4,
		Y: lo.Origin.Y + lineTop(heights, 1) + heights[1]/2,
	}
	got := e.caretFromPoint(click)
	want := Position{NodeID: emptyRun.NodeID(), Offset: 0}
	if got != want {
		t.Fatalf("click on empty line = %+v, want empty run start %+v", got, want)
	}
}

func TestHardBreak_ArrowRightCrossesInOnePress(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, _ := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	start := Position{NodeID: runA.NodeID(), Offset: runA.RuneCount()}
	e.Selection = Range{Anchor: start, Focus: start}
	pressKey(e, core.KeyArrowRight, 0)
	want := Position{NodeID: runB.NodeID(), Offset: 0}
	if e.Selection.Focus != want {
		t.Fatalf("ArrowRight from end of line = %+v, want %+v", e.Selection.Focus, want)
	}
	if !e.Selection.IsCollapsed() {
		t.Errorf("ArrowRight left a non-collapsed selection: %+v", e.Selection)
	}
	// Positions naming the break normalize onto the adjacent runs, never the
	// break itself.
	if got := normalizePosition(e.Doc, Position{NodeID: hb.NodeID(), Offset: 0}); got != start {
		t.Errorf("normalize break@0 = %+v, want %+v", got, start)
	}
	if got := normalizePosition(e.Doc, Position{NodeID: hb.NodeID(), Offset: 1}); got != want {
		t.Errorf("normalize break@1 = %+v, want %+v", got, want)
	}
}

func TestHardBreak_ArrowLeftCrossesInOnePress(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, _ := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	start := Position{NodeID: runB.NodeID(), Offset: 0}
	e.Selection = Range{Anchor: start, Focus: start}
	pressKey(e, core.KeyArrowLeft, 0)
	want := Position{NodeID: runA.NodeID(), Offset: runA.RuneCount()}
	if e.Selection.Focus != want {
		t.Fatalf("ArrowLeft from start of line = %+v, want %+v", e.Selection.Focus, want)
	}
	if !e.Selection.IsCollapsed() {
		t.Errorf("ArrowLeft left a non-collapsed selection: %+v", e.Selection)
	}
}

func TestHardBreak_ShiftArrowRightExtendsInOnePress(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, _ := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	start := Position{NodeID: runA.NodeID(), Offset: runA.RuneCount()}
	e.Selection = Range{Anchor: start, Focus: start}
	pressKey(e, core.KeyArrowRight, core.ModShift)
	wantFocus := Position{NodeID: runB.NodeID(), Offset: 0}
	if e.Selection.Anchor != start {
		t.Errorf("Shift+ArrowRight moved anchor to %+v, want %+v", e.Selection.Anchor, start)
	}
	if e.Selection.Focus != wantFocus {
		t.Errorf("Shift+ArrowRight focus = %+v, want %+v", e.Selection.Focus, wantFocus)
	}
}

func TestHardBreak_SelectionBandsCoverBothLines(t *testing.T) {
	hardBreakTestTheme(t)
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditorRect(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 400, H: 200}, runA, hb, runB)
	lo := e.layoutCache[p.NodeID()]
	if len(lo.Wraps) != 2 {
		t.Fatalf("expected 2 wrap lines, got %d: %+v", len(lo.Wraps), lo.Wraps)
	}
	heights := hardBreakHeights(e, p)
	e.Selection = Range{
		Anchor: Position{NodeID: runA.NodeID(), Offset: 0},
		Focus:  Position{NodeID: runB.NodeID(), Offset: runB.RuneCount()},
	}
	e.Repaint()
	surf := canvas.NewCPUSurface(400, 200)
	surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.Draw(surf)
	img := surf.Image()
	isSel := func(c color.RGBA) bool { return c.R > 200 && c.G < 80 && c.B > 200 }
	band := func(top, h int) (count, maxX int) {
		maxX = -1
		for y := top; y < top+h; y++ {
			for x := 0; x < 400; x++ {
				if isSel(img.RGBAAt(x, y)) {
					count++
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		return count, maxX
	}
	top0 := lo.Origin.Y
	top1 := top0 + heights[0]
	c0, max0 := band(top0, heights[0])
	c1, max1 := band(top1, heights[1])
	if c0 == 0 {
		t.Error("no selection band painted on the first line")
	}
	if c1 == 0 {
		t.Error("no selection band painted on the second line")
	}
	scale := e.blockRenderScale(p)
	eolPad := metricsFor(MarkdownFlavor{}).runWidth(" ", scale)
	xEndA := e.naturalPointForPosition(Position{NodeID: runA.NodeID(), Offset: runA.RuneCount()}).X
	if max0 < xEndA+eolPad-1 {
		t.Errorf("first line band ends at x=%d, want eol pad past text end %d (pad=%d)", max0, xEndA+eolPad-1, eolPad)
	}
	xEndB := e.naturalPointForPosition(Position{NodeID: runB.NodeID(), Offset: runB.RuneCount()}).X
	if max1 < xEndB-1 {
		t.Errorf("second line band ends at x=%d, want text end %d", max1, xEndB-1)
	}
}

func TestHardBreak_PaintsInkOnTwoLines(t *testing.T) {
	hardBreakTestTheme(t)
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditorRect(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 400, H: 200}, runA, hb, runB)
	lo := e.layoutCache[p.NodeID()]
	if len(lo.Wraps) != 2 {
		t.Fatalf("expected 2 wrap lines, got %d: %+v", len(lo.Wraps), lo.Wraps)
	}
	heights := hardBreakHeights(e, p)
	e.Repaint()
	surf := canvas.NewCPUSurface(400, 200)
	surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.Draw(surf)
	img := surf.Image()
	x0 := lo.Origin.X
	x1 := lo.Origin.X + lo.Size.W
	if x1 <= x0 {
		x1 = x0 + 1
	}
	y0 := lo.Origin.Y
	y1 := y0 + heights[0] + heights[1]
	rowHasInk := func(y int) bool {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			if c.R < 120 && c.G < 120 && c.B < 120 {
				return true
			}
		}
		return false
	}
	bands := 0
	inBand := false
	for y := y0; y < y1; y++ {
		has := rowHasInk(y)
		if has && !inBand {
			bands++
		}
		inBand = has
	}
	if bands < 2 {
		t.Fatalf("expected ink in two separate row bands, found %d across rows %d..%d", bands, y0, y1)
	}
	hasInkInPitch := func(top, h int) bool {
		for y := top; y < top+h; y++ {
			if rowHasInk(y) {
				return true
			}
		}
		return false
	}
	if !hasInkInPitch(y0, heights[0]) {
		t.Error("no glyph ink painted in the first line pitch")
	}
	if !hasInkInPitch(y0+heights[0], heights[1]) {
		t.Error("no glyph ink painted in the second line pitch")
	}
}

func TestHardBreak_LaidOutEditorKeepsBoundsContainment(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := newHardBreakEditorRect(t, MarkdownFlavor{}, render.Rect{X: 0, Y: 0, W: 400, H: 300}, runA, hb, runB)
	testutil.AssertBoundsContainment(t, e)
	lo := e.layoutCache[p.NodeID()]
	b := e.Bounds()
	if lo.Origin.X < b.X || lo.Origin.Y < b.Y || lo.Origin.X+lo.Size.W > b.Right() || lo.Origin.Y+lo.Size.H > b.Bottom() {
		t.Errorf("paragraph layout %v..%v outside editor bounds %v", lo.Origin, render.Point{X: lo.Origin.X + lo.Size.W, Y: lo.Origin.Y + lo.Size.H}, b)
	}
}

func assertEveryBreakSurrounded(t *testing.T, para *ParagraphNode) {
	t.Helper()
	kids := para.Children()
	for i, ch := range kids {
		if !isHardBreak(ch) {
			continue
		}
		if i == 0 {
			t.Errorf("break at %d has no preceding child", i)
		} else if _, ok := kids[i-1].(*TextRunNode); !ok {
			t.Errorf("break at %d preceded by %T, want *TextRunNode", i, kids[i-1])
		}
		if i+1 >= len(kids) {
			t.Errorf("break at %d has no following child", i)
		} else if _, ok := kids[i+1].(*TextRunNode); !ok {
			t.Errorf("break at %d followed by %T, want *TextRunNode", i, kids[i+1])
		}
	}
}

func TestEnsureHardBreakRuns(t *testing.T) {
	// No break: untouched, same child pointers.
	noBreak := NewParagraphNode()
	a, b := NewTextRunNode("a"), NewTextRunNode("b")
	noBreak.AppendChild(a)
	noBreak.AppendChild(b)
	EnsureHardBreakRuns(noBreak)
	if got := noBreak.Children(); len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("no-break paragraph changed: %v", got)
	}

	// Already satisfies the rule: untouched, same child pointers.
	satisfied := NewParagraphNode()
	s0, sh, s2 := NewTextRunNode("x"), NewHardBreakNode(), NewTextRunNode("y")
	satisfied.AppendChild(s0)
	satisfied.AppendChild(sh)
	satisfied.AppendChild(s2)
	EnsureHardBreakRuns(satisfied)
	if got := satisfied.Children(); len(got) != 3 || got[0] != s0 || got[1] != sh || got[2] != s2 {
		t.Fatalf("already-satisfied paragraph changed: %v", got)
	}

	// Break as first child: gains an empty text run before it.
	first := NewParagraphNode()
	fh, fw := NewHardBreakNode(), NewTextRunNode("world")
	first.AppendChild(fh)
	first.AppendChild(fw)
	EnsureHardBreakRuns(first)
	kf := first.Children()
	if len(kf) != 3 {
		t.Fatalf("break as first child: children = %d, want 3", len(kf))
	}
	tr, ok := kf[0].(*TextRunNode)
	if !ok || tr.Text() != "" || len(tr.Attrs()) != 0 {
		t.Fatalf("break as first child: leading child = %T (text %q), want empty TextRunNode", kf[0], textOfNode(kf[0]))
	}
	if kf[1] != fh || kf[2] != fw {
		t.Errorf("break as first child: original child pointers not preserved")
	}
	assertEveryBreakSurrounded(t, first)

	// Break as last child: gains an empty text run after it.
	last := NewParagraphNode()
	lw, lh := NewTextRunNode("x"), NewHardBreakNode()
	last.AppendChild(lw)
	last.AppendChild(lh)
	EnsureHardBreakRuns(last)
	kl := last.Children()
	if len(kl) != 3 {
		t.Fatalf("break as last child: children = %d, want 3", len(kl))
	}
	if kl[0] != lw || kl[1] != lh {
		t.Errorf("break as last child: original child pointers not preserved")
	}
	tr, ok = kl[2].(*TextRunNode)
	if !ok || tr.Text() != "" || len(tr.Attrs()) != 0 {
		t.Fatalf("break as last child: trailing child = %T, want empty TextRunNode", kl[2])
	}
	assertEveryBreakSurrounded(t, last)

	// Two breaks in a row: exactly one empty text run between them.
	consecutive := NewParagraphNode()
	c0, ch1, ch2, c3 := NewTextRunNode("x"), NewHardBreakNode(), NewHardBreakNode(), NewTextRunNode("y")
	consecutive.AppendChild(c0)
	consecutive.AppendChild(ch1)
	consecutive.AppendChild(ch2)
	consecutive.AppendChild(c3)
	EnsureHardBreakRuns(consecutive)
	kc := consecutive.Children()
	if len(kc) != 5 {
		t.Fatalf("two breaks in a row: children = %d, want 5", len(kc))
	}
	if kc[0] != c0 || kc[1] != ch1 || kc[3] != ch2 || kc[4] != c3 {
		t.Errorf("two breaks in a row: original child pointers not preserved")
	}
	tr, ok = kc[2].(*TextRunNode)
	if !ok || tr.Text() != "" {
		t.Fatalf("two breaks in a row: middle child = %T, want empty TextRunNode", kc[2])
	}
	assertEveryBreakSurrounded(t, consecutive)

	// Break directly before an inline EmbedNode.
	beforeEmbed := NewParagraphNode()
	be0, beh, bem := NewTextRunNode("x"), NewHardBreakNode(), NewEmbedNode(nil)
	beforeEmbed.AppendChild(be0)
	beforeEmbed.AppendChild(beh)
	beforeEmbed.AppendChild(bem)
	EnsureHardBreakRuns(beforeEmbed)
	kb := beforeEmbed.Children()
	if len(kb) != 4 {
		t.Fatalf("break before embed: children = %d, want 4", len(kb))
	}
	if kb[0] != be0 || kb[1] != beh || kb[3] != bem {
		t.Errorf("break before embed: original child pointers not preserved")
	}
	tr, ok = kb[2].(*TextRunNode)
	if !ok || tr.Text() != "" {
		t.Fatalf("break before embed: inserted child = %T, want empty TextRunNode", kb[2])
	}
	assertEveryBreakSurrounded(t, beforeEmbed)

	// Break directly after an inline EmbedNode.
	afterEmbed := NewParagraphNode()
	aem, aeh, ae2 := NewEmbedNode(nil), NewHardBreakNode(), NewTextRunNode("y")
	afterEmbed.AppendChild(aem)
	afterEmbed.AppendChild(aeh)
	afterEmbed.AppendChild(ae2)
	EnsureHardBreakRuns(afterEmbed)
	ka := afterEmbed.Children()
	if len(ka) != 4 {
		t.Fatalf("break after embed: children = %d, want 4", len(ka))
	}
	if ka[0] != aem || ka[2] != aeh || ka[3] != ae2 {
		t.Errorf("break after embed: original child pointers not preserved")
	}
	tr, ok = ka[1].(*TextRunNode)
	if !ok || tr.Text() != "" {
		t.Fatalf("break after embed: inserted child = %T, want empty TextRunNode", ka[1])
	}
	assertEveryBreakSurrounded(t, afterEmbed)

	// Lone break: gains empty runs on both sides.
	solo := NewParagraphNode()
	sh2 := NewHardBreakNode()
	solo.AppendChild(sh2)
	EnsureHardBreakRuns(solo)
	ks := solo.Children()
	if len(ks) != 3 || ks[1] != sh2 {
		t.Fatalf("lone break: children = %d, want [empty, break, empty]", len(ks))
	}
	for _, i := range []int{0, 2} {
		tr, ok := ks[i].(*TextRunNode)
		if !ok || tr.Text() != "" {
			t.Fatalf("lone break: child %d = %T, want empty TextRunNode", i, ks[i])
		}
	}
	assertEveryBreakSurrounded(t, solo)
}

func textOfNode(n Node) string {
	if n == nil {
		return ""
	}
	return n.Text()
}
