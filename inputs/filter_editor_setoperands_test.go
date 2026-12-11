package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestFilterEditor_SetOperandsSwapsValueField(t *testing.T) {
	e := NewFilterEditor("e", textOps, nil, ColumnFilter{})
	if e.valEd == nil || e.valBox != nil {
		t.Fatal("initial: want free-text value field")
	}
	var fired int
	e.SubscribeChanged(func(ColumnFilter) { fired++ })
	e.SetOperands(FilterOpsFor(FilterKindEnum), []ComboOption{{Value: "a", Label: "A"}}, ColumnFilter{Op: FilterEquals, Value: "a"})
	if e.valBox == nil || e.valEd != nil {
		t.Fatal("after SetOperands: want combo value field")
	}
	if f := e.Filter(); f.Value != "a" {
		t.Errorf("Filter().Value = %q, want a", f.Value)
	}
	e.valBox.commitIndex(0)
	if fired == 0 {
		t.Fatal("Changed subscriber registered before SetOperands did not fire")
	}
}

func TestFilterEditor_SetOperandsKeepsVariant(t *testing.T) {
	e := NewFilterEditor("e", textOps, nil, ColumnFilter{}).SetVariant(FilterEditorInline)
	if e.opCombo == nil {
		t.Fatal("initial inline: want combo operator control")
	}
	e.SetOperands(FilterOpsFor(FilterKindEnum), []ComboOption{{Value: "a", Label: "A"}}, ColumnFilter{Op: FilterEquals, Value: "a"})
	if e.Variant() != FilterEditorInline {
		t.Fatalf("Variant = %v, want Inline", e.Variant())
	}
	if e.opCombo == nil {
		t.Fatal("after SetOperands: want combo operator control")
	}
}

func TestFilterEditor_InCatalog(t *testing.T) {
	spec, ok := catalog.Get("FilterEditor")
	if !ok {
		t.Fatal("FilterEditor not registered")
	}
	w := spec.New("fe")
	fe, ok := w.(*FilterEditor)
	if !ok {
		t.Fatalf("New returned %T, want *FilterEditor", w)
	}
	if err := catalog.ApplyVariant(w, "FilterEditor", "Inline"); err != nil {
		t.Fatalf("ApplyVariant: %v", err)
	}
	if fe.Variant() != FilterEditorInline {
		t.Fatalf("Variant() = %v, want Inline", fe.Variant())
	}
}
