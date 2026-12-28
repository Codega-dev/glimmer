package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// With CaretFolds a folder's name opens it and never folds it, and its caret
// folds it without selecting it. Without, a click on the name does both.
func TestCaretFolds(t *testing.T) {
	const variant = "test: only the caret folds"
	catalog.RegisterVariant(catalog.Variant{
		Base: "FileExplorer", Name: variant,
		FieldOverrides: []catalog.FieldOverride{{Field: "CaretFolds", Value: true}},
	})
	t.Cleanup(func() { catalog.UnregisterVariant("FileExplorer", variant) })
	fe, _ := newExplorerOnTempTree(t)
	fe.Layout(fe.Bounds())
	sub := fe.VisibleNodes()[1]
	row := fe.CellRect(1, 0)
	at := func(dx int) *core.MouseEvent {
		return &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: row.X + dx, Y: row.Y + row.H/2}}
	}
	caret := -1
	for dx := range row.W {
		if fe.CaretAt(at(dx).Pos) == sub {
			caret = dx + 1
			break
		}
	}
	if caret < 0 {
		t.Fatal("the folder has no caret")
	}
	name := caret + 60
	press := func(dx int) {
		fe.handleMouseDown(at(dx))
		fe.Layout(fe.Bounds())
	}

	press(name)
	was := sub.Expanded
	if press(name); sub.Expanded == was {
		t.Error("by default a click on the name does not fold")
	}
	if err := catalog.ApplyVariant(fe, "FileExplorer", variant); err != nil {
		t.Fatal(err)
	}
	fe.ClearSelection()
	was = sub.Expanded
	if press(caret); sub.Expanded == was || fe.IsSelected(sub) {
		t.Errorf("the caret: expanded %v -> %v, selected %v", was, sub.Expanded, fe.IsSelected(sub))
	}
	for i := range 2 {
		if press(name); !sub.Expanded || !fe.IsSelected(sub) {
			t.Errorf("click %d on the name: expanded %v, selected %v, want both", i+1, sub.Expanded, fe.IsSelected(sub))
		}
	}
	if fe.OnDoubleClick(at(name)); !sub.Expanded {
		t.Error("a double click on the name folds the folder")
	}
}
