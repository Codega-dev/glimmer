package view

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

// metrics for the layout tests: round numbers, so the arithmetic can be read.
var testBlockMetrics = blockMetrics{Gap: 10, MinW: 20, MinH: 10}

func leaf(id string, w, h int) *blockItem { return &blockItem{ID: id, Span: 1, W: w, H: h} }

func spanned(id string, w, h, span int) *blockItem {
	b := leaf(id, w, h)
	b.Span = span
	return b
}

func space(span int) *blockItem {
	return &blockItem{ID: fmt.Sprintf("sp%d", span), Space: true, Span: span}
}

func nested(id string, cols, span, titleW, titleH int, kids ...*blockItem) *blockItem {
	return &blockItem{ID: id, Group: true, Span: span, Cols: cols, W: titleW, H: titleH, Kids: kids}
}

func rootOf(cols int, kids ...*blockItem) *blockItem {
	return &blockItem{ID: "", Group: true, Span: 1, Cols: cols, Kids: kids}
}

func cellOf(g blockGrid, id string) blockCell {
	for _, c := range g.Cells {
		if c.ID == id {
			return c
		}
	}
	panic("no cell " + id)
}

func TestPlanGrid(t *testing.T) {
	kids := func(spans ...int) []*blockItem {
		var out []*blockItem
		for i, s := range spans {
			out = append(out, spanned(fmt.Sprint(i), 10, 10, s))
		}
		return out
	}
	cases := []struct {
		name    string
		spans   []int
		setting int
		cols    int
		rows    int
		at      []blockAt
	}{
		{"one row with no setting", []int{1, 1, 1}, 0, 3, 1, []blockAt{{0, 0, 1}, {0, 1, 1}, {0, 2, 1}}},
		{"spans add up with no setting", []int{2, 1}, 0, 3, 1, []blockAt{{0, 0, 2}, {0, 2, 1}}},
		{"wrap at the columns", []int{1, 1, 1, 1, 1}, 2, 2, 3, []blockAt{{0, 0, 1}, {0, 1, 1}, {1, 0, 1}, {1, 1, 1}, {2, 0, 1}}},
		{"a setting wider than the blocks need", []int{1, 1}, 5, 2, 1, []blockAt{{0, 0, 1}, {0, 1, 1}}},
		{"a span that does not fit starts the next row", []int{1, 2, 1}, 2, 2, 3, []blockAt{{0, 0, 1}, {1, 0, 2}, {2, 0, 1}}},
		{"a span wider than the columns takes the row", []int{5, 1}, 2, 2, 2, []blockAt{{0, 0, 2}, {1, 0, 1}}},
		{"one column", []int{1, 1, 1}, 1, 1, 3, []blockAt{{0, 0, 1}, {1, 0, 1}, {2, 0, 1}}},
		{"no blocks", nil, 3, 1, 0, nil},
	}
	for _, c := range cases {
		p := planGrid(kids(c.spans...), c.setting)
		if p.cols != c.cols || p.rows != c.rows || len(c.at) > 0 && !reflect.DeepEqual(p.at, c.at) {
			t.Errorf("%s: cols %d rows %d at %v, want %d %d %v", c.name, p.cols, p.rows, p.at, c.cols, c.rows, c.at)
		}
	}
}

func TestLayoutBlocks_UniformColumnsAndRows(t *testing.T) {
	// Columns are all the width the widest block needs; a row is as tall as its
	// tallest block, and the blocks of the row stretch to it.
	g := layoutBlocks(rootOf(2, leaf("a", 40, 20), leaf("b", 100, 30), leaf("c", 60, 50)), testBlockMetrics)
	a, b, c := cellOf(g, "a"), cellOf(g, "b"), cellOf(g, "c")
	if a.W != 100 || b.W != 100 || c.W != 100 {
		t.Errorf("widths %d %d %d, want 100 each", a.W, b.W, c.W)
	}
	if a.H != 30 || b.H != 30 || c.H != 50 {
		t.Errorf("heights %d %d %d, want 30 30 50", a.H, b.H, c.H)
	}
	if b.X != a.X+a.W+10 || c.Y != a.Y+a.H+10 || c.X != a.X {
		t.Errorf("places a %+v b %+v c %+v", a, b, c)
	}
	if g.W != 210 || g.H != 90 {
		t.Errorf("size %dx%d, want 210x90", g.W, g.H)
	}
}

