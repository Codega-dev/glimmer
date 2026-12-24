package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

// A tree query built from a node with ValRef keeps that ValRef through
// canonicalization, encoding and decode.
func TestTreeQueryKeepsValRef(t *testing.T) {
	n := predicate.Node{Op: predicate.OpBefore, Ref: "due", ValRef: "deadline"}
	got := canonicalQueryNode(n)
	if got.ValRef != "deadline" || got.Ref != "due" || got.Val != nil {
		t.Fatalf("canonicalQueryNode = %+v, want Ref=due ValRef=deadline Val=nil", got)
	}
	q := TreeQuery{Where: predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		n,
		{Op: predicate.OpEq, Ref: "title", Val: "x"},
	}}}
	enc := EncodeTreeQuery(q)
	back, err := DecodeTreeQuery(enc)
	if err != nil {
		t.Fatalf("DecodeTreeQuery(%q): %v", enc, err)
	}
	if !back.Equal(q) {
		t.Fatalf("round trip lost ValRef: %q -> %q", enc, EncodeTreeQuery(back))
	}
	found := false
	for _, a := range back.Where.Args {
		if a.ValRef == "deadline" {
			found = true
		}
	}
	if !found {
		t.Fatalf("decoded Where = %+v, want a ValRef leaf", back.Where)
	}
	// A ValRef leaf is not empty, so it survives the storable prune.
	if _, ok := storableRule(n); !ok {
		t.Fatal("storableRule dropped a ValRef leaf")
	}
	// collectRuleRefs includes the ValRef.
	refs := map[string]bool{}
	collectRuleRefs(n, refs)
	if !refs["due"] || !refs["deadline"] {
		t.Fatalf("collectRuleRefs = %v, want both due and deadline", refs)
	}
}
