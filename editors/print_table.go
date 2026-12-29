package editors

import (
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Geometry of a printed table, in grid units and as a share of document text.
const (
	printCellPadXMult = 2
	printCellPadYMult = 1.5
	printCellScale    = 0.9
)

// A table with so many columns that each has less than printColumnEms of text
// sets its cells smaller, down to printScaleMin of their size.
const (
	printColumnEms = 4
	printScaleMin  = 0.5
)

// printColumnMinEms is the width, in ems of cell text, that a column of text
// is not narrowed below to make the table shorter, unless its own text is
// narrower. printColumnMinCost is how much taller it may make the table: a column
// of short names beside long texts wraps rather than take their room.
const (
	printColumnMinEms  = 12
	printColumnMinCost = 1.02
)

// A row moves to the next sheet whole unless it is long and a good part of it
// fits: both in lines of cell text.
const (
	printRowSplitMin = 10
	printRowHeadMin  = 4
)

// printHeadMax is the share of a sheet a header may take on every sheet. A
// taller one is shown once, as the first row.
const printHeadMax = 0.5

// printTable is a table as paper shows it: cells are paragraphs drawn by
// ParagraphNode, so bold, links, code, icons and images appear, the header
// wraps and repeats on every sheet, and column widths follow the content. The
// screen's table is an inputs.Tree whose cells (tableCell) draw the same
// paragraphs.
//
// The look is the embedded Tree's: a rounded outline, a raised header band and
// hairlines between rows.
//
// **invariant:** every row has len(widths) cells, and a part made by split
// keeps the widths, so columns line up from sheet to sheet.
type printTable struct {
	BaseNode
	head   *printRow // nil when no header cell holds anything, unless it is all there is
	rows   []*printRow
	widths []int
	aligns []inputs.ColumnAlign
	scale  float64 // the cells' size as a share of their usual one
	cutRow bool    // the first row may be cut anywhere: it fits no sheet whole
}

// printRow is one row of a printed table.
//
// **invariant:** a row does not change once its table is built, so height, read
// first by rowHeight, holds for every part the row is in.
type printRow struct {
	cells  []printCell
	height int // 0 before it is measured
}

// printCell is one cell: its lines as blocks.
type printCell []Node

// cellFlavor is the optional Flavor seam that reads a table cell's source.
type cellFlavor interface {
	parseCell(src string) []Node
}

// cellParser reads the one-row table parseCell wraps a cell in. Building one
// costs more than reading a cell.
var cellParser = sync.OnceValue(func() goldmark.Markdown {
	return goldmark.New(goldmark.WithExtensions(extension.GFM))
})

// parseCell reads a cell's markdown into one paragraph per <br>-separated
// line. Empty lines at the ends are dropped.
func (f MarkdownFlavor) parseCell(src string) []Node {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	srcB := []byte("| h |\n| --- |\n| " + strings.ReplaceAll(src, "\n", " ") + " |\n")
	root := cellParser().Parser().Parse(text.NewReader(srcB))
	var cell gast.Node
	if t := root.FirstChild(); t != nil && t.LastChild() != nil {
		cell = t.LastChild().FirstChild()
	}
	if cell == nil {
		return nil
	}
	all := NewParagraphNode()
	f.mapInlineChildren(all, cell, srcB, markSet{})
	lines := []Node{NewParagraphNode()}
	for _, leaf := range all.Children() {
		if IsTableCellBreak(leaf) {
			lines = append(lines, NewParagraphNode())
			continue
		}
		lines[len(lines)-1].AppendChild(leaf)
	}
	blank := func(n Node) bool { return strings.TrimSpace(blockSourceText(n)) == "" }
	for len(lines) > 0 && blank(lines[0]) {
		lines = lines[1:]
	}
	for len(lines) > 0 && blank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// newPrintTable is the printed form of a table paragraph at width w, or nil
// when p is not one.
func newPrintTable(p *ParagraphNode, w int, fl Flavor) *printTable {
	cf, ok := fl.(cellFlavor)
	if !ok || tableEmbedOf(p) == nil {
		return nil
	}
	attr, _ := p.Children()[0].Attr(tableGridAttr).(map[string]any)
	g := decodeGrid(attr)
	if len(g.headers) == 0 {
		return nil
	}
	t := &printTable{BaseNode: newBaseNode(true, false), aligns: g.aligns, scale: 1}
	em := render.BaseEm() * editorDocScale() * printCellScale
	if need := float64(len(g.headers)) * (float64(2*t.padX()) + printColumnEms*em); need > float64(w) {
		t.scale = max(printScaleMin, float64(w)/need)
	}
	row := func(cells []gridCell, bold bool) (out *printRow, any bool) {
		out = &printRow{}
		for _, c := range cells {
			lines := cf.parseCell(c.md)
			for _, l := range lines {
				l.SetAttr(textScaleAttr, printCellScale*t.scale)
				for _, leaf := range l.Children() {
					readyLeaf(leaf, w)
					if _, isText := leaf.(*TextRunNode); isText && bold {
						leaf.SetAttr("bold", true)
					}
				}
				collapseSpaces(l)
			}
			any = any || len(lines) > 0
			out.cells = append(out.cells, lines)
		}
		return out, any
	}
	if head, any := row(g.headers, true); any || len(g.rows) == 0 {
		t.head = head
	}
	for _, r := range g.rows {
		cells, _ := row(r, false)
		t.rows = append(t.rows, cells)
	}
	t.widths = t.columnWidths(w, fl)
	for c, cw := range t.widths {
		t.eachCell(c, func(cell printCell) {
			for _, l := range cell {
				for _, leaf := range l.Children() {
					if eb, ok := leaf.(*EmbedNode); ok {
						if img, ok := eb.Renderer.(*imageEmbedRenderer); ok {
							img.maxW = max(1, cw-2*t.padX())
						}
					}
				}
			}
		})
	}
	return t
}

// collapseSpaces prints a cell line's runs of spaces as one, as markdown reads
// them, and takes the spaces from its ends, so that no wrapped line starts
// with one. Code means what it says and is left alone.
func collapseSpaces(line Node) {
	var kept []Node
	space := true // the text so far ends in a space, or there is none
	for _, leaf := range line.Children() {
		if _, isText := leaf.(*TextRunNode); !isText {
			space = false
			kept = append(kept, leaf)
			continue
		}
		if isCodeRun(leaf) {
			space = false
			kept = append(kept, leaf)
			continue
		}
		var b strings.Builder
		for _, r := range leaf.Text() {
			if r == ' ' || r == '\t' || r == '\n' {
				if space {
					continue
				}
				r = ' '
			}
			space = r == ' '
			b.WriteRune(r)
		}
		if b.Len() > 0 {
			leaf.SetText(b.String())
			kept = append(kept, leaf)
		}
	}
	if n := len(kept); n > 0 {
		if last, isText := kept[n-1].(*TextRunNode); isText && !isCodeRun(last) {
			if trimmed := strings.TrimSuffix(last.Text(), " "); trimmed == "" {
				kept = kept[:n-1]
			} else {
				last.SetText(trimmed)
			}
		}
	}
	line.SetChildren(kept)
}

// padX and padY are the space around a cell's text.
func (t *printTable) padX() int { return theme.Active().Tokens.Space(printCellPadXMult * t.scale) }
func (t *printTable) padY() int { return theme.Active().Tokens.Space(printCellPadYMult * t.scale) }

// hairline is the width of a table's lines: half a logical pixel, and never
// less than a device pixel.
func hairline() int { return max(1, int(math.Round(render.UIScale()/2))) }

func (t *printTable) eachCell(col int, fn func(printCell)) {
	for _, r := range t.allRows() {
		fn(r.cells[col])
	}
}

// allRows is the header, when there is one, and the rows.
func (t *printTable) allRows() []*printRow {
	if t.head == nil {
		return t.rows
	}
	return append([]*printRow{t.head}, t.rows...)
}

// cellSize is what a cell asks of its column, in pixels without padding: each
// line set on one line, and the longest word.
type cellSize struct {
	lines []int
	word  int
}

// columnWidths shares w between the columns. A column that holds only
// pictures is as wide as its widest picture or its heading's longest word,
// and no wider. The others share what is left (see balanceColumns).
//
// **Ensures:** the widths add up to w.
func (t *printTable) columnWidths(w int, fl Flavor) []int {
	ctx := &RenderCtx{MaxW: math.MaxInt32, Flavor: fl, Print: true}
	rows := t.allRows()
	n := len(rows[0].cells)
	sizes := make([][]cellSize, len(rows))
	full, word := make([]int, n), make([]int, n)
	body, head := make([]int, n), make([]int, n) // the longest body line; the heading's longest word
	text, pic := make([]bool, n), make([]bool, n)
	for r, row := range rows {
		sizes[r] = make([]cellSize, n)
		isHead := t.head != nil && r == 0
		for c, cell := range row.cells {
			sz := &sizes[r][c]
			for _, l := range cell {
				runes, widths := l.(*ParagraphNode).paragraphRuneWidths(ctx)
				line, run := 0, 0
				for i, r := range runes {
					line += widths[i]
					if run += widths[i]; r == ' ' {
						run = 0
					}
					sz.word = max(sz.word, run)
				}
				sz.lines = append(sz.lines, line)
				full[c] = max(full[c], line)
				if isHead {
					continue
				}
				body[c] = max(body[c], line)
				for _, leaf := range l.Children() {
					if _, isPic := leaf.(*EmbedNode); isPic {
						pic[c] = true
					} else if strings.TrimSpace(leaf.Text()) != "" {
						text[c] = true
					}
				}
			}
			word[c] = max(word[c], sz.word)
			if isHead {
				head[c] = sz.word
			}
		}
	}
	pad := 2*t.padX() + 1
	fixed, taken := make([]int, n), 0
	for c := range n {
		if pic[c] && !text[c] {
			fixed[c] = max(body[c], head[c]) + pad
			taken += fixed[c]
		}
	}
	var open []int // the columns that share what the pictures leave
	for c := range n {
		if fixed[c] == 0 {
			open = append(open, c)
		}
	}
	if len(open) == 0 || taken > w/2 {
		open, taken, fixed = allOf(n), 0, make([]int, n)
	}
	sub := make([][]cellSize, len(sizes))
	subFull, subWord := make([]int, len(open)), make([]int, len(open))
	for i, c := range open {
		subFull[i], subWord[i] = full[c], word[c]
	}
	for r := range sizes {
		sub[r] = make([]cellSize, len(open))
		for i, c := range open {
			sub[r][i] = sizes[r][c]
		}
	}
	em := render.BaseEm() * editorDocScale() * printCellScale * t.scale
	floor := int(em * printColumnMinEms)
	got, cost := balanceColumns(w-taken, sub, subFull, subWord, pad, 0)
	if roomy, c := balanceColumns(w-taken, sub, subFull, subWord, pad, floor); c <= cost*printColumnMinCost {
		got = roomy
	}
	for i, c := range open {
		fixed[c] = got[i]
	}
	return fixed
}

// allOf is 0 to n-1.
func allOf(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// balanceColumns shares w between columns whose cells are sizes, whose longest
// lines are full and longest words word, both without padding. A column whose
// longest line fits its fair share gets just that, so a date or a short label
// does not wrap, and the rest share what is left by the square root of their
// content. Then each column in turn gives up room, down to its longest word,
// when that makes the whole table clearly shorter: one long label must not
// squeeze the text. No column is narrower than floor unless its longest line is.
// cost is the table's height at those widths (tableCost).
func balanceColumns(w int, sizes [][]cellSize, full, word []int, pad, floor int) (widths []int, cost float64) {
	n := len(full)
	full, word = append([]int(nil), full...), append([]int(nil), word...)
	words := 0
	for c := range n {
		word[c] = max(word[c], min(full[c], floor))
		full[c] += pad
		word[c] = min(word[c]+pad, max(w/n, w*2/5))
		words += word[c]
	}
	if words > w { // the longest words do not fit side by side: each gives up as much
		for c := range n {
			word[c] = max(1, word[c]*w/words)
		}
	}
	return settleColumns(w, sizes, full, word, pad)
}

// settleColumns is balanceColumns for widths that hold the padding, once the
// longest words fit w.
func settleColumns(w int, sizes [][]cellSize, full, word []int, pad int) (widths []int, cost float64) {
	n := len(full)
	ask := append([]int(nil), full...)
	best := shareWidth(w, ask, word)
	cost = tableCost(sizes, best, pad)
	for range 2 {
		for c := range n {
			for _, keep := range []float64{0.8, 0.65, 0.5, 0.35, 0} {
				try := append([]int(nil), ask...)
				try[c] = max(word[c], int(float64(full[c])*keep))
				wide := shareWidth(w, try, word)
				if got := tableCost(sizes, wide, pad); got < cost {
					ask, best, cost = try, wide, got
				}
			}
		}
	}
	return best, cost
}

// tableCost is a table's height in lines of text at widths, plus a little for
// every cell line that wraps, so a column is narrowed only for a real gain.
func tableCost(sizes [][]cellSize, widths []int, pad int) float64 {
	const wrapCost = 0.35
	total := 0.0
	for _, row := range sizes {
		tall := 1
		for c, cell := range row {
			lines := 0
			for _, l := range cell.lines {
				k := max(1, int(math.Ceil(float64(l)/float64(max(1, widths[c]-pad)))))
				lines += k
				if k > 1 {
					total += wrapCost
				}
			}
			tall = max(tall, lines)
		}
		total += float64(tall)
	}
	return total
}

// shareWidth divides w: a column gets what it asks when that is no more than
// its fair share of what is left and leaves the others their longest words;
// the others share the remainder by the square root of what they ask, none
// below its longest word. Room nobody asked for is spread in proportion.
//
// **Requires:** no column asks for less than its word, and the words fit w.
// **Ensures:** the widths add up to w.
func shareWidth(w int, ask, word []int) []int {
	n := len(ask)
	out := make([]int, n)
	left, open := w, n
	owed := 0 // the longest words of the columns without a width yet
	for _, v := range word {
		owed += v
	}
	for again := true; again; {
		again = false
		for c := range n {
			if out[c] == 0 && open > 0 && ask[c] <= left/open && left-ask[c] >= owed-word[c] {
				out[c], again = ask[c], true
				left -= ask[c]
				owed -= word[c]
				open--
			}
		}
	}
	spread := func(in func(int) bool, weight func(int) float64) {
		total := 0.0
		for c := range n {
			if in(c) {
				total += weight(c)
			}
		}
		rest := left
		for c := range n {
			if in(c) {
				add := int(float64(rest) * weight(c) / total)
				out[c] += add
				left -= add
			}
		}
		for c := 0; left > 0; c = (c + 1) % n { // the rounding, a pixel each
			if in(c) {
				out[c]++
				left--
			}
		}
	}
	if open == 0 {
		spread(func(int) bool { return true }, func(c int) float64 { return float64(ask[c]) })
		return out
	}
	byContent := func(c int) float64 { return math.Sqrt(float64(ask[c])) }
	wide := func(c int) bool { return out[c] == 0 }
	for again := true; again && open > 1; {
		again = false
		total := 0.0
		for c := range n {
			if wide(c) {
				total += byContent(c)
			}
		}
		for c := range n {
			if wide(c) && float64(left)*byContent(c)/total < float64(word[c]) {
				out[c], again = min(word[c], left), true
				left -= out[c]
				open--
				break
			}
		}
	}
	taken := append([]int(nil), out...)
	spread(func(c int) bool { return taken[c] == 0 }, byContent)
	return out
}

func (t *printTable) Type() string     { return "print_table" }
func (t *printTable) Clone() Node      { out := *t; return &out }
func (t *printTable) CloneFresh() Node { return t.Clone() }

func (t *printTable) width() int {
	w := 0
	for _, c := range t.widths {
		w += c
	}
	return w
}

// cellCtx is the context a cell of column c measures and paints in.
func (t *printTable) cellCtx(c int, ctx *RenderCtx) *RenderCtx {
	cell := withMaxW(ctx, max(1, t.widths[c]-2*t.padX()))
	if cell != nil {
		cell.align = AlignStart // the table's columns have their own
	}
	return cell
}

// rowHeight is a row's height with its padding.
func (t *printTable) rowHeight(row *printRow, ctx *RenderCtx) int {
	if row.height > 0 {
		return row.height
	}
	h := 0
	for c, cell := range row.cells {
		h = max(h, cellHeight(cell, t.cellCtx(c, ctx)))
	}
	if h == 0 {
		h = t.lineHeight(ctx)
	}
	row.height = h + 2*t.padY()
	return row.height
}

// cellHeight is the height of a cell's lines; ctx is the cell's.
func cellHeight(cell printCell, ctx *RenderCtx) int {
	h := 0
	for _, l := range cell {
		h += l.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx).H
	}
	return h
}

// lineHeight is the pitch of one line of cell text.
func (t *printTable) lineHeight(ctx *RenderCtx) int {
	p := NewParagraphNode()
	p.SetAttr(textScaleAttr, printCellScale*t.scale)
	p.AppendChild(NewTextRunNode("0"))
	return p.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx).H
}

// Measure is the header, the rows and the hairlines between them.
func (t *printTable) Measure(_ render.Constraints, ctx *RenderCtx) render.Size {
	h := 0
	for _, r := range t.allRows() {
		h += t.rowHeight(r, ctx)
	}
	return render.Size{W: t.width(), H: h}
}

// Paint draws the table with its top left corner at origin.
func (t *printTable) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	tk := ctxTheme(ctx).Tokens
	sz := t.Measure(render.Constraints{}, ctx)
	box := render.Rect{X: origin.X, Y: origin.Y, W: sz.W, H: sz.H}
	radius := int(float64(theme.ShapeRadius(tk.Shape, box.W, box.H)) * render.UIScale())
	line := hairline()
	y := origin.Y
	if t.head != nil {
		h := t.rowHeight(t.head, ctx)
		band := render.Rect{X: box.X, Y: y, W: box.W, H: h}
		if len(t.rows) == 0 {
			render.DrawRoundedFilled(layer, band, radius, tk.SurfaceHigh)
		} else {
			render.DrawRoundedFilledCornersAA(layer, band, radius, radius, 0, 0, tk.SurfaceHigh)
		}
		t.paintRow(layer, t.head, y, origin.X, ctx)
		y += h
	}
	for i, r := range t.rows {
		if i > 0 || t.head != nil {
			fillRect(layer, float64(box.X), float64(y), float64(box.W), float64(line), tk.OutlineVariant)
		}
		t.paintRow(layer, r, y, origin.X, ctx)
		y += t.rowHeight(r, ctx)
	}
	render.DrawRoundedOutline(layer, box, radius, line, tk.OutlineVariant)
}

