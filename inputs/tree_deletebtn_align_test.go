package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestTree_DeleteBtnRepositionsOnHover guards against the alignment bug
// the user reported: hover-revealed "✕" buttons are per-node, and
// OnMouseMove updates hot + calls RepaintSelf (not Layout). Without
// repositioning on the hot transition the new row's button would draw
// at zero / stale bounds, putting the icon nowhere near the row.
func TestTree_DeleteBtnRepositionsOnHover(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "C"}})
	tt.Deletable = true
	ttKids := map[RowKey][]Row{"root": []Row{
		{Key: "A", Label: "A"},
		{Key: "B", Label: "B"},
	}}
	ttSrc := &SliceSource[Row]{Items: []Row{
		{Key: "root", Label: "root", HasKids: true},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}, Kids: func(r Row) []Row {
		return ttKids[r.Key]
	}}
	tt.SetSource(ttSrc)
	expandKey(t, tt, "root")
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	// Hover row A (visible index 1 — root is at 0).
	rowAY := tt.headerH() + tt.rowH() + tt.rowH()/2
	tt.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 200, Y: rowAY}})
	btnA := tt.deleteBtnFor(tt.visible[1])
	gotA := btnA.Bounds()
	if gotA.IsEmpty() {
		t.Fatalf("hover row A: delete button bounds empty (button never positioned)")
	}
	wantAY := tt.bodyTop() + 1*tt.rowH()
	if gotA.Y < wantAY || gotA.Y >= wantAY+tt.rowH() {
		t.Errorf("hover row A: button Y=%d, want inside [%d, %d) (row A midline)",
			gotA.Y, wantAY, wantAY+tt.rowH())
	}

	// Hover row B (visible index 2). OnMouseMove repositions the new
	// hot's button before the next paint.
	rowBY := tt.headerH() + 2*tt.rowH() + tt.rowH()/2
	tt.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 200, Y: rowBY}})
	btnB := tt.deleteBtnFor(tt.visible[2])
	gotB := btnB.Bounds()
	if gotB.IsEmpty() {
		t.Fatalf("hover row B: delete button bounds empty (button not repositioned on hot change)")
	}
	wantBY := tt.bodyTop() + 2*tt.rowH()
	if gotB.Y < wantBY || gotB.Y >= wantBY+tt.rowH() {
		t.Errorf("hover row B: button Y=%d, want inside [%d, %d) (row B midline)",
			gotB.Y, wantBY, wantBY+tt.rowH())
	}
	// Cross-check: row B button must not be at row A's Y — that's the
	// "stale bounds" failure mode the fix prevents.
	if gotB.Y == gotA.Y {
		t.Errorf("hover row B: button Y unchanged from row A (%d); stale bounds — repositioning missed", gotB.Y)
	}
}
