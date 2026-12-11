package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

// splitTestResolve maps three refs to field indexes 0, 1 and 2.
func splitTestResolve(ref string) (int, bool) {
	switch ref {
	case "a":
		return 0, true
	case "b":
		return 1, true
	case "c":
		return 2, true
	}
	return 0, false
}

func splitLeaf(ref string) predicate.Node {
	return predicate.Node{Op: predicate.OpEq, Ref: ref, Val: "x"}
}

func TestSplitQueryWhere_BareLeaf(t *testing.T) {
	split, err := splitQueryWhere(splitLeaf("a"), splitTestResolve)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if split.rooted {
		t.Fatal("bare leaf must not mark the root as said")
	}
	if len(split.free) != 0 {
		t.Fatalf("free = %d children, want none", len(split.free))
	}
	got, ok := split.groups[0]
	if !ok || len(got) != 1 {
		t.Fatalf("groups = %+v, want one child on index 0", split.groups)
	}
}

func TestSplitQueryWhere_AndAcrossTwoFields(t *testing.T) {
	where := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{splitLeaf("a"), splitLeaf("b")}}
	split, err := splitQueryWhere(where, splitTestResolve)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if !split.rooted || split.logic != FilterLogicAnd {
		t.Fatalf("logic = %v rooted = %v, want AND rooted", split.logic, split.rooted)
	}
	if len(split.groups) != 2 || len(split.groups[0]) != 1 || len(split.groups[1]) != 1 {
		t.Fatalf("groups = %+v, want one child each on 0 and 1", split.groups)
	}
}

func TestSplitQueryWhere_TwoLeavesOneField(t *testing.T) {
	where := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{splitLeaf("a"), splitLeaf("a")}}
	split, err := splitQueryWhere(where, splitTestResolve)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if len(split.groups) != 1 || len(split.groups[0]) != 2 {
		t.Fatalf("groups = %+v, want two children on index 0", split.groups)
	}
}

func TestSplitQueryWhere_OrRoot(t *testing.T) {
	where := predicate.Node{Op: predicate.OpOr, Args: []predicate.Node{splitLeaf("a"), splitLeaf("c")}}
	split, err := splitQueryWhere(where, splitTestResolve)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if !split.rooted || split.logic != FilterLogicOr {
		t.Fatalf("logic = %v rooted = %v, want OR rooted", split.logic, split.rooted)
	}
	if len(split.groups) != 2 {
		t.Fatalf("groups = %+v, want children on 0 and 2", split.groups)
	}
}

func TestSplitQueryWhere_StateLeaf(t *testing.T) {
	where := predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "true"}
	split, err := splitQueryWhere(where, splitTestResolve)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if len(split.free) != 1 {
		t.Fatalf("free = %+v, want the state leaf", split.free)
	}
	if len(split.groups) != 0 {
		t.Fatalf("groups = %+v, want none", split.groups)
	}
}

func TestSplitQueryWhere_UnknownRef(t *testing.T) {
	where := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{splitLeaf("a"), splitLeaf("nope")}}
	_, err := splitQueryWhere(where, splitTestResolve)
	if err == nil {
		t.Fatal("unknown ref must error")
	}
	if !strings.Contains(err.Error(), `"nope"`) {
		t.Fatalf("error must list the ref, got %v", err)
	}
	if !strings.HasPrefix(err.Error(), "tree query: unknown ref(s)") {
		t.Fatalf("error must keep its text, got %v", err)
	}
}

func TestSplitQueryWhere_ChildNamingTwoFields(t *testing.T) {
	inner := predicate.Node{Op: predicate.OpOr, Args: []predicate.Node{splitLeaf("a"), splitLeaf("b")}}
	where := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{inner}}
	_, err := splitQueryWhere(where, splitTestResolve)
	if err == nil {
		t.Fatal("two-field child must error")
	}
	if !strings.Contains(err.Error(), "two columns") {
		t.Fatalf("error must name the multi-column problem, got %v", err)
	}
	if !strings.HasPrefix(err.Error(), "tree query: child touches two columns:") {
		t.Fatalf("error must keep its text, got %v", err)
	}
}

func TestSplitQueryWhere_EmptyNode(t *testing.T) {
	split, err := splitQueryWhere(predicate.Node{}, splitTestResolve)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if split.rooted || len(split.groups) != 0 || len(split.free) != 0 {
		t.Fatalf("empty node must split to nothing, got %+v", split)
	}
}
