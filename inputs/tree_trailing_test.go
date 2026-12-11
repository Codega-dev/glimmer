package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
)

func multiDelTree(t *testing.T, n int) (*Tree, []*TreeNode) {
	t.Helper()
	tt, kids := delTree(t, n)
	tt.Selection = SelectionMulti
	return tt, kids
}

func TestTree_TrailingGroup_AddOnlyHidesDelete(t *testing.T) {
	gridTheme(t)
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SubscribeAddRow(func() {})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "One", Label: "One"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if !tt.trailingAddBtn.Base().IsVisible() {
		t.Error("Add row must show with a designer-add subscriber")
	}
	if tt.trailingDelBtn.Base().IsVisible() {
		t.Error("bulk Delete must hide on a non-deletable tree")
	}
}

func TestTree_TrailingGroup_BulkDeleteEndToEnd(t *testing.T) {
	gridTheme(t)
	tt, kids := multiDelTree(t, 5)
	tt.Select(kids[1])
	tt.Select(kids[3])
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	if !tt.trailingDelBtn.Base().IsVisible() {
		t.Fatal("bulk Delete must show with 2 rows selected on a deletable multi tree")
	}
	if got, want := tt.trailingDelBtn.Text, "Delete (2)"; got != want {
		t.Errorf("Delete label = %q, want %q (the live count)", got, want)
	}

	tt.trailingDelBtn.TriggerClick()
	tt.Layout(tt.Bounds())

	var got []string
	for _, n := range tt.VisibleNodes() {
		got = append(got, n.Label)
	}
	want := []string{"row0", "row2", "row4"}
	if len(got) != len(want) {
		t.Fatalf("rows after bulk delete = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rows after bulk delete = %v, want %v", got, want)
		}
	}

	if got, want := tt.trailingDelBtn.Text, "Delete (1)"; got != want {
		t.Errorf("Delete label after re-seat = %q, want %q", got, want)
	}

	tt.ClearSelection()
	tt.Layout(tt.Bounds())
	if tt.trailingDelBtn.Base().IsVisible() {
		t.Error("bulk Delete must hide once the selection is resolved")
	}
	if tt.topBandH() != 0 {
		t.Errorf("topBandH = %d after the bar emptied, want 0", tt.topBandH())
	}
}

func TestTree_TrailingGroup_DeleteHiddenSingleSelect(t *testing.T) {
	gridTheme(t)
	tt, kids := delTree(t, 3)
	tt.Selection = SelectionSingle
	tt.Select(kids[0])
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	tt.trailingGroupFor()

	if tt.trailingDelBtn.Base().IsVisible() {
		t.Error("bulk Delete must hide on a single-select tree")
	}
}

func TestTree_SelectionCountChangedFollowsSelection(t *testing.T) {
	gridTheme(t)
	tt, kids := multiDelTree(t, 3)

	var got []int
	tt.SubscribeSelectionCountChanged(func(n int) { got = append(got, n) })
	tt.Select(kids[0])
	tt.Select(kids[1])
	tt.Deselect(kids[0])
	tt.ClearSelection()

	want := []int{1, 2, 1, 0}
	if len(got) != len(want) {
		t.Fatalf("count fires = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("count fires = %v, want %v", got, want)
		}
	}
}

func TestTree_BulkCatalogSurface(t *testing.T) {
	tree, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("Tree not registered")
	}
	hasMethod := false
	for _, m := range tree.Methods {
		if m.Name == "DeleteSelected" && len(m.ParamTypes) == 0 {
			hasMethod = true
		}
	}
	if !hasMethod {
		t.Error("Tree exposes no nullary DeleteSelected method")
	}
	hasSignal := false
	for _, s := range tree.Signals {
		if s.Name == "SelectionCountChanged" {
			hasSignal = true
		}
	}
	if !hasSignal {
		t.Error("Tree exposes no SelectionCountChanged signal")
	}
	hasOutput := false
	for _, o := range tree.Outputs {
		if o.Field == "selectedCount" && o.Accessor == "SelectionCount" &&
			o.Subscribe == "SubscribeSelectionCountChanged" {
			hasOutput = true
		}
	}
	if !hasOutput {
		t.Error("Tree exposes no selectedCount output")
	}

	bg, ok := catalog.Get("ButtonGroup")
	if !ok {
		t.Fatal("ButtonGroup not registered")
	}
	hasAction := false
	for _, s := range bg.Signals {
		if s.Name == "ActionPressed" {
			hasAction = true
		}
	}
	if !hasAction {
		t.Error("ButtonGroup exposes no ActionPressed signal")
	}
	if _, ok := bg.LookupField("CollapseToMenu"); !ok {
		t.Error("ButtonGroup exposes no CollapseToMenu feature")
	}
}
