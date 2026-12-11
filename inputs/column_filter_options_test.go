package inputs

import (
	"strconv"
	"testing"
)

func TestNoFilterColumn_SuppressesAffordance(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Template"}, {Title: "Title"}})
	tt.SetColumnNoFilter(0, true)

	if tt.ColumnFilterable(0) {
		t.Error("locked column 0 should not be filterable")
	}
	if !tt.ColumnFilterable(1) {
		t.Error("column 1 should remain filterable")
	}

	cols := tt.FilterableColumns()
	if len(cols) != 1 || cols[0].Index != 1 {
		t.Errorf("FilterableColumns = %+v, want only column 1", cols)
	}

}

// selectRuleOp commits the editor's operator picker to the entry reading
// label. The editor rebuilds on the switch, so callers re-resolve combos
// afterwards.
func selectRuleOp(e *RuleEditor, label string) {
	cbs := ruleEditorCombos(e)
	if len(cbs) < 2 {
		return
	}
	for i, opt := range cbs[1].Options() {
		if opt == label {
			cbs[1].commitIndex(i)
			return
		}
	}
}

// sameLabels reports whether got matches want exactly, in order.
func sameLabels(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func hasColumnMenuFilterItem(tt *Tree, col int) bool {
	for _, it := range tt.buildColumnMenuItems(col) {
		if it.Label == "Filter…" {
			return true
		}
	}
	return false
}

func TestColumnMenu_HasNoFilterItem(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.ShowSort = true
	tt.SetColumns([]TreeColumn{{Title: "Title"}})

	if !tt.ColumnFilterable(0) {
		t.Fatal("premise: the column should be filterable")
	}
	if hasColumnMenuFilterItem(tt, 0) {
		t.Error("the column ⋮ menu still offers Filter… — filtering belongs to the FilterBar")
	}
}

func TestColumnMenu_FilterAloneDoesNotSummonTheMenu(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Title"}})

	if got := tt.buildColumnMenuItems(0); len(got) != 0 {
		t.Fatalf("premise: ShowFilter alone should contribute no menu items, got %d", len(got))
	}
	if tt.hasColumnMenu() {
		t.Error(`ShowFilter alone still shows the "⋮" button, which would open an empty menu`)
	}

	tt.ShowSort = true
	if !tt.hasColumnMenu() {
		t.Error("ShowSort should still summon the column menu")
	}
}

func TestFilterPopup_Options_EnumEditor(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Role"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "admin", Label: "admin"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Designer.ColumnFilterOptionsFor = func(col int) []ComboOption {
		if col != 0 {
			return nil
		}
		return []ComboOption{{Value: "r1", Label: "admin"}, {Value: "r2", Label: "viewer"}}
	}
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	e := tt.filterPopup.editor
	cbs := ruleEditorCombos(e)
	if len(cbs) != 3 {
		t.Fatalf("enum leaf wants field/op/value combos, got %d", len(cbs))
	}
	if got := cbs[1].Options(); !sameLabels(got, []string{"is", "is not", "is any of", "is none of", "is not set", "is set"}) {
		t.Errorf("enum ops = %v, want the choice set", got)
	}
	if got := cbs[2].Options(); len(got) != 2 || got[0] != "admin" || got[1] != "viewer" {
		t.Errorf("combo labels = %v, want [admin viewer]", got)
	}
	if got := e.Node(); got.Op != "eq" || got.Ref != "Role" {
		t.Errorf("fresh enum leaf = %+v, want {eq Role}", got)
	}
}

func TestFilterPopup_Options_ApplyUsesMachineValue(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Role"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "admin", Label: "admin"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption {
		return []ComboOption{{Value: "r1", Label: "admin"}, {Value: "r2", Label: "viewer"}}
	}
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	p := tt.filterPopup
	ruleEditorCombos(p.editor)[2].commitIndex(1)
	p.apply()

	f, ok := tt.ColumnFilters()[0]
	if !ok || f.Value != "r2" {
		t.Errorf("filter = %+v, want value r2 (machine value)", f)
	}
	if f.Op != FilterEquals {
		t.Errorf("filter op = %d, want FilterEquals", f.Op)
	}
}

func TestFilterPopup_Options_PrefillByValue(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Role"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "admin", Label: "admin"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption {
		return []ComboOption{{Value: "r1", Label: "admin"}, {Value: "r2", Label: "viewer"}}
	}
	layoutForFilter(tt)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "r2"})
	tt.openFilterPopup(0)
	if got := tt.filterPopup.editor.Node(); got.Ref != "Role" {
		t.Errorf("combo prefill ref = %q, want Role", got.Ref)
	} else if v, _ := got.Val.(string); v != "r2" {
		t.Errorf("combo prefill value = %v, want r2", got.Val)
	}
}

func TestFilterPopup_NoOptions_UsesLoadedValues(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	items := make([]Row, 0, 3)
	for i, s := range []string{"open", "closed", "open"} {
		items = append(items, Row{Key: RowKey("r" + strconv.Itoa(i)), Label: s})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	p := tt.filterPopup
	cbs := ruleEditorCombos(p.editor)
	if len(cbs) != 3 {
		t.Fatal("unbound table should offer the distinct loaded values as a dropdown")
	}
	if got := cbs[2].Options(); len(got) != 2 || got[0] != "closed" || got[1] != "open" {
		t.Errorf("loaded options = %v, want sorted distinct [closed open]", got)
	}
	cbs[2].commitIndex(1)
	p.apply()
	if n := len(tt.VisibleNodes()); n != 2 {
		t.Errorf("picking 'open' + Apply should leave 2 visible rows, got %d", n)
	}
}

func TestDistinctColumnValues(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	items := make([]Row, 0, 5)
	for i, s := range []string{"banana", "apple", "apple", "", "cherry"} {
		items = append(items, Row{Key: RowKey("r" + strconv.Itoa(i)), Label: s})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	got := tt.distinctColumnValues(0, 10)
	want := []string{"apple", "banana", "cherry"}
	if len(got) != len(want) {
		t.Fatalf("distinct = %v, want %v", got, want)
	}
	for i, w := range want {
		if got[i].Value != w || got[i].Label != w {
			t.Errorf("distinct[%d] = %+v, want %q", i, got[i], w)
		}
	}
	if over := tt.distinctColumnValues(0, 2); over != nil {
		t.Errorf("3 distinct values over a cap of 2 should return nil, got %v", over)
	}
}

func TestFilterPopup_BoundTable_NoLoadedDropdown(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "open", Label: "open"}, Row{Key: "closed", Label: "closed"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	layoutForFilter(tt)
	tt.source = &SliceSource[string]{}

	tt.openFilterPopup(0)
	e := tt.filterPopup.editor
	if len(ruleEditorCombos(e)) != 2 || len(ruleEditorTexts(e)) == 0 {
		t.Error("a bound table should fall back to free text, not a loaded-values dropdown")
	}
}

func TestFilterPopup_HostOptionsBeatLoadedValues(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Role"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "admin", Label: "admin"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption {
		return []ComboOption{{Value: "r1", Label: "Administrator"}}
	}
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	e := tt.filterPopup.editor
	cbs := ruleEditorCombos(e)
	if len(cbs) != 3 {
		t.Fatal("host options should produce a combo")
	}
	if got := cbs[2].Options(); len(got) != 1 || got[0] != "Administrator" {
		t.Errorf("host options should win, got %v", got)
	}
}
