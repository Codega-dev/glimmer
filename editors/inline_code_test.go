package editors

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installCodeTheme stages a theme whose roles make the code rules observable:
// Paragraph 16, H2 28, Code 14 in the mono family, a 4px spacing base (so the
// chip inset and radius are a known 4px).
func installCodeTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	th := &theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4,
		OnSurface:   color.RGBA{A: 255},
	}}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleParagraph] = theme.TextStyle{FontSize: 16}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleH2] = theme.TextStyle{FontSize: 28, Family: render.FamilySerif, Weight: 600}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleCode] = theme.TextStyle{FontSize: 14, Family: render.FamilyMono}
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// paintedChip is one chip as drawInlineCodeChip reported it.
type paintedChip struct {
	rect   render.Rect
	radius int
}

// recordChips paints e through its real Draw path (ParagraphNode.Paint) and
// returns every chip rectangle drawInlineCodeChip painted, in paint order.
func recordChips(t *testing.T, e *Editor, w, h int) []paintedChip {
	t.Helper()
	var chips []paintedChip
	inlineCodeChipHook = func(r render.Rect, radius int) { chips = append(chips, paintedChip{r, radius}) }
	t.Cleanup(func() { inlineCodeChipHook = nil })
	e.Repaint()
	e.Draw(canvas.NewCPUSurface(w, h))
	inlineCodeChipHook = nil
	return chips
}

// codeCells returns, from the editor's own caret geometry, the left and right
// x and the row top of each rune of the paragraph's first code run.
type codeCell struct{ l, r, rowY int }

func codeCells(t *testing.T, e *Editor, para *ParagraphNode) []codeCell {
	t.Helper()
	for _, ch := range para.Children() {
		if !ch.IsLeaf() || !isCodeRun(ch) {
			continue
		}
		var cells []codeCell
		for off := 0; off < ch.RuneCount(); off++ {
			a := e.pointForPosition(Position{NodeID: ch.NodeID(), Offset: off})
			b := e.pointForPosition(Position{NodeID: ch.NodeID(), Offset: off + 1})
			cells = append(cells, codeCell{l: a.X, r: b.X, rowY: a.Y})
		}
		return cells
	}
	t.Fatal("paragraph has no inline code run")
	return nil
}

// assertCellsInsideChips fails unless every cell sits in the straight part of a
// chip painted on its own row.
func assertCellsInsideChips(t *testing.T, cells []codeCell, chips []paintedChip, rowH int) {
	t.Helper()
	for i, c := range cells {
		ok := false
		for _, pc := range chips {
			ch, radius := pc.rect, pc.radius
			if ch.Y < c.rowY || ch.Y+ch.H > c.rowY+rowH {
				continue
			}
			if c.l >= ch.X+radius && c.r <= ch.X+ch.W-radius {
				ok = true
				break
			}
		}
		if !ok {
			t.Errorf("cell %d [%d,%d] on row y=%d lies outside the straight part of every chip %v", i, c.l, c.r, c.rowY, chips)
		}
	}
}

// codePara returns the editor's first block as a paragraph.
func codePara(t *testing.T, e *Editor) *ParagraphNode {
	t.Helper()
	p, ok := e.Doc.Children()[0].(*ParagraphNode)
	if !ok {
		t.Fatalf("first block is %T", e.Doc.Children()[0])
	}
	return p
}

