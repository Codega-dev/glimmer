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

// blockMetrics are the distances of the grid.
type blockMetrics struct {
	// Gap lies between the cells of a block and, as padding, round the cells of a
	// nested block.
	Gap int
	// MinW and MinH are the smallest a column and a row are, so a block of
	// nothing but spaces, or with nothing in it, still has a shape.
	MinW, MinH int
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

// seps are the distances of a grid of these metrics: its gap is the
// padding of a nested block and the least gap between columns, between rows and
// under a title, round what every kind of diagram keeps.
func (m blockMetrics) seps(base routeSep) routeSep {
	base.pad, base.head, base.gx, base.gy = m.Gap, m.Gap, m.Gap, m.Gap
	return base
}

// blockPlace is where a block stands: a cell of a grid.
type blockPlace struct {
	item, parent *blockItem
	grid         *routeGrid
	cell         int
	box          *routeBox // nil for a space
}

// blockBoxes turns the tree of blocks under root into boxes on grids, each gap
// the least there is, and says where every block stands, in the order of the
// text, a nested block before the blocks in it.
func blockBoxes(root *blockItem, m blockMetrics, sep routeSep) (page *routeBox, places []blockPlace) {
	var fill func(it *blockItem, b *routeBox)
	fill = func(it *blockItem, b *routeBox) {
		p := planGrid(it.Kids, it.Cols)
		g := newRouteGrid(p.cols, p.rows, sep, b.parent != nil && b.h > 0)
		g.minW, g.minH = m.MinW, m.MinH
		b.group, b.grid = true, g
		for i, k := range it.Kids {
			a := p.at[i]
			g.cells = append(g.cells, routeCell{row: a.row, col: a.col, span: a.span})
			at := blockPlace{item: k, parent: it, grid: g, cell: i}
			if !k.Space {
				at.box = &routeBox{id: k.ID, parent: b, w: k.W, h: k.H}
				g.cells[i].box = at.box
			}
			places = append(places, at)
			switch {
			case k.Group && len(k.Kids) > 0:
				fill(k, at.box)
			case k.Group: // nothing in it: a box with its title
				at.box.w = 2*m.Gap + max(k.W, m.MinW)
				if at.box.h = 2*m.Gap + m.MinH; k.H > 0 {
					at.box.h += k.H + m.Gap
				}
			}
		}
	}
	page = &routeBox{}
	fill(root, page)
	return page, places
}

// layoutBlocks lays out the tree of blocks under root (whose own size, title
// and padding are not used) with every gap the least there is, which is how a
// diagram with no edges is drawn. With edges the router widens gaps of the same
// grid (routeDiagram), and the rules above still hold.
//
// **Requires:** m.Gap, m.MinW and m.MinH are not negative; every block's Span is
// at least 1, and no block appears twice.
// **Ensures:** the result is the same for the same input; every rectangle is
// finite, lies inside its parent's, and is at least as large as the block
// needs; the blocks of one block do not overlap; a block of span s in a
// block of c columns lies in columns Col to Col+s-1 of its c, and the grid
// has at most c of them; Cells holds every block under root once.
func layoutBlocks(root *blockItem, m blockMetrics) blockGrid {
	if len(root.Kids) == 0 {
		return blockGrid{}
	}
	page, places := blockBoxes(root, m, m.seps(routeSep{}))
	placeGrid(page, 0, 0, m.seps(routeSep{}))
	return blockGridOf(page, places)
}

// blockGridOf reads the cells of a placed page.
func blockGridOf(page *routeBox, places []blockPlace) blockGrid {
	out := blockGrid{W: page.rect.W, H: page.rect.H}
	for _, p := range places {
		c := p.grid.cells[p.cell]
		r := p.grid.cell(c)
		out.Cells = append(out.Cells, blockCell{ID: p.item.ID, Parent: p.parent.ID, Group: p.item.Group, Space: p.item.Space,
			Row: c.row, Col: c.col, Span: c.span, X: r.X, Y: r.Y, W: r.W, H: r.H})
	}
	return out
}
