package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func clickOp(t *testing.T, e *FilterEditor, op FilterOp) {
	t.Helper()
	layoutEditor(e)
	idx := opIndex(e.ops, op)
	b := e.opPick.Bounds()
	for y := b.Y; y < b.Bottom(); y++ {
		if e.opPick.optionAt(b.X+2, y) == idx {
			e.opPick.OnMouseDown(&core.MouseEvent{
				Pos:    render.Point{X: b.X + 2, Y: y},
				Button: core.MouseButtonLeft,
			})
			if e.selectedOp() != op {
				t.Fatalf("clicking row %d selected op %d, want %d", idx, e.selectedOp(), op)
			}
			return
		}
	}
	t.Fatalf("no picker row found for operator %d", op)
}

func layoutEditor(e *FilterEditor) {
	w := 260
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: e.Measure(render.Constraints{MaxW: w}).H})
}

func setOptsTable(id string) *Tree {
	tt := NewTable(id)
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "Paid", Label: "Paid"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption { return statusOpts }
	return tt
}

func TestFilterEditor_SetOp_PickerLabelsMatchOps(t *testing.T) {
	ops := FilterOpsFor(FilterKindEnum)
	e := NewFilterEditor("e", ops, statusOpts, ColumnFilter{})
	got := e.opPick.Options
	want := []string{"Equals", "Not equals", "Is one of", "Is not one of"}
	if len(got) != len(want) {
		t.Fatalf("picker labels = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("label %d = %q, want %q", i, got[i], want[i])
		}
		e.opPick.SelectedIndex = i
		if e.selectedOp() != ops[i] {
			t.Errorf("label %q selects op %d, want %d", got[i], e.selectedOp(), ops[i])
		}
	}
}

func TestFilterEditor_SetOp_SoleOperatorHidesPicker(t *testing.T) {
	e := NewFilterEditor("e", []FilterOp{FilterIsOneOf}, statusOpts, ColumnFilter{})
	if e.opPick != nil {
		t.Error("a single-operator column should hide the picker")
	}
	if e.selectedOp() != FilterIsOneOf {
		t.Errorf("selectedOp = %d, want FilterIsOneOf", e.selectedOp())
	}
	if !e.valSet.Base().IsVisible() || e.valBox.Base().IsVisible() {
		t.Error("a sole set operator should open on the set field")
	}
	e.valSet.SetValues([]string{"s1"})
	if f := e.Filter(); f.Op != FilterIsOneOf || len(f.Values) != 1 {
		t.Errorf("Filter() = %+v, want IsOneOf over 1 value", f)
	}
}

func TestFilterEditor_StaleSetOpOnNumberColumn(t *testing.T) {
	e := NewFilterEditor("e", FilterOpsFor(FilterKindNumber), nil,
		ColumnFilter{Op: FilterIsOneOf, Values: []string{"1", "2"}})
	if got := e.selectedOp(); got != FilterEquals {
		t.Errorf("stale set op fell back to %d, want FilterEquals", got)
	}
	if e.valSet != nil {
		t.Error("a number column must not build a set field for a stale set operator")
	}
	if f := e.Filter(); f.Op.IsSet() || len(f.Values) != 0 {
		t.Errorf("Filter() = %+v, want a scalar filter", f)
	}
}

func TestFilterEditor_SetOp_SharesTheColumnOptions(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{})
	if got := e.valSet.Options(); len(got) != 3 || got[0] != "Paid" || got[2] != "Refunded" {
		t.Errorf("set field options = %v, want the column's three labels", got)
	}
	if len(e.valSet.Options()) != len(e.valBox.Options()) {
		t.Error("the two value fields should offer the same options")
	}
}

func TestFilterEditor_SetOp_SeedWithNoMembers(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{Op: FilterIsNotOneOf})
	if !e.valSet.Base().IsVisible() {
		t.Error("a set operator with no members should still open on the set field")
	}
	if f := e.Filter(); !f.empty() {
		t.Errorf("Filter() = %+v, want an empty (droppable) filter", f)
	}
}

func TestFilterEditor_SetOp_PreservesPickOrder(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{})
	selectOp(e, FilterIsOneOf)
	e.valSet.addValue("s3")
	e.valSet.addValue("s1")
	if got := e.Filter().Values; len(got) != 2 || got[0] != "s3" || got[1] != "s1" {
		t.Errorf("Values = %v, want [s3 s1] in pick order", got)
	}
}

