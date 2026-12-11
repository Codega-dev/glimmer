package dispatch

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestHitTest_RespectsParentBoundsBeforeRecursing exercises the package
// invariant: hitTest never returns a widget whose ancestor's bounds do not
// contain the point. The scenario mirrors the production bug — a child laid
// out at Y < parent.Y (as ScrollArea does when scrolled down). Reverting the
// "check parent bounds before recursing" guard in hitTest makes the
// non-nil-result-outside-container case fail.
func TestHitTest_RespectsParentBoundsBeforeRecursing(t *testing.T) {
	// Tree:
	//   container         bounds (0,   0,  100, 100)
	//     scrolledChild   bounds (0, -50,  100, 200)  -- extends above & below
	//       leaf          bounds (0, -30,  100,  10)  -- entirely above container
	scrolledChild := testutil.NewFakeLeaf("scrolled", 100, 200)
	scrolledChild.SetBounds(render.Rect{X: 0, Y: -50, W: 100, H: 200})

	leaf := testutil.NewFakeLeaf("leaf", 100, 10)
	leaf.SetBounds(render.Rect{X: 0, Y: -30, W: 100, H: 10})
	scrolledChild.AddChild(leaf)

	container := testutil.NewFakeContainer("container", scrolledChild)
	container.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	cases := []struct {
		name    string
		point   render.Point
		wantNil bool
		wantID  string
	}{
		// Inside container, inside scrolledChild, NOT inside leaf — hits the
		// scrolled content (which is the correct behavior — that's where the
		// click lands).
		{name: "inside-container-on-scrolled-content", point: render.Point{X: 50, Y: 50}, wantID: "scrolled"},
		// Outside container (Y=190), but scrolledChild's bounds do contain
		// (50, 190). The bug let hitTest descend into scrolledChild and
		// return it, which is wrong — the cursor is below the container
		// entirely. The guard makes this return nil.
		{name: "below-container", point: render.Point{X: 50, Y: 190}, wantNil: true},
		// Above container (Y=-10) — same shape as the scroll bug: leaf's
		// bounds are at Y=-30..-20, which DO contain the y=-25 ancestor
		// chain. But the container starts at Y=0, so this must be nil.
		{name: "above-container", point: render.Point{X: 50, Y: -25}, wantNil: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := HitTest(container, tc.point)
			if tc.wantNil {
				if got != nil {
					t.Fatalf("HitTest(%+v) = %q, want nil (point is outside container.Bounds)", tc.point, got.ID())
				}
				return
			}
			if got == nil {
				t.Fatalf("HitTest(%+v) = nil, want %q", tc.point, tc.wantID)
			}
			if got.ID() != tc.wantID {
				t.Fatalf("HitTest(%+v) = %q, want %q", tc.point, got.ID(), tc.wantID)
			}
		})
	}
}

// TestHitTest_PropertyAcrossPoints uses the testutil property assertion to
// verify the invariant in bulk: any non-nil hit-test result has bounds
// containing the point, and so does every ancestor up to the root.
func TestHitTest_PropertyAcrossPoints(t *testing.T) {
	leaf1 := testutil.NewFakeLeaf("a", 50, 50)
	leaf1.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})

	leaf2 := testutil.NewFakeLeaf("b", 50, 50)
	leaf2.SetBounds(render.Rect{X: 50, Y: 0, W: 50, H: 50})

	row := testutil.NewFakeContainer("row", leaf1, leaf2)
	row.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 50})

	scrolled := testutil.NewFakeLeaf("scrolled", 100, 200)
	scrolled.SetBounds(render.Rect{X: 0, Y: 60, W: 100, H: 200})

	root := testutil.NewFakeContainer("root", row, scrolled)
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	points := []render.Point{
		{X: 25, Y: 25},   // inside leaf1
		{X: 75, Y: 25},   // inside leaf2
		{X: 50, Y: 80},   // inside scrolled (and root)
		{X: 50, Y: 150},  // inside scrolled by Y, but outside root
		{X: -10, Y: 25},  // left of everything
		{X: 200, Y: 200}, // outside everything
	}
	testutil.AssertHitTestProperty(t, root, points, HitTest)
}
