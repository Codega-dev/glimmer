package predicate

import (
	"strings"
	"testing"
)

// Acceptance 1: RefValue/ValueRef round trip, including Canonical then
// Decode, and false for other shapes.
func TestRefValueAndValueRef(t *testing.T) {
	if ref, ok := ValueRef(RefValue("actor.id")); !ok || ref != "actor.id" {
		t.Fatalf("ValueRef(RefValue) = %q,%v, want actor.id,true", ref, ok)
	}
	n := Node{Op: OpEq, Ref: "a", Val: RefValue("actor.id")}
	d, err := Decode(n.Canonical())
	if err != nil {
		t.Fatal(err)
	}
	if ref, ok := ValueRef(d.Val); !ok || ref != "actor.id" {
		t.Fatalf("after Canonical/Decode ValueRef = %q,%v", ref, ok)
	}
	for _, v := range []any{
		"actor.id", 3, float64(3), []any{"actor.id"},
		RefValue(""), map[string]any{"ref": ""},
		map[string]any{"widget": "w", "field": "f"},
		map[string]any{"ref": "actor.id", "extra": 1},
		nil,
	} {
		if _, ok := ValueRef(v); ok {
			t.Errorf("ValueRef(%#v) = true, want false", v)
		}
	}
}

// Acceptance 2: Evaluate and Program.Match agree on ref-valued leaves.
func TestRefValueEvaluationAgrees(t *testing.T) {
	cases := []struct {
		op        string
		left, ref string
	}{
		{OpEq, "same", "same"},
		{OpEq, "left", "right"},
		{OpNe, "same", "same"},
		{OpNe, "left", "right"},
		{OpGt, "10", "2"},
		{OpGt, "2", "10"},
		{OpGte, "10", "10"},
		{OpGte, "2", "10"},
		{OpLt, "2", "10"},
		{OpLt, "10", "2"},
		{OpLte, "10", "10"},
		{OpLte, "10", "2"},
		{OpBefore, "2024-01-01", "2024-01-02"},
		{OpBefore, "2024-01-02", "2024-01-01"},
		{OpAfter, "2024-01-02", "2024-01-01"},
		{OpAfter, "2024-01-01", "2024-01-02"},
		{OpContains, "hello world", "world"},
		{OpContains, "hello", "world"},
		{OpStartsWith, "hello world", "hello"},
		{OpStartsWith, "hello world", "world"},
	}
	for _, tc := range cases {
		n := Node{Op: tc.op, Ref: "a", Val: RefValue("b")}
		resolve := Resolver(func(ref string) any {
			if ref == "a" {
				return tc.left
			}
			return tc.ref
		})
		got, _ := Evaluate(n, resolve)
		p, err := Compile(n)
		if err != nil {
			t.Fatalf("%s: Compile: %v", tc.op, err)
		}
		if m := p.Match(resolve); m != got {
			t.Errorf("%s (%q vs %q): Evaluate=%v Match=%v", tc.op, tc.left, tc.ref, got, m)
		}
		// Absent referenced value: false for every operator.
		absent := Resolver(func(ref string) any {
			if ref == "a" {
				return tc.left
			}
			return nil
		})
		if got, _ := Evaluate(n, absent); got {
			t.Errorf("%s absent: Evaluate=true, want false", tc.op)
		}
		if p.Match(absent) {
			t.Errorf("%s absent: Match=true, want false", tc.op)
		}
		// Empty referenced value is absent too.
		empty := Resolver(func(ref string) any {
			if ref == "a" {
				return tc.left
			}
			return ""
		})
		if got, _ := Evaluate(n, empty); got {
			t.Errorf("%s empty: Evaluate=true, want false", tc.op)
		}
		if p.Match(empty) {
			t.Errorf("%s empty: Match=true, want false", tc.op)
		}
	}
}

