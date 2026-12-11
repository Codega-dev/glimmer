package predicate

import (
	"testing"
)

func testSchema() Schema {
	return SliceSchema([]Field{
		{Ref: "ticket.status", Label: "Status", Kind: KindChoice, Options: []Option{{Value: "open", Label: "Open"}}},
		{Ref: "amount", Label: "Amount", Kind: KindNumber},
		{Ref: "title", Label: "Title", Kind: KindText},
	})
}

func TestOpsForKinds(t *testing.T) {
	if len(OpsFor(KindNumber)) == 0 || len(OpsFor(KindText)) == 0 {
		t.Fatal("OpsFor must return ops per kind")
	}
	for _, op := range OpsFor(KindNumber) {
		if op == OpContains || op == OpIn {
			t.Errorf("number ops must not include %q", op)
		}
	}
}

func TestValidRefAgreesWithSchema(t *testing.T) {
	s := testSchema()
	v := ValidRef(s)
	if !v("amount") || v("bogus") {
		t.Error("ValidRef must agree with Schema")
	}
	if ValidRef(nil) != nil {
		t.Error("nil Schema must stay nil (any ref acceptable)")
	}
}

func TestDescribeAsStatementVoice(t *testing.T) {
	n := Node{Op: OpEq, Ref: "ticket.status", Val: "open"}
	req := DescribeAs(n, VoiceRequirement)
	stm := DescribeAs(n, VoiceStatement)
	if len(req) != 1 || len(stm) != 1 {
		t.Fatalf("describe len %d %d", len(req), len(stm))
	}
	if req[0] == stm[0] {
		t.Error("voices must differ")
	}
}

func TestNoneRoundTrip(t *testing.T) {
	inner := []Node{{Op: OpEq, Ref: "a", Val: "1"}, {Op: OpEq, Ref: "b", Val: "2"}}
	n := None(inner)
	got, ok := AsNone(n)
	if !ok || len(got) != 2 {
		t.Fatalf("AsNone(None) = %v %v", got, ok)
	}
}

func TestProgramAgreesWithEvaluate(t *testing.T) {
	trees := []Node{
		{Op: OpEq, Ref: "a", Val: "open"},
		{Op: OpNe, Ref: "a", Val: "shut"},
		{Op: OpContains, Ref: "a", Val: "pe"},
		{Op: OpGt, Ref: "n", Val: "3"},
		{Op: OpIn, Ref: "a", Val: []any{"open", "review"}},
		{Op: OpAnd, Args: []Node{{Op: OpEq, Ref: "a", Val: "open"}, {Op: OpGt, Ref: "n", Val: "3"}}},
		None([]Node{{Op: OpEq, Ref: "a", Val: "x"}}),
	}
	resolve := Resolver(func(ref string) any {
		if ref == "a" {
			return "Open"
		}
		return "5"
	})
	for i, n := range trees {
		p, err := Compile(n)
		if err != nil {
			t.Fatalf("tree %d compile: %v", i, err)
		}
		want, _ := Evaluate(n, resolve)
		if got := p.Match(resolve); got != want {
			t.Errorf("tree %d match=%v want %v", i, got, want)
		}
	}
}

