package editors

import (
	"slices"
	"strings"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// Widths of a table's columns on screen, in ems of cell text.
const (
	// tableRoomyEms is what a column of text gets when the table scrolls
	// sideways anyway, unless its own text is narrower.
	tableRoomyEms = 9
	// tableWordEms is the longest word a column makes room for whatever the
	// table's width. A longer one, such as an address, may be broken when it
	// would take more than its share.
	tableWordEms = 16
)

// fitColumns shares total between the columns as paper does (balanceColumns):
// a column whose text is short does not wrap, the others share the rest, and
// no word is broken. Columns the user has resized keep their width. When the
// longest words do not fit side by side, the table is wider than total and
// scrolls. It is the table's FitColumns.
func (r *tableEmbedRenderer) fitColumns(total int, least, titles []int) []int {
	cols := r.table.Columns()
	widths := make([]int, len(cols))
	var open []int // the columns nobody has resized
	left := total
	for c, col := range cols {
		if col.Sizing == inputs.ColumnFixed {
			widths[c] = max(col.Width, least[c])
			left -= widths[c]
		} else {
			open = append(open, c)
		}
	}
	defer func() {
		sum := 0
		for c := range widths {
			sum += max(widths[c], least[c])
		}
		r.tooWide = sum > total
	}()
	if len(open) == 0 {
		return widths
	}

	pad := 2 * r.table.CellPadPx()
	em := render.UIEm()
	rows := r.table.VisibleNodes()
	sizes := make([][]cellSize, 1, len(rows)+1)
	sizes[0] = make([]cellSize, len(open)) // the titles
	full, word := make([]int, len(open)), make([]int, len(open))
	for i, c := range open {
		word[i], full[i] = least[c]-pad, titles[c]-pad
		sizes[0][i] = cellSize{lines: []int{full[i]}, word: word[i]}
	}
	for _, node := range rows {
		if node.IsPlaceholder {
			continue
		}
		key := r.table.RowKeyOf(node)
		row := make([]cellSize, len(open))
		for i, c := range open {
			row[i] = r.measureCell(key, c)
			full[i] = max(full[i], slices.Max(row[i].lines))
			word[i] = max(word[i], row[i].word)
		}
		sizes = append(sizes, row)
	}
	need := 0
	for i := range open {
		share := max(left/len(open), left*2/5) - pad
		word[i] = min(word[i], max(share, int(tableWordEms*em), least[open[i]]-pad)) + pad
		full[i] = max(full[i]+pad, word[i])
		need += word[i]
	}
	if need > left { // it scrolls: no reason to squeeze every column to a word
		left = 0
		for i := range open {
			word[i] = max(word[i], min(full[i], int(tableRoomyEms*em)+pad))
			left += word[i]
		}
	}
	got, _ := settleColumns(left, sizes, full, word, pad)
	for i, c := range open {
		widths[c] = got[i]
	}
	return widths
}

// measureCell is the size of a cell. It has a line, also when there is nothing
// in it.
func (r *tableEmbedRenderer) measureCell(key inputs.RowKey, col int) cellSize {
	src := r.cellSourceAt(key, col)
	if lines := r.cellLinesAt(key, col, src); lines != nil {
		return measureLines(lines, r.flavor)
	}
	var sz cellSize
	for _, line := range strings.Split(r.labelText(src), "\n") {
		sz.lines = append(sz.lines, render.MeasureUITextWidth(line))
		for _, w := range strings.Fields(line) {
			sz.word = max(sz.word, render.MeasureUITextWidth(w))
		}
	}
	return sz
}