func TestLayoutBlocks_Spans(t *testing.T) {
	// A block spanning two columns is as wide as the two and the gap between them, and
	// the columns are wide enough for its share of it.
	g := layoutBlocks(rootOf(3, leaf("a", 30, 10), spanned("b", 150, 10, 2), leaf("c", 30, 10), space(2), leaf("d", 30, 10)), testBlockMetrics)
	b := cellOf(g, "b")
	colW := 70 // (150 - 10) / 2
	if b.W != 2*colW+10 || cellOf(g, "a").W != colW || b.Col != 1 || b.Span != 2 {
		t.Errorf("b %+v, a %+v", b, cellOf(g, "a"))
	}
	// c and the space fill the second row, so d starts the third.
	if d := cellOf(g, "d"); d.Row != 2 || d.Col != 0 {
		t.Errorf("d %+v", d)
	}
	if sp := cellOf(g, "sp2"); !sp.Space || sp.Span != 2 || sp.W != 2*colW+10 {
		t.Errorf("space %+v", sp)
	}
}

func TestLayoutBlocks_SpanWiderThanTheColumns(t *testing.T) {
	g := layoutBlocks(rootOf(2, spanned("a", 10, 10, 5), leaf("b", 10, 10)), testBlockMetrics)
	a := cellOf(g, "a")
	if a.Span != 2 || a.Col != 0 || a.W != g.W {
		t.Errorf("a %+v in a grid %d wide", a, g.W)
	}
	if b := cellOf(g, "b"); b.Row != 1 || b.Col != 0 {
		t.Errorf("b %+v", b)
	}
}

func TestLayoutBlocks_UnfinishedRowIsNotStretched(t *testing.T) {
	g := layoutBlocks(rootOf(3, leaf("a", 30, 10), leaf("b", 30, 10), leaf("c", 30, 10), leaf("d", 30, 10)), testBlockMetrics)
	if d, a := cellOf(g, "d"), cellOf(g, "a"); d.W != a.W || d.Col != 0 || d.Row != 1 {
		t.Errorf("d %+v a %+v", d, a)
	}
}

func TestLayoutBlocks_RowOfSpaces(t *testing.T) {
	g := layoutBlocks(rootOf(2, leaf("a", 30, 40), leaf("b", 30, 20), space(2), leaf("c", 30, 10)), testBlockMetrics)
	if sp := cellOf(g, "sp2"); sp.H != 40 {
		t.Errorf("a row of spaces is as tall as the tallest row: %+v", sp)
	}
}

func TestLayoutBlocks_Nested(t *testing.T) {
	inner := nested("g", 2, 1, 50, 14, leaf("x", 40, 20), leaf("y", 40, 20), leaf("z", 40, 30))
	g := layoutBlocks(rootOf(0, leaf("a", 30, 10), inner), testBlockMetrics)
	n := cellOf(g, "g")
	// Padding of one gap round the blocks, a title row of its height and a gap.
	x, z := cellOf(g, "x"), cellOf(g, "z")
	if x.X != n.X+10 || x.Y != n.Y+10+14+10 {
		t.Errorf("x %+v in %+v", x, n)
	}
	if z.Row != 1 || z.Y != x.Y+x.H+10 {
		t.Errorf("z %+v", z)
	}
	if n.W != 2*10+2*40+10 || n.H != 2*10+14+10+20+10+30 {
		t.Errorf("g is %dx%d", n.W, n.H)
	}
	// The block in the next column takes the nested block's width as its own: columns match.
	if a := cellOf(g, "a"); a.W != n.W {
		t.Errorf("a is %d wide, g %d", a.W, n.W)
	}
	// The top level has no padding.
	if a := cellOf(g, "a"); a.X != 0 || a.Y != 0 {
		t.Errorf("a at %d,%d", a.X, a.Y)
	}
}

func TestLayoutBlocks_AskedWidthSharedOut(t *testing.T) {
	// A nested block in a wide column shares the extra room among its columns, so
	// the blocks in it fill it.
	inner := nested("g", 0, 1, 0, 0, leaf("x", 20, 10), leaf("y", 20, 10))
	g := layoutBlocks(rootOf(1, leaf("wide", 300, 10), inner), testBlockMetrics)
	n, x, y := cellOf(g, "g"), cellOf(g, "x"), cellOf(g, "y")
	if n.W != 300 || x.W+y.W+10+2*10 != n.W || x.W-y.W > 1 || x.W-y.W < 0 {
		t.Errorf("g %+v x %+v y %+v", n, x, y)
	}
	if x.X != n.X+10 || y.X+y.W != n.X+n.W-10 {
		t.Errorf("the blocks do not fill g: %+v %+v %+v", n, x, y)
	}
}

