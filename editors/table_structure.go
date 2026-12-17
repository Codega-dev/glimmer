package editors

import (
	"strconv"

	"github.com/ricochet2200/glimmer/inputs"
)

// The grid structure edits below are pure: each takes a gridSnapshot, copies
// every slice it touches before editing, and returns a fresh snapshot. The
// caller writes the result to the "grid" attr as one OpSetAttr, so one undo
// step swaps the whole grid back.

// paddedAligns returns aligns copied out to ncols entries, the extra slots
// left at inputs.ColumnAlignAuto (the zero value). Every structural edit pads
// first so a column index always resolves to an alignment slot, and the copy
// keeps the input's aligns slice from ever being grown in place.
func paddedAligns(aligns []inputs.ColumnAlign, ncols int) []inputs.ColumnAlign {
	out := make([]inputs.ColumnAlign, ncols)
	copy(out, aligns)
	return out
}

func copyGridCells(cells []gridCell) []gridCell {
	out := make([]gridCell, len(cells))
	copy(out, cells)
	return out
}

func copyGridRows(rows [][]gridCell) [][]gridCell {
	out := make([][]gridCell, len(rows))
	for i, row := range rows {
		out[i] = copyGridCells(row)
	}
	return out
}

// gridInsertRow inserts a body row of empty cells at body index at, clamped
// to [0, len(rows)] so an out-of-range at appends (or prepends).
func gridInsertRow(g gridSnapshot, at int) gridSnapshot {
	if at < 0 {
		at = 0
	}
	if at > len(g.rows) {
		at = len(g.rows)
	}
	rows := copyGridRows(g.rows)
	out := make([][]gridCell, 0, len(rows)+1)
	out = append(out, rows[:at]...)
	out = append(out, make([]gridCell, len(g.headers)))
	out = append(out, rows[at:]...)
	return gridSnapshot{
		headers: copyGridCells(g.headers),
		rows:    out,
		aligns:  paddedAligns(g.aligns, len(g.headers)),
	}
}

// gridDeleteRow removes body row row and reports true. row == -1 promotes the
// first body row to the header — a GFM table needs one — and reports true
// while any body row exists; with none left it reports false so the caller
// removes the whole table. Any other out-of-range row reports true with the
// grid unchanged.
func gridDeleteRow(g gridSnapshot, row int) (gridSnapshot, bool) {
	if row == -1 {
		if len(g.rows) == 0 {
			return g, false
		}
		rows := copyGridRows(g.rows)
		return gridSnapshot{
			headers: rows[0],
			rows:    rows[1:],
			aligns:  paddedAligns(g.aligns, len(g.headers)),
		}, true
	}
	if row < 0 || row >= len(g.rows) {
		return g, true
	}
	rows := copyGridRows(g.rows)
	rows = append(rows[:row], rows[row+1:]...)
	return gridSnapshot{
		headers: copyGridCells(g.headers),
		rows:    rows,
		aligns:  paddedAligns(g.aligns, len(g.headers)),
	}, true
}

// gridInsertColumn inserts a column at column at, clamped to
// [0, len(headers)]: the header is titled "Column N" with N the column count
// after the insert (matching appendColumn), every body row gets an empty
// cell, and the new column takes inputs.ColumnAlignAuto — so each existing
// column's alignment moves with its cells.
func gridInsertColumn(g gridSnapshot, at int) gridSnapshot {
	ncols := len(g.headers)
	if at < 0 {
		at = 0
	}
	if at > ncols {
		at = ncols
	}
	title := "Column " + strconv.Itoa(ncols+1)
	headers := make([]gridCell, 0, ncols+1)
	headers = append(headers, g.headers[:at]...)
	headers = append(headers, gridCell{plain: title, md: encodeCellEdit(title)})
	headers = append(headers, g.headers[at:]...)
	rows := make([][]gridCell, len(g.rows))
	for i, row := range g.rows {
		pos := at
		if pos > len(row) {
			pos = len(row) // a ragged row keeps its own width plus the new cell
		}
		out := make([]gridCell, 0, len(row)+1)
		out = append(out, row[:pos]...)
		out = append(out, gridCell{})
		out = append(out, row[pos:]...)
		rows[i] = out
	}
	aligns := paddedAligns(g.aligns, ncols)
	padded := make([]inputs.ColumnAlign, 0, ncols+1)
	padded = append(padded, aligns[:at]...)
	padded = append(padded, inputs.ColumnAlignAuto)
	padded = append(padded, aligns[at:]...)
	return gridSnapshot{headers: headers, rows: rows, aligns: padded}
}

// gridDeleteColumn removes column col's header cell, body cells and
// alignment and reports true. A one-column grid reports false so the caller
// removes the whole table; an invalid col reports true with the grid
// unchanged.
func gridDeleteColumn(g gridSnapshot, col int) (gridSnapshot, bool) {
	ncols := len(g.headers)
	if ncols <= 1 {
		return g, false
	}
	if col < 0 || col >= ncols {
		return g, true
	}
	headers := make([]gridCell, 0, ncols-1)
	headers = append(headers, g.headers[:col]...)
	headers = append(headers, g.headers[col+1:]...)
	rows := make([][]gridCell, len(g.rows))
	for i, row := range g.rows {
		if col >= len(row) {
			rows[i] = copyGridCells(row)
			continue
		}
		out := make([]gridCell, 0, len(row)-1)
		out = append(out, row[:col]...)
		out = append(out, row[col+1:]...)
		rows[i] = out
	}
	aligns := paddedAligns(g.aligns, ncols)
	aligns = append(aligns[:col], aligns[col+1:]...)
	return gridSnapshot{headers: headers, rows: rows, aligns: aligns}, true
}
