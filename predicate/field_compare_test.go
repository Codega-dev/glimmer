package predicate

import (
	"reflect"
	"strings"
	"testing"
)

var fieldCompareOps = []string{
	OpEq, OpNe, OpContains, OpStartsWith,
	OpGt, OpGte, OpLt, OpLte,
	OpBefore, OpAfter,
}

func fieldCompareResolver(left, right any) Resolver {
	vals := map[string]any{}
	if left != nil {
		vals["left"] = left
	}
	if right != nil {
		vals["right"] = right
	}
	return resolverOf(vals)
}

func TestFieldCompareEvaluate(t *testing.T) {
	cases := []struct {
		op    string
		left  any
		right any
		want  bool
	}{
		{OpEq, "Open", " open ", true},
		{OpEq, "open", "shut", false},
		{OpNe, "open", "shut", true},
		{OpNe, "open", "OPEN", false},
		{OpContains, "glimmer/inputs/alert", "INPUTS", true},
		{OpContains, "glimmer/inputs", "missing", false},
		{OpStartsWith, "glimmer/inputs", " GLIMMER/ ", true},
		{OpStartsWith, "glimmer/inputs", "inputs", false},
		{OpGt, "5", "3", true},
		{OpGt, "3", "3", false},
		{OpGte, "3", "3", true},
		{OpGte, "2", "3", false},
		{OpLt, "3", "5", true},
		{OpLt, "5", "3", false},
		{OpLte, "3", "3", true},
		{OpLte, "4", "3", false},
		{OpBefore, "2024-01-01", "2024-01-02", true},
		{OpBefore, "2024-01-02", "2024-01-02", false},
		{OpAfter, "2024-01-03", "2024-01-02", true},
		{OpAfter, "2024-01-02", "2024-01-02", false},
	}
	for _, tc := range cases {
		n := Node{Op: tc.op, Ref: "left", ValRef: "right"}
		got, _ := Evaluate(n, fieldCompareResolver(tc.left, tc.right))
		if got != tc.want {
			t.Errorf("Evaluate(%+v) = %v, want %v", n, got, tc.want)
		}
	}
}

func TestFieldCompareAbsentSideDenies(t *testing.T) {
	for _, op := range fieldCompareOps {
		for _, missing := range []string{"left", "right", "both"} {
			left, right := any("open"), any("shut")
			switch missing {
			case "left":
				left = nil
			case "right":
				right = nil
			case "both":
				left, right = nil, nil
			}
			n := Node{Op: op, Ref: "left", ValRef: "right"}
			if got, _ := Evaluate(n, fieldCompareResolver(left, right)); got {
				t.Errorf("%s with %s absent held, want deny", op, missing)
			}
		}
	}
}

func TestFieldCompareEnvelope(t *testing.T) {
	withValRef := Node{Op: OpAnd, Args: []Node{
		{Op: OpEq, Ref: "a", ValRef: "b"},
	}}
	if got := withValRef.Canonical(); !strings.HasPrefix(got, VersionRefs+":") {
		t.Errorf("field comparison canonical = %q, want %q prefix", got, VersionRefs+":")
	}
	without := Node{Op: OpEq, Ref: "a", Val: "1"}
	if got := without.Canonical(); !strings.HasPrefix(got, Version+":") {
		t.Errorf("literal comparison canonical = %q, want %q prefix", got, Version+":")
	}

	for _, doc := range []string{
		`v2:{"op":"eq","ref":"a","val_ref":"b"}`,
		`v2:{"op":"and","args":[{"op":"eq","ref":"a","val_ref":"b"}]}`,
	} {
		if _, err := Decode(doc); err == nil {
			t.Errorf("Decode(%q) must reject val_ref under v2", doc)
		}
	}

	illegal := map[string]string{
		OpAnd:      `v3:{"op":"and","args":[{"op":"eq","ref":"a","val":"1"}],"val_ref":"b"}`,
		OpNot:      `v3:{"op":"not","arg":{"op":"eq","ref":"a","val":"1"},"val_ref":"b"}`,
		OpEmpty:    `v3:{"op":"empty","ref":"a","val_ref":"b"}`,
		OpNotEmpty: `v3:{"op":"not_empty","ref":"a","val_ref":"b"}`,
		OpIn:       `v3:{"op":"in","ref":"a","val_ref":"b"}`,
		OpNotIn:    `v3:{"op":"not_in","ref":"a","val_ref":"b"}`,
		OpRegex:    `v3:{"op":"regex","ref":"a","val_ref":"b"}`,
	}
	for op, doc := range illegal {
		_, err := Parse(doc, nil)
		if err == nil {
			t.Errorf("Parse(%s with val_ref) must fail", op)
		} else if !strings.Contains(err.Error(), op) {
			t.Errorf("Parse(%s with val_ref) error %q must name the operator", op, err)
		}
	}

	if _, err := Parse(`v3:{"op":"eq","ref":"a","val":"1","val_ref":"b"}`, nil); err == nil {
		t.Error("Parse must reject a node with both val and val_ref")
	}
	rejectB := func(ref string) bool { return ref == "a" }
	if _, err := Parse(`v3:{"op":"eq","ref":"a","val_ref":"bogus"}`, rejectB); err == nil {
		t.Error("Parse must validate val_ref like ref")
	}
}