func TestLayoutBlocks_EmptyAndNothing(t *testing.T) {
	if g := layoutBlocks(rootOf(0), testBlockMetrics); g.W != 0 || g.H != 0 || len(g.Cells) != 0 {
		t.Errorf("empty: %+v", g)
	}
	g := layoutBlocks(rootOf(0, nested("e", 3, 1, 30, 12)), testBlockMetrics)
	if e := cellOf(g, "e"); e.W < 30+2*10 || e.H < 12 {
		t.Errorf("an empty nested block is still a box: %+v", e)
	}
	g = layoutBlocks(rootOf(0, space(3)), testBlockMetrics)
	if len(g.Cells) != 1 || g.W < 1 || g.H < 1 {
		t.Errorf("only a space: %+v", g)
	}
}

// A gap the router widens is widened for the whole column or row boundary, and
// every rule of the grid holds with it.
func TestLayoutBlocks_WiderGapsKeepTheGrid(t *testing.T) {
	inner := nested("g", 2, 2, 30, 10, leaf("x", 20, 10), leaf("y", 20, 10), leaf("z", 20, 10))
	root := rootOf(3, leaf("a", 30, 20), leaf("b", 30, 20), leaf("c", 30, 20), inner, leaf("d", 30, 20))
	m := testBlockMetrics
	sep := m.seps(routeSep{})
	page, places := blockBoxes(root, m, sep)
	page.grid.gapX[0], page.grid.gapY[1] = 70, 44
	for _, p := range places {
		if p.item.ID == "g" {
			p.box.grid.gapX[0], p.box.grid.gapY[0] = 55, 21
		}
	}
	placeGrid(page, 0, 0, sep)
	g := blockGridOf(page, places)
	at := func(id string) blockCell { return cellOf(g, id) }
	a, b, c, n, x, y, z := at("a"), at("b"), at("c"), at("g"), at("x"), at("y"), at("z")
	if b.X-(a.X+a.W) != 70 || c.X-(b.X+b.W) != 10 || n.Y-(a.Y+a.H) != 44 {
		t.Errorf("gaps: a %+v b %+v c %+v g %+v", a, b, c, n)
	}
	if a.W != b.W || b.W != c.W || n.X != a.X || n.X+n.W != b.X+b.W || at("d").X != c.X {
		t.Errorf("columns: a %+v b %+v c %+v g %+v d %+v", a, b, c, n, at("d"))
	}
	if y.X-(x.X+x.W) != 55 || z.X != x.X || z.W != x.W || x.Y != n.Y+10+10+21 {
		t.Errorf("in the nested block: x %+v y %+v z %+v in %+v", x, y, z, n)
	}
	if x.X != n.X+10 || y.X+y.W != n.X+n.W-10 || z.Y+z.H != n.Y+n.H-10 {
		t.Errorf("the blocks do not fill g: %+v %+v %+v in %+v", x, y, z, n)
	}
}

// --- properties -------------------------------------------------------------------

// randomItems builds a random tree of blocks: nested up to depth, with spans,
// spaces, column settings and natural sizes.
func randomItems(r *rand.Rand, depth int, next *int) []*blockItem {
	var out []*blockItem
	for i := r.Intn(7); i >= 0; i-- {
		*next++
		id := fmt.Sprintf("b%d", *next)
		span := 1 + r.Intn(4)
		switch k := r.Intn(10); {
		case k < 1:
			out = append(out, &blockItem{ID: fmt.Sprintf("s%d", *next), Space: true, Span: span})
		case k < 3 && depth > 0:
			g := &blockItem{ID: id, Group: true, Span: span, Cols: r.Intn(5) - 1, Kids: randomItems(r, depth-1, next)}
			if r.Intn(2) == 0 {
				g.W, g.H = 10+r.Intn(80), 8+r.Intn(10)
			}
			out = append(out, g)
		default:
			out = append(out, &blockItem{ID: id, Span: span, W: 5 + r.Intn(120), H: 5 + r.Intn(60)})
		}
	}
	return out
}

func allCells(g blockGrid) map[string]blockCell {
	m := map[string]blockCell{}
	for _, c := range g.Cells {
		m[c.ID] = c
	}
	return m
}

