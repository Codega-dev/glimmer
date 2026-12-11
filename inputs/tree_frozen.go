package inputs

import (
	"image"

	"github.com/ricochet2200/glimmer/canvas"
)

// frozenCount clamps FrozenCols to the live column range: negative reads
// as 0, anything past the last column pins every column.
func (tt *Tree) frozenCount() int {
	n := tt.FrozenCols
	if n < 0 {
		return 0
	}
	if n > len(tt.columns) {
		n = len(tt.columns)
	}
	return n
}

// frozenWidth sums the resolved widths of the frozen block.
func (tt *Tree) frozenWidth(widths []int) int {
	total := 0
	for i := 0; i < tt.frozenCount() && i < len(widths); i++ {
		total += widths[i]
	}
	return total
}

// columnLeftW returns the absolute X of column col's left edge over an
// already-resolved widths slice, honouring FrozenCols + ScrollX. Columns
// inside the frozen block pin to the Tree's left edge; the rest ride the
// scrollable block, which starts at the frozen block's right edge.
// Out-of-range indices clamp to the nearest edge of the grid.
func (tt *Tree) columnLeftW(widths []int, col int) int {
	if col < 0 {
		col = 0
	}
	if col > len(widths) {
		col = len(widths)
	}
	frozen := tt.frozenCount()
	if col < frozen {
		x := tt.Bounds().X
		for i := 0; i < col; i++ {
			x += widths[i]
		}
		return x
	}
	x := tt.Bounds().X + tt.frozenWidth(widths) - tt.ScrollX
	for i := frozen; i < col; i++ {
		x += widths[i]
	}
	return x
}

// SetFrozenCols pins the first n columns to the Tree's left edge; n <= 0
// clears the pin. Values past the last column pin every column. It
// repaints so the new geometry takes effect on the next frame.
func (tt *Tree) SetFrozenCols(n int) {
	if n < 0 {
		n = 0
	}
	tt.FrozenCols = n
	tt.Repaint()
}

// frozenEdge returns the absolute X where the frozen block ends — the
// line scrollable content slides underneath. Meaningful only when
// frozenCount() > 0.
func (tt *Tree) frozenEdge(widths []int) int {
	return tt.Bounds().X + tt.frozenWidth(widths)
}

// frozenCellTarget returns the surface a column's row paint should draw
// through. Frozen columns draw direct; scrollable columns draw through
// a clip starting at the frozen block's right edge, so content sliding
// underneath never overpaints the pinned columns (hit-testing already
// prefers the frozen column there — the walk order puts frozen first).
// ok=false means the column hides fully behind the frozen block.
func (tt *Tree) frozenCellTarget(target canvas.Surface, widths []int, col, row int) (canvas.Surface, bool) {
	if col < tt.frozenCount() {
		return target, true
	}
	cr := tt.columnRectInRow(col, row)
	edge := tt.frozenEdge(widths)
	x0 := cr.X
	if x0 < edge {
		x0 = edge
	}
	if x0 >= cr.X+cr.W {
		return target, false
	}
	clip := image.Rect(x0, cr.Y, cr.X+cr.W, cr.Y+cr.H)
	if clip.Empty() {
		return target, false
	}
	return target.SubSurface(clip), true
}

// columnLeft returns the absolute X of column col's left edge, honouring
// FrozenCols + ScrollX. Out-of-range indices clamp to the nearest edge
// of the grid.
func (tt *Tree) columnLeft(col int) int {
	return tt.columnLeftW(tt.columnWidths(), col)
}