func (t *printTable) paintRow(layer canvas.Surface, row *printRow, y, x int, ctx *RenderCtx) {
	for c, cell := range row.cells {
		cctx := t.cellCtx(c, ctx)
		cy := y + t.padY()
		for _, l := range cell {
			sz := l.Measure(render.Constraints{MaxW: cctx.MaxW}, cctx)
			cx := x + t.padX()
			if c < len(t.aligns) {
				switch t.aligns[c] {
				case inputs.ColumnAlignRight:
					cx += cctx.MaxW - sz.W
				case inputs.ColumnAlignCenter:
					cx += (cctx.MaxW - sz.W) / 2
				}
			}
			l.Paint(layer, render.Point{X: cx, Y: cy}, cctx)
			cy += sz.H
		}
		x += t.widths[c]
	}
}

// with is a copy of the table holding head and rows.
func (t *printTable) with(head *printRow, rows ...*printRow) *printTable {
	out := *t
	out.BaseNode = newBaseNode(true, false)
	out.head, out.rows, out.cutRow = head, rows, false
	return &out
}

// split cuts the table between rows, or inside a row long enough that moving
// it whole would leave a hole. Both parts have the header.
func (t *printTable) split(h int, ctx *RenderCtx) (head, tail Node) {
	y := 0
	if t.head != nil {
		y = t.rowHeight(t.head, ctx)
	}
	line := t.lineHeight(ctx)
	for i, r := range t.rows {
		rh := t.rowHeight(r, ctx)
		if y+rh <= h {
			y += rh
			continue
		}
		long := rh >= printRowSplitMin*line && h-y >= printRowHeadMin*line+2*t.padY()
		if long || (i == 0 && t.cutRow) {
			if a, b := t.splitRow(r, h-y, ctx); a != nil {
				return t.with(t.head, append(slices.Clone(t.rows[:i]), a)...),
					t.with(t.head, append([]*printRow{b}, t.rows[i+1:]...)...)
			}
		}
		if i == 0 {
			return nil, nil
		}
		return t.with(t.head, t.rows[:i:i]...), t.with(t.head, t.rows[i:]...)
	}
	return nil, nil
}

