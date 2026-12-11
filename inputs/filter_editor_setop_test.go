package inputs

import "testing"

var setOps = []FilterOp{FilterEquals, FilterIsOneOf, FilterIsNotOneOf}
var statusOpts = []ComboOption{
	{Value: "s1", Label: "Paid"},
	{Value: "s2", Label: "Pending"},
	{Value: "s3", Label: "Refunded"},
}

func opIndexOf(e *FilterEditor, op FilterOp) int { return opIndex(e.ops, op) }

func selectOp(e *FilterEditor, op FilterOp) {
	e.opPick.SelectedIndex = opIndexOf(e, op)
	e.syncValueField()
}

func TestFilterEditor_SetOp_SwapsValueField(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{})
	if e.valSet == nil {
		t.Fatal("a column offering set operators needs a multi-select value field")
	}
	if !e.valSet.Multiple {
		t.Error("the set value field must be multi-select")
	}
	if e.valSet.Base().IsVisible() || !e.valBox.Base().IsVisible() {
		t.Error("with 'is' selected the scalar field shows and the set field hides")
	}

	selectOp(e, FilterIsOneOf)
	if !e.valSet.Base().IsVisible() || e.valBox.Base().IsVisible() {
		t.Error("with 'is one of' selected the set field shows and the scalar field hides")
	}
}

func TestFilterEditor_SetOp_FilterCarriesMachineValues(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{})
	selectOp(e, FilterIsNotOneOf)
	e.valSet.SetValues([]string{"s1", "s3"})

	f := e.Filter()
	if f.Op != FilterIsNotOneOf {
		t.Errorf("op = %d, want FilterIsNotOneOf", f.Op)
	}
	if len(f.Values) != 2 || f.Values[0] != "s1" || f.Values[1] != "s3" {
		t.Errorf("Values = %v, want [s1 s3] (machine values)", f.Values)
	}
	if f.Value != "" {
		t.Errorf("a set filter should leave Value empty, got %q", f.Value)
	}
}

func TestFilterEditor_SetOp_PrefillFromExistingFilter(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts,
		ColumnFilter{Op: FilterIsOneOf, Values: []string{"s2", "s3"}})
	if got := e.selectedOp(); got != FilterIsOneOf {
		t.Errorf("seeded op = %d, want FilterIsOneOf", got)
	}
	if got := e.valSet.Values(); len(got) != 2 || got[0] != "s2" {
		t.Errorf("prefilled values = %v, want [s2 s3]", got)
	}
	if !e.valSet.Base().IsVisible() {
		t.Error("an editor seeded with a set filter should open on the set field")
	}
}

func TestFilterEditor_SetOp_CarriesValueAcross(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{Op: FilterEquals, Value: "s2"})
	selectOp(e, FilterIsOneOf)
	if got := e.Filter().Values; len(got) != 1 || got[0] != "s2" {
		t.Errorf("after 'is' → 'is one of', Values = %v, want [s2]", got)
	}

	e2 := NewFilterEditor("e2", setOps, statusOpts, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s3"}})
	selectOp(e2, FilterEquals)
	if got := e2.Filter().Value; got != "s3" {
		t.Errorf("after 'is one of' → 'is', Value = %q, want s3", got)
	}
}

func TestFilterEditor_SetOp_KeepsSetAcrossSetOps(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts,
		ColumnFilter{Op: FilterIsOneOf, Values: []string{"s1", "s2"}})
	selectOp(e, FilterIsNotOneOf)
	if got := e.Filter().Values; len(got) != 2 {
		t.Errorf("flipping between set operators dropped the list: %v", got)
	}
}

func TestFilterEditor_SetOp_NoOptionsAcceptsTypedValues(t *testing.T) {
	ops := FilterOpsFor(FilterKindText)
	e := NewFilterEditor("e", ops, nil, ColumnFilter{})
	if e.valSet == nil {
		t.Fatal("a text column offering set operators still needs the set field")
	}
	if !e.valSet.freeSolo {
		t.Error("with no options the set field must accept typed values (free solo)")
	}
	selectOp(e, FilterIsOneOf)
	e.valSet.addValue("draft")
	e.valSet.addValue("archived")
	if got := e.Filter().Values; len(got) != 2 || got[0] != "draft" {
		t.Errorf("typed values = %v, want [draft archived]", got)
	}
	if e.valEd.Base().IsVisible() {
		t.Error("the free-text scalar field should hide behind the set field")
	}
}

func TestFilterEditor_NumberColumn_HasNoSetField(t *testing.T) {
	e := NewFilterEditor("e", FilterOpsFor(FilterKindNumber), nil, ColumnFilter{})
	if e.valSet != nil {
		t.Error("a number column offers no set operator and needs no set field")
	}
	if !e.valEd.Base().IsVisible() {
		t.Error("the scalar field stays visible when there is no set field")
	}
}

func TestFilterPopup_SetOp_ApplyStoresValues(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "Paid", Label: "Paid"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption { return statusOpts }
	layoutForFilter(tt)

	tt.openFilterPopup(0)
	e := tt.filterPopup.editor
	selectRuleOp(e, "is any of")
	cbs := ruleEditorCombos(e)
	cbs[2].addValue("s1")
	cbs[2].addValue("s2")
	tt.filterPopup.apply()

	f, ok := tt.ColumnFilters()[0]
	if !ok {
		t.Fatal("apply should store the set filter")
	}
	if f.Op != FilterIsOneOf || len(f.Values) != 2 {
		t.Errorf("stored filter = %+v, want IsOneOf over 2 values", f)
	}
}

func TestFilterBar_ChipPhrasing_SetOps(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption { return statusOpts }
	b := NewFilterBar("bar", tt)

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s1", "s2"}})
	if got := b.chipLabel(0, tt.ColumnFilters()[0]); got != "Status is one of Paid, Pending" {
		t.Errorf("chip = %q, want \"Status is one of Paid, Pending\"", got)
	}
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsNotOneOf, Values: []string{"s3"}})
	if got := b.chipLabel(0, tt.ColumnFilters()[0]); got != "Status is not one of Refunded" {
		t.Errorf("chip = %q, want \"Status is not one of Refunded\"", got)
	}
}

func TestFilterBar_ChipPhrasing_LongSetTruncates(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	b := NewFilterBar("bar", tt)

	f := ColumnFilter{Op: FilterIsOneOf, Values: []string{"a", "b", "c", "d", "e"}}
	if got := b.chipLabel(0, f); got != "Status is one of a, b, c +2" {
		t.Errorf("chip = %q, want \"Status is one of a, b, c +2\"", got)
	}
}
