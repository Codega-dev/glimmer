package editors

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// leadingTestTheme returns a minimal theme with body LineSpacing 1.4 and
// high-contrast ink so CPU-surface scans can find glyph rows.
func leadingTestTheme() *theme.Theme {
	th := &theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4,
		OnSurface:   color.RGBA{R: 0, G: 0, B: 0, A: 255},
		SurfaceDim:  color.RGBA{R: 255, G: 255, B: 255, A: 255},
	}}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleParagraph] = theme.TextStyle{FontSize: 16, LineSpacing: 1.4}
	th.Editor.Selection = color.RGBA{R: 255, G: 0, B: 255, A: 255}
	return th
}

func paragraphInkBounds(t *testing.T, img interface {
	RGBAAt(x, y int) color.RGBA
}, x0, x1, y0, y1 int, bg color.RGBA) (first, last int, ok bool) {
	t.Helper()
	// Dark glyph ink only (R,G,B all low): the magenta selection wash is
	// far from white too, but its R is 255, so it never counts as ink.
	isInk := func(p color.RGBA) bool {
		return p.R < 120 && p.G < 120 && p.B < 120
	}
	first, last = -1, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if isInk(img.RGBAAt(x, y)) {
				if first < 0 {
					first = y
				}
				last = y
				break
			}
		}
	}
	return first, last, first >= 0
}

// TestParagraph_LeadingSplitAboveAndBelow pins the leading split: a paragraph
// with LineSpacing 1.4 has equal space above the first line's ink and below
// the last line's baseline, within 1px, at UI scale 1 and 2. The box is the
// same logical size at both scales (480×300 logical px), because the document
// em is a ratio of two physical ems and so the same logical size at any UI
// scale (documentBodyRatio).
func TestParagraph_LeadingSplitAboveAndBelow(t *testing.T) {
	prevTheme := theme.Active()
	prevScale := render.UIScale()
	t.Cleanup(func() {
		theme.SetTheme(prevTheme)
		render.SetUIScale(prevScale)
	})
	// Descender-free so the last baseline is the last ink row.
	const src = "How do I center a container"
	for _, scale := range []float64{1, 2} {
		render.SetUIScale(scale)
		theme.SetTheme(leadingTestTheme())
		w, h := int(480*scale), int(300*scale)
		e := NewEditorFromSource("e", src, MarkdownFlavor{})
		e.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
		para, ok := e.Doc.Children()[0].(*ParagraphNode)
		if !ok {
			e.Close()
			t.Fatalf("scale %v: first block is %T, want *ParagraphNode", scale, e.Doc.Children()[0])
		}
		blo := e.layoutCache[para.NodeID()]
		if len(blo.Wraps) != 1 {
			e.Close()
			t.Fatalf("scale %v: expected 1 wrap line at W=%d, got %d", scale, w, len(blo.Wraps))
		}
		surf := canvas.NewCPUSurface(w, h)
		surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
		e.Draw(surf)
		img := surf.Image()
		bg := color.RGBA{R: 255, G: 255, B: 255, A: 255}
		x0 := blo.Origin.X
		x1 := blo.Origin.X + blo.Size.W
		if x1 <= x0 {
			x1 = x0 + 1
		}
		y0 := blo.Origin.Y
		y1 := blo.Origin.Y + blo.Size.H
		first, last, ok := paragraphInkBounds(t, img, x0, x1, y0, y1, bg)
		if !ok {
			e.Close()
			t.Fatalf("scale %v: no ink in paragraph box", scale)
		}
		top := first - y0
		bottom := y1 - 1 - last
		e.Close()
		if d := top - bottom; d > 1 || d < -1 {
			t.Errorf("scale %v: top gap %d, bottom gap %d: must match within 1px", scale, top, bottom)
		}
	}
}

