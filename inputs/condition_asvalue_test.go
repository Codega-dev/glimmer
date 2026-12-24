package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

func asValueSchema() predicate.Schema {
	return predicate.SliceSchema([]predicate.Field{
		{Ref: "a", Label: "A", Kind: predicate.KindText},
		{Ref: "b", Label: "The person", Kind: predicate.KindText, AsValue: true},
		{Ref: "n", Label: "Number", Kind: predicate.KindNumber, AsValue: true},
	})
}

func lastCombo(t *testing.T, c *Condition) *ComboBox {
	t.Helper()
	kids := c.shell.Children()
	if len(kids) == 0 {
		t.Fatal("no segments")
	}
	cb, ok := kids[len(kids)-1].(*ComboBox)
	if !ok {
		t.Fatalf("value segment is %T, want *ComboBox", kids[len(kids)-1])
	}
	return cb
}

func comboLabelIndex(cb *ComboBox, label string) int {
	for i, o := range cb.options {
		if o == label {
			return i
		}
	}
	return -1
}

// Acceptance 7: AsValue fields offered for text/choice scalar ops, not
// for in or other kinds; picking stores a ref value.
func TestConditionAsValueOfferedAndPicks(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", asValueSchema(), predicate.Node{Op: predicate.OpEq, Ref: "a"})
	cb := lastCombo(t, c)
	i := comboLabelIndex(cb, "The person")
	if i < 0 {
		t.Fatal(`value segment does not offer "The person"`)
	}
	if comboLabelIndex(cb, "Number") >= 0 {
		t.Fatal("number AsValue field offered for a text field")
	}
	cb.commitIndex(i)
	if ref, ok := predicate.ValueRef(c.Node().Val); !ok || ref != "b" {
		t.Fatalf("picked Val = %#v, want ref b", c.Node().Val)
	}
	if !c.Complete() {
		t.Fatal("ref-valued leaf must be Complete")
	}
	n, err := predicate.Decode(c.Value())
	if err != nil {
		t.Fatal(err)
	}
	if ref, ok := predicate.ValueRef(n.Val); !ok || ref != "b" {
		t.Fatalf("decoded Val = %#v, want ref b", n.Val)
	}
	// A loaded ref value shows its label selected.
	c2 := NewCondition("c2", asValueSchema(), predicate.Node{Op: predicate.OpEq, Ref: "a", Val: predicate.RefValue("b")})
	if got := c2.Problem(); got != ConditionOK {
		t.Fatalf("loaded ref value problem = %v, want OK", got)
	}
	// in does not offer it.
	c.SetNode(predicate.Node{Op: predicate.OpIn, Ref: "a", Val: []string{"x"}})
	if len(c.offeredAsValues()) != 0 {
		t.Fatal("in must not offer AsValue fields")
	}
	// A stale ref value is an invalid value segment.
	c3 := NewCondition("c3", asValueSchema(), predicate.Node{Op: predicate.OpEq, Ref: "a", Val: predicate.RefValue("gone")})
	if got := c3.Problem(); got != ConditionBadValue {
		t.Fatalf("stale ref value problem = %v, want ConditionBadValue", got)
	}
	if c3.Complete() {
		t.Fatal("stale ref value must not be Complete")
	}
}
