package inputs

import "github.com/ricochet2200/glimmer/render"

// CellAt resolves p — in the Tree's own coordinate space, as RowAt takes —
// to the cell beneath it. A body cell comes back as (row, col) with both
// indices >= 0; the header strip comes back as (-1, col), the row being -1
// because the header is chrome, not a body row. (-1, -1) means no cell: p
// is outside the Tree's bounds, in the gap between the header and the body,
// or past the last column. Hosts such as the editor's table embed use it to
// place a row or column menu where a right-click landed.
func (tt *Tree) CellAt(p render.Point) (row, col int) {
	if !tt.SuppressHeader && tt.Bounds().ContainsPoint(p) &&
		p.Y >= tt.headerTop() && p.Y < tt.headerTop()+tt.headerH() {
		return -1, tt.headerColAt(p.X)
	}
	// rowColAt already answers (-1, -1) outside the body and in the
	// RowOffset strip, so falling through here covers every non-header
	// point without duplicating its bounds checks.
	return tt.rowColAt(p)
}

// CellCursor returns the grid-edit cell cursor's position as (row, col),
// or (-1, -1) while the cursor is unset — the state a grid carries until
// something is clicked or SetCellCursor places it. It mirrors the
// unexported cursorRow/cursorCol that SetCellCursor and the arrow/Tab keys
// maintain, so a host can draw the cursor without owning the edit state.
func (tt *Tree) CellCursor() (row, col int) {
	return tt.cursorRow, tt.cursorCol
}

// CellRect returns the rect cell (row, col) occupies, in the Tree's own
// coordinate space — enough geometry for a host to draw a focus ring or
// anchor a menu to a cell. row == -1 with a valid col names the header
// cell. Out-of-range rows and columns come back as the zero render.Rect,
// so a caller can compare against render.Rect{} instead of bounds-checking
// first.
func (tt *Tree) CellRect(row, col int) render.Rect {
	if row == -1 {
		if col < 0 || col >= len(tt.columns) {
			return render.Rect{}
		}
		x, w := tt.headerColBounds(col)
		return render.Rect{X: x, Y: tt.headerTop(), W: w, H: tt.headerH()}
	}
	if row < 0 || row >= len(tt.visible) || col < 0 || col >= len(tt.columns) {
		return render.Rect{}
	}
	return tt.columnRectInRow(col, row)
}
