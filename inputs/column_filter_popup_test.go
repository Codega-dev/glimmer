package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func layoutForFilter(tt *Tree) {
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 480, H: 300})
	tt.Refresh()
}

// setPopupExpr seeds the open filter popup's editor by parsing src and
// installing the node through the live SetNode path.
func setPopupExpr(t *testing.T, tt *Tree, p *columnFilterPopup, src string) {
	t.Helper()
	n, errs := predicate.ParseExpr(src, tt.ColumnSchema(p.col))
	if len(errs) > 0 {
		t.Fatalf("ParseExpr(%q) errs %v", src, errs)
	}
	p.editor.SetNode(n)
}

func TestColumnFilter_Matches_Contains(t *testing.T) {
	cases := []struct {
		cell, value string
		want        bool
	}{
		{"apple pie", "apple", true},
		{"Apple Pie", "apple", true},
		{"apple pie", "APPLE", true},
		{"banana", "apple", false},
		{"", "apple", false},
		{"apple", "", true},
		{"apple ", "apple", true},
		{"apple", " apple", true},
		{"apple", "apple ", true},
	}
	for _, c := range cases {
		f := ColumnFilter{Op: FilterContains, Value: c.value}
		got := f.matches(c.cell)
		if got != c.want {
			t.Errorf("Contains cell=%q value=%q: got %v; want %v", c.cell, c.value, got, c.want)
		}
	}
}

func TestColumnFilter_Matches_Equals(t *testing.T) {
	cases := []struct {
		cell, value string
		want        bool
	}{
		{"apple", "apple", true},
		{"Apple", "apple", true},
		{"apple", "Apple", true},
		{"apple", "banana", false},
		{"apple", "", true},
		{"apple", " apple ", true},
		{" apple ", "apple", true},
	}
	for _, c := range cases {
		f := ColumnFilter{Op: FilterEquals, Value: c.value}
		got := f.matches(c.cell)
		if got != c.want {
			t.Errorf("Equals cell=%q value=%q: got %v; want %v", c.cell, c.value, got, c.want)
		}
	}
}

func TestColumnFilter_Matches_StartsWith(t *testing.T) {
	cases := []struct {
		cell, value string
		want        bool
	}{
		{"apple", "app", true},
		{"Apple", "app", true},
		{"apple", "App", true},
		{"apple", "banana", false},
		{"apple", "", true},
		{"apple", " app", true},
		{" apple", "apple", true},
	}
	for _, c := range cases {
		f := ColumnFilter{Op: FilterStartsWith, Value: c.value}
		got := f.matches(c.cell)
		if got != c.want {
			t.Errorf("StartsWith cell=%q value=%q: got %v; want %v", c.cell, c.value, got, c.want)
		}
	}
}

func TestColumnFilter_Matches_GreaterThan(t *testing.T) {
	cases := []struct {
		cell, value string
		want        bool
	}{
		{"10", "5", true},
		{"5", "10", false},
		{"5", "5", false},
		{"abc", "5", false},
		{"10", "abc", false},
		{"10", "", true},
		{" 10 ", " 5 ", true},
	}
	for _, c := range cases {
		f := ColumnFilter{Op: FilterGreaterThan, Value: c.value}
		got := f.matches(c.cell)
		if got != c.want {
			t.Errorf("GreaterThan cell=%q value=%q: got %v; want %v", c.cell, c.value, got, c.want)
		}
	}
}

func TestColumnFilter_Matches_LessThan(t *testing.T) {
	cases := []struct {
		cell, value string
		want        bool
	}{
		{"5", "10", true},
		{"10", "5", false},
		{"5", "5", false},
		{"abc", "5", false},
		{"5", "", true},
		{" 3 ", " 5 ", true},
	}
	for _, c := range cases {
		f := ColumnFilter{Op: FilterLessThan, Value: c.value}
		got := f.matches(c.cell)
		if got != c.want {
			t.Errorf("LessThan cell=%q value=%q: got %v; want %v", c.cell, c.value, got, c.want)
		}
	}
}