// TestLayoutBlocks_Properties: for random nested trees the layout is the same
// every time, every rectangle is finite and inside its parent's, siblings do not
// overlap, a block of span s in c columns lies in the columns it was given, and
// each block is as large as it needs.
func TestLayoutBlocks_Properties(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	for trial := 0; trial < 400; trial++ {
		next := 0
		root := rootOf(r.Intn(6)-1, randomItems(r, 3, &next)...)
		m := blockMetrics{Gap: r.Intn(14), MinW: 1 + r.Intn(30), MinH: 1 + r.Intn(20)}
		// Half of the layouts have gaps of any width, as the router gives them.
		seed := r.Int63()
		layoutBlocks := func(root *blockItem, m blockMetrics) blockGrid {
			if trial%2 == 0 {
				return layoutBlocks(root, m)
			}
			gaps, sep := rand.New(rand.NewSource(seed)), m.seps(routeSep{})
			page, places := blockBoxes(root, m, sep)
			widen := func(g []int) {
				for i := range g {
					if g[i] > 0 {
						g[i] += gaps.Intn(60)
					}
				}
			}
			widen(page.grid.gapX)
			widen(page.grid.gapY)
			for _, p := range places {
				if p.box != nil && p.box.grid != nil {
					widen(p.box.grid.gapX)
					widen(p.box.grid.gapY)
				}
			}
			placeGrid(page, 0, 0, sep)
			return blockGridOf(page, places)
		}
		g := layoutBlocks(root, m)
		if again := layoutBlocks(root, m); !reflect.DeepEqual(g, again) {
			t.Fatalf("trial %d: two layouts of one input differ", trial)
		}
		cells := allCells(g)
		var count func(it *blockItem) int
		count = func(it *blockItem) int {
			n := 0
			for _, k := range it.Kids {
				n += 1 + count(k)
			}
			return n
		}
		if len(g.Cells) != count(root) {
			t.Fatalf("trial %d: %d cells for %d blocks", trial, len(g.Cells), count(root))
		}
		var check func(it *blockItem, area blockCell)
		check = func(it *blockItem, area blockCell) {
			plan := planGrid(it.Kids, it.Cols)
			occupied := map[[2]int]string{}
			for i, k := range it.Kids {
				c := cells[k.ID]
				// finite, non-negative, inside the parent's rectangle
				if c.W < 0 || c.H < 0 || c.X < area.X || c.Y < area.Y || c.X+c.W > area.X+area.W || c.Y+c.H > area.Y+area.H {
					t.Fatalf("trial %d: %s %+v outside %+v", trial, k.ID, c, area)
				}
				a := plan.at[i]
				if c.Row != a.row || c.Col != a.col || c.Span != a.span || a.col+a.span > plan.cols || a.span < 1 {
					t.Fatalf("trial %d: %s is at %+v, the plan says %+v of %d columns", trial, k.ID, c, a, plan.cols)
				}
				if a.span > max(k.Span, 1) {
					t.Fatalf("trial %d: %s takes %d columns for a span of %d", trial, k.ID, a.span, k.Span)
				}
				for col := a.col; col < a.col+a.span; col++ {
					if other, taken := occupied[[2]int{a.row, col}]; taken {
						t.Fatalf("trial %d: %s and %s share row %d column %d", trial, k.ID, other, a.row, col)
					}
					occupied[[2]int{a.row, col}] = k.ID
				}
				// big enough for what it holds
				if !k.Space && !k.Group && (c.W < k.W || c.H < k.H) {
					t.Fatalf("trial %d: %s is %dx%d, needs %dx%d", trial, k.ID, c.W, c.H, k.W, k.H)
				}
				if k.Group {
					check(k, c)
				}
			}
			// siblings do not overlap
			for i, a := range it.Kids {
				for _, b := range it.Kids[i+1:] {
					ca, cb := cells[a.ID], cells[b.ID]
					if ca.W > 0 && ca.H > 0 && cb.W > 0 && cb.H > 0 &&
						ca.X < cb.X+cb.W && cb.X < ca.X+ca.W && ca.Y < cb.Y+cb.H && cb.Y < ca.Y+ca.H {
						t.Fatalf("trial %d: %s %+v and %s %+v overlap", trial, a.ID, ca, b.ID, cb)
					}
				}
			}
			if it.Group && len(it.Kids) > 0 && it != root {
				// A nested block is at least the size its padding asks.
				if area.W < 2*m.Gap || area.H < 2*m.Gap {
					t.Fatalf("trial %d: nested block %+v has no padding", trial, area)
				}
			}
		}
		check(root, blockCell{W: g.W, H: g.H})
	}
}