func TestFilterEditor_SetOp_RepickRemovesMember(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{})
	selectOp(e, FilterIsOneOf)
	e.valSet.addValue("s1")
	e.valSet.addValue("s2")
	e.valSet.addValue("s1")
	if got := e.Filter().Values; len(got) != 1 || got[0] != "s2" {
		t.Errorf("Values = %v, want [s2] after re-picking s1", got)
	}
}

func TestFilterEditor_SetOp_FilterReturnsCopy(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s1"}})
	f := e.Filter()
	f.Values[0] = "mutated"
	if got := e.Filter().Values[0]; got != "s1" {
		t.Errorf("editor value = %q after mutating a returned filter, want s1", got)
	}
}

func TestFilterEditor_SetOp_ClickPublishesOperatorSwitch(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{})
	var last ColumnFilter
	calls := 0
	e.SubscribeChanged(func(f ColumnFilter) { last = f; calls++ })

	clickOp(t, e, FilterIsOneOf)

	if calls != 1 {
		t.Fatalf("subscriber called %d times, want 1", calls)
	}
	if last.Op != FilterIsOneOf {
		t.Errorf("published op = %d, want FilterIsOneOf", last.Op)
	}
}

func TestFilterEditor_SetOp_ClickSwapsVisibleField(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{})
	clickOp(t, e, FilterIsNotOneOf)
	if !e.valSet.Base().IsVisible() || e.valBox.Base().IsVisible() {
		t.Error("clicking 'is not one of' should reveal the set field and hide the scalar one")
	}
	clickOp(t, e, FilterEquals)
	if e.valSet.Base().IsVisible() || !e.valBox.Base().IsVisible() {
		t.Error("clicking back to 'is' should restore the scalar field")
	}
}

func TestFilterEditor_SetOp_ExactlyOneFieldVisibleThroughout(t *testing.T) {
	e := NewFilterEditor("e", FilterOpsFor(FilterKindText), statusOpts, ColumnFilter{})
	for _, op := range e.ops {
		clickOp(t, e, op)
		visible := 0
		if e.scalarWidget().Base().IsVisible() {
			visible++
		}
		if e.valSet.Base().IsVisible() {
			visible++
		}
		if visible != 1 {
			t.Errorf("op %q: %d value fields visible, want exactly 1", filterOpLabels[op], visible)
		}
	}
}

func TestFilterEditor_SetOp_PublishesOnPick(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{Op: FilterIsOneOf})
	var last ColumnFilter
	e.SubscribeChanged(func(f ColumnFilter) { last = f })

	e.valSet.addValue("s2")
	if last.Op != FilterIsOneOf || len(last.Values) != 1 || last.Values[0] != "s2" {
		t.Errorf("published filter = %+v, want IsOneOf over [s2]", last)
	}
}

func TestFilterEditor_SetOp_HiddenFieldCostsNoHeight(t *testing.T) {

	scalarOnly := NewFilterEditor("scalar", []FilterOp{FilterEquals}, statusOpts, ColumnFilter{})
	withSet := NewFilterEditor("withset", []FilterOp{FilterIsOneOf}, statusOpts, ColumnFilter{})

	cs := render.Constraints{MaxW: 240}
	if a, b := scalarOnly.Measure(cs).H, withSet.Measure(cs).H; a != b {
		t.Errorf("editor heights differ (%d vs %d) — the hidden value field is taking space", a, b)
	}
}

func TestFilterEditor_SetOp_HiddenFieldHasNoBounds(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{})
	e.Layout(render.Rect{X: 0, Y: 0, W: 240, H: e.Measure(render.Constraints{MaxW: 240}).H})
	if r := e.valSet.Bounds(); r.W != 0 || r.H != 0 {
		t.Errorf("hidden set field has bounds %+v, want zero size", r)
	}

	selectOp(e, FilterIsOneOf)
	e.Layout(render.Rect{X: 0, Y: 0, W: 240, H: e.Measure(render.Constraints{MaxW: 240}).H})
	if r := e.valBox.Bounds(); r.W != 0 || r.H != 0 {
		t.Errorf("hidden scalar field has bounds %+v, want zero size", r)
	}
	if r := e.valSet.Bounds(); r.W == 0 || r.H == 0 {
		t.Error("the visible set field should have been laid out")
	}
}

