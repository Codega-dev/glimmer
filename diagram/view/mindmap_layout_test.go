package view

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/render"
)

var mindOpt = mindOptions{LevelGap: 24, RootGap: 40, SiblingGap: 8, Margin: 12}

// mindInputs builds the layout's input from parent indices (a node's parent
// comes first) and sizes.
func mindInputs(parent []int, sizes []render.Size) []mindIn {
	in := make([]mindIn, len(parent))
	for i, p := range parent {
		in[i] = mindIn{Size: sizes[i], Parent: p}
		if p >= 0 {
			in[p].Children = append(in[p].Children, i)
		}
	}
	return in
}

// randomTree is a tree of n nodes: each node's parent is a random earlier node,
// drawn from the last window nodes (a small window makes it deep, a large one
// bushy).
func randomTree(r *rand.Rand, n, window int) []mindIn {
	parent := make([]int, n)
	sizes := make([]render.Size, n)
	for i := range parent {
		parent[i] = -1
		if i > 0 {
			parent[i] = i - 1 - r.Intn(min(i, window))
		}
		sizes[i] = render.Size{W: 20 + r.Intn(180), H: 14 + r.Intn(70)}
	}
	return mindInputs(parent, sizes)
}

func rectsMeet(a, b render.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// segsCross reports a proper crossing of the segments ab and cd: one that is
// neither a shared end nor a touch.
func segsCross(a, b, c, d [2]float64) bool {
	o := func(p, q, r [2]float64) float64 { return (q[0]-p[0])*(r[1]-p[1]) - (q[1]-p[1])*(r[0]-p[0]) }
	const eps = 1e-9
	d1, d2, d3, d4 := o(c, d, a), o(c, d, b), o(a, b, c), o(a, b, d)
	return (d1 > eps && d2 < -eps || d1 < -eps && d2 > eps) && (d3 > eps && d4 < -eps || d3 < -eps && d4 > eps)
}

// branchPoly samples a branch into a polyline, at a thirty-second by default,
// or at an eighth under -short: the curve is smooth, so a crossing of two of
// them still falls between the coarser samples, and a thousand-node tree then
// has 64 times fewer segment pairs to test.
func branchPoly(b mindBranch) [][2]float64 {
	steps := 32
	if testing.Short() {
		steps = 8
	}
	pts := make([][2]float64, steps+1)
	for i := range pts {
		pts[i] = b.At(float64(i) / float64(steps))
	}
	return pts
}

// checkMindLayout holds a layout to its invariants.
func checkMindLayout(t *testing.T, name string, in []mindIn, o mindOptions, l *mindLayout) {
	t.Helper()
	n := len(in)
	if n == 0 {
		if l.Size != (render.Size{}) || len(l.Nodes) != 0 {
			t.Errorf("%s: an empty tree gives %+v", name, l)
		}
		return
	}
	if len(l.Nodes) != n || len(l.Branches) != n-1 {
		t.Fatalf("%s: %d nodes and %d branches for %d nodes", name, len(l.Nodes), len(l.Branches), n)
	}
	// Finite, sized as asked, inside.
	for i, p := range l.Nodes {
		r := p.Rect
		if r.W != in[i].Size.W || r.H != in[i].Size.H {
			t.Errorf("%s: node %d is %dx%d, asked %+v", name, i, r.W, r.H, in[i].Size)
		}
		if r.X < o.Margin || r.Y < o.Margin || r.X+r.W > l.Size.W-o.Margin || r.Y+r.H > l.Size.H-o.Margin {
			t.Errorf("%s: node %d at %+v is outside %+v with margin %d", name, i, r, l.Size, o.Margin)
		}
	}
	for i, b := range l.Branches {
		for _, p := range branchPoly(b) {
			if math.IsNaN(p[0]) || math.IsInf(p[0], 0) || math.IsNaN(p[1]) || math.IsInf(p[1], 0) {
				t.Fatalf("%s: branch %d is not finite", name, i)
			}
			if p[0] < 0 || p[1] < 0 || p[0] > float64(l.Size.W) || p[1] > float64(l.Size.H) {
				t.Errorf("%s: branch %d leaves the picture at %v", name, i, p)
				break
			}
		}
	}
	// No two nodes meet: sweep by left edge, so a thousand nodes cost little.
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return l.Nodes[idx[a]].Rect.X < l.Nodes[idx[b]].Rect.X })
	for a := 0; a < n; a++ {
		ra := l.Nodes[idx[a]].Rect
		for b := a + 1; b < n; b++ {
			rb := l.Nodes[idx[b]].Rect
			if rb.X >= ra.X+ra.W {
				break // every later node starts further right still
			}
			if rectsMeet(ra, rb) {
				t.Errorf("%s: nodes %d and %d meet: %+v %+v", name, idx[a], idx[b], ra, rb)
			}
		}
	}
	// A branch meets no node's inside, and no other branch crosses it.
	polys := make([][][2]float64, len(l.Branches))
	boxes := make([][4]float64, len(l.Branches))
	for i, b := range l.Branches {
		polys[i] = branchPoly(b)
		bx := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
		for _, p := range polys[i] {
			bx = [4]float64{math.Min(bx[0], p[0]), math.Min(bx[1], p[1]), math.Max(bx[2], p[0]), math.Max(bx[3], p[1])}
		}
		boxes[i] = bx
	}
	for i := range l.Branches {
		bx := boxes[i]
		for j, p := range l.Nodes {
			r := p.Rect
			if float64(r.X) >= bx[2] || float64(r.X+r.W) <= bx[0] || float64(r.Y) >= bx[3] || float64(r.Y+r.H) <= bx[1] {
				continue
			}
			for _, pt := range polys[i] {
				if pt[0] > float64(r.X) && pt[0] < float64(r.X+r.W) && pt[1] > float64(r.Y) && pt[1] < float64(r.Y+r.H) {
					t.Errorf("%s: branch %d (%d to %d) runs through node %d at %v", name, i, l.Branches[i].From, l.Branches[i].To, j, pt)
					break
				}
			}
		}
	}
	for i := range l.Branches {
		for j := i + 1; j < len(l.Branches); j++ {
			a, b := boxes[i], boxes[j]
			if a[0] >= b[2] || b[0] >= a[2] || a[1] >= b[3] || b[1] >= a[3] {
				continue
			}
			for s := 0; s+1 < len(polys[i]); s++ {
				for u := 0; u+1 < len(polys[j]); u++ {
					if segsCross(polys[i][s], polys[i][s+1], polys[j][u], polys[j][u+1]) {
						t.Errorf("%s: branches %d and %d cross", name, i, j)
						s = len(polys[i])
						break
					}
				}
			}
		}
	}
	// Children stand beside their parent, in order.
	for i := 1; i < n; i++ {
		p, c := l.Nodes[in[i].Parent].Rect, l.Nodes[i]
		gap := o.LevelGap
		if in[i].Parent == 0 {
			gap = o.RootGap
		}
		switch {
		case c.Side > 0 && c.Rect.X != p.X+p.W+gap:
			t.Errorf("%s: node %d is not a gap right of its parent", name, i)
		case c.Side < 0 && c.Rect.X+c.Rect.W != p.X-gap:
			t.Errorf("%s: node %d is not a gap left of its parent", name, i)
		case c.Side == 0:
			t.Errorf("%s: node %d has no side", name, i)
		}
		if l.Nodes[i].Depth != l.Nodes[in[i].Parent].Depth+1 {
			t.Errorf("%s: node %d has depth %d", name, i, l.Nodes[i].Depth)
		}
	}
	cy := func(i int) int { return 2*l.Nodes[i].Rect.Y + l.Nodes[i].Rect.H }
	for i := 0; i < n; i++ {
		kids := in[i].Children
		if i == 0 {
			var right, left []int
			for _, k := range kids {
				if l.Nodes[k].Side > 0 {
					right = append(right, k)
				} else {
					left = append(left, k)
				}
			}
			if len(right)+len(left) != len(kids) || (len(kids) > 0 && len(right) == 0) {
				t.Errorf("%s: the root's children are split %d and %d", name, len(right), len(left))
			}
			for j, k := range append(append([]int{}, right...), left...) {
				if k != kids[j] {
					t.Errorf("%s: the right group is not the first children, in order", name)
					break
				}
			}
			for j := 1; j < len(right); j++ {
				if cy(right[j]) <= cy(right[j-1]) {
					t.Errorf("%s: the right group is out of order at %d", name, right[j])
				}
			}
			for j := 1; j < len(left); j++ {
				if cy(left[j]) >= cy(left[j-1]) {
					t.Errorf("%s: the left group does not read from the bottom up at %d", name, left[j])
				}
			}
			continue
		}
		for j := 1; j < len(kids); j++ {
			if cy(kids[j]) <= cy(kids[j-1]) {
				t.Errorf("%s: the children of %d are out of order at %d", name, i, kids[j])
			}
		}
	}
	// The split is the most even the order allows.
	checkMindSplit(t, name, in, o, l)
}

