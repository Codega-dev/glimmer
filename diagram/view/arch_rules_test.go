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
)

// archRuleScene is an architecture diagram as the shared route rules see it.
func archRuleScene(d *diagram.Doc) *ruleScene {
	_, sep, _ := archSizes(d)
	return ruleSceneOf(archGraph(d), sep)
}

// TestArchitectureView_RulesOnTheCorpus: the edges of every architecture diagram of
// both corpora keep the rules the C4 relations and the block edges keep, on the
// sides they name.
func TestArchitectureView_RulesOnTheCorpus(t *testing.T) {
	useTheme(t, lightTheme())
	src, names := archCorpus(t)
	var total ruleFaults
	edges := 0
	for _, n := range names {
		d := mermaid.Parse(src[n])
		if d.Graph == nil {
			continue
		}
		s := archRuleScene(d)
		edges += len(s.edges)
		f := s.faults(t, n)
		total.add(f)
		if f != (ruleFaults{}) {
			t.Errorf("%s: %v", n, f)
		}
	}
	t.Logf("%d diagrams, %d edges: %v", len(names), edges, total)
}

// archRandom writes an architecture diagram: groups up to three deep, services of
// every kind, junctions, edges on every pair of sides with titles, arrowheads and
// `{group}` ends, mostly the opposite sides that people write, and alignments.
func archRandom(rng *rand.Rand, nodes, edges int) string {
	var b strings.Builder
	b.WriteString("architecture-beta\n")
	var groups []string
	for i := range rng.Intn(5) {
		in := ""
		if len(groups) > 0 && rng.Intn(2) == 0 {
			in = " in " + groups[rng.Intn(len(groups))]
		}
		id := fmt.Sprintf("g%d", i)
		fmt.Fprintf(&b, "  group %s(cloud)[Group %d]%s\n", id, i, in)
		groups = append(groups, id)
	}
	var ids []string
	kinds := []string{"(server)[Server %d]", "(database)[Orders database %d]", "(cloud)[C%d]", "(logos:aws-s3)[Store %d]", " \"v%d\"", "[Plain %d]", "(internet)"}
	for i := range nodes {
		in := ""
		if len(groups) > 0 && rng.Intn(4) > 0 {
			in = " in " + groups[rng.Intn(len(groups))]
		}
		id := fmt.Sprintf("n%d", i)
		ids = append(ids, id)
		if rng.Intn(6) == 0 {
			fmt.Fprintf(&b, "  junction %s%s\n", id, in)
			continue
		}
		k := kinds[rng.Intn(len(kinds))]
		if strings.Contains(k, "%d") {
			k = fmt.Sprintf(k, i)
		}
		fmt.Fprintf(&b, "  service %s%s%s\n", id, k, in)
	}
	pairs := []string{"RL", "LR", "BT", "TB"}
	for range edges {
		k := rng.Intn(len(ids))
		from, to := ids[k], ids[rng.Intn(len(ids))]
		if rng.Intn(3) > 0 { // most edges join nodes near each other in the text
			to = ids[min(len(ids)-1, k+rng.Intn(4))]
		}
		p := pairs[rng.Intn(4)]
		if rng.Intn(3) == 0 {
			p = string("LRTB"[rng.Intn(4)]) + string("LRTB"[rng.Intn(4)])
		}
		ga, gb, line := "", "", "--"
		if rng.Intn(8) == 0 {
			ga = "{group}"
		}
		if rng.Intn(8) == 0 {
			gb = "{group}"
		}
		if rng.Intn(3) == 0 {
			line = "-[" + []string{"reads", "reads and writes", "x", "asks for the price list"}[rng.Intn(4)] + "]-"
		}
		fmt.Fprintf(&b, "  %s%s:%c %s%s%s %c:%s%s\n", from, ga, p[0], []string{"", "", "<"}[rng.Intn(3)], line, []string{"", ">", ">"}[rng.Intn(3)], p[1], to, gb)
	}
	for range rng.Intn(3) {
		at := rng.Perm(len(ids))[:min(len(ids), 2+rng.Intn(2))]
		fmt.Fprintf(&b, "  align %s", []string{"row", "column"}[rng.Intn(2)])
		for _, i := range at {
			b.WriteString(" " + ids[i])
		}
		b.WriteString("\n")
	}
	return b.String()
}

// archSeeds are the random diagrams a test runs over: "200-800" in ROUTE_SEEDS
// tries others.
func archSeeds() (first, last int64) {
	last = 200
	if v := os.Getenv("ROUTE_SEEDS"); v != "" {
		fmt.Sscanf(v, "%d-%d", &first, &last)
	}
	return first, last
}

// TestArchitectureView_RulesOnRandomDiagrams runs the same rules over random
// diagrams.
func TestArchitectureView_RulesOnRandomDiagrams(t *testing.T) {
	useTheme(t, lightTheme())
	var total ruleFaults
	edges, bad := 0, 0
	start := time.Now()
	first, last := archSeeds()
	for _, seed := range sweepSeeds(first, last) {
		rng := rand.New(rand.NewSource(seed))
		d := mermaid.Parse(archRandom(rng, 3+rng.Intn(12), 2+rng.Intn(14)))
		for _, r := range d.Raw {
			if !strings.Contains(r.Text, "{group}") { // one the database takes no `{group}` on
				t.Fatalf("seed %d: not read: %v", seed, r)
			}
		}
		s := archRuleScene(d)
		f := s.faults(t, fmt.Sprintf("seed %d", seed))
		edges += len(s.edges)
		total.add(f)
		if f != (ruleFaults{}) {
			bad++
			t.Errorf("seed %d: %v", seed, f)
		}
	}
	t.Logf("%d edges, %d diagrams with a fault: %v (%v)", edges, bad, total, time.Since(start))
}
