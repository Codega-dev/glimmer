package graphs

import "testing"

// TestEdgeLabelsVisible pins the hover-only contract: default draws
// everything; opted in, only the hovered edge keeps its text.
func TestEdgeLabelsVisible(t *testing.T) {
	g := NewGraph("g")
	if !g.edgeLabelsVisible(false) || !g.edgeLabelsVisible(true) {
		t.Error("default graph should draw all edge labels")
	}
	g.EdgeLabelsOnHover = true
	if g.edgeLabelsVisible(false) {
		t.Error("hover-only graph should hide non-hovered edge labels")
	}
	if !g.edgeLabelsVisible(true) {
		t.Error("hover-only graph should draw the hovered edge label")
	}
}