func TestFilterEditor_SetOp_BothFieldsAreChildren(t *testing.T) {
	e := NewFilterEditor("e", setOps, statusOpts, ColumnFilter{})
	var sawScalar, sawSet bool
	for _, c := range e.Children() {
		if c == core.Widget(e.valBox) {
			sawScalar = true
		}
		if c == core.Widget(e.valSet) {
			sawSet = true
		}
	}
	if !sawScalar || !sawSet {
		t.Errorf("children: scalar=%v set=%v, want both present", sawScalar, sawSet)
	}
}

func TestFilterPopup_SetOp_ApplyEmptySetClears(t *testing.T) {
	tt := setOptsTable("t")
	layoutForFilter(tt)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "s1"})

	tt.openFilterPopup(0)
	e := tt.filterPopup.editor
	selectRuleOp(e, "is any of")
	cbs := ruleEditorCombos(e)
	cbs[2].addValue("s1") // toggles the seeded member off
	tt.filterPopup.apply()

	if _, ok := tt.ColumnFilters()[0]; ok {
		t.Error("applying an empty set should clear the column's filter")
	}
}

func TestFilterPopup_SetOp_ClearRemovesFilter(t *testing.T) {
	tt := setOptsTable("t")
	layoutForFilter(tt)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s1", "s2"}})

	tt.openFilterPopup(0)
	tt.filterPopup.clear()
	if _, ok := tt.ColumnFilters()[0]; ok {
		t.Error("Clear should remove the set filter")
	}
	if tt.filterPopup != nil {
		t.Error("Clear should close the popup")
	}
}

func TestFilterPopup_SetOp_ReopenSeedsFromStoredFilter(t *testing.T) {
	tt := setOptsTable("t")
	layoutForFilter(tt)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsNotOneOf, Values: []string{"s2"}})

	tt.openFilterPopup(0)
	e := tt.filterPopup.editor
	if got := e.Node().Op; got != "not_in" {
		t.Errorf("seeded op = %q, want not_in", got)
	}
	cbs := ruleEditorCombos(e)
	if len(cbs) != 3 || !cbs[2].Multiple {
		t.Fatalf("seeded set leaf wants a multi value combo, got %d combos", len(cbs))
	}
	if got := cbs[2].Values(); len(got) != 1 || got[0] != "s2" {
		t.Errorf("seeded values = %v, want [s2]", got)
	}
}

func TestFilterPopup_SetOp_NarrowStoredFilter(t *testing.T) {
	tt := setOptsTable("t")
	layoutForFilter(tt)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s1", "s2", "s3"}})

	tt.openFilterPopup(0)
	ruleEditorCombos(tt.filterPopup.editor)[2].addValue("s1")
	ruleEditorCombos(tt.filterPopup.editor)[2].addValue("s2")
	tt.filterPopup.apply()

	f := tt.ColumnFilters()[0]
	if len(f.Values) != 1 || f.Values[0] != "s3" {
		t.Errorf("stored Values = %v, want [s3]", f.Values)
	}
}

func TestFilterPanel_SetOp_AddModeCommits(t *testing.T) {
	tt := setOptsTable("t")
	committed := false
	p := newFilterPanel("p", tt, -1, func() { committed = true })

	p.buildEditor(0, ColumnFilter{})
	selectRuleOp(p.ruleEditor, "is any of")
	cbs := ruleEditorCombos(p.ruleEditor)
	cbs[2].addValue("s1")
	cbs[2].addValue("s2")
	p.apply()

	if !committed {
		t.Error("apply should fire onCommit")
	}
	f, ok := tt.ColumnFilters()[0]
	if !ok || f.Op != FilterIsOneOf || len(f.Values) != 2 {
		t.Errorf("committed filter = %+v, want IsOneOf over 2 values", f)
	}
}