func TestColumnFilter_Matches_ValueConsistency(t *testing.T) {
	cell := "apple"
	value := "apple "

	ops := []struct {
		op   FilterOp
		name string
	}{
		{FilterContains, "Contains"},
		{FilterEquals, "Equals"},
		{FilterStartsWith, "StartsWith"},
	}
	for _, tc := range ops {
		f := ColumnFilter{Op: tc.op, Value: value}
		if !f.matches(cell) {
			t.Errorf("%s(cell=%q, value=%q): got false; want true — filter value must be trimmed", tc.name, cell, value)
		}
	}
}

func TestPassesFilters_NoFilters(t *testing.T) {
	tt := NewTable("t")
	if !tt.passesFilters(&TreeNode{Label: "anything"}) {
		t.Error("no filters: want true")
	}
}

func TestPassesFilters_NilNode(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "x"})
	if !tt.passesFilters(nil) {
		t.Error("nil node: want true")
	}
}

func TestPassesFilters_And_AllMatch(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "B"})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "app"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "red"})
	n := &TreeNode{Label: "apple", Texts: []string{"", "red"}}
	if !tt.passesFilters(n) {
		t.Error("AND: both match → want true")
	}
}

func TestPassesFilters_And_OneMismatch(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "B"})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "app"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "blue"})
	n := &TreeNode{Label: "apple", Texts: []string{"", "red"}}
	if tt.passesFilters(n) {
		t.Error("AND: one misses → want false")
	}
}

func TestPassesFilters_Or_OnlyOneMatches(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "B"})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "app"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "blue"})
	tt.SetFilterLogic(FilterLogicOr)
	n := &TreeNode{Label: "apple", Texts: []string{"", "red"}}
	if !tt.passesFilters(n) {
		t.Error("OR: col-0 matches → want true even though col-1 misses")
	}
}

func TestPassesFilters_Or_NoneMatch(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "B"})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "xyz"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "xyz"})
	tt.SetFilterLogic(FilterLogicOr)
	n := &TreeNode{Label: "apple", Texts: []string{"", "red"}}
	if tt.passesFilters(n) {
		t.Error("OR: none match → want false")
	}
}

func TestSetColumnFilter_EmptyValueRemovesFilter(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "x"})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: ""})
	if len(tt.ColumnFilters()) != 0 {
		t.Errorf("empty value: want filter removed, got %v", tt.ColumnFilters())
	}
}

func TestSetColumnFilter_WhitespaceOnlyValueRemovesFilter(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "x"})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "   "})
	if len(tt.ColumnFilters()) != 0 {
		t.Errorf("whitespace-only value: want filter removed, got %v", tt.ColumnFilters())
	}
}

func TestClearColumnFilter_WhenNoFilter(t *testing.T) {
	tt := NewTable("t")
	tt.ClearColumnFilter(0)
	if len(tt.ColumnFilters()) != 0 {
		t.Errorf("want 0 filters, got %d", len(tt.ColumnFilters()))
	}
}

func TestClearColumnFilter_RemovesFilterAndUnhidesRows(t *testing.T) {
	tt := NewTable("t")
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "banana", Label: "banana"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "apple"})
	if n := len(tt.VisibleNodes()); n != 1 {
		t.Fatalf("pre: want 1 visible row, got %d", n)
	}
	tt.ClearColumnFilter(0)
	if len(tt.ColumnFilters()) != 0 {
		t.Errorf("after clear: want 0 filters, got %v", tt.ColumnFilters())
	}
	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("after clear: want 2 visible rows, got %d", n)
	}
}

