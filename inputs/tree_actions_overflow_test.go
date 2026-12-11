package inputs

import (
	"strconv"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// actionLabels are the three action columns every test below folds.
var actionLabels = []string{"Edit", "Approve", "Delete"}

// actionsTree builds a Table with two data columns and three action columns
// (CellType "action"), each cell a Button that fires RowAction for its column —
// the shape garnish's action columns take. mode is the overflow policy.
func actionsTree(t *testing.T, mode ActionsOverflowMode, rows int) *Tree {
	t.Helper()
	cellTemplateTheme(t)
	tt := NewTree("tt")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	cols := []TreeColumn{{Title: "Name", Field: "name"}, {Title: "State", Field: "state"}}
	for _, l := range actionLabels {
		cols = append(cols, TreeColumn{Title: l, CellType: "action", Sizing: ColumnFixed, Width: 90})
	}
	tt.SetColumns(cols)
	tt.Designer.CellFromType = func(n *TreeNode, col int, typeName string) core.Widget {
		b := NewButton(tt.cellID(n, col), actionLabels[col-2])
		b.SubscribeClicked(func() { tt.FireRowAction(col, n) })
		return b
	}
	items := make([]Row, rows)
	for i := range items {
		name := "row" + strconv.Itoa(i)
		items[i] = Row{Key: RowKey(name), Label: name, Texts: []string{name, "open"}, Record: map[string]any{"name": name, "state": "open"}}
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.SetActionsOverflow(mode)
	tt.Refresh()
	return tt
}

func layoutAt(tt *Tree, w int) {
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: w, H: 240})
	tt.Layout(tt.Bounds())
}

func sumInts(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

// Three action columns fold into one kebab column when the grid is too narrow
// for them beside the data columns, and unfold again when it widens — the same
// Tree, re-decided on each Layout.
func TestActionsOverflow_NarrowFoldsAndUnfolds(t *testing.T) {
	tt := actionsTree(t, ActionsOverflowNarrow, 3)
	node := func() *TreeNode { return tt.VisibleNodes()[0] }

	layoutAt(tt, 900)
	if tt.ActionsFolded() {
		t.Fatal("a wide grid folded its actions; they fit and must stay buttons")
	}
	for col := 2; col <= 4; col++ {
		if _, ok := tt.cellFor(node(), col).(*Button); !ok || tt.cellFor(node(), col).(*Button).Text != actionLabels[col-2] {
			t.Fatalf("unfolded col %d cell = %T, want its own %q button", col, tt.cellFor(node(), col), actionLabels[col-2])
		}
	}
	wide := tt.columnWidths()
	t.Logf("unfolded widths at 900: %v", wide)

	layoutAt(tt, 200)
	if !tt.ActionsFolded() {
		t.Fatal("a 200px grid kept three action buttons; it should fold them into a kebab")
	}
	narrow := tt.columnWidths()
	t.Logf("folded widths at 200: %v", narrow)
	if narrow[2] != 0 || narrow[3] != 0 {
		t.Errorf("collapsed action columns kept width %d, %d; want 0", narrow[2], narrow[3])
	}
	if narrow[4] <= 0 {
		t.Errorf("the kebab column has width %d, want a visible slot", narrow[4])
	}
	if sumInts(narrow) >= sumInts(wide) {
		t.Errorf("folding did not narrow the grid: folded %d >= unfolded %d", sumInts(narrow), sumInts(wide))
	}
	if tt.cellFor(node(), 2) != nil || tt.cellFor(node(), 3) != nil {
		t.Error("a collapsed action column still hands out a cell")
	}
	kebab, ok := tt.cellFor(node(), 4).(*Button)
	if !ok {
		t.Fatalf("the host column cell = %T, want the kebab *Button", tt.cellFor(node(), 4))
	}
	if kebab.Text == "Delete" {
		t.Error("the host column still shows the Delete button instead of the kebab")
	}
	if b := kebab.Bounds(); b.W <= 0 || b.H <= 0 || b.Right() > tt.Bounds().Right() {
		t.Errorf("kebab bounds %+v are empty or outside the tree %+v", b, tt.Bounds())
	}
	testutil.AssertBoundsContainment(t, tt)

	layoutAt(tt, 900)
	testutil.AssertBoundsContainment(t, tt)
	if tt.ActionsFolded() {
		t.Error("widening the grid did not unfold the actions")
	}
	if got := tt.columnWidths(); sumInts(got) != sumInts(wide) {
		t.Errorf("unfolded widths %v differ from the original %v", got, wide)
	}
	if b, ok := tt.cellFor(node(), 4).(*Button); !ok || b.Text != "Delete" {
		t.Errorf("after unfolding, col 4 = %T, want the Delete button back", tt.cellFor(node(), 4))
	}
}

// Between "the actions fit" and "the data columns fit": folding hands the freed
// width back to the data columns, so the folded grid fills what it was granted
// instead of leaving a hole where the buttons were.
func TestActionsOverflow_FoldedGridFillsTheGrant(t *testing.T) {
	tt := actionsTree(t, ActionsOverflowNarrow, 2)
	layoutAt(tt, 320)
	if !tt.ActionsFolded() {
		t.Fatal("premise: three 90px actions do not fit beside two data columns in 320px")
	}
	if got := sumInts(tt.columnWidths()); got != 320 {
		t.Errorf("folded widths sum to %d, want the full 320px grant", got)
	}
}

// The menu lists the row's actions by label and picking one publishes the very
// RowAction{Col} the unfolded button would have.
func TestActionsOverflow_MenuFiresTheRightCol(t *testing.T) {
	tt := actionsTree(t, ActionsOverflowAlways, 2)
	layoutAt(tt, 900)
	if !tt.ActionsFolded() {
		t.Fatal("ActionsOverflowAlways did not fold at 900px")
	}
	var got []RowActionEvent
	tt.SubscribeRowAction(func(ev RowActionEvent) { got = append(got, ev) })

	node := tt.VisibleNodes()[1]
	kebab := tt.cellFor(node, 4).(*Button)
	kebab.TriggerClick()

	menu := tt.ActionsMenu()
	if menu == nil {
		t.Fatal("pressing the kebab built no menu")
	}
	if len(menu.Items) != 3 {
		t.Fatalf("menu has %d items, want 3", len(menu.Items))
	}
	for i, want := range actionLabels {
		if menu.Items[i].Label != want {
			t.Errorf("item %d label = %q, want %q", i, menu.Items[i].Label, want)
		}
	}

	menu.Items[1].OnClick() // "Approve" is the column at index 3
	if len(got) != 1 {
		t.Fatalf("picking an item published %d RowActions, want 1", len(got))
	}
	if got[0].Col != 3 || got[0].Row.Node != node {
		t.Errorf("RowAction = {col:%d node:%v}, want {col:3 node:%v}", got[0].Col, got[0].Row.Node, node)
	}
	if tt.ActionRowKey() != string(tt.RowKeyOf(node)) {
		t.Errorf("ActionRowKey = %q, want the picked row %q", tt.ActionRowKey(), tt.RowKeyOf(node))
	}
}

// ActionsOverflowNever never folds, whatever the width, and ActionsOverflowAlways folds
// whatever the width: the two bounds the narrow mode sits between.
func TestActionsOverflow_NeverAndAlways(t *testing.T) {
	never := actionsTree(t, ActionsOverflowNever, 1)
	layoutAt(never, 150)
	if never.ActionsFolded() {
		t.Error("ActionsOverflowNever folded the actions at 150px")
	}
	always := actionsTree(t, ActionsOverflowAlways, 1)
	layoutAt(always, 2000)
	if !always.ActionsFolded() {
		t.Error("ActionsOverflowAlways left the actions unfolded at 2000px")
	}
	// A Tree with no action columns has nothing to fold in any mode.
	plain := NewTree("plain")
	plain.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}})
	plain.SetActionsOverflow(ActionsOverflowAlways)
	layoutAt(plain, 100)
	if plain.ActionsFolded() {
		t.Error("a Tree without action columns reported ActionsFolded")
	}
}