func TestFilterPanel_SetOp_EditModeSeedsAndCancels(t *testing.T) {
	tt := setOptsTable("t")
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s1"}})
	p := newFilterPanel("p", tt, 0, func() {})

	if got := ruleEditorCombos(p.ruleEditor)[2].Values(); len(got) != 1 || got[0] != "s1" {
		t.Errorf("seeded values = %v, want [s1]", got)
	}
	cbs := ruleEditorCombos(p.ruleEditor)
	cbs[2].addValue("s1")
	cbs[2].addValue("s2")
	cbs[2].addValue("s3")
	p.cancel()

	if f := tt.ColumnFilters()[0]; len(f.Values) != 1 || f.Values[0] != "s1" {
		t.Errorf("cancel changed the stored filter to %v", f.Values)
	}
}

func TestFilterPanel_SetOp_TextColumnTypesMembers(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Note", FilterKind: FilterKindText}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "draft", Label: "draft"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	p := newFilterPanel("p", tt, 0, func() {})

	// The leaf is a composed Condition: field/op combos plus a free-solo
	// suggestion combo seeded from the loaded rows — not a bare text field.
	if len(ruleEditorCombos(p.ruleEditor)) != 3 || len(ruleEditorTexts(p.ruleEditor)) != 0 {
		t.Fatal("a fresh text leaf wants field/op combos and a suggestion combo for the value")
	}
	if got := ruleEditorCombos(p.ruleEditor)[1].Options(); !sameLabels(got, []string{"is", "is not", "contains", "starts with", "is any of", "is none of", "is not set", "is set"}) {
		t.Fatalf("text ops = %v, want the text set with set operators", got)
	}
	selectRuleOp(p.ruleEditor, "is none of")
	ruleEditorCombos(p.ruleEditor)[2].addValue("draft")
	p.apply()

	f, ok := tt.ColumnFilters()[0]
	if !ok || f.Op != FilterIsNotOneOf || len(f.Values) != 1 || f.Values[0] != "draft" {
		t.Errorf("committed filter = %+v, want IsNotOneOf over [draft]", f)
	}
}

func TestFilterBar_SetOp_ChipTracksFilter(t *testing.T) {
	tt := setOptsTable("t")
	b := NewFilterBar("bar", tt)
	defer b.Close()

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s1", "s2"}})
	chips := childChips(b)
	if len(chips) != 1 {
		t.Fatalf("%d chips, want 1", len(chips))
	}
	if !strings.Contains(chips[0].Text, "is one of") {
		t.Errorf("chip text = %q, want it to name the operator", chips[0].Text)
	}

	tt.ClearColumnFilter(0)
	if n := len(childChips(b)); n != 0 {
		t.Errorf("%d chips after clear, want 0", n)
	}
}

func TestFilterBar_SetOp_ChipDeleteClearsColumn(t *testing.T) {
	tt := setOptsTable("t")
	b := NewFilterBar("bar", tt)
	defer b.Close()

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsNotOneOf, Values: []string{"s1"}})
	chips := childChips(b)
	if len(chips) != 1 {
		t.Fatalf("%d chips, want 1", len(chips))
	}
	chips[0].deleted.Publish(struct{}{})
	if _, ok := tt.ColumnFilters()[0]; ok {
		t.Error("deleting the chip should clear the set filter")
	}
}

func TestFilterBar_SetOp_ChipTruncationBoundary(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	b := NewFilterBar("bar", tt)
	defer b.Close()

	atCap := make([]string, chipValueCap)
	for i := range atCap {
		atCap[i] = string(rune('a' + i))
	}
	if got := b.chipLabel(0, ColumnFilter{Op: FilterIsOneOf, Values: atCap}); strings.Contains(got, "+") {
		t.Errorf("chip = %q, want no summary at exactly the cap", got)
	}
	overCap := append(append([]string(nil), atCap...), "d")
	if got := b.chipLabel(0, ColumnFilter{Op: FilterIsOneOf, Values: overCap}); !strings.HasSuffix(got, "+1") {
		t.Errorf("chip = %q, want a +1 summary one past the cap", got)
	}
}

