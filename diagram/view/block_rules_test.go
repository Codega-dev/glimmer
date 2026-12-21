package view

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/theme"
)

// blockRuleScene is a block diagram as the shared route rules see it.
func blockRuleScene(d *diagram.Doc) *ruleScene {
	tk := theme.Active().Tokens
	sep := blockMetrics{Gap: tk.Space(blockGapMultOf(d))}.seps(routeSeps(tk))
	return ruleSceneOf(blockGraph(d, nil), sep)
}

// TestBlockView_RulesOnTheCorpus: the edges of every block diagram of both
// corpora keep the rules the C4 relations keep.
func TestBlockView_RulesOnTheCorpus(t *testing.T) {
	useTheme(t, lightTheme())
	corpus := blockCorpus(t)
	var total ruleFaults
	edges := 0
	for _, n := range blockNames(corpus) {
		d := mermaid.Parse(corpus[n])
		if d.Graph == nil {
			continue
		}
		s := blockRuleScene(d)
		edges += len(s.edges)
		f := s.faults(t, n)
		total.add(f)
		if f != (ruleFaults{}) {
			t.Errorf("%s: %v", n, f)
		}
	}
	t.Logf("%d diagrams, %d edges: %v", len(corpus), edges, total)
}

// blockRandom writes a block diagram of nested blocks up to three deep, with
// spans, spaces, shapes and columns of every kind, and edges between any two
// blocks: nested ones, a nested one and a block inside it, a block and itself, and
// several between one pair.
func blockRandom(rng *rand.Rand, blocks, edges int) string {
	var b strings.Builder
	var ids []string
	b.WriteString("block-beta\n")
	words := []string{"uses", "reads and writes", "sends mail", "asks for the current price list", "x", "keeps"}
	shapes := [][2]string{{"[\"", "\"]"}, {"[\"", "\"]"}, {"[\"", "\"]"}, {"(\"", "\")"}, {"([\"", "\"])"}, {"[(\"", "\")]"}, {"((\"", "\"))"}, {"{{\"", "\"}}"}, {"{\"", "\"}"}}
	left := blocks
	var body func(depth int, pad string)
	body = func(depth int, pad string) {
		fmt.Fprintf(&b, "%scolumns %d\n", pad, 1+rng.Intn(4))
		for n := 2 + rng.Intn(6); (n > 0 || depth == 0) && left > 0; n-- {
			span := ""
			if rng.Intn(5) == 0 {
				span = fmt.Sprintf(":%d", 2+rng.Intn(2))
			}
			id := fmt.Sprintf("n%d", len(ids))
			switch k := rng.Intn(9); {
			case k == 0:
				fmt.Fprintf(&b, "%sspace%s\n", pad, span)
			case k == 1 && depth < 3:
				ids = append(ids, id)
				title := ""
				if rng.Intn(3) > 0 {
					title = fmt.Sprintf("[\"Group %s\"]", id)
				}
				fmt.Fprintf(&b, "%sblock:%s%s%s\n", pad, id, title, span)
				body(depth+1, pad+"  ")
				fmt.Fprintf(&b, "%send\n", pad)
			default:
				ids = append(ids, id)
				left--
				s := shapes[rng.Intn(len(shapes))]
				label := strings.TrimSpace(strings.Repeat("Block ", 1+rng.Intn(3)) + id)
				fmt.Fprintf(&b, "%s%s%s%s%s%s\n", pad, id, s[0], label, s[1], span)
			}
		}
	}
	body(0, "  ")
	arrows := [][2]string{{"--", "-->"}, {"--", "-->"}, {"--", "---"}, {"-.", ".->"}, {"==", "==>"}, {"--", "--o"}, {"<--", "-->"}}
	for range edges {
		from, to := ids[rng.Intn(len(ids))], ids[rng.Intn(len(ids))]
		if rng.Intn(3) > 0 { // most edges join blocks near each other in the text
			k := rng.Intn(len(ids))
			from, to = ids[k], ids[min(len(ids)-1, k+rng.Intn(4))]
		}
		a := arrows[rng.Intn(len(arrows))]
		if rng.Intn(2) == 0 {
			fmt.Fprintf(&b, "  %s %s \"%s\" %s %s\n", from, a[0], words[rng.Intn(len(words))], a[1], to)
		} else {
			plain := map[string]string{"-->": "-->", "---": "---", ".->": "-.->", "==>": "==>", "--o": "--o"}[a[1]]
			if a[0] == "<--" {
				plain = "<-->"
			}
			fmt.Fprintf(&b, "  %s %s %s\n", from, plain, to)
		}
	}
	return b.String()
}

// overfull names a box with more line ends than its sides have places for them an
// arrowhead apart, "" when there is none. Only the gaps of a grid can grow, so no
// route can keep the ends of such a box apart.
func (s *ruleScene) overfull() string {
	ends := map[string]int{}
	for _, e := range s.edges {
		ends[e.FromID]++
		ends[e.ToID]++
	}
	for _, e := range s.edges {
		for _, id := range [2]string{e.FromID, e.ToID} {
			room := 0
			for _, spans := range s.ports[id] {
				for _, sp := range spans {
					room += (sp.hi-sp.lo)/16 + 1
				}
			}
			if ends[id] > room {
				return id
			}
		}
	}
	return ""
}

