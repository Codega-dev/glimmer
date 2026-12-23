package view

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram/mermaid"
)

// randomBlockSource writes a random block diagram: a grid with spans, spaces and a
// nested block, and labelled and plain edges between random blocks.
func randomBlockSource(r *rand.Rand, labelled bool) string {
	var b strings.Builder
	b.WriteString("block-beta\n")
	cols := 2 + r.Intn(3)
	fmt.Fprintf(&b, "  columns %d\n", cols)
	var ids []string
	n := 3 + r.Intn(7)
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("n%d", i)
		switch k := r.Intn(8); {
		case k == 0:
			b.WriteString("  space\n")
			continue
		case k == 1:
			fmt.Fprintf(&b, "  block:g%d[\"Group %d\"]\n    %s_a %s_b\n  end\n", i, i, id, id)
			ids = append(ids, fmt.Sprintf("g%d", i))
			continue
		case k < 4:
			fmt.Fprintf(&b, "  %s[\"Block %d\"]:%d\n", id, i, 1+r.Intn(2))
		default:
			fmt.Fprintf(&b, "  %s[\"Block %d\"]\n", id, i)
		}
		ids = append(ids, id)
	}
	used := map[[2]string]bool{}
	for e := r.Intn(5); e >= 0 && len(ids) > 1; e-- {
		a, c := ids[r.Intn(len(ids))], ids[r.Intn(len(ids))]
		if a == c || used[[2]string{a, c}] || used[[2]string{c, a}] {
			continue // (two edges between one pair put their labels side by side in one gap)
		}
		used[[2]string{a, c}] = true
		if labelled && r.Intn(2) == 0 {
			fmt.Fprintf(&b, "  %s -- \"label %d\" --> %s\n", a, e, c)
		} else {
			fmt.Fprintf(&b, "  %s --> %s\n", a, c)
		}
	}
	return b.String()
}

// Random block diagrams with edges (no two edges between one pair of blocks) build,
// measure, lay out and draw in both themes at any width without a panic, and keep
// their labels clear of blocks, foreign lines, other labels and the titles of
// nested blocks.
func TestBlockView_RandomDiagrams(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	labels, hits := 0, 0
	trials := 150
	if testing.Short() {
		trials = 40
	}
	for trial := 0; trial < trials; trial++ {
		src := randomBlockSource(r, true)
		d := mermaid.Parse(src)
		// Under -short the first trial runs in both themes at both widths and the
		// rest at one of each: every trial is still built, measured and drawn.
		themes, widths := []int{0, 1}, []int{900, 300}
		if testing.Short() && trial > 0 {
			themes, widths = themes[:1], widths[:1]
		}
		for _, th := range themes {
			if th == 0 {
				useTheme(t, lightTheme())
			} else {
				useTheme(t, darkTheme())
			}
			for _, w := range widths {
				f := figureOf(t, d, nil)
				sz, _ := settle(f, w)
				if sz.W > w || sz.H < 0 {
					t.Fatalf("%s\nmeasured %+v at %d", src, sz, w)
				}
			}
		}
		useTheme(t, lightTheme())
		f := figureOf(t, d, nil)
		settle(f, 900)
		a := f.graph.AuditRoutes()
		labels += a.Labels
		hits += a.LabelsOnEdges + a.LabelsOnNodes
		if a.LabelsOnNodes > 0 && testing.Verbose() {
			t.Logf("on a block:\n%s\n%+v", src, a)
		}
		if a.LabelsOnLabels > 0 || a.RoutesOnGroupTitles > 0 {
			t.Errorf("%s\naudit %+v", src, a)
		}
	}
	t.Logf("%d labels, %d on a line or block", labels, hits)
	if hits > 0 {
		t.Errorf("%d of %d labels are on a line or a block", hits, labels)
	}
}
