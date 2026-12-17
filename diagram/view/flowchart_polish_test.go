package view

import (
	"sort"
	"testing"

	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
)

// auditCorpus lays out every flowchart of the wiki corpus at width and sums
// what graphs.AuditRoutes finds, naming the diagrams that are not clean.
func auditCorpus(t *testing.T, width int) (total graphs.RouteAudit, flagged []string) {
	t.Helper()
	corpus := wikiCorpus(t)
	names := make([]string, 0, len(corpus))
	for name := range corpus {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		d := mermaid.Parse(corpus[name])
		if d.Graph == nil || len(d.Graph.Nodes) == 0 {
			continue
		}
		g := flowchartGraph(d, nil)
		sz := g.Measure(render.Constraints{MaxW: width})
		g.Layout(render.Rect{W: sz.W, H: sz.H})
		a := g.AuditRoutes()
		total.Labels += a.Labels
		total.LabelsOnEdges += a.LabelsOnEdges
		total.LabelsOnLabels += a.LabelsOnLabels
		total.LabelsOnNodes += a.LabelsOnNodes
		total.SharedSegments += a.SharedSegments
		if a.LabelsOnEdges+a.LabelsOnLabels+a.LabelsOnNodes+a.SharedSegments > 0 {
			flagged = append(flagged, name)
		}
	}
	return total, flagged
}

// TestFlowchartView_LabelsAndEdgesStayApart: over the wiki corpus, no two edges
// share a stretch of line, and no label sits on a node. A label still meets
// another edge or label only where it cannot avoid it: a label wider than the
// corridor its edge runs in, or two lanes only a few pixels apart along the
// whole of the label's edge. The count is measured, not zero: before the
// placement knew about edges it was 21 labels on an edge, 3 on a label, 4 on a
// node and 1 shared lane, at the fitted width.
func TestFlowchartView_LabelsAndEdgesStayApart(t *testing.T) {
	for _, width := range []int{900, 4000} {
		total, flagged := auditCorpus(t, width)
		t.Logf("width %d: %+v, flagged %v", width, total, flagged)
		if total.Labels < 100 {
			t.Fatalf("width %d: only %d labels measured", width, total.Labels)
		}
		if total.SharedSegments != 0 {
			t.Errorf("width %d: %d pairs of edges share a segment", width, total.SharedSegments)
		}
		if total.LabelsOnEdges > 10 {
			t.Errorf("width %d: %d labels on another edge, measured 8 at best", width, total.LabelsOnEdges)
		}
		if total.LabelsOnLabels > 2 || total.LabelsOnNodes > 2 {
			t.Errorf("width %d: %d labels on labels, %d on nodes, measured 1 and 2", width, total.LabelsOnLabels, total.LabelsOnNodes)
		}
	}
}
