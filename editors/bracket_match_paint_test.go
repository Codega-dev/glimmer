package editors

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// bracketOutlinePixels paints a GlimmerDoc editor holding "(a)" with the
// caret before the "(" and counts pixels in the bracket-match colour
// (Primary, set to a colour nothing else in the editor uses).
func bracketOutlinePixels(t *testing.T, editable, focused bool) int {
	t.Helper()
	prev := theme.Active()
	th := *prev
	marker := color.RGBA{R: 0, G: 255, B: 0, A: 255}
	th.Tokens.Primary = marker
	theme.SetTheme(&th)
	t.Cleanup(func() { theme.SetTheme(prev) })

	e := NewEditorFromSource("e", "(a)", NewGlimmerDocFlavor())
	defer e.Close()
	e.SetEditable(editable)
	e.focused = focused
	leaf := LeavesInOrder(e.Doc)[0]
	at := Position{NodeID: leaf.NodeID(), Offset: 0}
	e.Selection = Range{Anchor: at, Focus: at}
	e.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 100})
	e.Repaint()

	surf := canvas.NewCPUSurface(300, 100)
	e.Draw(surf)
	img := surf.Image()
	// Count only inside the two bracket cells: a focused editor's focus
	// ring is also Primary and runs along the editor's bounds.
	n := 0
	for _, off := range []int{0, 2} {
		x0, y0, w, h, ok := e.bracketCellRect(Position{NodeID: leaf.NodeID(), Offset: off})
		if !ok {
			t.Fatalf("no cell rect for offset %d", off)
		}
		for y := y0; y < y0+h; y++ {
			for x := x0; x < x0+w; x++ {
				if img.RGBAAt(x, y) == marker {
					n++
				}
			}
		}
	}
	return n
}

// TestBracketMatch_NotPaintedReadOnly is the regression for read-only
// Discussion comment bodies: a body of "(a)" showed both parens outlined,
// because the read-only editor's Selection sits at offset 0, beside the
// "(", and the bracket-match paint ignored the caret's gate. Bracket
// matching is an editing affordance: read-only or unfocused, it never shows.
func TestBracketMatch_NotPaintedReadOnly(t *testing.T) {
	if n := bracketOutlinePixels(t, true, true); n == 0 {
		t.Fatal("control: editable + focused editor painted no bracket outline; the probe is not measuring the highlight")
	}
	if n := bracketOutlinePixels(t, false, true); n != 0 {
		t.Errorf("read-only editor painted %d bracket-outline pixels, want 0", n)
	}
	if n := bracketOutlinePixels(t, false, false); n != 0 {
		t.Errorf("read-only unfocused editor painted %d bracket-outline pixels, want 0", n)
	}
	if n := bracketOutlinePixels(t, true, false); n != 0 {
		t.Errorf("unfocused editable editor painted %d bracket-outline pixels, want 0", n)
	}
}
