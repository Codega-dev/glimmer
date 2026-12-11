package inputs

import "testing"

var textOps = []FilterOp{FilterContains, FilterEquals, FilterStartsWith}
var numberOps = []FilterOp{FilterEquals, FilterGreaterThan, FilterLessThan}
var enumOps = []FilterOp{FilterEquals}

// With no options the editor uses a free-text value field and round-trips the
// seeded operator + value.
func TestFilterEditor_FreeText(t *testing.T) {
	e := NewFilterEditor("e", textOps, nil, ColumnFilter{Op: FilterStartsWith, Value: "app"})
	if e.valEd == nil || e.valBox != nil {
		t.Fatal("no options: want a free-text value field")
	}
	if f := e.Filter(); f.Op != FilterStartsWith || f.Value != "app" {
		t.Errorf("Filter() = %+v, want {StartsWith app}", f)
	}
}

// An enum column offers a single operator (equals), so the operator picker is
// hidden and the value is a combo committing the machine value.
func TestFilterEditor_Enum_HidesPickerUsesMachineValue(t *testing.T) {
	opts := []ComboOption{{Value: "r1", Label: "admin"}, {Value: "r2", Label: "viewer"}}
	e := NewFilterEditor("e", enumOps, opts, ColumnFilter{})
	if e.opPick != nil {
		t.Error("single-operator (enum) column should hide the operator picker")
	}
	if e.valBox == nil || e.valEd != nil {
		t.Fatal("enum: want a combo value field")
	}
	if got := e.Filter().Op; got != FilterEquals {
		t.Errorf("enum op = %d, want FilterEquals", got)
	}
	e.valBox.commitIndex(1) // pick "viewer"
	if f := e.Filter(); f.Value != "r2" {
		t.Errorf("committed value = %q, want machine value r2", f.Value)
	}
}

// A number column offers equals/greater/less (no contains) and types its value.
func TestFilterEditor_Number_OpsAndFreeText(t *testing.T) {
	e := NewFilterEditor("e", numberOps, nil, ColumnFilter{})
	if e.valEd == nil {
		t.Fatal("number: want a free-text (typed) value field")
	}
	if e.opPick == nil {
		t.Fatal("number: want an operator picker (equals/greater/less)")
	}
	if len(e.ops) != 3 || e.ops[0] != FilterEquals {
		t.Errorf("number ops = %v, want [Equals Greater Less]", e.ops)
	}
	// GreaterThan is offered at index 1; selecting it round-trips.
	e.opPick.SelectedIndex = 1
	if got := e.Filter().Op; got != FilterGreaterThan {
		t.Errorf("op = %d, want FilterGreaterThan", got)
	}
}

// A stale operator not offered for the column falls back to the first one.
func TestFilterEditor_StaleOpFallsBackToFirst(t *testing.T) {
	// "contains" isn't a number operator → seed should land on Equals (index 0).
	e := NewFilterEditor("e", numberOps, nil, ColumnFilter{Op: FilterContains, Value: "5"})
	if got := e.Filter().Op; got != FilterEquals {
		t.Errorf("stale op fallback = %d, want FilterEquals (first offered)", got)
	}
}

// An existing filter pre-selects the combo by machine value.
func TestFilterEditor_Enum_PrefillByValue(t *testing.T) {
	opts := []ComboOption{{Value: "r1", Label: "admin"}, {Value: "r2", Label: "viewer"}}
	e := NewFilterEditor("e", enumOps, opts, ColumnFilter{Op: FilterEquals, Value: "r2"})
	if got := e.valBox.Value(); got != "r2" {
		t.Errorf("prefill Value() = %q, want r2", got)
	}
}

// Committing a combo pick fires SubscribeChanged with the resulting filter.
func TestFilterEditor_Changed_FiresOnPick(t *testing.T) {
	opts := []ComboOption{{Value: "r1", Label: "admin"}, {Value: "r2", Label: "viewer"}}
	e := NewFilterEditor("e", enumOps, opts, ColumnFilter{})
	var got ColumnFilter
	fired := 0
	e.SubscribeChanged(func(f ColumnFilter) { got = f; fired++ })
	e.valBox.commitIndex(0) // "admin"
	if fired == 0 {
		t.Fatal("SubscribeChanged did not fire on pick")
	}
	if got.Value != "r1" || got.Op != FilterEquals {
		t.Errorf("changed payload = %+v, want {Equals r1}", got)
	}
}
