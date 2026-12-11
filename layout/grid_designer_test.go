package layout

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestGridLayout_LaysOutContainerChildren guards the designer path: a grid set
// on a container via SetLayout — children added through AddChild, never
// grid.Add — must still size to and arrange those children. Regression for the
// grid collapsing to nothing (an invisible thin strip) when the designer
// switches a populated container's layout to Grid.
func TestGridLayout_LaysOutContainerChildren(t *testing.T) {
	c := core.NewBaseWidget("grid")
	for i := 0; i < 4; i++ {
		c.AddChild(testutil.NewFakeLeaf(fmt.Sprintf("c%d", i), 40, 20))
	}
	c.SetLayout(NewGridLayout(2, 8, 8)) // 2 cols, 8px gaps → two rows of two

	got := c.Measure(render.Constraints{})
	if got.W == 0 || got.H == 0 {
		t.Fatalf("grid container measured to %+v — grid ignored its AddChild children", got)
	}
	if got.H < 40 {
		t.Errorf("grid container H=%d, want >=40 (two rows of 20); grid did not size to fit", got.H)
	}

	c.Layout(render.Rect{X: 0, Y: 0, W: got.W, H: got.H})
	pos := map[string]render.Rect{}
	for _, k := range c.Children() {
		pos[k.ID()] = k.Bounds()
	}
	if len(pos) != 4 {
		t.Fatalf("Children = %d, want 4", len(pos))
	}
	if pos["c0"].Y != pos["c1"].Y {
		t.Errorf("c0/c1 should share the first row: %+v vs %+v", pos["c0"], pos["c1"])
	}
	if pos["c1"].X <= pos["c0"].X {
		t.Errorf("c1 should sit in the right column: c0.X=%d c1.X=%d", pos["c0"].X, pos["c1"].X)
	}
	if pos["c2"].Y <= pos["c0"].Y {
		t.Errorf("c2 should wrap to the second row: c0.Y=%d c2.Y=%d", pos["c0"].Y, pos["c2"].Y)
	}
}

// TestGridLayout_LaysOutCellsAndChildrenTogether guards the mixed case: a grid
// that owns cells (Add/AddAt) hosted by a container that ALSO has children of
// its own — which is what a bound container is, since Container.SetSource
// stamps one template instance per row through AddChild. core.BaseWidget hands
// a layout only b.children, so a grid that stopped at its cells left every
// stamped row at zero bounds while Children() still reported it: drawn and
// hit-testable, but invisible and unclickable.
func TestGridLayout_LaysOutCellsAndChildrenTogether(t *testing.T) {
	c := core.NewBaseWidget("grid")
	g := NewGridLayout(2, 8, 8)
	c.SetLayout(g)
	g.Add(testutil.NewFakeLeaf("cell", 40, 20))
	for i := 0; i < 3; i++ {
		c.AddChild(testutil.NewFakeLeaf(fmt.Sprintf("row%d", i), 40, 20))
	}

	got := c.Measure(render.Constraints{})
	c.Layout(render.Rect{X: 0, Y: 0, W: got.W, H: got.H})

	pos := map[string]render.Rect{}
	for _, k := range c.Children() {
		pos[k.ID()] = k.Bounds()
	}
	for _, id := range []string{"cell", "row0", "row1", "row2"} {
		if pos[id].W == 0 || pos[id].H == 0 {
			t.Errorf("%s was never arranged: %+v", id, pos[id])
		}
	}
	// cell + row0 fill the first row; row1 + row2 the second.
	if pos["cell"].Y != pos["row0"].Y {
		t.Errorf("cell/row0 should share the first row: %+v vs %+v", pos["cell"], pos["row0"])
	}
	if pos["row0"].X <= pos["cell"].X {
		t.Errorf("row0 should sit right of the cell: %+v vs %+v", pos["cell"], pos["row0"])
	}
	if pos["row1"].Y <= pos["cell"].Y {
		t.Errorf("row1 should wrap to the second row: %+v vs %+v", pos["cell"], pos["row1"])
	}
	if got.H < 40 {
		t.Errorf("grid H=%d, want >=40 (two rows of 20) — it sized to the cell alone", got.H)
	}
}