// A content-sized parent must be able to unfold: Measure reports the width the
// Tree wants unfolded, folded or not, so the grant that follows can exceed it.
func TestActionsOverflow_MeasureReportsUnfoldedWidth(t *testing.T) {
	tt := actionsTree(t, ActionsOverflowNarrow, 2)
	layoutAt(tt, 900)
	before := tt.Measure(render.Constraints{MaxW: 4000, MaxH: 4000})
	layoutAt(tt, 200)
	if !tt.ActionsFolded() {
		t.Fatal("premise: the grid should be folded at 200px")
	}
	after := tt.Measure(render.Constraints{MaxW: 4000, MaxH: 4000})
	if after.W != before.W {
		t.Errorf("Measure reported %d while folded but %d unfolded; a folded Tree must still ask for its unfolded width", after.W, before.W)
	}
}

// Folded, the collapsed columns' real cells must not be reachable by the
// dispatcher (stale bounds would steal clicks), and each kebab must be.
func TestActionsOverflow_ChildrenExposeOnlyTheKebabs(t *testing.T) {
	tt := actionsTree(t, ActionsOverflowAlways, 3)
	layoutAt(tt, 400)
	kebabs, buttons := 0, 0
	for _, c := range tt.Children() {
		b, ok := c.(*Button)
		if !ok {
			continue
		}
		buttons++
		switch b.Text {
		case "Edit", "Approve", "Delete":
			t.Errorf("folded Tree still exposes the %q action button", b.Text)
		case "":
			kebabs++
		}
	}
	if kebabs != 3 {
		t.Errorf("Children exposes %d kebabs, want one per row (3); %d buttons total", kebabs, buttons)
	}
}

