package view

// The layout of a block diagram is a column grid, and it is a pure function of
// the tree of blocks and the natural size of each box: no text is measured here
// and nothing is drawn, so it is the same on every run and can be tested on its
// own.
//
// The rules, for the top level and for every nested block alike:
//
//   - A block has a number of columns: its `columns` setting, or, with none (or
//     `auto`), one for every column its blocks take, which puts them in one row.
//     A setting wider than the blocks need counts only the columns they fill.
//   - The blocks are placed in the order of the text, left to right, a row at a
//     time. A block takes as many columns as its span says. One that does not fit
//     in what is left of its row starts the next row, and the cells it leaves
//     behind stay empty: an unfinished row is not stretched, and the last row is
//     the same as any other. Mermaid lets such a block run past the end of the row.
//   - A span wider than the columns is as wide as the columns: the block takes a
//     row of its own. Mermaid draws it as wide as it says and lets it hang out of
//     its block.
//   - A `space` takes its span's columns and draws nothing. A row of nothing but
//     spaces is as tall as the tallest row of its block.
//   - The columns of a block are all one width, wide enough for the widest block
//     in them: a block that spans n columns needs a width of n columns and the
//     gaps between them. That is Mermaid's rule, and it makes the blocks of a
//     block equal, whatever their labels hold.
//   - A row is as tall as its tallest block, and the blocks of a row stretch to
//     fill it. Mermaid gives every block the height of the tallest block of the
//     whole diagram; here a row of short blocks is short.
//   - A block that is given more room than it needs (a nested block in a column
//     that a wider neighbour made wide) shares the extra among its columns and
//     rows equally, a pixel at a time to the first ones, so what it holds fills it.
//   - A nested block has the gap of the diagram as padding on every side, a
//     title row above its blocks when it has a title, and its blocks inside.

// blockItem is one block to place: a box with a natural size, a space, or a
// nested block with the blocks it holds.
type blockItem struct {
	ID string
	// Group marks a nested block; Space a `space`.
	Group, Space bool
	// Span is the number of columns the block takes, at least 1.
	Span int
	// W and H are a box's natural size, and a nested block's title's.
	W, H int
	// Cols is a nested block's `columns` setting: 0 or less is as many as it needs.
	Cols int
	Kids []*blockItem
}

// blockSep is a stretch of gap two blocks need between them when they stand side
// by side (W) or one above the other (H): the room a labelled edge between them
// has for its label. It lies between the two blocks that hold the ends when they
// are neighbours in the grid of the block that holds both, and is nothing when
// something stands between them.
type blockSep struct {
	A, B string
	W, H int
}

// blockMetrics are the distances of the grid.
type blockMetrics struct {
	// Gap lies between the cells of a block and, as padding, round the cells of a
	// nested block.
	Gap int
	// MinW and MinH are the smallest a column and a row are, so a block of
	// nothing but spaces, or with nothing in it, still has a shape.
	MinW, MinH int
	// Seps widen single gaps, by block ids (see blockSep).
	Seps []blockSep
	// ColGap and RowGap, when above Gap, are the least gap between two columns and
	// between two rows; zero means Gap.
	ColGap, RowGap int
}

// blockCell is one block placed. Its rectangle is in the diagram's own space,
// with the top left corner of the top level at 0, 0.
type blockCell struct {
	ID     string
	Parent string
	Group  bool
	Space  bool
	// Row, Col and Span are its place in its parent's grid.
	Row, Col, Span int
	X, Y, W, H     int
}

// blockGrid is a laid out diagram: its size and every block in the order of
// the text, a nested block before the blocks in it.
type blockGrid struct {
	W, H  int
	Cells []blockCell
}

// blockPlan is where the blocks of one block go in its grid.
type blockPlan struct {
	cols, rows int
	// at holds a kid's row, column and span, in the order of the kids.
	at []blockAt
}

type blockAt struct{ row, col, span int }

// planGrid places kids in a grid of the columns setting (see the rules above).
//
// **Ensures:** every kid has 1 <= span <= cols, col+span <= cols, and no two
// kids share a cell; kids come in row-major order; cols is at least 1 and at
// most the columns the kids' spans add up to.
func planGrid(kids []*blockItem, setting int) blockPlan {
	total := 0
	for _, k := range kids {
		total += max(k.Span, 1)
	}
	cols := max(total, 1)
	if setting > 0 {
		cols = max(min(setting, total), 1)
	}
	p := blockPlan{cols: cols, at: make([]blockAt, len(kids))}
	row, col := 0, 0
	for i, k := range kids {
		s := min(max(k.Span, 1), cols)
		if col+s > cols {
			row, col = row+1, 0
		}
		p.at[i] = blockAt{row, col, s}
		p.rows = max(p.rows, row+1)
		col += s
		if col == cols {
			row, col = row+1, 0
		}
	}
	return p
}

