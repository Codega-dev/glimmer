package graphs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// edgeTextLabelBox returns the screen rect in which drawEdge*Label paints
// text whose anchor x and baseline y are given.
func edgeTextLabelBox(anchorX, baselineY int, text string) image.Rectangle {
	w := render.MeasureUITextWidth(text)
	x := anchorX - w/2
	return image.Rect(x-1, baselineY-14, x+w+1, baselineY+4)
}

func changedPixels(a, b *image.RGBA, r image.Rectangle) int {
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

// TestEdgeLabelsFollowSelectionWithoutHover pins the touch fallback for
// EdgeLabelsOnHover: when hover is unavailable, selecting a node draws the
// labels of every edge touching it, while an unrelated edge keeps its labels
// hidden.
func TestEdgeLabelsFollowSelectionWithoutHover(t *testing.T) {
	prevHover := core.HoverReporter
	core.HoverReporter = func() bool { return false }
	t.Cleanup(func() { core.HoverReporter = prevHover })

	prevTheme := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prevTheme) })

	g := graphs.NewGraph("g")
	g.EdgeLabelsOnHover = true
	for _, n := range []*graphs.GraphNode{
		{NodeID: "a", X: 20, Y: 40, W: 40, H: 40},
		{NodeID: "b", X: 260, Y: 40, W: 40, H: 40},
		{NodeID: "c", X: 20, Y: 200, W: 40, H: 40},
		{NodeID: "d", X: 260, Y: 200, W: 40, H: 40},
	} {
		if err := g.AddNode(n); err != nil {
			t.Fatalf("AddNode(%s): %v", n.NodeID, err)
		}
	}
	if err := g.AddEdge(&graphs.GraphEdge{
		FromID: "a", ToID: "b", Style: graphs.EdgeStraight,
		Label: "ab", SourceLabel: "src", TargetLabel: "dst",
	}); err != nil {
		t.Fatalf("AddEdge(a-b): %v", err)
	}
	if err := g.AddEdge(&graphs.GraphEdge{
		FromID: "c", ToID: "d", Style: graphs.EdgeStraight,
		Label: "cd", SourceLabel: "csrc", TargetLabel: "cdst",
	}); err != nil {
		t.Fatalf("AddEdge(c-d): %v", err)
	}
	g.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 320})

	surfBefore := canvas.NewCPUSurface(400, 320)
	g.Draw(surfBefore)

	g.SetSelected("a", true)
	surfAfter := canvas.NewCPUSurface(400, 320)
	g.Draw(surfAfter)

	before, after := surfBefore.Image(), surfAfter.Image()

	// The straight horizontal a-b edge runs from x=60 to x=260 at y=60; c-d
	// runs similarly at y=220. Mid labels sit at the route midpoint with
	// baseline 4px above the line; end labels sit 14px inward and 8px below.
	selected := []image.Rectangle{
		edgeTextLabelBox(160, 56, "ab"),
		edgeTextLabelBox(74, 68, "src"),
		edgeTextLabelBox(246, 68, "dst"),
	}
	for _, box := range selected {
		if n := changedPixels(before, after, box); n == 0 {
			t.Errorf("selecting node a: no label ink appeared in %v", box)
		}
	}
	unrelated := []image.Rectangle{
		edgeTextLabelBox(160, 216, "cd"),
		edgeTextLabelBox(74, 228, "csrc"),
		edgeTextLabelBox(246, 228, "cdst"),
	}
	for _, box := range unrelated {
		if n := changedPixels(before, after, box); n != 0 {
			t.Errorf("unrelated edge label drew %d pixels in %v", n, box)
		}
	}
}
