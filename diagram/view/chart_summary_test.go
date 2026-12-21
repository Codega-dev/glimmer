package view

import (
	"testing"

	"github.com/ricochet2200/glimmer/diagram/mermaid"
)

// The summary of a chart says what it plots, whether or not the view draws it.
func TestSummary_Charts(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"pie title Pets\naccTitle: Adopted\n\"Dogs\" : 386\n\"Cats\" : 85\n\"Rats\" : 15\n", "Pets. Adopted. Pie chart, 3 slices"},
		{"pie\n\"Dogs\" : 386\n", "Pie chart, 1 slice"},
		{"pie\n", "Pie chart, 0 slices"},
		{"xychart\ntitle \"Sales\"\nx-axis [a, b, c]\nbar [1, 2, 3]\nline [3, 2, 1]\n", "Sales. XY chart, 2 series, 3 points"},
		{"xychart\nbar [1]\n", "XY chart, 1 series, 1 point"},
		{"xychart\n", "XY chart, 0 series, 0 points"},
		{"sankey\nA,B,5\nB,C,3\nA,C,1\n", "Sankey diagram, 3 nodes, 3 links"},
		{"sankey\nA,A,1\n", "Sankey diagram, 1 node, 1 link"},
	} {
		if got := Summary(mermaid.Parse(c.src)); got != c.want {
			t.Errorf("%q: got %q, want %q", c.src, got, c.want)
		}
	}
}
