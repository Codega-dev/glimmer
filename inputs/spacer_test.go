package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// TestSpacer_AdaptsToParentLayout verifies a single Spacer claims leftover space
// along its parent layout's main axis: horizontal in a row, vertical in a column,
// and both when the parent isn't a directional layout.
func TestSpacer_AdaptsToParentLayout(t *testing.T) {
	row := core.NewBaseWidget("row")
	row.SetLayout(layout.NewHorizontalLayout(0))
	hsp := NewSpacer("hsp")
	row.AddChild(hsp)
	hsp.Measure(render.Constraints{})
	if hsp.Hints.StretchH != 1 || hsp.Hints.StretchV != 0 {
		t.Errorf("HorizontalLayout parent: stretch = (%d,%d), want (1,0)", hsp.Hints.StretchH, hsp.Hints.StretchV)
	}

	col := core.NewBaseWidget("col")
	col.SetLayout(layout.NewVerticalLayout(0))
	vsp := NewSpacer("vsp")
	col.AddChild(vsp)
	vsp.Measure(render.Constraints{})
	if vsp.Hints.StretchH != 0 || vsp.Hints.StretchV != 1 {
		t.Errorf("VerticalLayout parent: stretch = (%d,%d), want (0,1)", vsp.Hints.StretchH, vsp.Hints.StretchV)
	}

	orphan := NewSpacer("orphan")
	orphan.Measure(render.Constraints{})
	if orphan.Hints.StretchH != 1 || orphan.Hints.StretchV != 1 {
		t.Errorf("no parent: stretch = (%d,%d), want (1,1)", orphan.Hints.StretchH, orphan.Hints.StretchV)
	}

	// Re-parenting into a different layout re-adapts on the next Measure.
	col.AddChild(hsp)
	hsp.Measure(render.Constraints{})
	if hsp.Hints.StretchH != 0 || hsp.Hints.StretchV != 1 {
		t.Errorf("after re-parent into column: stretch = (%d,%d), want (0,1)", hsp.Hints.StretchH, hsp.Hints.StretchV)
	}
}

// TestSpacer_AdaptsThroughPassThroughWrapper reproduces the garnish designer
// case: every authored widget is reparented into a per-widget wrapper node that
// exposes no layout engine of its own, so the spacer's immediate Parent() is the
// wrapper, not the column the user dropped it into. The spacer must still see the
// column's VerticalLayout (one level up) and orient its spring vertically.
func TestSpacer_AdaptsThroughPassThroughWrapper(t *testing.T) {
	col := core.NewBaseWidget("col")
	col.SetLayout(layout.NewVerticalLayout(0))

	wrapper := core.NewBaseWidget("wrapper") // no SetLayout → LayoutEngine()==nil
	col.AddChild(wrapper)

	sp := NewSpacer("sp")
	wrapper.AddChild(sp)

	sp.Measure(render.Constraints{})
	if sp.Hints.StretchH != 0 || sp.Hints.StretchV != 1 {
		t.Errorf("spacer in column via pass-through wrapper: stretch = (%d,%d), want (0,1)", sp.Hints.StretchH, sp.Hints.StretchV)
	}

	// Same, but the column is horizontal → horizontal spring through the wrapper.
	row := core.NewBaseWidget("row")
	row.SetLayout(layout.NewHorizontalLayout(0))
	rwrap := core.NewBaseWidget("rwrap")
	row.AddChild(rwrap)
	rsp := NewSpacer("rsp")
	rwrap.AddChild(rsp)
	rsp.Measure(render.Constraints{})
	if rsp.Hints.StretchH != 1 || rsp.Hints.StretchV != 0 {
		t.Errorf("spacer in row via pass-through wrapper: stretch = (%d,%d), want (1,0)", rsp.Hints.StretchH, rsp.Hints.StretchV)
	}
}
