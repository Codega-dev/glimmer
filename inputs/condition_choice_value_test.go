package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

func TestConditionChoiceWithoutOptionsTypesValue(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema{
		{Ref: "result.outcome", Label: "Result Outcome", Kind: predicate.KindChoice},
		{Ref: "ticket.status", Label: "Ticket Status", Kind: predicate.KindChoice},
	}
	c := NewCondition("c", schema, predicate.Node{Op: predicate.OpEq, Ref: "result.outcome"})
	cb := lastValueCombo(t, c)
	cb.Trigger().SetText("shipped")
	c.CommitPendingText()
	if n := c.Node(); n.Val != "shipped" || n.ValRef != "" {
		t.Fatalf("typed value left %+v, want Val=shipped ValRef=\"\"", n)
	}
	pickValueLabel(t, c, "Ticket Status")
	if n := c.Node(); n.ValRef != "ticket.status" || n.Val != nil {
		t.Fatalf("field pick left %+v, want ValRef=ticket.status Val=nil", n)
	}
}