// TestParagraph_CaretAndSelectionFollowTheGlyphs pins the interactive paths to
// the glyph band: the caret rectangle and a one-word selection rectangle
// vertically contain the glyph ink of their line (first and last of three),
// and clicking the vertical centre of a line's glyphs puts the caret there.
func TestParagraph_CaretAndSelectionFollowTheGlyphs(t *testing.T) {
	prevTheme := theme.Active()
	prevScale := render.UIScale()
	t.Cleanup(func() {
		theme.SetTheme(prevTheme)
		render.SetUIScale(prevScale)
	})
	render.SetUIScale(1)
	theme.SetTheme(leadingTestTheme())

	src := "The quick brown fox jumps over the lazy dog again and again and then some more words to wrap"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	const w = 400
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: 400})
	para, ok := e.Doc.Children()[0].(*ParagraphNode)
	if !ok {
		t.Fatalf("first block is %T, want *ParagraphNode", e.Doc.Children()[0])
	}
	blo := e.layoutCache[para.NodeID()]
	if len(blo.Wraps) != 3 {
		t.Fatalf("expected 3 wrap lines at W=%d, got %d (%v)", w, len(blo.Wraps), blo.Wraps)
	}
	scale := e.blockRenderScale(para)
	m := metricsFor(e.Flavor)
	heights := paragraphLineHeights(blo.Wraps, para.paragraphSpans(), scale, m, para.lineSpacingFactor())
	unspaced := paragraphUnspacedHeight(scale, m)

	surf := canvas.NewCPUSurface(w, 400)
	surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.Draw(surf)
	img := surf.Image()
	bg := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	// Caret at the start of the first and last lines must contain that
	// line's ink.
	for _, li := range []int{0, len(blo.Wraps) - 1} {
		line := blo.Wraps[li]
		pos := positionAtBlockRune(para, line.RuneStart)
		pt := e.naturalPointForPosition(pos)
		caretH := paragraphUnspacedHeight(scale, m)
		// Ink rows for this line: scan the line's pitch band.
		pitchTop := blo.Origin.Y + lineTop(heights, li)
		pitchBot := pitchTop + heights[li]
		first, last, ok := paragraphInkBounds(t, img, blo.Origin.X, blo.Origin.X+blo.Size.W, pitchTop, pitchBot, bg)
		if !ok {
			t.Fatalf("line %d: no ink in pitch [%d,%d)", li, pitchTop, pitchBot)
		}
		if pt.Y > first || pt.Y+caretH-1 < last {
			t.Errorf("line %d: caret [%d,%d) does not contain ink [%d,%d]", li, pt.Y, pt.Y+caretH, first, last)
		}
		// One-word selection on this line must contain the ink too: the
		// band covers the pitch, which contains the centred glyph band.
		textTop := blo.Origin.Y + lineTextTop(heights, unspaced, li)
		if first < textTop || last >= textTop+unspaced {
			t.Errorf("line %d: ink [%d,%d] escapes glyph band [%d,%d)", li, first, last, textTop, textTop+unspaced)
		}
		// Clicking the vertical centre of the glyphs lands on this line.
		centreY := textTop + unspaced/2 - e.offsetY
		got := e.caretFromPoint(render.Point{X: blo.Origin.X + 4, Y: centreY})
		gotIdx := blockRuneIndex(para, got.NodeID, got.Offset)
		if gotIdx < line.RuneStart || gotIdx > line.RuneEnd {
			t.Errorf("line %d: click at glyph centre y=%d landed at rune %d, want [%d,%d]", li, centreY, gotIdx, line.RuneStart, line.RuneEnd)
		}
	}

	// A one-word selection band on the middle line contains its ink.
	mid := 1
	midLine := blo.Wraps[mid]
	wordEnd := midLine.RuneStart + 4
	if wordEnd > midLine.RuneEnd {
		wordEnd = midLine.RuneEnd
	}
	e.Selection = Range{
		Anchor: positionAtBlockRune(para, midLine.RuneStart),
		Focus:  positionAtBlockRune(para, wordEnd),
	}
	e.Repaint()
	surf2 := canvas.NewCPUSurface(w, 400)
	surf2.FillRect(surf2.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.Draw(surf2)
	img2 := surf2.Image()
	pitchTop := blo.Origin.Y + lineTop(heights, mid)
	pitchBot := pitchTop + heights[mid]
	first, last, ok := paragraphInkBounds(t, img2, blo.Origin.X, blo.Origin.X+blo.Size.W, pitchTop, pitchBot, bg)
	if !ok {
		t.Fatalf("middle line: no ink in pitch [%d,%d)", pitchTop, pitchBot)
	}
	textTop := blo.Origin.Y + lineTextTop(heights, unspaced, mid)
	if first < textTop || last >= textTop+unspaced {
		t.Errorf("middle line: ink [%d,%d] escapes glyph band [%d,%d)", first, last, textTop, textTop+unspaced)
	}
	// The pitch band (what paintSelection fills) contains the glyph band.
	if pitchTop > textTop || pitchBot < textTop+unspaced {
		t.Errorf("middle line: pitch [%d,%d) does not contain glyph band [%d,%d)", pitchTop, pitchBot, textTop, textTop+unspaced)
	}
}