// A code span that ends a wrapped line which is not the paragraph's last still
// has every glyph cell inside its chip. The width is searched so the layout
// provably produces that case, and the test asserts it did.
func TestInlineCodeChipCoversGlyphs(t *testing.T) {
	installCodeTheme(t)
	src := "alpha beta gamma delta `codespan` epsilon zeta eta theta iota kappa lambda mu nu"
	found := false
	for w := 160; w <= 420 && !found; w++ {
		e := NewEditorFromSource("e", src, MarkdownFlavor{})
		e.Layout(render.Rect{X: 0, Y: 0, W: w, H: 400})
		para := codePara(t, e)
		lo := e.layoutCache[para.NodeID()]
		// rune range of the code run
		start, end, idx := 0, 0, 0
		for _, ch := range para.Children() {
			if !ch.IsLeaf() {
				continue
			}
			if isCodeRun(ch) {
				start, end = idx, idx+ch.RuneCount()
			}
			idx += ch.RuneCount()
		}
		runes := []rune(para.paragraphText())
		for li, ln := range lo.Wraps {
			if li == len(lo.Wraps)-1 || ln.RuneStart >= end || ln.RuneEnd < end || ln.RuneStart > start {
				continue
			}
			if strings.TrimSpace(string(runes[end:ln.RuneEnd])) != "" {
				continue
			}
			found = true
			chips := recordChips(t, e, w, 400)
			if len(chips) == 0 {
				t.Fatal("no chip painted")
			}
			assertCellsInsideChips(t, codeCells(t, e, para), chips, lo.Size.H/len(lo.Wraps))
		}
	}
	if !found {
		t.Fatal("no width produced a code span ending a non-final wrapped line")
	}
}

// Inline code inside an H2 renders at Code size × (H2 size / Paragraph size),
// and its chip still covers its glyph cells.
func TestInlineCodeInHeadingScalesAndCovers(t *testing.T) {
	installCodeTheme(t)
	cellW := func(src string) (int, *Editor, *ParagraphNode) {
		e := NewEditorFromSource("e", src, MarkdownFlavor{})
		e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})
		p := codePara(t, e)
		cs := codeCells(t, e, p)
		return cs[1].l - cs[0].l, e, p
	}
	bodyW, _, _ := cellW("text `mmmm` text")
	headW, e, p := cellW("## head `mmmm` head")
	ratio := float64(headW) / float64(bodyW)
	if want := 28.0 / 16.0; ratio < want*0.9 || ratio > want*1.1 {
		t.Errorf("H2 code cell / body code cell = %.2f, want ≈ %.2f", ratio, want)
	}
	chips := recordChips(t, e, 600, 300)
	if len(chips) == 0 {
		t.Fatal("no chip painted in the H2")
	}
	lo := e.layoutCache[p.NodeID()]
	assertCellsInsideChips(t, codeCells(t, e, p), chips, lo.Size.H)
}

func inkPixels(img *image.RGBA, ok func(r, g, b uint8) bool) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if ok(c.R, c.G, c.B) {
				n++
			}
		}
	}
	return n
}

func paintCodeDoc(t *testing.T, src string) *image.RGBA {
	t.Helper()
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	s := canvas.NewCPUSurface(400, 200)
	e.Draw(s)
	return s.Image()
}

func sameImage(a, b *image.RGBA) bool { return string(a.Pix) == string(b.Pix) }

// The Code role is the one definition of how code glyphs look: changing its
// family or colour changes what both the inline chip and a code block paint.
func TestCodeRoleDrivesInlineAndBlock(t *testing.T) {
	installCodeTheme(t)
	docs := map[string]string{
		"inline": "see `fmt.Println(x)` here",
		"block":  "```\nfmt.Println(x)\nreturn nil\n```",
	}
	set := func(fn func(*theme.TextStyle)) {
		ts := &theme.Active().Tokens.EditorTextStyles[theme.EditorTextStyleCode]
		fn(ts)
	}
	for name, src := range docs {
		base := paintCodeDoc(t, src)
		set(func(ts *theme.TextStyle) { ts.Family = render.FamilySerif })
		if sameImage(base, paintCodeDoc(t, src)) {
			t.Errorf("%s: changing the Code role's family did not change the paint", name)
		}
		set(func(ts *theme.TextStyle) { ts.Family = render.FamilyMono })
		if !sameImage(base, paintCodeDoc(t, src)) {
			t.Errorf("%s: restoring the Code family did not restore the paint", name)
		}
		set(func(ts *theme.TextStyle) { ts.Color = color.RGBA{R: 255, B: 255, A: 255} })
		magenta := func(r, g, b uint8) bool { return r > 200 && g < 80 && b > 200 }
		if n := inkPixels(paintCodeDoc(t, src), magenta); n == 0 {
			t.Errorf("%s: Code role colour magenta painted no magenta glyph pixels", name)
		}
		set(func(ts *theme.TextStyle) { ts.Color = color.RGBA{} })
	}
}