// blockSpare is c4Spare for the random grids: how many of their edges may have a
// bend too many or miss a straight line. The other rules have no exception.
const blockSpare = 1

// TestBlockView_RulesOnRandomGrids runs the same rules over random nested grids.
// A diagram with a box that cannot hold the ends of its lines is only held to
// what it can keep: every line is drawn, and none runs through a block or a title.
func TestBlockView_RulesOnRandomGrids(t *testing.T) {
	useTheme(t, lightTheme())
	var total ruleFaults
	edges, bad, full := 0, 0, 0
	start := time.Now()
	first, last := int64(0), int64(200)
	if v := os.Getenv("ROUTE_SEEDS"); v != "" { // "200-800" tries others
		fmt.Sscanf(v, "%d-%d", &first, &last)
	}
	for _, seed := range sweepSeeds(first, last) {
		rng := rand.New(rand.NewSource(seed))
		d := mermaid.Parse(blockRandom(rng, 3+rng.Intn(12), 2+rng.Intn(14)))
		if len(d.Raw) > 0 {
			t.Fatalf("seed %d: %d statements not read: %v", seed, len(d.Raw), d.Raw[0])
		}
		s := blockRuleScene(d)
		f := s.faults(t, fmt.Sprintf("seed %d", seed))
		edges += len(s.edges)
		if id := s.overfull(); id != "" {
			full++
			t.Logf("seed %d: %s has more ends than places for them: %v", seed, id, f)
			f = ruleFaults{unrouted: f.unrouted, through: f.through}
		}
		total.add(f)
		if f != (ruleFaults{}) {
			bad++
		}
		if f.unrouted+f.close+f.labels+f.through > 0 {
			t.Errorf("seed %d: %v", seed, f)
		}
	}
	if n := total.crooked + total.bent; n > blockSpare {
		t.Errorf("%d edges crooked or bent, allowed %d", n, blockSpare)
	}
	t.Logf("%d edges, %d diagrams with a fault, %d with an overfull box: %v (%v)", edges, bad, full, total, time.Since(start))
}

// blockLarge writes a block diagram of nested blocks of ten, four columns each,
// with edges that join blocks at most reach apart in the order of the text, one in
// five any two blocks: what c4Large writes for C4.
func blockLarge(rng *rand.Rand, blocks, edges, reach int) string {
	var b strings.Builder
	b.WriteString("block-beta\n  columns 2\n")
	for i := range blocks {
		if i%10 == 0 {
			if i > 0 {
				b.WriteString("  end\n")
			}
			fmt.Fprintf(&b, "  block:g%d[\"Area %d\"]\n    columns 4\n", i/10, i/10)
		}
		fmt.Fprintf(&b, "    n%d[\"Service %d\"]\n", i, i)
	}
	b.WriteString("  end\n")
	for range edges {
		x := rng.Intn(blocks)
		y := min(max(x+rng.Intn(2*reach+1)-reach, 0), blocks-1)
		if x == y || rng.Intn(5) == 0 {
			y = (x + 1 + rng.Intn(blocks-1)) % blocks
		}
		fmt.Fprintf(&b, "  n%d -- \"calls\" --> n%d\n", x, y)
	}
	return b.String()
}

// BenchmarkBlockView_Place times the layout and the routes of the sizes that
// BenchmarkC4View_Place does.
func BenchmarkBlockView_Place(b *testing.B) {
	for _, c := range []struct {
		name                 string
		blocks, edges, reach int
	}{{"10edges", 8, 10, 4}, {"30edges", 20, 30, 5}, {"200edges", 80, 200, 6}, {"200anywhere", 80, 200, 80}} {
		d := mermaid.Parse(blockLarge(rand.New(rand.NewSource(1)), c.blocks, c.edges, c.reach))
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				blockGraph(d, nil)
			}
		})
	}
}

// A line between two blocks of one row runs at the middle of their sides when
// nothing is in its way, in the first row, in the last and in a nested block.
func TestBlockView_LinesMeetTheMiddleOfASide(t *testing.T) {
	useTheme(t, lightTheme())
	d := mermaid.Parse("block-beta\n  columns 2\n  A B\n  C D\n  block:g[\"G\"]:2\n    E F\n  end\n  A --> B\n  C --- D\n  E -- \"to\" --> F\n")
	s := blockRuleScene(d)
	for _, e := range s.edges {
		a, b := s.box[e.FromID], s.box[e.ToID]
		if len(e.Route) != 2 || abs(e.Route[0].Y-(a.Y+a.H/2)) > 1 || a.Y != b.Y {
			t.Errorf("%s to %s: %v beside %v and %v", e.FromID, e.ToID, e.Route, a, b)
		}
	}
}