// A row with nothing to offer shows no kebab: a ⋮ that opens an empty menu is a
// dead control.
func TestActionsOverflow_NoActionsNoKebab(t *testing.T) {
	tt := actionsTree(t, ActionsOverflowAlways, 2)
	layoutAt(tt, 400)
	dead := tt.VisibleNodes()[0]
	for col := 2; col <= 4; col++ {
		tt.realCellFor(dead, col).(*Button).Enabled = false
	}
	if tt.cellFor(dead, 4) != nil {
		t.Error("a row whose every action is disabled still draws a kebab")
	}
	if tt.cellFor(tt.VisibleNodes()[1], 4) == nil {
		t.Error("a row with live actions lost its kebab")
	}
	// A disabled button is left out of the menu rather than listed greyed.
	tt.realCellFor(dead, 3).(*Button).Enabled = true
	acts := tt.rowActions(dead)
	if len(acts) != 1 || acts[0].col != 3 {
		t.Errorf("rowActions = %+v, want only the enabled Approve (col 3)", acts)
	}
}

// Pressing the kebab with the pointer reaches the button (it owns its cell
// click, so the row is not selected) and builds the menu.
func TestActionsOverflow_KebabClickOpensMenuWithoutSelecting(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()

	tt := actionsTree(t, ActionsOverflowAlways, 2)
	layoutAt(tt, 400)
	kebab := tt.cellFor(tt.VisibleNodes()[0], 4).(*Button)
	bb := kebab.Bounds()
	d.SimulateClick(tt, core.MouseButtonLeft, render.ScreenPoint{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2}, core.Modifiers(0), time.Now())

	if tt.ActionsMenu() == nil {
		t.Fatal("clicking the kebab did not build the actions menu")
	}
	if tt.SelectionCount() != 0 {
		t.Errorf("the kebab click selected %d rows, want 0", tt.SelectionCount())
	}
}

// Folded or not, the Tree paints: the kebab column lays down ink on every row.
func TestActionsOverflow_FoldedTreeDraws(t *testing.T) {
	tt := actionsTree(t, ActionsOverflowAlways, 2)
	layoutAt(tt, 400)
	surf := canvas.NewCPUSurface(400, 240)
	tt.Draw(surf)
	for i, n := range tt.VisibleNodes() {
		r := tt.cellFor(n, 4).Bounds()
		if !surfaceHasInk(surf, r) {
			t.Errorf("row %d: nothing painted where the kebab sits (%+v)", i, r)
		}
	}
}

// surfaceHasInk reports whether r holds any pixel that differs from its own
// top-left corner — i.e. something was painted over the row's plain background.
func surfaceHasInk(s *canvas.CPUSurface, r render.Rect) bool {
	img := s.Image()
	bg := img.RGBAAt(r.X, r.Y)
	for y := r.Y; y < r.Bottom(); y++ {
		for x := r.X; x < r.Right(); x++ {
			if img.RGBAAt(x, y) != bg {
				return true
			}
		}
	}
	return false
}

// The inspector reaches the mode through the catalog, as an enum with its
// options, and the dense variant pins it.
func TestActionsOverflow_CatalogFieldAndVariant(t *testing.T) {
	w, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("Tree is not registered")
	}
	spec, ok := w.LookupField("ActionsOverflow")
	if !ok {
		t.Fatal("Tree has no ActionsOverflow field; the designer cannot choose the overflow mode")
	}
	if g := w.Group("ActionsOverflow"); g != "Features" {
		t.Errorf("ActionsOverflow selects behaviour, not paint — want group Features, got %q", g)
	}
	if len(spec.Options) != 3 {
		t.Errorf("ActionsOverflow offers %d options, want Never / Narrow / Always", len(spec.Options))
	}
	tt := NewTree("t")
	spec.Set(tt, ActionsOverflowNarrow)
	if spec.Get(tt) != ActionsOverflowNarrow || tt.ActionsOverflow != ActionsOverflowNarrow {
		t.Errorf("Set/Get round trip failed: %v", spec.Get(tt))
	}

	v, ok := catalog.LookupVariant("Tree", "Table Compact Actions")
	if !ok {
		t.Fatal(`built-in variant "Table Compact Actions" is not registered`)
	}
	if !v.BuiltIn {
		t.Error("Table Compact Actions should be a built-in variant")
	}
	fields, _ := catalog.InspectorFields("Tree", "Table Compact Actions")
	shown := false
	for _, f := range fields {
		if f == "ActionsOverflow" {
			shown = true
		}
	}
	if !shown {
		t.Errorf("the variant must surface ActionsOverflow in the inspector: %v", fields)
	}
	fresh := NewTable("v")
	if err := catalog.ApplyVariant(fresh, "Tree", "Table Compact Actions"); err != nil {
		t.Fatalf("ApplyVariant: %v", err)
	}
	if fresh.ActionsOverflow != ActionsOverflowAlways {
		t.Errorf("the variant left ActionsOverflow at %v, want ActionsOverflowAlways", fresh.ActionsOverflow)
	}
	// Every other built-in leaves the default untouched.
	for _, other := range catalog.VariantsFor("Tree") {
		if other.Name == "Table Compact Actions" {
			continue
		}
		for _, ov := range other.FieldOverrides {
			if ov.Field == "ActionsOverflow" {
				t.Errorf("variant %q pins ActionsOverflow; only Table Compact Actions may", other.Name)
			}
		}
	}
}