// splitRow cuts every cell of a row at the same height; nil when one of them
// has no place to cut.
func (t *printTable) splitRow(row *printRow, h int, ctx *RenderCtx) (*printRow, *printRow) {
	inner := h - 2*t.padY()
	head, tail := make([]printCell, len(row.cells)), make([]printCell, len(row.cells))
	for c, cell := range row.cells {
		cctx := t.cellCtx(c, ctx)
		if cellHeight(cell, cctx) <= inner {
			head[c] = cell
			continue
		}
		a, b := splitStack(cell, inner, cctx, func(int) int { return 0 })
		if a == nil {
			return nil, nil
		}
		head[c], tail[c] = a, b
	}
	return &printRow{cells: head}, &printRow{cells: tail}
}

// headRoom is what a sheet h tall leaves for rows, and the header the table
// keeps on one: nil when it is too tall to repeat.
func (t *printTable) headRoom(h int, ctx *RenderCtx) (head *printRow, room int) {
	if t.head == nil {
		return nil, h
	}
	if hh := t.rowHeight(t.head, ctx); float64(hh) <= printHeadMax*float64(h) {
		return t.head, h - hh
	}
	return nil, h
}

// fit returns a copy whose pictures leave room for the header and padding on
// a sheet h tall, or nil when none was too tall.
func (t *printTable) fit(h int, ctx *RenderCtx) Node {
	_, room := t.headRoom(h, ctx)
	changed := false
	fitRow := func(row *printRow) *printRow {
		var cells []printCell
		for c, cell := range row.cells {
			for i, l := range cell {
				small := fitNode(l, room-2*t.padY(), t.cellCtx(c, ctx))
				if small == nil {
					continue
				}
				if cells == nil {
					cells = slices.Clone(row.cells)
				}
				if &cells[c][0] == &cell[0] {
					cells[c] = slices.Clone(cell)
				}
				cells[c][i] = small
			}
		}
		if cells == nil {
			return row
		}
		changed = true
		return &printRow{cells: cells}
	}
	rows := make([]*printRow, len(t.rows))
	for i, r := range t.rows {
		rows[i] = fitRow(r)
	}
	head := t.head
	if head != nil {
		head = fitRow(head)
	}
	if !changed {
		return nil
	}
	return t.with(head, rows...)
}

// squeeze makes the table's start fit h: a header too tall to repeat becomes
// its first row, and a first row that fits no sheet is cut anywhere or, when
// it has no place to cut, drawn smaller. See the function of this name.
func (t *printTable) squeeze(h int, ctx *RenderCtx) Node {
	head, room := t.headRoom(h, ctx)
	rows := t.rows
	if head != t.head {
		rows = t.allRows()
	}
	out := t.with(head, rows...)
	if len(rows) == 0 || t.rowHeight(rows[0], ctx) <= room {
		return out
	}
	if a, _ := t.splitRow(rows[0], room, ctx); a != nil {
		out.cutRow = true
		return out
	}
	first := &printRow{cells: slices.Clone(rows[0].cells)}
	for c, cell := range first.cells {
		cctx := t.cellCtx(c, ctx)
		if inner := max(1, room-2*t.padY()); cellHeight(cell, cctx) > inner {
			stack := NewContainerNode(nil)
			stack.SetChildren(cell)
			first.cells[c] = printCell{scaled(stack, inner, cctx)}
		}
	}
	out.rows = append([]*printRow{first}, rows[1:]...)
	return out
}