func TestFilterBar_SetOp_ChipFallsBackToRawValue(t *testing.T) {
	tt := setOptsTable("t")
	b := NewFilterBar("bar", tt)
	defer b.Close()

	got := b.chipLabel(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s1", "unknown"}})
	if got != "Status is one of Paid, unknown" {
		t.Errorf("chip = %q, want the unresolved value spelled as-is", got)
	}
}

func TestFilterBar_SetOp_ChipClickOpensSeededPanel(t *testing.T) {
	tt := setOptsTable("t")
	b := NewFilterBar("bar", tt)
	defer b.Close()

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s2"}})
	p := newFilterPanel(b.ID()+"-panel", tt, 0, func() {})
	if got := p.ruleEditor.Node().Op; got != "in" {
		t.Errorf("panel op = %q, want in", got)
	}
	if got := ruleEditorCombos(p.ruleEditor)[2].Values(); len(got) != 1 || got[0] != "s2" {
		t.Errorf("panel values = %v, want [s2]", got)
	}
}

func TestFunnelBadge_SetOp_LightsAndClears(t *testing.T) {
	tt := setOptsTable("t")
	layoutForFilter(tt)
	if !tt.columnFilterRect(0).IsEmpty() {
		t.Fatal("an unfiltered column should show no funnel")
	}

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"s1"}})
	layoutForFilter(tt)
	if tt.columnFilterRect(0).IsEmpty() {
		t.Error("a set filter should light the column's funnel badge")
	}

	tt.ClearColumnFilter(0)
	layoutForFilter(tt)
	if !tt.columnFilterRect(0).IsEmpty() {
		t.Error("clearing the set filter should put the funnel away")
	}
}

func TestFunnelBadge_SetOp_EmptySetLightsNothing(t *testing.T) {
	tt := setOptsTable("t")
	layoutForFilter(tt)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf})
	layoutForFilter(tt)
	if !tt.columnFilterRect(0).IsEmpty() {
		t.Error("an empty set filter should not light the funnel")
	}
}

func TestFilterBar_SetOp_TwoColumnsTwoChips(t *testing.T) {
	tt := NewTable("t")
	tt.ShowFilter = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"", "Paid"}}, Row{Key: "b", Label: "b", Texts: []string{"", "Paid"}}, Row{Key: "c", Label: "c", Texts: []string{"", "Pending"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	b := NewFilterBar("bar", tt)
	defer b.Close()

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterIsOneOf, Values: []string{"a", "c"}})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsNotOneOf, Values: []string{"Pending"}})

	if n := len(childChips(b)); n != 2 {
		t.Errorf("%d chips, want 2", n)
	}
	if got := labelsOf(tt.VisibleNodes()); got != "a" {
		t.Errorf("visible = %q, want a", got)
	}
}

func TestFilterPopup_SetOp_ShowsLogicRowWithAnotherFilter(t *testing.T) {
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

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "a"})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Paid"}})
	tt.openFilterPopup(1)

	found := false
	for _, c := range tt.filterPopup.Children() {
		if strings.HasSuffix(c.ID(), "-logic") {
			found = true
		}
	}
	if !found {
		t.Error("the AND/OR toggle should appear when another column is filtered")
	}
}

func TestFilterEditor_SetOp_EnumWithoutOptionsTypesMembers(t *testing.T) {
	e := NewFilterEditor("e", FilterOpsFor(FilterKindEnum), nil, ColumnFilter{})
	if e.valSet == nil {
		t.Fatal("an enum column should still build the set field")
	}
	if !e.valSet.freeSolo {
		t.Error("with no options the set field must accept typed values")
	}
	if e.valEd == nil {
		t.Error("with no options the scalar field should be free text")
	}
}

func TestFilterEditor_NoOpsFallsBackToEquals(t *testing.T) {
	e := NewFilterEditor("e", nil, nil, ColumnFilter{Op: FilterIsOneOf, Values: []string{"a"}})
	if e.selectedOp() != FilterEquals {
		t.Errorf("selectedOp = %d, want FilterEquals", e.selectedOp())
	}
	if e.valSet != nil {
		t.Error("no set operator offered, so no set field")
	}
	if f := e.Filter(); f.Op.IsSet() {
		t.Errorf("Filter() = %+v, want a scalar filter", f)
	}
}

func TestFilterBar_SetOp_ChipWithNoMembers(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Status"}})
	b := NewFilterBar("bar", tt)
	defer b.Close()

	if got := b.chipLabel(0, ColumnFilter{Op: FilterIsOneOf}); got != "Status is one of" {
		t.Errorf("chip = %q, want \"Status is one of\"", got)
	}
}
