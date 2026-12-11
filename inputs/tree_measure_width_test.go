package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func measureWidthTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// measureWidthTable is a two-column table whose labels wrap at the stretch
// column's floor: the shape that over-reported before the first Layout.
func measureWidthTable(id string) *inputs.Tree {
	items := []string{"#10482  Northwind Ltd", "#10483  Northwind Ltd", "#10484  Northwind Ltd", "#10485  Northwind Ltd", "#10486  Northwind Ltd"}
	cols := []inputs.TreeColumn{
		{Title: "Order", Sizing: inputs.ColumnStretch, MinWidth: 72},
		{Title: "Total", Sizing: inputs.ColumnFixed, Width: 84},
	}
	tt := inputs.TableFromSlice(id, items, cols, func(s string) inputs.Row {
		return inputs.Row{Key: inputs.RowKey(s), Label: s, Texts: []string{s, "$10"}}
	})
	tt.HideRoot = true
	tt.FlatHeader = true
	tt.Frameless = true
	return tt
}

func laidOutMeasure(id string, layoutW, measureW int) (*inputs.Tree, int) {
	tt := measureWidthTable(id)
	tt.Layout(render.Rect{W: layoutW, H: 2000})
	return tt, tt.Measure(render.Constraints{MaxW: measureW}).H
}

func TestTableFirstMeasureMatchesLaidOut(t *testing.T) {
	measureWidthTheme(t)
	for _, w := range []int{372, 500, 1152} {
		fresh := measureWidthTable("fresh").Measure(render.Constraints{MaxW: w}).H
		_, laid := laidOutMeasure("laid", w, w)
		t.Logf("w=%d first=%d laidOut=%d", w, fresh, laid)
		if fresh != laid {
			t.Errorf("w=%d: first Measure H=%d, laid-out Measure H=%d", w, fresh, laid)
		}
	}
}

func TestTableMeasureFollowsConstraintWidth(t *testing.T) {
	measureWidthTheme(t)
	tt, h372 := laidOutMeasure("a", 372, 372)
	_, want150 := laidOutMeasure("b", 150, 150)
	cellBounds := func() []render.Rect {
		var out []render.Rect
		for _, c := range tt.Children() {
			out = append(out, c.Bounds())
		}
		return out
	}
	tt.Layout(render.Rect{W: 372, H: 2000})
	before := cellBounds()
	got150 := tt.Measure(render.Constraints{MaxW: 150}).H
	t.Logf("372=%d 150=%d", h372, got150)
	if got150 != want150 {
		t.Errorf("Measure at 150 after Layout 372 = %d, want %d", got150, want150)
	}
	if again := tt.Measure(render.Constraints{MaxW: 372}).H; again != h372 {
		t.Errorf("Measure at 372 again = %d, want %d", again, h372)
	}
	tt.Layout(render.Rect{W: 372, H: 2000})
	after := cellBounds()
	if len(before) != len(after) {
		t.Fatalf("cell count changed %d -> %d", len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Errorf("cell %d bounds %+v -> %+v after Measure", i, before[i], after[i])
		}
	}
}

func TestTableUnboundedMeasureUsesNaturalWidth(t *testing.T) {
	measureWidthTheme(t)
	fresh := measureWidthTable("fresh")
	size := fresh.Measure(render.Constraints{})
	tt := measureWidthTable("laid")
	tt.Layout(render.Rect{W: size.W, H: 2000})
	if got := tt.Measure(render.Constraints{}).H; got != size.H {
		t.Errorf("unbounded fresh H=%d, after Layout(natural %d) H=%d", size.H, size.W, got)
	}
}

func TestCardWrappedTableFirstMeasure(t *testing.T) {
	measureWidthTheme(t)
	build := func(id string) (*inputs.Card, *inputs.Tree) {
		c := inputs.NewCard(id)
		c.SetCardVariant(inputs.CardOutlined)
		c.SetHeadline("Orders")
		tt := measureWidthTable(id + "-t")
		c.AddChild(tt)
		return c, tt
	}
	fc, _ := build("fresh")
	first := fc.Measure(render.Constraints{MaxW: 372}).H
	lc, _ := build("laid")
	lc.Layout(render.Rect{W: 372, H: 2000})
	laid := lc.Measure(render.Constraints{MaxW: 372}).H
	t.Logf("card first=%d laidOut=%d", first, laid)
	if first != laid {
		t.Errorf("card first Measure H=%d, after Layout %d", first, laid)
	}
}