// mindRooms is the height of the band each subtree takes, by the layout's own
// definition: its node's height, or its children stacked with the sibling gap,
// whichever is more.
func mindRooms(in []mindIn, gap int) []int {
	room := make([]int, len(in))
	for i := len(in) - 1; i >= 1; i-- {
		stack := 0
		for j, c := range in[i].Children {
			stack += room[c]
			if j > 0 {
				stack += gap
			}
		}
		room[i] = max(in[i].Size.H, stack)
	}
	return room
}

// checkMindSplit compares the heights of the two groups of the root's children
// with every other way to cut the order in two: none is more even.
func checkMindSplit(t *testing.T, name string, in []mindIn, o mindOptions, l *mindLayout) {
	t.Helper()
	kids := in[0].Children
	if len(kids) < 2 {
		return
	}
	room := mindRooms(in, o.SiblingGap)
	stack := func(group []int) int {
		h := 0
		for j, c := range group {
			h += room[c]
			if j > 0 {
				h += o.SiblingGap
			}
		}
		return h
	}
	abs := func(v int) int { return max(v, -v) }
	k := 0
	for _, c := range kids {
		if l.Nodes[c].Side > 0 {
			k++
		}
	}
	got := abs(stack(kids[:k]) - stack(kids[k:]))
	for cut := 1; cut <= len(kids); cut++ {
		if d := abs(stack(kids[:cut]) - stack(kids[cut:])); d < got {
			t.Errorf("%s: the split at %d has a difference of %d, the cut at %d only %d", name, k, got, cut, d)
		}
	}
}

