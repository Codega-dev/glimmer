package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTreeSeparatorRowHeightIsOwnPadding: a separator row's height is
// 2*Space(SeparatorPadV)+1 whatever the row height, RowPadV or
// RowHeightFn say, and the row after it starts directly below it.
func TestTreeSeparatorRowHeightIsOwnPadding(t *testing.T) {
	tt := NewTree("sep-h")
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "a", Label: "a"},
		{Key: "sep", Separator: true},
		{Key: "b", Label: "b"},
	}, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
	tt.RowPadV = 6
	tt.RowHeightFn = func(*TreeNode) int { return 80 }
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 600})

	want := 2*theme.Active().Tokens.Space(float64(theme.GapUnitDefault)) + 1
	if got := tt.rowHOf(1); got != want {
		t.Fatalf("separator row height = %d, want 2*Space(SeparatorPadV)+1 = %d", got, want)
	}
	if tt.SeparatorPadV != theme.GapUnitDefault {
		t.Fatalf("SeparatorPadV = %d, want theme.GapUnitDefault %d", tt.SeparatorPadV, theme.GapUnitDefault)
	}
	tt.ensureRowYs()
	if got := tt.rowYOf(2) - tt.rowYOf(1); got != want {
		t.Fatalf("row after separator starts %d below it, want %d", got, want)
	}
}