func TestFilterPopup_Clear_ClosesPopupAndRemovesFilter(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "banana", Label: "banana"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "apple"})
	if n := len(tt.VisibleNodes()); n != 1 {
		t.Fatalf("pre: want 1 visible after filter, got %d", n)
	}

	tt.openFilterPopup(0)
	if tt.filterPopup == nil {
		t.Fatal("openFilterPopup: popup should be non-nil")
	}
	p := tt.filterPopup

	p.clear()

	if tt.filterPopup != nil {
		t.Error("after clear(): popup should be closed")
	}
	if len(tt.ColumnFilters()) != 0 {
		t.Errorf("after clear(): want 0 filters, got %v", tt.ColumnFilters())
	}
	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("after clear(): want 2 visible rows, got %d", n)
	}
}

func TestFilterPopup_Clear_WhenNoActiveFilter_ClosesPopup(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	p := tt.filterPopup
	setPopupExpr(t, tt, p, "Name:foo")
	p.clear()

	if tt.filterPopup != nil {
		t.Error("after clear() with no prior filter: popup should still be closed")
	}
}

func TestFilterPopup_Apply_SetsFilterAndClosesPopup(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "banana", Label: "banana"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	p := tt.filterPopup
	setPopupExpr(t, tt, p, "Name:apple")
	p.apply()

	if tt.filterPopup != nil {
		t.Error("after apply(): popup should be closed")
	}
	if n := len(tt.ColumnFilters()); n != 1 {
		t.Errorf("after apply(): want 1 filter, got %d", n)
	}
	if n := len(tt.VisibleNodes()); n != 1 {
		t.Errorf("after apply(): want 1 visible row ('apple'), got %d", n)
	}
}

func TestFilterPopup_Apply_EmptyValueClearsFilter(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "banana", Label: "banana"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "apple"})
	tt.openFilterPopup(0)
	p := tt.filterPopup
	ruleEditorCombos(p.editor)[2].ClearSelection()
	p.apply()

	if len(tt.ColumnFilters()) != 0 {
		t.Errorf("apply with empty value: want filter removed, got %v", tt.ColumnFilters())
	}
	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("apply with empty value: want 2 visible rows, got %d", n)
	}
}

// TestFilterPopup_Apply_TypedValueCommits: typing into the suggestion combo
// without picking, then hitting Apply, stores the typed text — the funnel
// flushes pending trigger text before reading the editor, like the bar panel.
func TestFilterPopup_Apply_TypedValueCommits(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption {
		return []ComboOption{{Value: "apple", Label: "apple"}, {Value: "apricot", Label: "apricot"}}
	}
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	p := tt.filterPopup
	cbs := ruleEditorCombos(p.editor)
	var val *ComboBox
	for _, cb := range cbs {
		if !cb.Multiple {
			val = cb
		}
	}
	if val == nil {
		t.Fatal("no value combo in funnel editor")
	}
	val.Trigger().SetText("apricot")
	p.apply()
	if f, ok := tt.ColumnFilters()[0]; !ok || f.Value != "apricot" {
		t.Errorf("after apply: want filter value apricot, got %v", tt.ColumnFilters())
	}
}

func TestFilterPopup_PreFillsFromExistingFilter(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}})

	layoutForFilter(tt)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "app"})
	tt.openFilterPopup(0)
	e := tt.filterPopup.editor

	if got := e.Node(); got.Op != "starts_with" || got.Ref != "Name" {
		t.Errorf("seed = %+v, want {starts_with Name}", got)
	} else if v, _ := got.Val.(string); v != "app" {
		t.Errorf("seed value = %v, want app", got.Val)
	}
}

func TestFilterPopup_OpenCloseCycle(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	if tt.filterPopup == nil {
		t.Fatal("first open: popup should be non-nil")
	}
	tt.closeFilterPopup()
	if tt.filterPopup != nil {
		t.Fatal("after close: popup should be nil")
	}
	tt.openFilterPopup(0)
	if tt.filterPopup == nil {
		t.Fatal("second open: popup should be non-nil")
	}
}