func TestMindLayout_Properties(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	for i := 0; i < 300; i++ {
		n := 1 + r.Intn(60)
		in := randomTree(r, n, 1+r.Intn(8))
		l := layoutMindmap(in, mindOpt)
		checkMindLayout(t, fmt.Sprintf("random %d (%d nodes)", i, n), in, mindOpt, l)
		if again := layoutMindmap(in, mindOpt); fmt.Sprint(again) != fmt.Sprint(l) {
			t.Fatalf("random %d: the layout differs between runs", i)
		}
	}
}

func TestMindLayout_Shapes(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(5))
	build := func(n int, parent func(i int) int) []mindIn {
		par := make([]int, n)
		sz := make([]render.Size, n)
		for i := range par {
			par[i] = -1
			if i > 0 {
				par[i] = parent(i)
			}
			sz[i] = render.Size{W: 40 + r.Intn(100), H: 20 + r.Intn(40)}
		}
		return mindInputs(par, sz)
	}
	for name, in := range map[string][]mindIn{
		"one node":           build(1, nil),
		"one child":          build(2, func(i int) int { return i - 1 }),
		"two children":       build(3, func(int) int { return 0 }),
		"a thousand deep":    build(1000, func(i int) int { return i - 1 }),
		"a thousand wide":    build(1001, func(int) int { return 0 }),
		"a thousand, bushy":  randomTree(r, 1000, 1000),
		"a thousand, narrow": randomTree(r, 1000, 3),
		"broom":              build(80, func(i int) int { return min(i-1, 29) }),
		"binary":             build(255, func(i int) int { return (i - 1) / 2 }),
		"caterpillar": build(201, func(i int) int {
			if i%2 == 1 {
				return i - 1 // a leaf on the spine node before it
			}
			return i - 2 // the spine goes on
		}),
	} {
		l := layoutMindmap(in, mindOpt)
		checkMindLayout(t, name, in, mindOpt, l)
	}
	if l := layoutMindmap(nil, mindOpt); l == nil || len(l.Nodes) != 0 {
		t.Errorf("nil input: %+v", l)
	}
}

// A root with one child puts it on the right; two equal children go one to each side.
func TestMindLayout_Sides(t *testing.T) {
	sz := render.Size{W: 60, H: 20}
	l := layoutMindmap(mindInputs([]int{-1, 0}, []render.Size{sz, sz}), mindOpt)
	if l.Nodes[1].Side != 1 {
		t.Errorf("one child on side %d", l.Nodes[1].Side)
	}
	l = layoutMindmap(mindInputs([]int{-1, 0, 0}, []render.Size{sz, sz, sz}), mindOpt)
	if l.Nodes[1].Side != 1 || l.Nodes[2].Side != -1 {
		t.Errorf("two children on sides %d and %d", l.Nodes[1].Side, l.Nodes[2].Side)
	}
	// Four children, the first much taller than the rest: it stands alone on the right.
	tall := render.Size{W: 60, H: 300}
	l = layoutMindmap(mindInputs([]int{-1, 0, 0, 0, 0}, []render.Size{sz, tall, sz, sz, sz}), mindOpt)
	if l.Nodes[1].Side != 1 || l.Nodes[2].Side != -1 || l.Nodes[3].Side != -1 || l.Nodes[4].Side != -1 {
		t.Errorf("sides %d %d %d %d", l.Nodes[1].Side, l.Nodes[2].Side, l.Nodes[3].Side, l.Nodes[4].Side)
	}
	// The left group reads clockwise: the last child on top.
	if !(l.Nodes[4].Rect.Y < l.Nodes[3].Rect.Y && l.Nodes[3].Rect.Y < l.Nodes[2].Rect.Y) {
		t.Errorf("left group out of order: %+v", l.Nodes[2:])
	}
	// The root is centred between the sides' rows.
	if l.Nodes[0].Side != 0 || l.Nodes[0].Trunk != -1 || l.Nodes[3].Trunk != 2 {
		t.Errorf("root %+v node 3 %+v", l.Nodes[0], l.Nodes[3])
	}
}

