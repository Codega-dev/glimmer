package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestTree_OnAddColumn_FiresFromHeaderClick(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 100}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	called := 0
	tt.SubscribeAddColumn(func() { called++ })
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	r := tt.addColumnRect()
	t.Logf("addColumnRect = %+v, bounds = %+v, headerH = %d", r, tt.Bounds(), tt.headerH())
	if r.IsEmpty() {
		t.Fatalf("addColumnRect should be non-empty when OnAddColumn is set and Tree is laid out")
	}
	pt := render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pt})
	if called != 1 {
		t.Errorf("OnAddColumn calls: want 1, got %d "+
			"(click at %+v inside addColumnRect %+v did not fire)", called, pt, r)
	}
}

func TestTree_AddColumnRect_StaysOnRightEdge(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Sizing: ColumnContent, MinWidth: 64},
	})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SubscribeAddColumn(func() {})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 200})

	r := tt.addColumnRect()
	want := tt.Bounds().Right() - r.W
	t.Logf("addColumnRect=%+v bounds.Right=%d", r, tt.Bounds().Right())
	if r.X != want {
		t.Errorf("addColumnRect.X = %d, want %d (right edge minus affordance width)", r.X, want)
	}
}