// TestInlineCodeFollowingRuneKeepsItsGap is the regression test for the
// eaten space after an inline-code chip: the widened rune after a code run
// is the first rune of the next slice, so ParagraphNode.Paint must start
// that slice padX right (the margin after a chip is leading space of the
// next slice). Uses the recordChips hook for the chip rect and the caret
// model for the measured x, then scans the painted surface for the first
// ink right of the chip.
func TestInlineCodeFollowingRuneKeepsItsGap(t *testing.T) {
	installCodeTheme(t)
	src := "The container's `CrossAlign` is stretching the buttons."
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	para := codePara(t, e)
	chips := recordChips(t, e, 600, 200)
	if len(chips) == 0 {
		t.Fatal("no chip painted")
	}
	chip := chips[0].rect
	padX := theme.Active().Tokens.Space(1)

	// White-backed surface so ink is any non-white pixel.
	e.Repaint()
	surf := canvas.NewCPUSurface(600, 200)
	surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.Draw(surf)
	img := surf.Image()
	isInk := func(x, y int) bool {
		c := img.RGBAAt(x, y)
		return c.R < 250 || c.G < 250 || c.B < 250
	}
	y0, y1 := chip.Y, chip.Y+chip.H
	if y0 < 0 {
		y0 = 0
	}
	if y1 > 200 {
		y1 = 200
	}
	firstInk := -1
	for x := chip.X + chip.W; x < 600; x++ {
		for y := y0; y < y1; y++ {
			if isInk(x, y) {
				firstInk = x
				break
			}
		}
		if firstInk >= 0 {
			break
		}
	}
	if firstInk < 0 {
		t.Fatal("no ink painted right of the chip")
	}
	// The next word starts one space-width after the chip: the first ink
	// (the 'i' of "is", the space itself has no ink) sits at least padX
	// right of the chip edge, minus 1px of raster tolerance.
	if firstInk < chip.X+chip.W+padX-1 {
		t.Errorf("first ink right of chip = %d, want >= chipRight(%d)+padX(%d)-1",
			firstInk, chip.X+chip.W, padX)
	}

	// The leaf boundary " buttons." starts with a space; its 'b' cell is
	// measured at offs[leafStart+1]. Its painted ink must sit there within
	// 1px (the second leaf after a chip gains no extra shift).
	lo := e.layoutCache[para.NodeID()]
	offs := lo.RuneOffsets
	leafStart := -1
	cum := 0
	for _, ch := range para.Children() {
		if ch.Text() == " buttons." {
			leafStart = cum
			break
		}
		cum += ch.RuneCount()
	}
	if leafStart < 0 {
		t.Fatal("leaf \" buttons.\" not found")
	}
	measB := lo.Origin.X + offs[leafStart+1]
	// Find the 'b' ink: first ink at or right of the space centre.
	measL := lo.Origin.X + offs[leafStart]
	measR := lo.Origin.X + offs[leafStart+1]
	centre := (measL + measR) / 2
	paintedB := -1
	for x := centre; x < 600; x++ {
		hit := false
		for y := y0; y < y1; y++ {
			if isInk(x, y) {
				hit = true
				break
			}
		}
		if hit {
			paintedB = x
			break
		}
	}
	if paintedB < 0 {
		t.Fatal("no 'b' ink found for \" buttons.\"")
	}
	if d := paintedB - measB; d < -1 || d > 1 {
		t.Errorf("painted 'b' x = %d, measured = %d, want within 1px", paintedB, measB)
	}
}