func TestFilterPopup_LogicRow_OrderedBelowInputs(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.AddColumn(TreeColumn{Title: "B"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple", Texts: []string{"", "red"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "red"})
	tt.openFilterPopup(0)
	p := tt.filterPopup

	children := p.Children()
	if len(children) != 5 {
		t.Fatalf("want 5 children (caption, logicGroup, editor, div, btnRow), got %d", len(children))
	}
	if lbl, ok := children[0].(*Label); !ok || lbl.Text != "Combine with other filters" {
		t.Errorf("children[0] should be the combine caption, got %T", children[0])
	}
	if _, ok := children[1].(*ButtonGroup); !ok {
		t.Errorf("children[1] should be the logic group, got %T", children[1])
	}
	if _, ok := children[2].(*RuleEditor); !ok {
		t.Errorf("children[2] should be the editor, got %T", children[2])
	}
	if _, ok := children[3].(*Separator); !ok {
		t.Errorf("children[3] should be the divider, got %T", children[3])
	}
}

func TestFilterPopup_LogicRow_ShownWhenOtherFilterActive(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.AddColumn(TreeColumn{Title: "B"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple", Texts: []string{"", "red"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "red"})
	tt.openFilterPopup(0)
	p := tt.filterPopup

	if n := len(p.Children()); n != 5 {
		t.Errorf("popup children with logic row: want 5, got %d", n)
	}
}

func TestFilterPopup_LogicRow_HiddenWhenNoOtherFilter(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	p := tt.filterPopup

	if n := len(p.Children()); n != 3 {
		t.Errorf("popup children without logic row: want 3, got %d", n)
	}
}

// popupHasLoadNote reports whether any Label under the popup captions the
// "filtered after loading" cost, wherever it sits in the popup's stack.
func popupHasLoadNote(p *columnFilterPopup) bool {
	found := false
	var walk func(ws []core.Widget)
	walk = func(ws []core.Widget) {
		for _, w := range ws {
			if found {
				return
			}
			if lbl, ok := w.(*Label); ok && lbl.Text == "filtered after loading" {
				found = true
				return
			}
			walk(w.Children())
		}
	}
	walk(p.Children())
	return found
}

// TestFilterPopup_NoLoadNoteForSliceSource pins the load-note cliff: a popup
// over complete local data never captions "filtered after loading", while
// the same rule over a source that cannot apply it does.
func TestFilterPopup_NoLoadNoteForSliceSource(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "banana", Label: "banana"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "apple"})
	tt.openFilterPopup(0)
	if tt.filterPopup == nil {
		t.Fatal("openFilterPopup: popup should be non-nil")
	}
	if popupHasLoadNote(tt.filterPopup) {
		t.Error("SliceSource popup: want no 'filtered after loading' caption")
	}
	tt.closeFilterPopup()

	pt := NewTable("p")
	pt.ShowFilter = true
	pt.SetSource(&pagedRows{rows: []Row{{Key: "apple", Label: "apple"}, {Key: "banana", Label: "banana"}}, cols: []TreeColumn{{Title: "Name"}}})
	layoutForFilter(pt)

	pt.SetColumnRule(0, predicate.Node{Op: predicate.OpContains, Ref: "Name", Val: "apple"})
	pt.openFilterPopup(0)
	if pt.filterPopup == nil {
		t.Fatal("openFilterPopup over paged source: popup should be non-nil")
	}
	if !popupHasLoadNote(pt.filterPopup) {
		t.Error("paged source popup: want the 'filtered after loading' caption")
	}
	pt.closeFilterPopup()
}

// filterLogicSpy counts SetFilterLogic calls while delegating to the Tree,
// so the logic-row test pins exactly-once delivery per click.
type filterLogicSpy struct {
	*Tree
	logicCalls int
}

func (s *filterLogicSpy) SetFilterLogic(l FilterLogic) {
	s.logicCalls++
	s.Tree.SetFilterLogic(l)
}

// TestColumnFilterLogicIsSegmented pins the one-segmented-control contract
// for the AND / OR row: it is one Small Segmented group (no Filled-variant
// Button in the row), it reflects FilterLogicOf() at open, and clicking OR
// calls SetFilterLogic(FilterLogicOr) once.
func TestColumnFilterLogicIsSegmented(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"", "Paid"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "Paid"})
	spy := &filterLogicSpy{Tree: tt}
	p := newColumnFilterPopup("p-logic", spy, 0, func() {})

	var grp *ButtonGroup
	for _, ch := range p.Children() {
		if g, ok := ch.(*ButtonGroup); ok && strings.HasSuffix(g.ID(), "-logic") {
			grp = g
			break
		}
	}
	if grp == nil {
		t.Fatal("logic row: no -logic ButtonGroup in the popup")
	}
	if grp.Look != ButtonGroupSegmented {
		t.Errorf("logic group Look = %v, want Segmented", grp.Look)
	}
	if grp.Size() != theme.ButtonSizeSmall {
		t.Errorf("logic group Size = %v, want Small", grp.Size())
	}
	if grp.Len() != 2 {
		t.Fatalf("logic group members = %d, want 2 (AND and OR)", grp.Len())
	}
	for i := 0; i < 2; i++ {
		if got := grp.Button(i).Variant; got == theme.ButtonFilled {
			t.Errorf("member %d variant = ButtonFilled, want no filled primary in the logic row", i)
			break
		}
	}
	if spy.Tree.FilterLogicOf() != FilterLogicAnd {
		t.Fatalf("precondition: FilterLogicOf = %v, want And", spy.Tree.FilterLogicOf())
	}
	if grp.Active() != 0 {
		t.Fatalf("logic group Active() = %d at open, want 0 (reflects And)", grp.Active())
	}

	grp.Button(1).TriggerClick()
	if spy.logicCalls != 1 {
		t.Errorf("clicking OR called SetFilterLogic %d times, want once", spy.logicCalls)
	}
	if spy.Tree.FilterLogicOf() != FilterLogicOr {
		t.Errorf("after OR click: FilterLogicOf = %v, want Or", spy.Tree.FilterLogicOf())
	}
	if grp.Active() != 1 {
		t.Errorf("after OR click: Active() = %d, want 1", grp.Active())
	}
}