// blockLayouter holds the natural sizes it works out once.
type blockLayouter struct {
	m   blockMetrics
	nat map[*blockItem]blockSize
	// root is the top level, which has no padding or title.
	root *blockItem
	// parent and index say where a block is: the block that holds it, and its
	// place among that block's blocks.
	parent map[*blockItem]*blockItem
	index  map[*blockItem]int
	byID   map[string]*blockItem
	// seps are the gap constraints of each block, by the places of its kids.
	seps map[*blockItem][]sepAt
}

// sepAt is a constraint between two kids of a block, by their places.
type sepAt struct{ a, b, w, h int }

// grid is what a nested block works out from its kids: where they go and how
// big its columns, rows and the gaps between them are.
type blockMetricsOf struct {
	plan blockPlan
	colW int
	rowH []int
	// colGap[k] lies between column k and k+1, rowGap[k] between row k and k+1.
	colGap, rowGap []int
}

type blockSize struct{ w, h int }

// ceilDiv is a/b rounded up, for b > 0.
func ceilDiv(a, b int) int {
	if a <= 0 {
		return 0
	}
	return (a + b - 1) / b
}

// titleRows is the height a nested block's title takes above its blocks.
func (l *blockLayouter) titleRows(it *blockItem) int {
	if it == l.root || it.H <= 0 {
		return 0
	}
	return it.H + l.m.Gap
}

// pad is the padding round the blocks of a nested block.
func (l *blockLayouter) pad(it *blockItem) int {
	if it == l.root {
		return 0
	}
	return l.m.Gap
}

// gaps are the gaps between columns and between rows: the grid's gap, widened
// where a labelled edge joins two blocks that stand side by side or one above the
// other.
func (l *blockLayouter) gaps(it *blockItem, p blockPlan) (colGap, rowGap []int) {
	colGap, rowGap = make([]int, max(p.cols-1, 0)), make([]int, max(p.rows-1, 0))
	for i := range colGap {
		colGap[i] = max(l.m.Gap, l.m.ColGap)
	}
	for i := range rowGap {
		rowGap[i] = max(l.m.Gap, l.m.RowGap)
	}
	for _, c := range l.seps[it] {
		a, b := p.at[c.a], p.at[c.b]
		if a.row == b.row {
			switch {
			case a.col+a.span == b.col:
				colGap[a.col+a.span-1] = max(colGap[a.col+a.span-1], c.w)
			case b.col+b.span == a.col:
				colGap[b.col+b.span-1] = max(colGap[b.col+b.span-1], c.w)
			}
			continue
		}
		if a.row > b.row {
			a, b = b, a
		}
		if a.row+1 == b.row && a.col < b.col+b.span && b.col < a.col+a.span {
			rowGap[a.row] = max(rowGap[a.row], c.h)
		}
	}
	return colGap, rowGap
}

// span is the width of the columns c to c+n-1 with the gaps between them.
func spanOf(widths, gaps []int, c, n int) int {
	w := 0
	for k := c; k < c+n; k++ {
		w += widths[k]
		if k > c {
			w += gaps[k-1]
		}
	}
	return w
}

// metrics works out the columns and rows of a nested block from its kids'
// natural sizes: the width every column has, the height of every row.
func (l *blockLayouter) metrics(it *blockItem) blockMetricsOf {
	p := planGrid(it.Kids, it.Cols)
	m := blockMetricsOf{plan: p, rowH: make([]int, p.rows)}
	m.colGap, m.rowGap = l.gaps(it, p)
	for i, k := range it.Kids {
		if k.Space {
			continue
		}
		a := p.at[i]
		n := l.size(k)
		inner := 0
		for c := a.col + 1; c < a.col+a.span; c++ {
			inner += m.colGap[c-1]
		}
		m.colW = max(m.colW, ceilDiv(n.w-inner, a.span))
		m.rowH[a.row] = max(m.rowH[a.row], n.h)
	}
	tallest := 0
	for _, h := range m.rowH {
		tallest = max(tallest, h)
	}
	if tallest == 0 {
		tallest = l.m.MinH
	}
	for r, h := range m.rowH {
		if h == 0 { // a row of spaces
			m.rowH[r] = tallest
		}
	}
	m.colW = max(m.colW, l.m.MinW)
	return m
}

// size is the natural size of a block: a box's own, a space's none, and a nested
// block's from its columns and rows.
func (l *blockLayouter) size(it *blockItem) blockSize {
	if s, ok := l.nat[it]; ok {
		return s
	}
	var s blockSize
	switch {
	case it.Space, it == l.root && len(it.Kids) == 0:
	case !it.Group:
		s = blockSize{max(it.W, 1), max(it.H, 1)}
	case len(it.Kids) == 0:
		pad := l.pad(it)
		s = blockSize{2*pad + max(it.W, l.m.MinW), 2*pad + l.titleRows(it) + l.m.MinH}
	default:
		m := l.metrics(it)
		innerW := m.plan.cols * m.colW
		for _, g := range m.colGap {
			innerW += g
		}
		innerH := 0
		for _, h := range m.rowH {
			innerH += h
		}
		for _, g := range m.rowGap {
			innerH += g
		}
		pad := l.pad(it)
		s = blockSize{2*pad + max(innerW, it.W), 2*pad + l.titleRows(it) + innerH}
	}
	l.nat[it] = s
	return s
}