// Every mindmap of both corpora lays out, with node sizes taken from the text.
func TestMindLayout_Corpus(t *testing.T) {
	n := 0
	for _, dir := range []string{"mermaid-12.4.1/mindmap", "mindmap-odd"} {
		files, _ := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", dir, "*.mmd"))
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			d := mermaid.Parse(string(src))
			if d.Kind != diagram.KindMindmap || d.Graph == nil || len(d.Graph.Nodes) == 0 {
				continue
			}
			tr := diagram.MindTree(d.Graph)
			pos := map[string]int{}
			for i, id := range tr.Order {
				pos[id] = i
			}
			byID := map[string]*diagram.Node{}
			for _, nd := range d.Graph.Nodes {
				byID[nd.ID] = nd
			}
			in := make([]mindIn, len(tr.Order))
			for i, id := range tr.Order {
				w := 14 + 8*len([]rune(byID[id].Label.Plain()))
				in[i] = mindIn{Size: render.Size{W: min(w, 200), H: 30 + 16*(w/200)}, Parent: -1}
				if p, ok := tr.Parent[id]; ok {
					in[i].Parent = pos[p]
				}
				for _, c := range tr.Children[id] {
					in[i].Children = append(in[i].Children, pos[c])
				}
			}
			checkMindLayout(t, f, in, mindOpt, layoutMindmap(in, mindOpt))
			n++
		}
	}
	if n < 70 {
		t.Errorf("only %d corpus mindmaps laid out", n)
	}
}

// The layout takes time linear in the number of nodes.
func TestMindLayout_Linear(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	timeOf := func(n int) time.Duration {
		in := randomTree(r, n, 40)
		best := time.Hour
		for k := 0; k < 5; k++ {
			// Collect first, so garbage an earlier test left is not
			// collected inside the timed layout.
			runtime.GC()
			start := time.Now()
			layoutMindmap(in, mindOpt)
			best = min(best, time.Since(start))
		}
		return best
	}
	// measure times the 5,000- and 80,000-node layouts in alternation,
	// keeping the minimum for each size, so a load spike hits both
	// sizes instead of only one.
	measure := func() (small, large time.Duration) {
		smallIn := randomTree(r, 5000, 40)
		largeIn := randomTree(r, 80000, 40)
		small, large = time.Hour, time.Hour
		for round := 0; round < 7; round++ {
			for _, tc := range []struct {
				in      []mindIn
				isLarge bool
			}{{smallIn, false}, {largeIn, true}} {
				// Collect first, so garbage an earlier test left is not
				// collected inside the timed layout.
				runtime.GC()
				start := time.Now()
				layoutMindmap(tc.in, mindOpt)
				elapsed := time.Since(start)
				if tc.isLarge {
					large = min(large, elapsed)
				} else {
					small = min(small, elapsed)
				}
			}
		}
		return small, large
	}
	var ratios []float64
	var small, large time.Duration
	for attempt := 0; attempt < 3; attempt++ {
		small, large = measure()
		ratio := float64(large) / float64(max(small, time.Microsecond))
		ratios = append(ratios, ratio)
		if ratio <= 40 {
			break
		}
	}
	if ratios[len(ratios)-1] > 40 {
		attempts := make([]string, len(ratios))
		for i, ratio := range ratios {
			attempts[i] = fmt.Sprintf("%.0f", ratio)
		}
		t.Errorf("80000 nodes take %s times as long as 5000 (linear is 16); attempt ratios: %s",
			attempts[len(attempts)-1], strings.Join(attempts, ", "))
	}
	if k := timeOf(1000); k > 50*time.Millisecond {
		t.Errorf("1,000 nodes take %v", k)
	}
	t.Logf("1,000 nodes: %v; 5,000: %v; 80,000: %v", timeOf(1000), small, large)
}

func BenchmarkMindLayout1000(b *testing.B) {
	in := randomTree(rand.New(rand.NewSource(1)), 1000, 30)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		layoutMindmap(in, mindOpt)
	}
}
