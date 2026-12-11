package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
)

// TestComboMenuWidth_GrowsPastNarrowTrigger: a bare trigger is only as wide as
// its value (a Condition's field segment), and a menu pinned to it ellipsised
// every option. The paper matches the trigger but never drops below what its
// options need, within Menu's floor and cap.
func TestComboMenuWidth_GrowsPastNarrowTrigger(t *testing.T) {
	cb := NewComboBox("cb", []string{"Tree2 activated row", "dataset-tickets selected row", "x"})
	cb.MinWidth = 0
	cb.SetBounds(render.Rect{W: 40, H: 30})
	cb.Open()
	defer cb.pop.Dismiss()
	got := cb.pop.Bounds().W
	want := min(max(cb.content.naturalWidth(), popupMenuMinWidth()), popupMenuMaxWidth())
	if got != want || got <= 40 {
		t.Fatalf("menu width = %d, want %d (options' natural width, past the 40px trigger)", got, want)
	}

	wide := NewComboBox("wide", []string{"a", "b"})
	wide.SetBounds(render.Rect{W: 400, H: 30})
	wide.Open()
	defer wide.pop.Dismiss()
	if w := wide.pop.Bounds().W; w != 400 {
		t.Errorf("menu under a wide trigger = %d, want the trigger's 400", w)
	}
}

// TestCondition_ClearFieldUnpicks: once a field is picked its segment is
// clearable, and clearing returns the condition to unpicked (Value "").
func TestCondition_ClearFieldUnpicks(t *testing.T) {
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "status", Kind: predicate.KindText},
		{Ref: "count", Kind: predicate.KindNumber},
	})
	c := NewCondition("c", schema, predicate.Node{Op: predicate.OpEq, Ref: "status", Val: "open"})
	field, ok := c.shell.Children()[0].(*ComboBox)
	if !ok || !field.Clearable {
		t.Fatalf("picked field segment should be a clearable combo, got %T", c.shell.Children()[0])
	}
	var last *ConditionChangeEvent
	c.SubscribeChanged(func(ev ConditionChangeEvent) { last = &ev })
	field.ClearSelection()
	if last == nil || last.Value != "" || c.Value() != "" {
		t.Fatalf("clearing the field should publish an unpicked condition, got %+v", last)
	}
	if f, _ := c.shell.Children()[0].(*ComboBox); f == nil || f.Clearable {
		t.Error("an unpicked field has nothing to clear, so shows no ✕")
	}
}
