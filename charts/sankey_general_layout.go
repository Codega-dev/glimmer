package charts

import (
	"image"
	"math"
	"sort"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// sankeyGenPlaced is what a general flow's layout knows beyond the
// rectangles and ribbons every placed flow carries: the shared scale, the
// exact (unrounded) node extents, where each ribbon meets its nodes, and
// the labels that survived placement.
type sankeyGenPlaced struct {
	// ky is pixels per unit of flow: a ribbon's width and a node's height
	// both come from it.
	ky float64
	// ny0 and ny1 are each node's top and bottom before rounding to pixels.
	ny0, ny1 []float64
	// nx0 is each node's left edge, nodeW its width.
	nx0   []float64
	nodeW float64
	// outY and inY are the ribbon centres where link i leaves its source
	// and enters its target.
	outY, inY []float64
	// width is each link's layout width (value times ky), which is what
	// tiles its nodes; the drawn width is never under one pixel.
	width  []float64
	labels []sankeyGenLabel
	// dropped lists the nodes left without a caption: none of their spots
	// was free. spots(node) returns every rectangle the weakest attempts
	// could use, so a reader can check that claim.
	dropped []int
	spots   func(node int) []image.Rectangle
	// hit is each node's pointer target: the node, grown to a usable height
	// when it is thin, never into a neighbour.
	hit []render.Rect
}

// sankeyGenLabel is a node's caption: its lines, where they start and the
// box they fill.
type sankeyGenLabel struct {
	node  int
	lines []string
	x     int
	base  []int
	rect  image.Rectangle
	// shortened marks a name cut to fit; valueDropped one printed without
	// its value (shown only when the layer asks for values).
	shortened, valueDropped bool
}

// genLayout is one general flow's layout in progress.
type genLayout struct {
	flow            *sankeyFlow
	l               Layer
	plot            render.Rect
	tk              theme.Tokens
	n, ncol         int
	cols            [][]int
	fwdOut, fwdIn   [][]int
	backOut, backIn [][]int
	back            []int

	nodeW, py, ky, minH float64
	bandTop, bandBot    float64
	laneGap, laneTotal  float64
	exitX               float64
	colX                []float64
	leftM, rightM       float64
	y0, h               []float64
	lw                  []float64
	lines               [][]string
	lineW               []int
	outY, inY           []float64
	// rects are the nodes in pixels, for the caption search.
	rects []render.Rect
}

// sankeyGeneralLayout places a general flow in the plot: columns left to
// right, each column ordered to cut crossings, one shared scale from
// pixels to flow, nodes relaxed toward the middle of what they connect to,
// and ribbons stacked at every node in the order that avoids crossing
// their neighbours. Return links loop below the nodes. An empty placement
// means the plot has no room.
func sankeyGeneralLayout(flow sankeyFlow, plot render.Rect, l Layer) sankeyPlaced {
	g := newGenLayout(&flow, plot, l)
	if g == nil {
		return sankeyPlaced{}
	}
	g.orderColumns()
	g.solveScale()
	g.initBreadths()
	g.relax()
	g.settle()
	g.stackLinks()
	return g.place()
}

// sankeyGenLabelLines is a node's caption: its name, then its flow with
// the layer's prefix and suffix when values are shown.
func sankeyGenLabelLines(nd sankeyNode, l Layer) []string {
	lines := []string{nd.name}
	if l.ShowValues {
		lines = append(lines, l.ValuePrefix+arcFormat(nd.value, "")+l.ValueSuffix)
	}
	return lines
}

// newGenLayout buckets the nodes into columns, indexes the links by end,
// measures the labels and fixes the horizontal geometry. It returns nil
// when the plot cannot hold the diagram.
func newGenLayout(flow *sankeyFlow, plot render.Rect, l Layer) *genLayout {
	n := len(flow.nodes)
	if n == 0 || plot.W < 8 || plot.H < 8 {
		return nil
	}
	g := &genLayout{flow: flow, l: l, plot: plot, tk: theme.Active().Tokens, n: n}
	for _, nd := range flow.nodes {
		if nd.col+1 > g.ncol {
			g.ncol = nd.col + 1
		}
	}
	g.cols = make([][]int, g.ncol)
	for i, nd := range flow.nodes {
		g.cols[nd.col] = append(g.cols[nd.col], i)
	}
	g.fwdOut = make([][]int, n)
	g.fwdIn = make([][]int, n)
	g.backOut = make([][]int, n)
	g.backIn = make([][]int, n)
	for li, fl := range flow.links {
		if fl.backward {
			g.back = append(g.back, li)
			g.backOut[fl.from] = append(g.backOut[fl.from], li)
			g.backIn[fl.to] = append(g.backIn[fl.to], li)
			continue
		}
		g.fwdOut[fl.from] = append(g.fwdOut[fl.from], li)
		g.fwdIn[fl.to] = append(g.fwdIn[fl.to], li)
	}
	g.lines = make([][]string, n)
	g.lineW = make([]int, n)
	for i, nd := range flow.nodes {
		g.lines[i] = sankeyGenLabelLines(nd, l)
		for _, ln := range g.lines[i] {
			if w := render.MeasureUITextWidthSmall(ln); w > g.lineW[i] {
				g.lineW[i] = w
			}
		}
	}
	if !g.fitHorizontally() {
		return nil
	}
	return g
}

// fitHorizontally reserves the label margins and spaces the columns.
// Labels of the first column sit to the left of its nodes and those of the
// last column to the right, in margins capped at a fraction of the plot so
// a long name shortens instead of squeezing the ribbons out; the columns
// between label into their gutters.
func (g *genLayout) fitHorizontally() bool {
	W := float64(g.plot.W)
	gap := float64(g.tk.Space(1))
	g.nodeW = float64(g.tk.Space(flowNodeWidthMult(g.l)))
	if lim := W / float64(3*g.ncol); g.nodeW > lim {
		g.nodeW = lim
	}
	if g.nodeW < 2 {
		return false
	}
	widest := func(col int) float64 {
		w := 0
		for _, v := range g.cols[col] {
			if g.lineW[v] > w {
				w = g.lineW[v]
			}
		}
		return float64(w)
	}
	capFrac := 0.22
	if g.ncol >= 2 {
		g.leftM = math.Min(widest(0)+gap, capFrac*W)
		g.rightM = math.Min(widest(g.ncol-1)+gap, capFrac*W)
	} else {
		g.rightM = math.Min(widest(0)+gap, 0.4*W)
	}
	g.exitX = float64(g.tk.Space(3))
	if len(g.back) > 0 {
		g.leftM += g.exitX
		g.rightM += g.exitX
	}
	// A gutter a little wider than a node keeps ribbons readable. Margins
	// give way first, but not below what holds a short name (a name is what
	// makes a node readable), and then the nodes narrow.
	need := float64(g.ncol) * g.nodeW * 1.6
	if usable := W - g.leftM - g.rightM; usable < need {
		floor := float64(g.tk.Space(7))
		l0, r0 := g.leftM, g.rightM
		f := 0.0
		if sum := l0 + r0; sum > 0 {
			f = math.Max(W-need, 0) / sum
		}
		g.leftM = math.Max(l0*f, math.Min(l0, floor))
		g.rightM = math.Max(r0*f, math.Min(r0, floor))
		if usable = W - g.leftM - g.rightM; usable < need {
			g.nodeW = math.Max(usable/(float64(g.ncol)*1.6), 2)
		}
	}
	usable := W - g.leftM - g.rightM
	kx := 0.0
	if g.ncol > 1 {
		kx = (usable - g.nodeW) / float64(g.ncol-1)
		if kx < g.nodeW {
			kx = g.nodeW
		}
	}
	g.colX = make([]float64, g.ncol)
	for c := range g.colX {
		g.colX[c] = float64(g.plot.X) + g.leftM + float64(c)*kx
	}
	if g.ncol > 1 {
		if gutter := kx - g.nodeW; g.exitX > gutter*0.4 {
			g.exitX = gutter * 0.4
		}
	}
	return g.colX[g.ncol-1]+g.nodeW <= float64(g.plot.X+g.plot.W)+1e-6
}

// orderColumns reorders each column to cut crossings: sweeps alternate
// left to right and right to left, sorting every column by the weighted
// mean position of the neighbours it links to, and the order with the
// fewest crossings wins. Ties keep the earlier order, so the result is a
// function of the input alone.
func (g *genLayout) orderColumns() {
	if g.ncol < 2 {
		return
	}
	pos := make([]float64, g.n)
	setPos := func() {
		for _, col := range g.cols {
			for i, v := range col {
				pos[v] = (float64(i) + 0.5) / float64(len(col))
			}
		}
	}
	setPos()
	best := g.snapshot()
	bestCross := g.crossings(pos)
	sweep := func(c int, out bool) {
		col := g.cols[c]
		key := make([]float64, g.n)
		for _, v := range col {
			var sum, w float64
			refs := g.fwdIn[v]
			if out {
				refs = g.fwdOut[v]
			}
			for _, li := range refs {
				fl := g.flow.links[li]
				o := fl.from
				if out {
					o = fl.to
				}
				sum += pos[o] * fl.value
				w += fl.value
			}
			if w > 0 {
				key[v] = sum / w
			} else {
				key[v] = pos[v]
			}
		}
		sort.SliceStable(col, func(a, b int) bool { return key[col[a]] < key[col[b]] })
		for i, v := range col {
			pos[v] = (float64(i) + 0.5) / float64(len(col))
		}
	}
	for it := 0; it < 12 && bestCross > 0; it++ {
		if it%2 == 0 {
			for c := 1; c < g.ncol; c++ {
				sweep(c, false)
			}
		} else {
			for c := g.ncol - 2; c >= 0; c-- {
				sweep(c, true)
			}
		}
		if x := g.crossings(pos); x < bestCross {
			bestCross = x
			best = g.snapshot()
		}
	}
	g.cols = best
}

// snapshot copies the column order.
func (g *genLayout) snapshot() [][]int {
	out := make([][]int, len(g.cols))
	for i, c := range g.cols {
		out[i] = append([]int(nil), c...)
	}
	return out
}

// crossings counts pairs of forward links that cross, judged by node
// positions along their columns: two links whose column spans overlap
// cross when their ends are in opposite order. A pair that shares a node
// does not cross there.
func (g *genLayout) crossings(pos []float64) int {
	var links []int
	for li, fl := range g.flow.links {
		if !fl.backward {
			links = append(links, li)
		}
	}
	n := 0
	for a := 0; a < len(links); a++ {
		fa := g.flow.links[links[a]]
		for b := a + 1; b < len(links); b++ {
			fb := g.flow.links[links[b]]
			if fa.from == fb.from || fa.to == fb.to {
				continue
			}
			if g.flow.nodes[fa.to].col <= g.flow.nodes[fb.from].col ||
				g.flow.nodes[fb.to].col <= g.flow.nodes[fa.from].col {
				continue
			}
			if (pos[fa.from]-pos[fb.from])*(pos[fa.to]-pos[fb.to]) < 0 {
				n++
			}
		}
	}
	return n
}

// solveScale picks the one scale (pixels per unit of flow) the diagram
// shares, the gap between stacked nodes, and the strip under the nodes
// that return-link loops take. The tallest column, with its gaps, fills
// the height; nodes whose flow would draw under the hairline keep it and
// leave the scale to the rest. The gap shrinks before the nodes do, but
// never takes more than a third of the height.
func (g *genLayout) solveScale() {
	H := float64(g.plot.H)
	maxN := 0
	for _, col := range g.cols {
		if len(col) > maxN {
			maxN = len(col)
		}
	}
	gapWant := float64(g.tk.Space(flowNodeGapMult(g.l)))
	if g.l.ShowValues {
		// A two-line caption needs room between neighbours.
		gapWant += float64(render.UITextHeightSmall)
	}
	g.py = gapWant
	if maxN > 1 {
		g.py = math.Min(gapWant, H/3/float64(maxN-1))
	} else {
		g.py = 0
	}
	g.minH = math.Min(sankeyGeneralHairline, 0.5*H/float64(maxN))
	if g.minH < 0.25 {
		g.minH = 0.25
	}
	var sumBack float64
	for _, li := range g.back {
		sumBack += g.flow.links[li].value
	}
	// Each loop is drawn at least a pixel thick, so a lane may take a pixel
	// more than its share of the scale; the fixed part of the strip allows
	// for that and for the gap between lanes.
	laneFixed := 0.0
	g.laneGap = 2
	if nB := float64(len(g.back)); nB > 0 {
		laneFixed = 4 + nB*(g.laneGap+1)
		if laneFixed > H/4 {
			laneFixed = H / 4
			g.laneGap = math.Max((laneFixed-4)/nB-1, 0)
		}
	}
	vals := make([]float64, g.n)
	for i, nd := range g.flow.nodes {
		vals[i] = nd.size
	}
	fixed := make([]bool, g.n)
	for it := 0; it < 8; it++ {
		ky := math.Inf(1)
		for _, col := range g.cols {
			var sumV, fixedH float64
			for _, v := range col {
				if fixed[v] {
					fixedH += g.minH
				} else {
					sumV += vals[v]
				}
			}
			avail := H - laneFixed - float64(len(col)-1)*g.py - fixedH
			if den := sumV + sumBack; den > 0 {
				ky = math.Min(ky, avail/den)
			}
		}
		if math.IsInf(ky, 1) || ky < 0 {
			ky = 0
		}
		g.ky = ky
		changed := false
		for v := range vals {
			if !fixed[v] && vals[v]*ky < g.minH {
				fixed[v] = true
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	g.h = make([]float64, g.n)
	for v := range g.h {
		g.h[v] = math.Max(vals[v]*g.ky, g.minH)
	}
	g.lw = make([]float64, len(g.flow.links))
	for li, fl := range g.flow.links {
		g.lw[li] = fl.value * g.ky
	}
	g.laneTotal = 0
	if len(g.back) > 0 {
		g.laneTotal = laneFixed + sumBack*g.ky
	}
	g.bandTop = float64(g.plot.Y)
	g.bandBot = float64(g.plot.Y+g.plot.H) - g.laneTotal
}

// initBreadths stacks each column from the top in its current order and
// spreads what is left evenly through the gaps.
func (g *genLayout) initBreadths() {
	g.y0 = make([]float64, g.n)
	for _, col := range g.cols {
		y := g.bandTop
		for _, v := range col {
			g.y0[v] = y
			y += g.h[v] + g.py
		}
		slack := (g.bandBot - y + g.py) / float64(len(col)+1)
		if slack < 0 {
			slack = 0
		}
		for i, v := range col {
			g.y0[v] += slack * float64(i+1)
		}
	}
	for v := range g.flow.nodes {
		g.sortOut(v)
		g.sortIn(v)
	}
}

// centre is node v's vertical middle.
func (g *genLayout) centre(v int) float64 { return g.y0[v] + g.h[v]/2 }

// sortOut orders v's outgoing forward links by where their targets sit, so
// the stack leaves in the order that avoids crossing; the link's position
// in the input breaks ties.
func (g *genLayout) sortOut(v int) {
	lst := g.fwdOut[v]
	sort.SliceStable(lst, func(a, b int) bool {
		ca, cb := g.centre(g.flow.links[lst[a]].to), g.centre(g.flow.links[lst[b]].to)
		if ca != cb {
			return ca < cb
		}
		return lst[a] < lst[b]
	})
}

// sortIn is sortOut for the links entering v, ordered by their sources.
func (g *genLayout) sortIn(v int) {
	lst := g.fwdIn[v]
	sort.SliceStable(lst, func(a, b int) bool {
		ca, cb := g.centre(g.flow.links[lst[a]].from), g.centre(g.flow.links[lst[b]].from)
		if ca != cb {
			return ca < cb
		}
		return lst[a] < lst[b]
	})
}

// reorderNodeLinks restacks the ribbons at both ends of v's links after v
// moved.
func (g *genLayout) reorderNodeLinks(v int) {
	for _, li := range g.fwdIn[v] {
		g.sortOut(g.flow.links[li].from)
	}
	for _, li := range g.fwdOut[v] {
		g.sortIn(g.flow.links[li].to)
	}
}

// targetTop is the top of target that would make the link from source to
// target straight, given how the other ribbons stack at both ends.
func (g *genLayout) targetTop(source, target int) float64 {
	y := g.y0[source] - float64(len(g.fwdOut[source])-1)*g.py/2
	for _, li := range g.fwdOut[source] {
		if g.flow.links[li].to == target {
			break
		}
		y += g.lw[li] + g.py
	}
	for _, li := range g.fwdIn[target] {
		if g.flow.links[li].from == source {
			break
		}
		y -= g.lw[li]
	}
	return y
}

// sourceTop is targetTop's mirror.
func (g *genLayout) sourceTop(source, target int) float64 {
	y := g.y0[target] - float64(len(g.fwdIn[target])-1)*g.py/2
	for _, li := range g.fwdIn[target] {
		if g.flow.links[li].from == source {
			break
		}
		y += g.lw[li] + g.py
	}
	for _, li := range g.fwdOut[source] {
		if g.flow.links[li].to == target {
			break
		}
		y -= g.lw[li]
	}
	return y
}

// colSort orders a column by node top, keeping the earlier order on a tie.
func (g *genLayout) colSort(c int) {
	col := g.cols[c]
	sort.SliceStable(col, func(a, b int) bool { return g.y0[col[a]] < g.y0[col[b]] })
}

// relax pulls every node toward the weighted middle of its neighbours,
// alternating directions with a shrinking step, and pushes overlaps apart
// with a growing one, so the last pass leaves no node overlapping.
func (g *genLayout) relax() {
	const iterations = 10
	for i := 0; i < iterations; i++ {
		alpha := math.Pow(0.99, float64(i))
		beta := math.Max(1-alpha, float64(i+1)/iterations)
		for c := g.ncol - 2; c >= 0; c-- {
			for _, v := range g.cols[c] {
				var y, w float64
				for _, li := range g.fwdOut[v] {
					fl := g.flow.links[li]
					k := fl.value * float64(g.flow.nodes[fl.to].col-g.flow.nodes[v].col)
					y += g.sourceTop(v, fl.to) * k
					w += k
				}
				if w > 0 {
					g.y0[v] += (y/w - g.y0[v]) * alpha
					g.reorderNodeLinks(v)
				}
			}
			g.colSort(c)
			g.resolveCollisions(g.cols[c], beta)
		}
		for c := 1; c < g.ncol; c++ {
			for _, v := range g.cols[c] {
				var y, w float64
				for _, li := range g.fwdIn[v] {
					fl := g.flow.links[li]
					k := fl.value * float64(g.flow.nodes[v].col-g.flow.nodes[fl.from].col)
					y += g.targetTop(fl.from, v) * k
					w += k
				}
				if w > 0 {
					g.y0[v] += (y/w - g.y0[v]) * alpha
					g.reorderNodeLinks(v)
				}
			}
			g.colSort(c)
			g.resolveCollisions(g.cols[c], beta)
		}
	}
}

// resolveCollisions pushes the nodes of one column apart from the middle
// one outward, then back inside the band from both ends.
func (g *genLayout) resolveCollisions(nodes []int, alpha float64) {
	if len(nodes) == 0 {
		return
	}
	i := len(nodes) >> 1
	s := nodes[i]
	g.collideUp(nodes, g.y0[s]-g.py, i-1, alpha)
	g.collideDown(nodes, g.y0[s]+g.h[s]+g.py, i+1, alpha)
	g.collideUp(nodes, g.bandBot, len(nodes)-1, alpha)
	g.collideDown(nodes, g.bandTop, 0, alpha)
}

func (g *genLayout) collideDown(nodes []int, y float64, i int, alpha float64) {
	for ; i < len(nodes); i++ {
		v := nodes[i]
		if dy := (y - g.y0[v]) * alpha; dy > 1e-6 {
			g.y0[v] += dy
		}
		y = g.y0[v] + g.h[v] + g.py
	}
}

func (g *genLayout) collideUp(nodes []int, y float64, i int, alpha float64) {
	for ; i >= 0; i-- {
		v := nodes[i]
		if dy := (g.y0[v] + g.h[v] - y) * alpha; dy > 1e-6 {
			g.y0[v] -= dy
		}
		y = g.y0[v] - g.py
	}
}

// settle leaves every column strictly separated and inside the band.
func (g *genLayout) settle() {
	for c := range g.cols {
		g.colSort(c)
		g.resolveCollisions(g.cols[c], 1)
		g.resolveCollisions(g.cols[c], 1)
	}
	for v := range g.y0 {
		if lim := g.bandBot - g.h[v]; g.y0[v] > lim {
			g.y0[v] = lim
		}
		if g.y0[v] < g.bandTop {
			g.y0[v] = g.bandTop
		}
	}
	for v := range g.flow.nodes {
		g.sortOut(v)
		g.sortIn(v)
	}
}

// stackLinks stacks each node's ribbons from its top, forward links in
// the order their far ends sit, return links last so their loops leave
// from the bottom of the stack.
func (g *genLayout) stackLinks() {
	g.outY = make([]float64, len(g.flow.links))
	g.inY = make([]float64, len(g.flow.links))
	for v := range g.flow.nodes {
		y := g.y0[v]
		for _, lst := range [][]int{g.fwdOut[v], g.backOut[v]} {
			for _, li := range lst {
				g.outY[li] = y + g.lw[li]/2
				y += g.lw[li]
			}
		}
		y = g.y0[v]
		for _, lst := range [][]int{g.fwdIn[v], g.backIn[v]} {
			for _, li := range lst {
				g.inY[li] = y + g.lw[li]/2
				y += g.lw[li]
			}
		}
	}
}

// place turns the solved layout into pixels: node rectangles, ribbon
// polygons and hit paths, and the placed labels.
func (g *genLayout) place() sankeyPlaced {
	flow := g.flow
	gen := &sankeyGenPlaced{
		ky: g.ky, nodeW: g.nodeW,
		ny0: make([]float64, g.n), ny1: make([]float64, g.n), nx0: make([]float64, g.n),
		outY: g.outY, inY: g.inY, width: g.lw,
	}
	placed := sankeyPlaced{nodes: make([]render.Rect, g.n), gen: gen}
	if g.ncol > 1 {
		placed.colW = g.colX[1] - g.colX[0]
	} else {
		placed.colW = float64(g.plot.W)
	}
	for v, nd := range flow.nodes {
		x0 := g.colX[nd.col]
		gen.nx0[v] = x0
		gen.ny0[v] = g.y0[v]
		gen.ny1[v] = g.y0[v] + g.h[v]
		rx0, rx1 := int(math.Round(x0)), int(math.Round(x0+g.nodeW))
		ry0, ry1 := int(math.Round(g.y0[v])), int(math.Round(g.y0[v]+g.h[v]))
		if rx1 <= rx0 {
			rx1 = rx0 + 1
		}
		if ry1 <= ry0 {
			ry1 = ry0 + 1
		}
		placed.nodes[v] = render.Rect{X: rx0, Y: ry0, W: rx1 - rx0, H: ry1 - ry0}
	}
	lane := g.laneRanks()
	laneY := make([]float64, len(flow.links))
	y := g.bandBot + 2
	for _, li := range lane {
		w := math.Max(g.lw[li], 1)
		laneY[li] = y + w/2
		y += w + g.laneGap
	}
	placed.links = make([]sankeyPlacedLink, len(flow.links))
	for li, fl := range flow.links {
		w := math.Max(g.lw[li], 1)
		pl := sankeyPlacedLink{
			width: w, outcome: fl.outcome, backward: fl.backward,
			value: fl.value, median: fl.median, from: fl.from, to: fl.to,
		}
		sx := g.colX[flow.nodes[fl.from].col] + g.nodeW
		tx := g.colX[flow.nodes[fl.to].col]
		if fl.backward {
			sy, ty, ly := g.outY[li], g.inY[li], laneY[li]
			// The loop's vertical runs sit in the margins; where the margin
			// is narrower than the usual offset they move in to stay inside.
			exR := math.Max(math.Min(g.exitX, float64(g.plot.X+g.plot.W)-sx-w/2-1), 0)
			exL := math.Max(math.Min(g.exitX, tx-float64(g.plot.X)-w/2-1), 0)
			pts := [][2]float64{
				{sx, sy}, {sx + exR, sy}, {sx + exR, ly}, {tx - exL, ly}, {tx - exL, ty}, {tx, ty},
			}
			pl.center = sankeyRoundCorners(pts, math.Min(math.Min(exR, exL), math.Max(w, 4)+2), 6)
		} else {
			pl.center = sankeyCurveCenter(sx, g.outY[li], tx, g.inY[li])
			pl.poly = sankeyCurvePoly(pl.center, w)
		}
		placed.links[li] = pl
	}
	g.rects = placed.nodes
	gen.hit = g.hitRects(placed.nodes)
	gen.labels, gen.dropped, gen.spots = g.placeLabels(placed.nodes)
	return placed
}

// laneRanks orders the return links top to bottom: shorter loops nearer
// the nodes, so a loop nested in another never crosses it.
func (g *genLayout) laneRanks() []int {
	out := append([]int(nil), g.back...)
	span := func(li int) float64 {
		fl := g.flow.links[li]
		return math.Abs(g.colX[g.flow.nodes[fl.from].col] - g.colX[g.flow.nodes[fl.to].col])
	}
	sort.SliceStable(out, func(a, b int) bool {
		if sa, sb := span(out[a]), span(out[b]); sa != sb {
			return sa < sb
		}
		return out[a] < out[b]
	})
	return out
}

// sankeyCurvePolyNormal widens a centreline into a ribbon of constant
// perpendicular width w. The curve leaves and enters level, so the ribbon
// ends meet their nodes squarely and the widths there are exactly w; in
// between a steep ribbon keeps its width instead of thinning the way a
// vertical offset would.
func sankeyCurvePolyNormal(center [][2]float64, w float64) [][2]float64 {
	n := len(center)
	top := make([][2]float64, n)
	bot := make([][2]float64, n)
	for i, p := range center {
		a, b := center[maxInt(i-1, 0)], center[minInt(i+1, n-1)]
		tx, ty := b[0]-a[0], b[1]-a[1]
		d := math.Hypot(tx, ty)
		nx, ny := 0.0, 1.0
		if d > 0 {
			nx, ny = -ty/d, tx/d
		}
		top[i] = [2]float64{p[0] - nx*w/2, p[1] - ny*w/2}
		bot[i] = [2]float64{p[0] + nx*w/2, p[1] + ny*w/2}
	}
	poly := make([][2]float64, 0, 2*n)
	poly = append(poly, top...)
	for i := n - 1; i >= 0; i-- {
		poly = append(poly, bot[i])
	}
	return poly
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// sankeyRoundCorners rounds the interior corners of a polyline with
// quadratic arcs of at most radius r, each limited to half the shorter
// neighbouring segment, so a loop reads as one smooth stroke.
func sankeyRoundCorners(pts [][2]float64, r float64, steps int) [][2]float64 {
	if len(pts) < 3 || r <= 0 {
		return pts
	}
	out := [][2]float64{pts[0]}
	for i := 1; i < len(pts)-1; i++ {
		p0, p1, p2 := pts[i-1], pts[i], pts[i+1]
		l0 := math.Hypot(p1[0]-p0[0], p1[1]-p0[1])
		l1 := math.Hypot(p2[0]-p1[0], p2[1]-p1[1])
		rr := math.Min(r, math.Min(l0, l1)/2)
		if rr <= 0 {
			out = append(out, p1)
			continue
		}
		a := [2]float64{p1[0] + (p0[0]-p1[0])*rr/l0, p1[1] + (p0[1]-p1[1])*rr/l0}
		b := [2]float64{p1[0] + (p2[0]-p1[0])*rr/l1, p1[1] + (p2[1]-p1[1])*rr/l1}
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			mt := 1 - t
			out = append(out, [2]float64{
				mt*mt*a[0] + 2*mt*t*p1[0] + t*t*b[0],
				mt*mt*a[1] + 2*mt*t*p1[1] + t*t*b[1],
			})
		}
	}
	return append(out, pts[len(pts)-1])
}

// placeLabels gives every node a caption if any reasonable spot is free.
// Larger flows choose first. For each node the attempts run from best to
// worst: the whole caption (name and value) unshortened, then the name alone
// unshortened (the value is the first thing to give), then the name shortened
// to the room beside the node. Within an attempt the side the node prefers
// comes before the other side, and each side tries the caption centred on the
// node, then slid up and down along it. A node is left without a caption only
// when every one of those spots, with the weakest attempt, touches a caption
// already placed or leaves the plot; sankeyGenPlaced.dropped lists them.
//
// The first column prefers its left, the last its right, the columns between
// the side Mermaid picks (right in the left half). A caption never reaches
// past the gutter beside its node, so it cannot cover another node.
func (g *genLayout) placeLabels(rects []render.Rect) ([]sankeyGenLabel, []int, func(int) []image.Rectangle) {
	order := make([]int, g.n)
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return g.flow.nodes[order[a]].value > g.flow.nodes[order[b]].value
	})
	var placed []sankeyGenLabel
	var taken []image.Rectangle
	var dropped []int
	free := func(r image.Rectangle) bool {
		for _, t := range taken {
			if r.Overlaps(t.Inset(-1)) {
				return false
			}
		}
		return true
	}
	for _, v := range order {
		done := false
		for attempt := 0; attempt < 3 && !done; attempt++ {
			for _, c := range g.labelSpots(v, rects[v], attempt) {
				if !free(c.rect) {
					continue
				}
				taken = append(taken, c.rect)
				placed = append(placed, sankeyGenLabel{
					node: v, lines: c.lines, x: c.x, base: c.base, rect: c.rect,
					shortened: c.shortened, valueDropped: c.valueDropped,
				})
				done = true
				break
			}
		}
		if !done {
			dropped = append(dropped, v)
		}
	}
	sort.SliceStable(placed, func(a, b int) bool { return placed[a].node < placed[b].node })
	sort.Ints(dropped)
	spots := func(v int) []image.Rectangle {
		var out []image.Rectangle
		for attempt := 0; attempt < 3; attempt++ {
			for _, c := range g.labelSpots(v, rects[v], attempt) {
				out = append(out, c.rect)
			}
		}
		return out
	}
	return placed, dropped, spots
}

// genSpot is one place a caption could go and what it would say there.
type genSpot struct {
	lines        []string
	x            int
	base         []int
	rect         image.Rectangle
	shortened    bool
	valueDropped bool
}

// labelSpots lists, best first, the places attempt (0 whole caption, 1 name
// alone, 2 name shortened) could put node v's caption: both sides, each
// centred and slid along the node. A spot is clear of every node and inside
// the plot; how far a caption may reach sideways is the free run to the next
// node in its rows, not the gutter, so it can cross the ribbons of the
// neighbouring column when no node is in the way.
func (g *genLayout) labelSpots(v int, r render.Rect, attempt int) []genSpot {
	lineH := render.UITextHeightSmall
	capH := render.UICapHeightSmall()
	gap := g.tk.Space(1)
	px0, px1 := g.plot.X, g.plot.X+g.plot.W
	py0, py1 := g.plot.Y, g.plot.Y+g.plot.H
	col := g.flow.nodes[v].col
	full := g.lines[v]
	if attempt == 1 && len(full) < 2 {
		return nil // the name alone is attempt 0 already
	}
	right := float64(r.X)+float64(r.W)/2 < float64(px0+px1)/2
	switch {
	case g.ncol == 1 || col == g.ncol-1 && g.ncol > 1:
		right = true
	case col == 0:
		right = false
	}
	nameW := render.MeasureUITextWidthSmall(full[0])
	// run is the clear width beside the node over the rows top..bottom.
	run := func(rt bool, top, bottom int) int {
		if rt {
			start, limit := r.X+r.W+gap, px1
			for i, o := range g.rects {
				if i != v && o.Y < bottom+1 && o.Y+o.H > top-1 && o.X+o.W > start && o.X-gap < limit {
					limit = o.X - gap
				}
			}
			return limit - start
		}
		start, limit := r.X-gap, px0
		for i, o := range g.rects {
			if i != v && o.Y < bottom+1 && o.Y+o.H > top-1 && o.X < start && o.X+o.W+gap > limit {
				limit = o.X + o.W + gap
			}
		}
		return start - limit
	}
	var out []genSpot
	for _, rt := range []bool{right, !right} {
		for _, off := range []int{0, lineH / 2, -lineH / 2, lineH, -lineH, lineH * 3 / 2, -lineH * 3 / 2, 2 * lineH, -2 * lineH} {
			lines := full
			total := lineH * len(lines)
			if attempt > 0 {
				lines = full[:1]
				total = lineH
			}
			mid := r.Y + r.H/2
			top := mid + off - total/2
			if top+total > py1 {
				top = py1 - total
			}
			if top < py0 {
				top = py0
			}
			if top < py0 || top+total > py1 {
				continue
			}
			if d := top + total/2 - mid; d > r.H/2+lineH*2 || -d > r.H/2+lineH*2 {
				continue
			}
			avail := run(rt, top, top+total)
			short, dropped := false, attempt > 0
			switch attempt {
			case 0:
				if g.lineW[v] > avail {
					continue
				}
			case 1:
				if nameW > avail {
					continue
				}
			default:
				if nameW <= avail || avail < minInt(sankeyLabelMinW, nameW) {
					continue
				}
				lines, short, dropped = []string{truncateSmall(full[0], avail)}, true, len(full) > 1
			}
			w := 0
			for _, ln := range lines {
				if lw := render.MeasureUITextWidthSmall(ln); lw > w {
					w = lw
				}
			}
			sx := r.X + r.W + gap
			if !rt {
				sx = r.X - gap - w
			}
			base := make([]int, len(lines))
			for i := range lines {
				base[i] = top + i*lineH + (lineH+capH)/2
			}
			out = append(out, genSpot{
				lines: lines, x: sx, base: base, shortened: short, valueDropped: dropped,
				rect: image.Rect(sx, top, sx+w, top+total),
			})
		}
	}
	return out
}

// hitRects grows each node to a pointer target at least Space(2.5) tall, so a
// node a pixel or two high can still be hovered and clicked. The growth is
// centred and stops halfway to the neighbour above or below in the column
// (and at the node's own edge when they touch), so a target never covers
// another node. Callers test the nodes' own rectangles first.
func (g *genLayout) hitRects(rects []render.Rect) []render.Rect {
	want := g.tk.Space(2.5)
	hit := append([]render.Rect(nil), rects...)
	for _, col := range g.cols {
		for k, v := range col {
			r := rects[v]
			if r.H >= want {
				continue
			}
			top, bot := r.Y+r.H/2-want/2, r.Y+r.H/2-want/2+want
			if top > r.Y {
				top = r.Y
			}
			if bot < r.Y+r.H {
				bot = r.Y + r.H
			}
			lo, hi := g.plot.Y, g.plot.Y+g.plot.H
			if k > 0 {
				p := rects[col[k-1]]
				lo = (p.Y + p.H + r.Y) / 2
			}
			if k+1 < len(col) {
				n := rects[col[k+1]]
				hi = (r.Y + r.H + n.Y + 1) / 2
			}
			if top < lo {
				top = lo
			}
			if bot > hi {
				bot = hi
			}
			if top > r.Y {
				top = r.Y
			}
			if bot < r.Y+r.H {
				bot = r.Y + r.H
			}
			hit[v] = render.Rect{X: r.X, Y: top, W: r.W, H: bot - top}
		}
	}
	return hit
}

// sankeyGenNodeAt is the node under a point: a node's own rectangle first,
// then the grown targets of thin ones. It reports -1 for none.
func sankeyGenNodeAt(placed sankeyPlaced, px, py int) int {
	in := func(r render.Rect) bool { return px >= r.X && px < r.X+r.W && py >= r.Y && py < r.Y+r.H }
	for i, r := range placed.nodes {
		if in(r) {
			return i
		}
	}
	if placed.gen != nil {
		for i, r := range placed.gen.hit {
			if in(r) {
				return i
			}
		}
	}
	return -1
}
