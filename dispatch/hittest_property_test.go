package dispatch

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestHitTest_PropertyOnLaidOutTree runs the HitTest invariant — any non-nil
// result and all its ancestors contain the query point — over randomly
// generated, fully-laid-out widget trees. This catches cases where a widget's
// bounds extend past its parent after a layout pass (the root cause of the
// scrolled-content HitTest regression).
func TestHitTest_PropertyOnLaidOutTree(t *testing.T) {
	for seed := 0; seed < 500; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		root := buildRandomLaidOutTree(r, "root", render.Rect{X: 0, Y: 0, W: 400, H: 300})
		points := samplePoints(r, root.Bounds(), 40)

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			testutil.AssertHitTestProperty(t, root, points, HitTest)
		})
	}
}

// buildRandomLaidOutTree creates a container with 1–5 leaf children laid out
// by a randomly-chosen VerticalLayout or HorizontalLayout. Bounds are set by
// a real Layout call so the tree reflects a realistic post-layout state.
func buildRandomLaidOutTree(r *rand.Rand, id string, area render.Rect) *testutil.FakeContainer {
	n := r.Intn(5) + 1
	leaves := make([]core.Widget, n)
	for i := range leaves {
		leaf := testutil.NewFakeLeaf(fmt.Sprintf("%s_c%d", id, i), r.Intn(150)+20, r.Intn(80)+15)
		if r.Intn(2) == 0 {
			leaf.SetStretch(r.Intn(3), r.Intn(3))
		}
		leaves[i] = leaf
	}
	root := testutil.NewFakeContainer(id, leaves...)
	root.SetBounds(area)

	if r.Intn(2) == 0 {
		layout.NewVerticalLayout(r.Intn(8)).Arrange(root.Children(), area)
	} else {
		layout.NewHorizontalLayout(r.Intn(8)).Arrange(root.Children(), area)
	}
	return root
}

// samplePoints generates n points spread across and around the given rect.
func samplePoints(r *rand.Rand, area render.Rect, n int) []render.Point {
	pts := make([]render.Point, n)
	for i := range pts {
		switch r.Intn(4) {
		case 0: // inside
			pts[i] = render.Point{X: area.X + r.Intn(area.W+1), Y: area.Y + r.Intn(area.H+1)}
		case 1: // outside left
			pts[i] = render.Point{X: area.X - r.Intn(50) - 1, Y: area.Y + r.Intn(area.H+1)}
		case 2: // outside right
			pts[i] = render.Point{X: area.Right() + r.Intn(50), Y: area.Y + r.Intn(area.H+1)}
		case 3: // far outside
			pts[i] = render.Point{X: -r.Intn(100), Y: -r.Intn(100)}
		}
	}
	return pts
}