// share divides total into n parts that differ by at most one, the larger first.
func share(total, n int) []int {
	out := make([]int, n)
	if n == 0 {
		return out
	}
	for i := range out {
		out[i] = total / n
		if i < total%n {
			out[i]++
		}
	}
	return out
}

// place gives the blocks of it their rectangles inside r, which is at least as
// large as it needs.
func (l *blockLayouter) place(it *blockItem, r blockCell, out *[]blockCell) {
	pad, head := l.pad(it), l.titleRows(it)
	inner := blockCell{X: r.X + pad, Y: r.Y + pad + head, W: max(r.W-2*pad, 0), H: max(r.H-2*pad-head, 0)}
	if len(it.Kids) == 0 {
		return
	}
	m := l.metrics(it)
	p := m.plan
	// What the nested block has beyond what it needs is shared out, so the blocks fill it.
	gapW := 0
	for _, g := range m.colGap {
		gapW += g
	}
	cw := share(max(inner.W-gapW, 0), p.cols)
	for i := range cw {
		cw[i] = max(cw[i], m.colW)
	}
	used := 0
	for _, h := range m.rowH {
		used += h
	}
	for _, g := range m.rowGap {
		used += g
	}
	extra := share(max(inner.H-used, 0), p.rows)
	rh := make([]int, p.rows)
	for i := range rh {
		rh[i] = m.rowH[i] + extra[i]
	}
	xs, ys := offsets(cw, m.colGap), offsets(rh, m.rowGap)
	for i, k := range it.Kids {
		a := p.at[i]
		c := blockCell{ID: k.ID, Parent: it.ID, Group: k.Group, Space: k.Space, Row: a.row, Col: a.col, Span: a.span,
			X: inner.X + xs[a.col], Y: inner.Y + ys[a.row]}
		c.W = xs[a.col+a.span-1] + cw[a.col+a.span-1] - xs[a.col]
		c.H = rh[a.row]
		*out = append(*out, c)
		if k.Group {
			l.place(k, c, out)
		}
	}
}

// offsets are the starts of consecutive extents of the sizes, with gaps[i]
// between extent i and the next.
func offsets(sizes, gaps []int) []int {
	out := make([]int, len(sizes))
	at := 0
	for i, s := range sizes {
		out[i] = at
		at += s
		if i < len(gaps) {
			at += gaps[i]
		}
	}
	return out
}

// layoutBlocks lays out the tree of blocks under root (whose own size, title
// and padding are not used).
//
// **Requires:** m.Gap, m.MinW and m.MinH are not negative; every block's Span is
// at least 1, and no block appears twice.
// **Ensures:** the result is the same for the same input; every rectangle is
// finite, lies inside its parent's, and is at least as large as the block
// needs; the blocks of one block do not overlap; a block of span s in a
// block of c columns lies in columns Col to Col+s-1 of its c, and the grid
// has at most c of them; Cells holds every block under root once.
func layoutBlocks(root *blockItem, m blockMetrics) blockGrid {
	l := &blockLayouter{m: m, nat: map[*blockItem]blockSize{}, root: root, parent: map[*blockItem]*blockItem{},
		index: map[*blockItem]int{}, byID: map[string]*blockItem{}, seps: map[*blockItem][]sepAt{}}
	var walk func(it *blockItem)
	walk = func(it *blockItem) {
		for i, k := range it.Kids {
			l.parent[k], l.index[k] = it, i
			if !k.Space && k.ID != "" {
				l.byID[k.ID] = k
			}
			walk(k)
		}
	}
	walk(root)
	for _, c := range m.Seps {
		l.addSep(c)
	}
	s := l.size(root)
	g := blockGrid{W: s.w, H: s.h}
	l.place(root, blockCell{W: s.w, H: s.h}, &g.Cells)
	return g
}

// addSep files a constraint under the nested block that holds both ends, with
// the ends replaced by the blocks of it that hold them.
func (l *blockLayouter) addSep(c blockSep) {
	a, b := l.byID[c.A], l.byID[c.B]
	if a == nil || b == nil || a == b {
		return
	}
	// The ancestors of a, itself first.
	up := map[*blockItem]bool{}
	for x := a; x != nil; x = l.parent[x] {
		up[x] = true
	}
	// Climb from b to the first block that holds a.
	hb := b
	for hb != nil && !up[l.parent[hb]] {
		hb = l.parent[hb]
	}
	if hb == nil || l.parent[hb] == nil {
		return
	}
	home := l.parent[hb]
	if home == a {
		return // an edge between a block and one inside it
	}
	ha := a
	for l.parent[ha] != home {
		ha = l.parent[ha]
	}
	if ha == hb || ha.Space || hb.Space {
		return
	}
	l.seps[home] = append(l.seps[home], sepAt{l.index[ha], l.index[hb], c.W, c.H})
}
