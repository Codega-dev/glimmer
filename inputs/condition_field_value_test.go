package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

func fieldValueSchema() predicate.SliceSchema {
	return predicate.SliceSchema{
		{Ref: "title", Label: "Title", Kind: predicate.KindText},
		{Ref: "body", Label: "Body", Kind: predicate.KindText},
		{Ref: "amount", Label: "Amount", Kind: predicate.KindNumber},
		{Ref: "cost", Label: "Cost", Kind: predicate.KindNumber},
		{Ref: "due", Label: "Due", Kind: predicate.KindDate},
		{Ref: "deadline", Label: "Deadline", Kind: predicate.KindDate},
		{Ref: "status", Label: "Status", Kind: predicate.KindChoice, Options: []predicate.Option{{Value: "open", Label: "Open"}, {Value: "review", Label: "Review"}}},
		{Ref: "state", Label: "State", Kind: predicate.KindChoice, Options: []predicate.Option{{Value: "new", Label: "New"}, {Value: "done", Label: "Done"}}},
		{Ref: "only", Label: "Only", Kind: predicate.KindText},
	}
}

func lastValueCombo(t *testing.T, c *Condition) *ComboBox {
	t.Helper()
	segs := condSegments(c)
	if len(segs) == 0 {
		t.Fatal("no segments")
	}
	cb, ok := segs[len(segs)-1].(*ComboBox)
	if !ok {
		t.Fatalf("value segment is %T, want *ComboBox", segs[len(segs)-1])
	}
	return cb
}

func pickValueLabel(t *testing.T, c *Condition, label string) {
	t.Helper()
	cb := lastValueCombo(t, c)
	for i, o := range cb.Options() {
		if o == label {
			cb.commitIndex(i)
			return
		}
	}
	t.Fatalf("value combo does not offer %q; have %v", label, cb.Options())
}

func TestConditionFieldValuePickStoresValRef(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", fieldValueSchema(), predicate.Node{Op: predicate.OpBefore, Ref: "due"})
	pickValueLabel(t, c, "Deadline")
	n := c.Node()
	if n.ValRef != "deadline" || n.Val != nil {
		t.Fatalf("Node() = %+v, want ValRef=deadline Val=nil", n)
	}
	if !c.Complete() {
		t.Fatal("field comparison must be Complete")
	}
}

func TestConditionFieldValueOfferedByKind(t *testing.T) {
	installCardTheme(t)
	cases := []struct {
		ref  string
		want []string
	}{
		{"title", []string{"body", "only"}},
		{"amount", []string{"cost"}},
		{"due", []string{"deadline"}},
		{"status", []string{"state"}},
	}
	for _, tc := range cases {
		c := NewCondition("c", fieldValueSchema(), predicate.Node{Op: predicate.OpEq, Ref: tc.ref})
		got := make([]string, 0)
		for _, f := range c.offeredFields() {
			got = append(got, f.Ref)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("offeredFields(%s) = %v, want %v", tc.ref, got, tc.want)
		}
	}
	// Nil schema offers nothing.
	c := NewCondition("c", nil, predicate.Node{Op: predicate.OpEq, Ref: "title"})
	if got := c.offeredFields(); len(got) != 0 {
		t.Errorf("nil schema offered %v, want none", got)
	}
	// No other field of the kind offers nothing.
	single := predicate.SliceSchema{{Ref: "a", Label: "A", Kind: predicate.KindText}}
	c = NewCondition("c", single, predicate.Node{Op: predicate.OpEq, Ref: "a"})
	if got := c.offeredFields(); len(got) != 0 {
		t.Errorf("single-field schema offered %v, want none", got)
	}
	// A list operator offers nothing.
	c = NewCondition("c", fieldValueSchema(), predicate.Node{Op: predicate.OpIn, Ref: "status", Val: []string{"open"}})
	if got := c.offeredFields(); len(got) != 0 {
		t.Errorf("in offered %v, want none", got)
	}
}

func TestConditionFieldValueRoundTrip(t *testing.T) {
	installCardTheme(t)
	want := predicate.Node{Op: predicate.OpBefore, Ref: "due", ValRef: "deadline"}
	c := NewCondition("c", fieldValueSchema(), predicate.Node{Op: predicate.OpBefore, Ref: "due", Val: "2026-10-02"})
	c.SetNode(want)
	if got := c.Node(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Node() = %+v, want %+v", got, want)
	}
	cb := lastValueCombo(t, c)
	if cb.Trigger().Text() != "Deadline" {
		t.Fatalf("value trigger = %q, want %q", cb.Trigger().Text(), "Deadline")
	}
	if !c.Complete() {
		t.Fatal("loaded ValRef must be Complete")
	}
}

func TestConditionTypedValueClearsValRef(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", fieldValueSchema(), predicate.Node{Op: predicate.OpBefore, Ref: "due"})
	pickValueLabel(t, c, "Deadline")
	if c.Node().ValRef != "deadline" {
		t.Fatal("precondition: ValRef not picked")
	}
	cb := lastValueCombo(t, c)
	cb.Trigger().SetText("2026-01-01")
	cb.CommitPendingText()
	if n := c.Node(); n.ValRef != "" || n.Val != "2026-01-01" {
		t.Fatalf("typed value left %+v, want ValRef=\"\" Val=2026-01-01", n)
	}
	// Changing the row's field to another kind clears a stored ValRef.
	c.SetNode(predicate.Node{Op: predicate.OpEq, Ref: "title", ValRef: "body"})
	if c.Node().ValRef != "body" {
		t.Fatalf("precondition: ValRef = %q", c.Node().ValRef)
	}
	condPickField(t, c, "amount")
	if c.Node().ValRef != "" {
		t.Fatalf("field change left ValRef = %q", c.Node().ValRef)
	}
}

func TestConditionFieldValueUnknownValRef(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", fieldValueSchema(), predicate.Node{Op: predicate.OpEq, Ref: "due", ValRef: "nope"})
	if got := c.Problem(); got != ConditionUnknownField {
		t.Fatalf("unknown ValRef problem = %v, want ConditionUnknownField", got)
	}
	if c.Complete() {
		t.Fatal("unknown ValRef must not be Complete")
	}
	c2 := NewCondition("c", fieldValueSchema(), predicate.Node{Op: predicate.OpEq, Ref: "due", ValRef: "amount"})
	if got := c2.Problem(); got != ConditionUnknownField {
		t.Fatalf("wrong-kind ValRef problem = %v, want ConditionUnknownField", got)
	}
}
