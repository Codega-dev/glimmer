package inputs

import "testing"

// ─── FilterNotEquals ─────────────────────────────────────────────────────────

// Not-equals is the exact complement of equals over the same cell: same
// trimming, same case-folding, opposite answer. A column that offers one always
// offers the other, so a user who can filter "is Paid" can filter "is not Paid".
func TestFilterNotEquals_ComplementsEquals(t *testing.T) {
	for _, cell := range []string{"Paid", " paid ", "PAID", "Pending", "", "paid up"} {
		eq := ColumnFilter{Op: FilterEquals, Value: "paid"}.matches(cell)
		ne := ColumnFilter{Op: FilterNotEquals, Value: "paid"}.matches(cell)
		if eq == ne {
			t.Errorf("cell %q: equals and not-equals both returned %v", cell, eq)
		}
	}
	// An empty operand is a half-typed filter, not a predicate — it matches
	// every row, the same escape every scalar operator takes.
	if !(ColumnFilter{Op: FilterNotEquals}).matches("anything") {
		t.Error("an empty not-equals operand should match everything")
	}
}

// Every kind offers equals and not-equals; only the kind-specific operators
// differ. Both filter front-ends and any consumer authoring filters read the
// set from here, so this is the one place the pairing is guaranteed.
func TestFilterOpsFor_AlwaysPairsEqualsAndNotEquals(t *testing.T) {
	for _, kind := range []FilterKind{FilterKindText, FilterKindNumber, FilterKindEnum} {
		var eq, ne bool
		for _, op := range FilterOpsFor(kind) {
			eq = eq || op == FilterEquals
			ne = ne || op == FilterNotEquals
		}
		if !eq || !ne {
			t.Errorf("kind %d ops = %v, want both equals and not-equals", kind, FilterOpsFor(kind))
		}
	}
}

// An operator ordinal a host persisted that this build doesn't have reads as
// the default operator rather than blanking the control.
func TestFilterOpLabel_UnknownOrdinalFallsBack(t *testing.T) {
	if got := FilterOpLabel(FilterOp(99)); got != "Equals" {
		t.Errorf("FilterOpLabel(99) = %q, want Equals", got)
	}
	if got := FilterOpLabel(FilterNotEquals); got != "Not equals" {
		t.Errorf("FilterOpLabel(FilterNotEquals) = %q, want Not equals", got)
	}
}

// ─── the inline layout ───────────────────────────────────────────────────────

// The inline editor is the same editor in a row: a compact operator dropdown
// instead of the radio list, the same value field, the same edited filter.
func TestInlineFilterEditor_UsesADropdownForTheOperator(t *testing.T) {
	ops := FilterOpsFor(FilterKindText)
	e := NewFilterEditor("e", ops, nil, ColumnFilter{Op: FilterNotEquals, Value: "draft"}).SetVariant(FilterEditorInline)
	if e.opPick != nil {
		t.Error("inline editor should not build the stacked radio picker")
	}
	if e.opCombo == nil {
		t.Fatal("inline editor should build the operator dropdown")
	}
	if got := e.opCombo.Options(); len(got) != len(ops) {
		t.Fatalf("dropdown options = %v, want one per offered operator %v", got, ops)
	}
	for i, op := range ops {
		if got := e.opCombo.Options()[i]; got != FilterOpLabel(op) {
			t.Errorf("option %d = %q, want %q", i, got, FilterOpLabel(op))
		}
	}
	if got := e.Filter(); got.Op != FilterNotEquals || got.Value != "draft" {
		t.Errorf("seeded filter = %+v, want not-equals draft", got)
	}
	// Picking through the dropdown drives selectedOp, the same way the radio
	// list does when stacked.
	e.opCombo.Selected = opIndex(ops, FilterContains)
	if got := e.Filter().Op; got != FilterContains {
		t.Errorf("after picking contains, op = %d, want %d", got, FilterContains)
	}
}

// A column with a known value set gets the option combo in either layout — the
// value field is the editor's, not the layout's.
func TestInlineFilterEditor_KeepsTheValuePicker(t *testing.T) {
	e := NewFilterEditor("e", FilterOpsFor(FilterKindEnum), statusOpts, ColumnFilter{}).SetVariant(FilterEditorInline)
	if e.valBox == nil || e.valEd != nil {
		t.Fatal("an options column should use the combo value editor inline too")
	}
	if got := len(e.valBox.Options()); got != len(statusOpts) {
		t.Errorf("value options = %d, want %d", got, len(statusOpts))
	}
}

// A single-operator column has nothing to pick, so neither layout builds a
// picker — inline included (no dead control in the row).
func TestInlineFilterEditor_NoPickerForASingleOperator(t *testing.T) {
	e := NewFilterEditor("e", []FilterOp{FilterEquals}, nil, ColumnFilter{}).SetVariant(FilterEditorInline)
	if e.opCombo != nil || e.opPick != nil {
		t.Error("a single-operator column should build no operator picker")
	}
	if got := e.Filter().Op; got != FilterEquals {
		t.Errorf("op = %d, want the one offered operator", got)
	}
}

// SetVariant rebuilds the operator control for the new shape and carries the
// edited filter across both ways.
func TestFilterEditorSetVariantCarriesTheFilter(t *testing.T) {
	ops := FilterOpsFor(FilterKindText)
	e := NewFilterEditor("e", ops, nil, ColumnFilter{Op: FilterNotEquals, Value: "draft"})
	if e.Variant() != FilterEditorStacked || e.opPick == nil {
		t.Fatal("a new editor should be the stacked panel with a radio operator list")
	}
	e.SetVariant(FilterEditorInline)
	if e.opPick != nil || e.opCombo == nil {
		t.Fatal("the inline shape should swap the radio list for a dropdown")
	}
	if got := e.Filter(); got.Op != FilterNotEquals || got.Value != "draft" {
		t.Fatalf("filter lost across SetVariant: %+v", got)
	}
	e.SetVariant(FilterEditorStacked)
	if e.opPick == nil || e.opCombo != nil {
		t.Fatal("switching back should restore the radio list")
	}
	if got := e.Filter(); got.Op != FilterNotEquals || got.Value != "draft" {
		t.Fatalf("filter lost switching back: %+v", got)
	}
	fresh := NewFilterEditor("f", ops, nil, ColumnFilter{})
	if n, want := len(e.Children()), len(fresh.Children()); n != want {
		t.Fatalf("switching back left %d children, a fresh stacked editor has %d — the old shape's controls leaked", n, want)
	}
}