// TestFilterPopup_LogicIsSegmentedAndFirst pins the combining control: with
// another column filtered the popup leads with the caption and one segmented
// ButtonGroup (AND/OR, never a second filled primary), and picking OR flips
// the target's logic and survives a reopen.
func TestFilterPopup_LogicIsSegmentedAndFirst(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"", "Paid"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "Paid"})
	tt.openFilterPopup(0)
	p := tt.filterPopup

	children := p.Children()
	if len(children) != 5 {
		t.Fatalf("want 5 children (caption, logicGroup, editor, div, btnRow), got %d", len(children))
	}
	lbl, ok := children[0].(*Label)
	if !ok {
		t.Fatalf("children[0] should be the combine caption, got %T", children[0])
	}
	if lbl.Text != "Combine with other filters" {
		t.Errorf("caption = %q, want %q", lbl.Text, "Combine with other filters")
	}
	grp, ok := children[1].(*ButtonGroup)
	if !ok {
		t.Fatalf("children[1] should be the logic ButtonGroup, got %T", children[1])
	}
	if !strings.HasSuffix(grp.ID(), "-logic") {
		t.Errorf("logic group id = %q, want suffix -logic", grp.ID())
	}
	if grp.Len() != 2 {
		t.Fatalf("logic group members = %d, want 2 (AND and OR)", grp.Len())
	}
	if got := grp.Button(0).Text; got != "AND" {
		t.Errorf("member 0 = %q, want AND", got)
	}
	if got := grp.Button(1).Text; got != "OR" {
		t.Errorf("member 1 = %q, want OR", got)
	}
	for i := 0; i < 2; i++ {
		if got := grp.Button(i).Variant; got == theme.ButtonFilled {
			t.Errorf("member %d variant = ButtonFilled, want no filled primary in the logic group", i)
		}
	}
	if grp.Active() != 0 {
		t.Errorf("Active() = %d, want 0 (AND) for a fresh AND target", grp.Active())
	}

	grp.Button(1).TriggerClick()
	if tt.FilterLogicOf() != FilterLogicOr {
		t.Errorf("after OR click: FilterLogicOf = %v, want FilterLogicOr", tt.FilterLogicOf())
	}
	if grp.Active() != 1 {
		t.Errorf("after OR click: Active() = %d, want 1", grp.Active())
	}

	tt.openFilterPopup(0)
	reopened, ok := tt.filterPopup.Children()[1].(*ButtonGroup)
	if !ok {
		t.Fatalf("reopened children[1] should be the logic ButtonGroup, got %T", tt.filterPopup.Children()[1])
	}
	if reopened.Active() != 1 {
		t.Errorf("reopened Active() = %d, want 1 (OR persists)", reopened.Active())
	}
	tt.closeFilterPopup()
}

