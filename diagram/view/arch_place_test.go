package view

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
)

// archCorpus is every architecture diagram of both corpora, by name.
func archCorpus(t testing.TB) (src map[string]string, names []string) {
	t.Helper()
	src = map[string]string{}
	for _, dir := range []string{"mermaid-12.4.1/architecture", "architecture-odd"} {
		files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", filepath.FromSlash(dir), "*.mmd"))
		if err != nil {
			t.Fatal(err)
		}
		files, _ = sweepCorpus(files) // the architecture corpora are stepped, the floor of archCorpus reflects it
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if d := mermaid.Parse(string(b)); d.Kind == diagram.KindArchitecture {
				n := dir[strings.LastIndex(dir, "/")+1:] + "/" + filepath.Base(f)
				src[n], names = string(b), append(names, n)
			}
		}
	}
	if len(names) < corpusLeastOf(300, true) {
		t.Fatalf("only %d architecture diagrams in the corpora", len(names))
	}
	sort.Strings(names)
	return src, names
}

// grid writes a plan as rows of ids, for a failure to be read.
func (p archPlan) grid() string {
	cells := make([][]string, p.n[1])
	for i := range cells {
		cells[i] = make([]string, p.n[0])
	}
	wide := 1
	for id, c := range p.cell {
		cells[c[1]][c[0]] += id
		wide = max(wide, len(cells[c[1]][c[0]]))
	}
	var b strings.Builder
	for _, row := range cells {
		for _, id := range row {
			fmt.Fprintf(&b, "%-*s ", wide, id+strings.Repeat(".", max(0, 1-len(id))))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// archPlaceFaults is what a placement breaks of what archPlace promises.
func archPlaceFaults(g *diagram.GraphData, p archPlan) (out []string) {
	fault := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }
	up := map[string]string{}
	for _, gr := range g.Groups {
		up[gr.ID] = gr.Parent
	}
	in := func(id, group string) bool {
		for q := id; q != ""; q = up[q] {
			if q == group {
				return true
			}
		}
		return false
	}
	span := map[string]*archRect{}
	seen := map[[2]int]string{}
	var used [2]map[int]bool
	for axis := range used {
		used[axis] = map[int]bool{}
	}
	put := func(id, parent string) {
		c, ok := p.cell[id]
		if !ok {
			fault("%s has no cell", id)
			return
		}
		if seen[c] != "" {
			fault("%s and %s share %v", id, seen[c], c)
		}
		seen[c] = id
		for axis := range 2 {
			if c[axis] < 0 || c[axis] >= p.n[axis] {
				fault("%s is at %v of %v", id, c, p.n)
			}
			used[axis][c[axis]] = true
		}
		for q := parent; q != ""; q = up[q] {
			if span[q] == nil {
				span[q] = &archRect{c, c}
			}
			for axis := range 2 {
				span[q].lo[axis], span[q].hi[axis] = min(span[q].lo[axis], c[axis]), max(span[q].hi[axis], c[axis])
			}
		}
	}
	full := map[string]bool{}
	parent := map[string]string{}
	for _, n := range g.Nodes {
		full[n.Group], parent[n.ID] = true, n.Group
	}
	for _, gr := range g.Groups {
		full[gr.Parent] = true
	}
	for _, n := range g.Nodes {
		put(n.ID, n.Group)
	}
	for _, gr := range g.Groups {
		if !full[gr.ID] {
			parent[gr.ID] = gr.Parent
			put(gr.ID, gr.Parent)
		}
	}
	for a, r := range span {
		for id, c := range p.cell {
			if !in(parent[id], a) && r.meets(archRect{c, c}) {
				fault("%s stands in group %s", id, a)
			}
		}
		for b, o := range span {
			if a < b && !in(a, b) && !in(b, a) && r.meets(*o) {
				fault("groups %s and %s overlap", a, b)
			}
		}
	}
	for axis := range used {
		if len(used[axis]) != p.n[axis] {
			fault("axis %d: %d of %d lines hold something", axis, len(used[axis]), p.n[axis])
		}
	}
	return out
}

// archUntrue is the edges of which an end is not on the side of its node the edge
// names, though one place or another would have it so: not an edge of a node to
// itself, nor one between two equal sides, which can never have both.
func archUntrue(g *diagram.GraphData, p archPlan) (out []string) {
	for _, e := range g.Edges {
		a, ok := p.cell[e.From]
		b, ok2 := p.cell[e.To]
		if !ok || !ok2 || e.From == e.To || e.FromSide == e.ToSide {
			continue
		}
		ax, way := sideAxis(archSide[e.FromSide])
		bx, yaw := sideAxis(archSide[e.ToSide])
		if (b[ax]-a[ax])*way <= 0 || (a[bx]-b[bx])*yaw <= 0 {
			out = append(out, fmt.Sprintf("%s:%v %v:%s", e.From, e.FromSide, e.ToSide, e.To))
		}
	}
	return out
}

// archUntrueWhy are the corpus diagrams with edges whose sides do not come out, how
// many, and why.
var archUntrueWhy = map[string]struct {
	n   int
	why string
}{
	"architecture-odd/139.mmd": {1, "three services in a ring, each to the right of the last: one edge has to come back"},
	"architecture-odd/171.mmd": {1, "an alignment in a row of two services that an edge puts one above the other"},
	"architecture-odd/225.mmd": {1, "an alignment in a column of two services with a junction to the right of one and to the left of the other"},
}

// TestArchPlace_Corpora: every diagram of the corpora is placed as archPlace
// promises, the same every time, and every side an edge names comes out but for
// the edges archUntrueWhy accounts for.
func TestArchPlace_Corpora(t *testing.T) {
	src, names := archCorpus(t)
	edges, untrue := 0, 0
	for _, n := range names {
		d := mermaid.Parse(src[n])
		if d.Graph == nil {
			continue
		}
		p := archPlace(d.Graph)
		for _, f := range archPlaceFaults(d.Graph, p) {
			t.Errorf("%s: %s\n%s", n, f, p.grid())
		}
		if !reflect.DeepEqual(p, archPlace(mermaid.Parse(src[n]).Graph)) {
			t.Errorf("%s: two placements differ", n)
		}
		u := archUntrue(d.Graph, p)
		edges, untrue = edges+len(d.Graph.Edges), untrue+len(u)
		if len(u) != archUntrueWhy[n].n {
			t.Errorf("%s: %d edges not on their sides, %d accounted for: %v\n%s", n, len(u), archUntrueWhy[n].n, u, p.grid())
		}
	}
	t.Logf("%d diagrams, %d edges, %d not on the sides they name", len(names), edges, untrue)
}

// TestArchPlace_RandomDiagrams: the same promises on random diagrams, whose edges
// contradict each other, the alignments and the groups.
func TestArchPlace_RandomDiagrams(t *testing.T) {
	t.Parallel()
	edges, untrue := 0, 0
	for _, seed := range sweepSeeds(0, 1500) {
		rng := rand.New(rand.NewSource(seed))
		src := archRandom(rng, 3+rng.Intn(24), rng.Intn(30))
		d := mermaid.Parse(src)
		p := archPlace(d.Graph)
		for _, f := range archPlaceFaults(d.Graph, p) {
			t.Fatalf("seed %d: %s\n%s\n%s", seed, f, p.grid(), src)
		}
		if !reflect.DeepEqual(p, archPlace(d.Graph)) {
			t.Fatalf("seed %d: two placements differ", seed)
		}
		edges, untrue = edges+len(d.Graph.Edges), untrue+len(archUntrue(d.Graph, p))
	}
	t.Logf("%d edges, %d not on the sides they name", edges, untrue)
}

// TestArchPlace_Rules: the rules of arch_place.go, one at a time.
func TestArchPlace_Rules(t *testing.T) {
	five := []string{"service a", "service b", "service c", "service d", "service e"}
	for _, c := range []struct {
		name  string
		lines []string
		want  string
	}{
		{"every side", append(five[:5:5], "a:L -- R:b", "a:R -- L:c", "a:T -- B:d", "a:B -- T:e"), ". d . / b a c / . e ."},
		{"sides on two axes", append(five[:5:5], "a:R -- T:b", "a:L -- B:c", "a:T -- L:d", "a:B -- R:e"), "c . d / . a . / e . b"},
		{"a fan has its middle line straight", append(five[:4:4], "a:R -- L:d", "b:R -- L:d", "c:R -- L:d"), "a . / b d / c ."},
		{"two on one side", append(five[:3:3], "a:R -- L:b", "a:R -- L:c"), "a b / . c"},
		{"equal sides stand level", append(five[:2:2], "a:R -- R:b"), "a / b"},
		{"a ring of sides that closes", append(five[:4:4], "a:R -- L:b", "b:B -- T:c", "c:L -- R:d", "d:T -- B:a"), "a b / d c"},
		{"a ring that cannot", append(five[:3:3], "a:R -- L:b", "b:R -- L:c", "c:R -- L:a"), "a b c"},
		{"both a side and the foot", append(five[:2:2], "a:R -- L:b", "a:B -- T:b"), "a . / . b"},
		{"unconnected sets in a row", five, "a b c d e"},
		{"more than a row of them, shared out", append(five[:5:5], "service f", "service g"), "a b c d / e f g ."},
		{"sets beside each other", append(five[:4:4], "a:R -- L:b", "c:B -- T:d"), "a b c / . . d"},
		{"align row", append(five[:3:3], "align row c a b"), "c a b"},
		{"align column", append(five[:3:3], "align column c a b"), "c / a / b"},
		{"align a fan the other way", append(five[:4:4], "a:B -- T:d", "b:B -- T:d", "c:B -- T:d", "align row c b a"), "c b a / . d ."},
		{"an alignment goes before a side", append(five[:2:2], "a:B -- T:b", "align row a b"), "a b"},
		{"the first of two alignments", append(five[:2:2], "align row a b", "align column a b"), "a b"},
		{"a group takes no stranger in", []string{"group g", "service a in g", "service x", "service b in g", "a:R -- L:x", "x:R -- L:b"}, "a . b / . x ."},
		{"a group keeps an alignment through it out", []string{"group g", "service a in g", "service x", "service b in g", "align row a x b"}, "a b x"},
		{"groups that interleave", []string{"group g", "group h", "service a in g", "service b in h", "service c in g", "service d in h", "a:R -- L:b", "b:R -- L:c", "c:R -- L:d"}, "a . c . / . b . d"},
		{"services in two groups line up", []string{"group g", "group h", "service a in g", "service b in g", "service x in h", "service y in h", "a:B -- T:x", "b:B -- T:y"}, "a b / x y"},
		{"the foot of a group is under all of it", []string{"group g", "service a in g", "service b in g", "service x", "a:B -- T:b", "a{group}:B -- T:x"}, "a / b / x"},
		{"a group with nothing in it", []string{"group g", "group h in g", "service a in g", "service b", "a:R -- L:b"}, "a b / h ."},
	} {
		d := archDoc(t, c.lines...)
		p := archPlace(d.Graph)
		rows := strings.Split(strings.TrimSpace(p.grid()), "\n")
		for i := range rows {
			rows[i] = strings.Join(strings.Fields(rows[i]), " ")
		}
		if got := strings.Join(rows, " / "); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
		for _, f := range archPlaceFaults(d.Graph, p) {
			t.Errorf("%s: %s", c.name, f)
		}
	}
}

// TestArchPlace_AgreesWithTheCells: where Mermaid's own cells leave nothing open (one
// set, no two nodes in a cell, every edge on one axis and true to its sides, no group
// and no alignment),
// every two nodes stand to each other as their cells do.
func TestArchPlace_AgreesWithTheCells(t *testing.T) {
	src, names := archCorpus(t)
	sign := func(v int) int { return min(max(v, -1), 1) }
	// The architecture corpora are stepped under -short (archCorpus sweeps them), so
	// the floor on how many diagrams this compares shrinks with them; corpusLeastOf
	// (10, true) is never less than one, so a pass that compares nothing still fails.
	comparedLeast := corpusLeastOf(10, true)
	compared := 0
	for _, n := range names {
		d := mermaid.Parse(src[n])
		if d.Graph == nil || len(d.Graph.Groups)+len(d.Graph.Aligns) > 0 || len(d.Graph.Nodes) < 2 {
			continue
		}
		maps := diagram.ArchSpatial(d.Graph).Maps
		open := len(maps) > 1
		for _, e := range d.Graph.Edges {
			open = open || archSide[e.FromSide]/2 != archSide[e.ToSide]/2 || e.FromSide == e.ToSide
		}
		seen := map[[2]int]bool{}
		for _, c := range maps[0] {
			open = open || seen[[2]int{c.X, c.Y}]
			seen[[2]int{c.X, c.Y}] = true
		}
		cell := map[string][2]int{} // as archUntrue reads them, rows going down
		for _, c := range maps[0] {
			cell[c.ID] = [2]int{c.X, -c.Y}
		}
		open = open || len(archUntrue(d.Graph, archPlan{cell: cell})) > 0
		if open || len(archUntrue(d.Graph, archPlace(d.Graph))) > 0 {
			continue
		}
		compared++
		p := archPlace(d.Graph)
		for i, a := range maps[0] {
			for _, b := range maps[0][:i] {
				pa, pb := p.cell[a.ID], p.cell[b.ID]
				if sign(pa[0]-pb[0]) != sign(a.X-b.X) || sign(pa[1]-pb[1]) != sign(b.Y-a.Y) {
					t.Errorf("%s: %s and %s are at %v and %v, their cells (%d,%d) and (%d,%d)", n, a.ID, b.ID, pa, pb, a.X, a.Y, b.X, b.Y)
				}
			}
		}
	}
	if compared < comparedLeast {
		t.Errorf("only %d diagrams compared", compared)
	}
	t.Logf("%d diagrams compared", compared)
}
