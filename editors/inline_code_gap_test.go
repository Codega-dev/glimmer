package editors

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestParagraphPaintMatchesMeasuredOffsetsAfterChip checks that the second
// leaf after an inline-code run paints where the measured offsets say: its
// slice starts at offsets[leafStart], and the gap between "the" and
// "buttons" equals the gap between "stretching" and "the" (one space,
// within 1px). Before the leading-margin fix the first slice after the chip
// painted padX left, so the later boundary showed a double gap.
func TestParagraphPaintMatchesMeasuredOffsetsAfterChip(t *testing.T) {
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
	lo := e.layoutCache[para.NodeID()]
	offs := lo.RuneOffsets

	// Rune indices in "The container's CrossAlign is stretching the buttons.":
	// leaf " is stretching the" is [26,44), leaf " buttons." starts at 44.
	// Space between "stretching" and "the" is rune 40; space before
	// "buttons" is rune 44.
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
	whiteRun := func(spaceIdx int) int {
		measL := lo.Origin.X + offs[spaceIdx]
		measR := lo.Origin.X + offs[spaceIdx+1]
		centre := (measL + measR) / 2
		l := centre
		for l >= 0 {
			hit := false
			for y := y0; y < y1; y++ {
				if isInk(l, y) {
					hit = true
					break
				}
			}
			if hit {
				break
			}
			l--
		}
		r := centre
		for r < 600 {
			hit := false
			for y := y0; y < y1; y++ {
				if isInk(r, y) {
					hit = true
					break
				}
			}
			if hit {
				break
			}
			r++
		}
		return r - l - 1
	}
	gapStretchThe := whiteRun(40)
	gapTheButtons := whiteRun(44)
	if d := gapTheButtons - gapStretchThe; d < -1 || d > 1 {
		t.Errorf("gap the/buttons = %d, gap stretching/the = %d, want equal within 1px",
			gapTheButtons, gapStretchThe)
	}

	// Second leaf paints at its measured offset: the white run for space
	// 44 starts at measured offsets[44] within 1px.
	measStart := lo.Origin.X + offs[44]
	measL := measStart
	// Find painted white-run left edge by backing off from the 'b' ink.
	measR := lo.Origin.X + offs[45]
	centre := (measL + measR) / 2
	l := centre
	for l >= 0 {
		hit := false
		for y := y0; y < y1; y++ {
			if isInk(l, y) {
				hit = true
				break
			}
		}
		if hit {
			break
		}
		l--
	}
	paintedStart := l + 1
	_ = theme.Active()
	if d := paintedStart - measStart; d < -1 || d > 1 {
		t.Errorf("second leaf painted x = %d, measured offsets[44] = %d, want within 1px",
			paintedStart, measStart)
	}
}