func TestFilter_VisibleNodesReflectsFilter(t *testing.T) {
	tt := NewTable("t")
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple"}, Row{Key: "apricot", Label: "apricot"}, Row{Key: "banana", Label: "banana"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "ap"})
	nodes := tt.VisibleNodes()
	if len(nodes) != 2 {
		t.Fatalf("StartsWith 'ap': want 2 visible rows, got %d", len(nodes))
	}
	for _, n := range nodes {
		if n.Label != "apple" && n.Label != "apricot" {
			t.Errorf("unexpected row: %q", n.Label)
		}
	}
}

func TestFilter_MultiColumn_And(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Color"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple", Texts: []string{"", "red"}}, Row{Key: "banana", Label: "banana", Texts: []string{"", "yellow"}}, Row{Key: "cherry", Label: "cherry", Texts: []string{"", "red"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "a"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "red"})

	if n := len(tt.VisibleNodes()); n != 1 {
		t.Errorf("AND: want 1 visible row (apple), got %d", n)
	} else if tt.VisibleNodes()[0].Label != "apple" {
		t.Errorf("AND: visible row should be 'apple', got %q", tt.VisibleNodes()[0].Label)
	}
}

func TestFilter_MultiColumn_Or(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Color"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple", Texts: []string{"", "red"}}, Row{Key: "banana", Label: "banana", Texts: []string{"", "yellow"}}, Row{Key: "cherry", Label: "cherry", Texts: []string{"", "red"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "a"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "red"})
	tt.SetFilterLogic(FilterLogicOr)

	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("OR: want 2 visible rows (apple, cherry), got %d", n)
	}
}

func TestFilter_ClearOneOfTwoFilters(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Color"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "apple", Label: "apple", Texts: []string{"", "red"}}, Row{Key: "banana", Label: "banana", Texts: []string{"", "yellow"}}, Row{Key: "cherry", Label: "cherry", Texts: []string{"", "red"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "a"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "red"})
	if n := len(tt.VisibleNodes()); n != 1 {
		t.Fatalf("pre: want 1 visible row, got %d", n)
	}

	tt.ClearColumnFilter(0)

	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("after clearing col-0 filter: want 2 visible rows, got %d", n)
	}
}

func TestFilter_NumberColumn_GreaterThan(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Size", CellType: "number"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"", "10"}}, Row{Key: "b", Label: "b", Texts: []string{"", "5"}}, Row{Key: "c", Label: "c", Texts: []string{"", "20"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterGreaterThan, Value: "9"})
	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("GreaterThan 9: want 2 visible rows (10, 20), got %d", n)
	}
}

func TestFilter_NumberColumn_LessThan(t *testing.T) {
	tt := NewTable("t")
	tt.AddColumn(TreeColumn{Title: "Size", CellType: "number"})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"", "10"}}, Row{Key: "b", Label: "b", Texts: []string{"", "5"}}, Row{Key: "c", Label: "c", Texts: []string{"", "20"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterLessThan, Value: "9"})
	if n := len(tt.VisibleNodes()); n != 1 {
		t.Errorf("LessThan 9: want 1 visible row (5), got %d", n)
	}
}