func TestFieldCompareProgramAgrees(t *testing.T) {
	cases := []struct {
		op    string
		left  any
		right any
		want  bool
	}{
		{OpEq, "Open", " open ", true},
		{OpEq, "open", "shut", false},
		{OpNe, "open", "shut", true},
		{OpNe, "open", "OPEN", false},
		{OpContains, "glimmer/inputs/alert", "INPUTS", true},
		{OpContains, "glimmer/inputs", "missing", false},
		{OpStartsWith, "glimmer/inputs", " GLIMMER/ ", true},
		{OpStartsWith, "glimmer/inputs", "inputs", false},
		{OpGt, "5", "3", true},
		{OpGt, "3", "3", false},
		{OpGte, "3", "3", true},
		{OpGte, "2", "3", false},
		{OpLt, "3", "5", true},
		{OpLt, "5", "3", false},
		{OpLte, "3", "3", true},
		{OpLte, "4", "3", false},
		{OpBefore, "2024-01-01", "2024-01-02", true},
		{OpBefore, "2024-01-02", "2024-01-02", false},
		{OpAfter, "2024-01-03", "2024-01-02", true},
		{OpAfter, "2024-01-02", "2024-01-02", false},
	}
	for _, tc := range cases {
		n := Node{Op: tc.op, Ref: "left", ValRef: "right"}
		resolve := fieldCompareResolver(tc.left, tc.right)
		p, err := Compile(n)
		if err != nil {
			t.Fatalf("Compile(%+v): %v", n, err)
		}
		want, _ := Evaluate(n, resolve)
		if want != tc.want {
			t.Errorf("Evaluate(%+v) = %v, want %v", n, want, tc.want)
		}
		if got := p.Match(resolve); got != want {
			t.Errorf("%s Match = %v, Evaluate = %v", tc.op, got, want)
		}
	}
	for _, op := range fieldCompareOps {
		for _, missing := range []string{"left", "right", "both"} {
			left, right := any("open"), any("shut")
			switch missing {
			case "left":
				left = nil
			case "right":
				right = nil
			case "both":
				left, right = nil, nil
			}
			n := Node{Op: op, Ref: "left", ValRef: "right"}
			resolve := fieldCompareResolver(left, right)
			p, err := Compile(n)
			if err != nil {
				t.Fatalf("Compile(%+v): %v", n, err)
			}
			want, _ := Evaluate(n, resolve)
			if want {
				t.Errorf("%s with %s absent: Evaluate = true, want deny", op, missing)
			}
			if got := p.Match(resolve); got != want {
				t.Errorf("%s with %s absent: Match = %v, Evaluate = %v", op, missing, got, want)
			}
		}
	}
	// A hand-built ValRef on an operator Parse refuses still agrees with
	// Evaluate's denial rather than falling into regex handling.
	for _, op := range []string{OpRegex, OpEmpty, OpNotEmpty, OpIn, OpNotIn} {
		n := Node{Op: op, Ref: "left", ValRef: "right"}
		resolve := fieldCompareResolver("open", "open")
		p, err := Compile(n)
		if err != nil {
			t.Fatalf("Compile(%+v): %v", n, err)
		}
		want, _ := Evaluate(n, resolve)
		if want {
			t.Errorf("Evaluate(%s with val_ref) = true, want deny", op)
		}
		if got := p.Match(resolve); got != want {
			t.Errorf("%s with val_ref: Match = %v, Evaluate = %v", op, got, want)
		}
	}
}