// TestEvaluateAgreesWithProgramPerOp is the one-core regression: every
// comparator must give the same, correct answer whether it runs through
// Evaluate or a compiled Program. Before compare.go, two pairs disagreed
// outright: " a" eq "a" was false through Evaluate (never trimmed) and
// true through Program; "12abc" gt 10 was true through Evaluate
// (fmt.Sscanf reads the leading "12" and stops) and false through
// Program (strconv.ParseFloat rejects the whole string). A third bug
// agreed on the wrong answer: before/after lowercased both operands
// before parsing, which breaks RFC3339's case-sensitive "T"/"Z" literals
// in both paths alike, so a literal RFC3339 Val could never compare.
func TestEvaluateAgreesWithProgramPerOp(t *testing.T) {
	cases := []struct {
		name string
		node Node
		left any
		want bool
	}{
		{"eq trims", Node{Op: OpEq, Ref: "v", Val: "a"}, " a", true},
		{"eq folds case", Node{Op: OpEq, Ref: "v", Val: "open"}, "OPEN", true},
		{"eq empty strings", Node{Op: OpEq, Ref: "v", Val: ""}, "", true},
		{"eq nil left denies", Node{Op: OpEq, Ref: "v", Val: "x"}, nil, false},
		{"ne trims", Node{Op: OpNe, Ref: "v", Val: "a"}, " a", false},
		{"in trims and folds", Node{Op: OpIn, Ref: "v", Val: []any{"open", "shut"}}, " OPEN ", true},
		{"not_in trims and folds", Node{Op: OpNotIn, Ref: "v", Val: []any{"shut"}}, " OPEN ", true},
		{"contains folds", Node{Op: OpContains, Ref: "v", Val: "PEN"}, "open", true},
		{"starts_with trims", Node{Op: OpStartsWith, Ref: "v", Val: "open"}, " open things", true},
		{"gt denies trailing junk", Node{Op: OpGt, Ref: "v", Val: "10"}, "12abc", false},
		{"gt reads scientific notation", Node{Op: OpGt, Ref: "v", Val: "999"}, "1e3", true},
		{"gte reads scientific notation", Node{Op: OpGte, Ref: "v", Val: "1000"}, "1e3", true},
		{"lt denies trailing junk", Node{Op: OpLt, Ref: "v", Val: "10"}, "12abc", false},
		{"lte reads scientific notation", Node{Op: OpLte, Ref: "v", Val: "1000"}, "1e3", true},
		{"before rfc3339 literal", Node{Op: OpBefore, Ref: "v", Val: "2024-01-02T00:00:00Z"}, "2024-01-01", true},
		{"after rfc3339 literal", Node{Op: OpAfter, Ref: "v", Val: "2024-01-02T00:00:00Z"}, "2024-01-03", true},
		{"empty holds for nil", Node{Op: OpEmpty, Ref: "v"}, nil, true},
		{"not_empty holds when set", Node{Op: OpNotEmpty, Ref: "v"}, "x", true},
		{"regex stays case-sensitive", Node{Op: OpRegex, Ref: "v", Val: "^glimmer/"}, "GLIMMER/INPUTS", false},
		{"regex pattern opts into (?i)", Node{Op: OpRegex, Ref: "v", Val: "(?i)^glimmer/"}, "GLIMMER/INPUTS", true},
		// A resolver may hand back an unconverted scalar — omni's link
		// counts are ints. Before stringOf read them, every one denied as
		// "not comparable numbers", so no links.* guard could pass.
		{"gte reads an int", Node{Op: OpGte, Ref: "v", Val: "1"}, 2, true},
		{"gte denies a smaller int", Node{Op: OpGte, Ref: "v", Val: "1"}, 0, false},
		{"eq reads an int", Node{Op: OpEq, Ref: "v", Val: "3"}, 3, true},
		{"eq reads a bool", Node{Op: OpEq, Ref: "v", Val: "true"}, true, true},
	}
	for _, tc := range cases {
		prog, err := Compile(tc.node)
		if err != nil {
			t.Fatalf("%s: compile: %v", tc.name, err)
		}
		resolve := Resolver(func(string) any { return tc.left })
		if got, _ := Evaluate(tc.node, resolve); got != tc.want {
			t.Errorf("%s: Evaluate = %v, want %v", tc.name, got, tc.want)
		}
		if got := prog.Match(resolve); got != tc.want {
			t.Errorf("%s: Program.Match = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestProgramMatchDoesNotAllocate(t *testing.T) {
	n := Node{Op: OpAnd, Args: []Node{
		{Op: OpEq, Ref: "a", Val: "open"},
		{Op: OpContains, Ref: "a", Val: "pe"},
		{Op: OpGt, Ref: "n", Val: "3"},
		{Op: OpIn, Ref: "a", Val: []any{"open"}},
	}}
	p, err := Compile(n)
	if err != nil {
		t.Fatal(err)
	}
	resolve := Resolver(func(ref string) any {
		if ref == "a" {
			return "open"
		}
		return "5"
	})
	if allocs := testing.AllocsPerRun(100, func() { p.Match(resolve) }); allocs != 0 {
		t.Errorf("Match allocated %v per run, want 0", allocs)
	}
}

func TestExprRoundTrip(t *testing.T) {
	s := testSchema()
	for _, op := range CompareOps() {
		var n Node
		switch op {
		case OpEmpty, OpNotEmpty:
			n = Node{Op: op, Ref: "title"}
		case OpIn, OpNotIn:
			n = Node{Op: op, Ref: "ticket.status", Val: []any{"open", "review"}}
		case OpGt, OpGte, OpLt, OpLte, OpBefore, OpAfter:
			n = Node{Op: op, Ref: "amount", Val: "3"}
		default:
			n = Node{Op: op, Ref: "title", Val: "auth"}
		}
		text := FormatExpr(n)
		back, errs := ParseExpr(text, s)
		if len(errs) > 0 {
			t.Errorf("op %q expr %q errs %v", op, text, errs)
			continue
		}
		if FormatExpr(back) != text {
			t.Errorf("op %q round trip %q -> %q", op, text, FormatExpr(back))
		}
	}
}

func TestExprErrorSpans(t *testing.T) {
	s := testSchema()
	_, errs := ParseExpr("status:overdue AND amuont>3", s)
	if len(errs) == 0 {
		t.Fatal("expected errors")
	}
	found := false
	for _, e := range errs {
		if e.Suggest == "amount" || e.Msg != "" {
			found = true
		}
		if e.Start < 0 || e.End < e.Start {
			t.Errorf("bad span %+v", e)
		}
	}
	if !found {
		t.Errorf("expected suggestion, got %+v", errs)
	}
}

func TestFlatten(t *testing.T) {
	n := Node{Op: OpAnd, Args: []Node{{Op: OpEq, Ref: "a", Val: "1"}}}
	leaves, ok := Flatten(n)
	if !ok || len(leaves) != 1 {
		t.Errorf("Flatten = %v %v", leaves, ok)
	}
	nested := Node{Op: OpOr, Args: []Node{{Op: OpEq, Ref: "a", Val: "1"}}}
	if _, ok := Flatten(nested); ok {
		t.Error("or must not flatten")
	}
}