// Acceptance 3: ref values refused on in/not_in/regex/empty/not_empty and
// unknown refs; error names the ref.
func TestParseRefValueValidation(t *testing.T) {
	valid := func(ref string) bool { return ref == "a" || ref == "b" }
	for _, op := range []string{OpIn, OpNotIn, OpRegex, OpEmpty, OpNotEmpty} {
		n := Node{Op: op, Ref: "a", Val: RefValue("b")}
		_, err := Parse(n.Canonical(), valid)
		if err == nil || !strings.Contains(err.Error(), "b") {
			t.Errorf("%s ref value: err=%v, want error naming b", op, err)
		}
	}
	// Unknown ref value.
	n := Node{Op: OpEq, Ref: "a", Val: RefValue("zz")}
	if _, err := Parse(n.Canonical(), valid); err == nil || !strings.Contains(err.Error(), "zz") {
		t.Errorf("unknown ref value: err=%v, want error naming zz", err)
	}
	// A valid ref value parses.
	if _, err := Parse(Node{Op: OpEq, Ref: "a", Val: RefValue("b")}.Canonical(), valid); err != nil {
		t.Errorf("valid ref value: %v", err)
	}
	// Canonical/Decode/Normalize carry it through unchanged.
	n = Node{Op: OpEq, Ref: "a", Val: RefValue("b")}
	if got := Normalize(n); got.Op != n.Op || got.Ref != n.Ref {
		t.Fatalf("Normalize changed leaf: %+v", got)
	}
	if ref, ok := ValueRef(Normalize(n).Val); !ok || ref != "b" {
		t.Fatalf("Normalize lost ref value: %#v", Normalize(n).Val)
	}
}

// Acceptance 4: words render ref text / referenced field's label.
func TestRefValueWords(t *testing.T) {
	n := Node{Op: OpEq, Ref: "owner", Val: RefValue("actor.id")}
	s := SliceSchema([]Field{
		{Ref: "owner", Label: "Owner", Kind: KindText},
		{Ref: "actor.id", Label: "The person", Kind: KindText, AsValue: true},
	})
	if got := SummarizeWithSchema(n, s); !strings.Contains(got, "The person") {
		t.Errorf("SummarizeWithSchema = %q, want referenced Label", got)
	}
	for name, got := range map[string]string{
		"Summarize":  Summarize(n),
		"Describe":   strings.Join(Describe(n), "\n"),
		"DescribeAs": strings.Join(DescribeAs(n, VoiceStatement), "\n"),
	} {
		if !strings.Contains(got, "actor.id") || strings.Contains(got, "map[") {
			t.Errorf("%s = %q, want ref text and no Go map", name, got)
		}
	}
	if got := DescribeText(n.Canonical()); len(got) == 0 || strings.Contains(strings.Join(got, "\n"), "map[") {
		t.Errorf("DescribeText = %v", got)
	}
}

// Acceptance 5: typed expression form round trips, and a literal that
// looks like the written form stays a literal.
func TestRefValueExprRoundTrip(t *testing.T) {
	s := SliceSchema([]Field{
		{Ref: "a", Label: "A", Kind: KindText},
		{Ref: "b", Label: "B", Kind: KindText, AsValue: true},
	})
	n := Node{Op: OpEq, Ref: "a", Val: RefValue("b")}
	got, errs := ParseExpr(FormatExpr(n), s)
	if len(errs) != 0 {
		t.Fatalf("ParseExpr(%q): %v", FormatExpr(n), errs)
	}
	if got.Op != n.Op || got.Ref != n.Ref {
		t.Fatalf("round trip = %+v, want %+v", got, n)
	}
	if ref, ok := ValueRef(got.Val); !ok || ref != "b" {
		t.Fatalf("round trip Val = %#v, want ref b", got.Val)
	}
	// A literal "@b" (quoted) stays a literal string.
	lit := Node{Op: OpEq, Ref: "a", Val: "@b"}
	got, errs = ParseExpr(FormatExpr(lit), s)
	if len(errs) != 0 {
		t.Fatalf("literal round trip: %v", errs)
	}
	if _, ok := ValueRef(got.Val); ok || got.Val != "@b" {
		t.Fatalf("literal round trip Val = %#v, want string @b", got.Val)
	}
}