func TestFieldCompareExpr(t *testing.T) {
	forms := []struct {
		src string
		op  string
	}{
		{"a:@b", OpEq},
		{"a!:@b", OpNe},
		{"a>@b", OpGt},
		{"a>=@b", OpGte},
		{"a<@b", OpLt},
		{"a<=@b", OpLte},
		{"a:~@b", OpContains},
		{"a:^@b", OpStartsWith},
	}
	for _, tc := range forms {
		n, errs := ParseExpr(tc.src, nil)
		if len(errs) > 0 {
			t.Errorf("ParseExpr(%q) errs %v", tc.src, errs)
			continue
		}
		if n.Op != tc.op || n.Ref != "a" || n.ValRef != "b" || n.Val != nil {
			t.Errorf("ParseExpr(%q) = %+v, want op %s ref a val_ref b nil val", tc.src, n, tc.op)
		}
		if got := FormatExpr(n); got != tc.src {
			t.Errorf("FormatExpr(%+v) = %q, want %q", n, got, tc.src)
		}
		back, errs := ParseExpr(FormatExpr(n), nil)
		if len(errs) > 0 {
			t.Errorf("reparse %q errs %v", FormatExpr(n), errs)
		} else if !reflect.DeepEqual(back, n) {
			t.Errorf("reparse %q = %+v, want %+v", FormatExpr(n), back, n)
		}
	}

	lit, errs := ParseExpr(`a:"@b"`, nil)
	if len(errs) > 0 {
		t.Fatalf("ParseExpr quoted literal errs %v", errs)
	}
	if lit.Op != OpEq || lit.Ref != "a" || lit.Val != "@b" || lit.ValRef != "" {
		t.Errorf(`ParseExpr("a:\"@b\"") = %+v, want eq with literal @b`, lit)
	}
	if got := FormatExpr(lit); got != `a:"@b"` {
		t.Errorf("FormatExpr(%+v) = %q, want quoted literal", lit, got)
	}
	back, errs := ParseExpr(FormatExpr(lit), nil)
	if len(errs) > 0 {
		t.Errorf("reparse quoted literal errs %v", errs)
	} else if !reflect.DeepEqual(back, lit) {
		t.Errorf("reparse quoted literal = %+v, want %+v", back, lit)
	}

	s := testSchema()
	if _, errs := ParseExpr("title:@bogus", s); len(errs) == 0 {
		t.Error("unknown right ref with schema must error")
	}
	known, errs := ParseExpr("title:@amount", s)
	if len(errs) > 0 {
		t.Fatalf("known right ref errs %v", errs)
	}
	if known.Op != OpEq || known.Ref != "title" || known.ValRef != "amount" {
		t.Errorf("title:@amount = %+v", known)
	}
}

func TestRefsAndMapRefs(t *testing.T) {
	makeTree := func() Node {
		return Node{Op: OpAnd, Args: []Node{
			{Op: OpEq, Ref: "a", ValRef: "b"},
			{Op: OpOr, Args: []Node{
				{Op: OpNe, Ref: "b", ValRef: "c"},
				{Op: OpGt, Ref: "a", ValRef: "d"},
			}},
		}}
	}
	original := makeTree()
	refs := Refs(original)
	wantRefs := []string{"a", "b", "c", "d"}
	if !reflect.DeepEqual(refs, wantRefs) {
		t.Errorf("Refs = %v, want %v", refs, wantRefs)
	}

	mapped := MapRefs(original, func(ref string) string { return "x." + ref })
	if !reflect.DeepEqual(original, makeTree()) {
		t.Error("MapRefs must leave the input tree unchanged")
	}
	if got := Refs(mapped); !reflect.DeepEqual(got, []string{"x.a", "x.b", "x.c", "x.d"}) {
		t.Errorf("Refs(MapRefs) = %v", got)
	}
	if mapped.Args[0].Ref != "x.a" || mapped.Args[0].ValRef != "x.b" {
		t.Errorf("MapRefs first leaf = %+v", mapped.Args[0])
	}
	if mapped.Args[1].Args[1].Ref != "x.a" || mapped.Args[1].Args[1].ValRef != "x.d" {
		t.Errorf("MapRefs nested leaf = %+v", mapped.Args[1].Args[1])
	}
}

func TestFieldCompareWords(t *testing.T) {
	s := testSchema()
	n := Node{Op: OpNe, Ref: "ticket.status", ValRef: "amount"}
	if got := SummarizeWithSchema(n, s); got != "Status is not Amount" {
		t.Errorf("SummarizeWithSchema = %q, want %q", got, "Status is not Amount")
	}
	if got := Summarize(n); got != "ticket.status is not amount" {
		t.Errorf("Summarize = %q", got)
	}
	if got := Describe(n); len(got) != 1 || got[0] != "ticket.status must not equal amount" {
		t.Errorf("Describe = %q", got)
	}
	if got := DescribeText(n.Canonical()); len(got) != 1 || got[0] != "ticket.status must not equal amount" {
		t.Errorf("DescribeText = %q", got)
	}
	if got := DescribeAs(n, VoiceStatement); len(got) != 1 || got[0] != "ticket.status is not amount" {
		t.Errorf("DescribeAs statement = %q", got)
	}
}

func TestFieldCompareAllocation(t *testing.T) {
	// Step 5's invariant: Match allocates nothing for a tree with no
	// ValRef, while a field comparison resolves and parses at match time
	// and so may allocate (a date comparison does).
	fixed, err := Compile(Node{Op: OpEq, Ref: "a", Val: "open"})
	if err != nil {
		t.Fatal(err)
	}
	if allocs := testing.AllocsPerRun(100, func() { fixed.Match(fieldCompareResolver("open", nil)) }); allocs != 0 {
		t.Errorf("no-ValRef tree allocated %v per run, want 0", allocs)
	}
	p, err := Compile(Node{Op: OpBefore, Ref: "left", ValRef: "right"})
	if err != nil {
		t.Fatal(err)
	}
	resolve := fieldCompareResolver("2024-01-01", "2024-01-02")
	if !p.Match(resolve) {
		t.Fatal("date field comparison should hold")
	}
	if allocs := testing.AllocsPerRun(100, func() { p.Match(resolve) }); allocs == 0 {
		t.Error("date field comparison allocated 0, comment says it may allocate when parsing a date")
	}
}
