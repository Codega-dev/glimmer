package view

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/diagram/mermaid"
)

// c4Random writes a C4 diagram with nested boundaries, rows of any length and
// relations between any two boxes, boundaries and a box and itself included.
func c4Random(rng *rand.Rand, cards, relations int) string {
	var b strings.Builder
	b.WriteString("C4Context\n")
	fmt.Fprintf(&b, "UpdateLayoutConfig($c4ShapeInRow=\"%d\", $c4BoundaryInRow=\"%d\")\n", 1+rng.Intn(5), 1+rng.Intn(3))
	kinds := []string{"Person", "System", "SystemDb", "SystemQueue", "System_Ext", "Container"}
	words := []string{"Uses", "Reads and writes", "Sends mail", "Asks for the current price list", "Calls", "Feeds", "x"}
	var ids, groups []string
	open := 0
	for i := range cards {
		switch r := rng.Intn(6); {
		case r == 0 && open < 3:
			id := fmt.Sprintf("g%d", len(groups))
			fmt.Fprintf(&b, "Boundary(%s, \"Group %s\", \"area\") {\n", id, strings.Repeat("of things ", rng.Intn(3)))
			groups = append(groups, id)
			open++
		case r == 1 && open > 0:
			b.WriteString("}\n")
			open--
		}
		id := fmt.Sprintf("n%d", i)
		descr := ""
		if rng.Intn(2) == 0 {
			descr = strings.TrimSpace(strings.Repeat("Does some work ", 1+rng.Intn(4)))
		}
		fmt.Fprintf(&b, "%s(%s, \"Box %d\", \"%s\")\n", kinds[rng.Intn(len(kinds))], id, i, descr)
		ids = append(ids, id)
	}
	b.WriteString(strings.Repeat("}\n", open))
	pick := func() string {
		if len(groups) > 0 && rng.Intn(12) == 0 {
			return groups[rng.Intn(len(groups))]
		}
		return ids[rng.Intn(len(ids))]
	}
	for range relations {
		rel := "Rel"
		if rng.Intn(5) == 0 {
			rel = "BiRel"
		}
		tech := ""
		if rng.Intn(3) == 0 {
			tech = ", \"JSON/HTTPS\""
		}
		fmt.Fprintf(&b, "%s(%s, %s, \"%s\"%s)\n", rel, pick(), pick(), words[rng.Intn(len(words))], tech)
	}
	return b.String()
}

// TestC4View_RulesOnTheCorpus: in every C4 diagram of both corpora boxes that
// face each other are joined straight, no two lines run together, every label
// is clear on its own line and no line runs through a box or a heading or bends
// more than it needs.
func TestC4View_RulesOnTheCorpus(t *testing.T) {
	corpus := c4Corpus(t)
	var names []string
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	var total ruleFaults
	for _, n := range names {
		d := mermaid.Parse(corpus[n])
		if d.Graph == nil {
			continue
		}
		f := ruleSceneOf(c4Graph(d, nil), c4Seps()).faults(t, n)
		total.add(f)
		if f != (ruleFaults{}) {
			t.Errorf("%s: %v", n, f)
		}
	}
	t.Logf("%d diagrams: %v", len(names), total)
}

// c4Spare is how many relations of the random placements may have a bend too many
// or miss the straight line their boxes allow: lines and labels already in the
// way can leave a route that a better order would have found. The other rules
// have no exception.
const c4Spare = 3

// TestC4View_RulesOnRandomRows runs the same rules over random placements.
func TestC4View_RulesOnRandomRows(t *testing.T) {
	var total ruleFaults
	relations, bad := 0, 0
	start := time.Now()
	for _, seed := range sweepSeeds(0, 200) {
		rng := rand.New(rand.NewSource(seed))
		src := c4Random(rng, 3+rng.Intn(12), 2+rng.Intn(14))
		d := mermaid.Parse(src)
		f := ruleSceneOf(c4Graph(d, nil), c4Seps()).faults(t, fmt.Sprintf("seed %d", seed))
		relations += len(d.Graph.Edges)
		if f != (ruleFaults{}) {
			bad++
		}
		total.add(f)
		if f.unrouted+f.close+f.labels+f.through > 0 {
			t.Errorf("seed %d: %v", seed, f)
		}
	}
	if n := total.crooked + total.bent; n > c4Spare {
		t.Errorf("%d relations crooked or bent, allowed %d", n, c4Spare)
	}
	t.Logf("%d relations, %d diagrams with a fault: %v (%v)", relations, bad, total, time.Since(start))
}

// c4Large writes a C4 diagram of cards in Mermaid's default rows, ten to a
// boundary, with relations that join cards at most reach apart in the order of
// the document, one in five any two cards.
func c4Large(rng *rand.Rand, cards, relations, reach int) string {
	var b strings.Builder
	b.WriteString("C4Container\n")
	for i := range cards {
		if i%10 == 0 {
			if i > 0 {
				b.WriteString("}\n")
			}
			fmt.Fprintf(&b, "Boundary(g%d, \"Area %d\", \"system\") {\n", i/10, i/10)
		}
		fmt.Fprintf(&b, "Container(n%d, \"Service %d\", \"Go\", \"Does its share of the work\")\n", i, i)
	}
	b.WriteString("}\n")
	for range relations {
		x := rng.Intn(cards)
		y := min(max(x+rng.Intn(2*reach+1)-reach, 0), cards-1)
		if x == y || rng.Intn(5) == 0 {
			y = (x + 1 + rng.Intn(cards-1)) % cards
		}
		fmt.Fprintf(&b, "Rel(n%d, n%d, \"Calls\", \"HTTPS\")\n", x, y)
	}
	return b.String()
}

// BenchmarkC4View_Place times the placement and the routes of a diagram of the
// usual size, and of one with 200 relations, between neighbours for the most part
// and between any two cards.
func BenchmarkC4View_Place(b *testing.B) {
	for _, c := range []struct {
		name                    string
		cards, relations, reach int
	}{{"10relations", 8, 10, 4}, {"30relations", 20, 30, 5}, {"200relations", 80, 200, 6}, {"200anywhere", 80, 200, 80}} {
		d := mermaid.Parse(c4Large(rand.New(rand.NewSource(1)), c.cards, c.relations, c.reach))
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				c4Graph(d, nil)
			}
		})
	}
}
