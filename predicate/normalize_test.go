package predicate

import (
	"reflect"
	"testing"
)

func nleaf(ref string) Node { return Node{Op: OpEq, Ref: ref, Val: "x"} }

// TestNormalizeFlattensSameOp pins that redundant nesting never survives:
// All in All (or Any in Any) means what the flat list means, so the inner
// group splices into its parent — at any depth, without touching leaves.
func TestNormalizeFlattensSameOp(t *testing.T) {
	in := Node{Op: OpAnd, Args: []Node{
		nleaf("a"),
		{Op: OpAnd, Args: []Node{nleaf("b"), {Op: OpAnd, Args: []Node{nleaf("c"), nleaf("d")}}}},
	}}
	want := Node{Op: OpAnd, Args: []Node{nleaf("a"), nleaf("b"), nleaf("c"), nleaf("d")}}
	if got := Normalize(in); !reflect.DeepEqual(got, want) {
		t.Errorf("Normalize = %+v, want %+v", got, want)
	}

	orIn := Node{Op: OpOr, Args: []Node{
		nleaf("a"),
		{Op: OpOr, Args: []Node{nleaf("b")}},
	}}
	orWant := Node{Op: OpOr, Args: []Node{nleaf("a"), nleaf("b")}}
	if got := Normalize(orIn); !reflect.DeepEqual(got, orWant) {
		t.Errorf("Normalize(or) = %+v, want %+v", got, orWant)
	}
}

// TestNormalizeKeepsMixedNesting pins that real expressiveness survives:
// Any inside All (the mockup's Title plus nested Owner-any-of) keeps its
// group — flattening it would change what the rule matches.
func TestNormalizeKeepsMixedNesting(t *testing.T) {
	in := Node{Op: OpAnd, Args: []Node{
		{Op: OpOr, Args: []Node{nleaf("a"), nleaf("b")}},
		nleaf("c"),
	}}
	if got := Normalize(in); !reflect.DeepEqual(got, in) {
		t.Errorf("Normalize = %+v, want unchanged %+v", got, in)
	}
}

// TestNormalizeKeepsNoneWrapper pins that None stays one logical
// combinator: the Not/Or wrapper is structural, while a same-op Or nested
// inside it still flattens.
func TestNormalizeKeepsNoneWrapper(t *testing.T) {
	in := None([]Node{
		nleaf("a"),
		{Op: OpOr, Args: []Node{nleaf("b"), nleaf("c")}},
	})
	got := Normalize(in)
	inner, ok := AsNone(got)
	if !ok {
		t.Fatalf("Normalize(%+v) lost the None wrapper: %+v", in, got)
	}
	want := []Node{nleaf("a"), nleaf("b"), nleaf("c")}
	if !reflect.DeepEqual(inner, want) {
		t.Errorf("inner = %+v, want %+v", inner, want)
	}

	single := None([]Node{nleaf("a")})
	if got := Normalize(single); !reflect.DeepEqual(got, single) {
		t.Errorf("single-leaf None = %+v, want unchanged", got)
	}
}

// TestNormalizeLeavesAndEmptiesAlone pins the boundaries: leaves pass
// through untouched, and empty groups are left for the replant paths
// (delete/drop) that own them.
func TestNormalizeLeavesAndEmptiesAlone(t *testing.T) {
	leaf := nleaf("a")
	if got := Normalize(leaf); !reflect.DeepEqual(got, leaf) {
		t.Errorf("leaf = %+v, want unchanged", got)
	}
	empty := Node{Op: OpAnd}
	if got := Normalize(empty); len(got.Args) != 0 || got.Op != OpAnd {
		t.Errorf("empty = %+v, want untouched empty And", got)
	}
}
