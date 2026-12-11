package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestBulkEditPopoverSpacing pins the bulk-edit popover to the compact
// surface roles: 8px inset on each side (InsetUnitSm) and an 8px stack gap
// (GapUnitDefault) between field groups.
func TestBulkEditPopoverSpacing(t *testing.T) {
	f := newBulkFixture(t, "a", "b")
	f.owner[f.kids[1]] = "u2"
	f.moves["a"] = []ComboOption{{Value: "x", Label: "Verify"}}
	f.moves["b"] = []ComboOption{{Value: "y", Label: "Verify"}}
	f.selectAll()

	f.tt.openBulkEdit()
	p := f.tt.bulkEdit
	if p == nil {
		t.Fatal("the Edit action must open the panel")
	}
	tok := theme.Active().Tokens
	wantPad := tok.Space(theme.InsetUnitSm)
	if wantPad != 8 {
		t.Fatalf("test precondition: InsetUnitSm = %d, want 8 at base 4", wantPad)
	}
	st := p.Base().Style()
	if st == nil {
		t.Fatal("bulk-edit popup has no style")
	}
	if st.Padding.Left != wantPad || st.Padding.Right != wantPad || st.Padding.Top != wantPad || st.Padding.Bottom != wantPad {
		t.Errorf("bulk-edit padding = %+v, want 8 on each side", st.Padding)
	}
	vl, ok := p.Base().LayoutEngine().(*layout.VerticalLayout)
	if !ok {
		t.Fatalf("bulk-edit layout is %T, want *layout.VerticalLayout", p.Base().LayoutEngine())
	}
	wantGap := tok.Space(theme.GapUnitDefault)
	if vl.Spacing != wantGap {
		t.Errorf("bulk-edit stack gap = %d, want %d (GapUnitDefault)", vl.Spacing, wantGap)
	}

	// Measured distance between the two field groups, through layout.
	p.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	kids := p.Children()
	if len(kids) < 3 {
		t.Fatalf("bulk-edit children = %d, want at least title + 2 fields", len(kids))
	}
	// Children are title, one field per row, then the button row.
	first := kids[1].Bounds()
	second := kids[2].Bounds()
	if got := second.Y - (first.Y + first.H); got != wantGap {
		t.Errorf("field-group gap = %d, want %d", got, wantGap)
	}
}
