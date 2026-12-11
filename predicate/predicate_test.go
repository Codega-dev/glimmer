package predicate

import (
	"strings"
	"testing"
)

func mustParse(t *testing.T, text string) Node {
	t.Helper()
	n, err := Parse(text, nil)
	if err != nil {
		t.Fatalf("Parse(%q): %v", text, err)
	}
	return n
}

func resolverOf(vars map[string]any) Resolver {
	return func(ref string) any { return vars[ref] }
}

func TestParseRequiresVersionPrefix(t *testing.T) {
	if _, err := Parse(`{"op":"eq","ref":"a","val":"1"}`, nil); err == nil {
		t.Error("missing version prefix must fail")
	}
	if _, err := Parse("", nil); err == nil {
		t.Error("empty text must fail")
	}
}

func TestParseNormalizesAliases(t *testing.T) {
	n := mustParse(t, `v2:{"op":"equals","ref":"a","val":"1"}`)
	if n.Op != OpEq {
		t.Errorf("op = %q, want canonical %q", n.Op, OpEq)
	}
	n = mustParse(t, `v2:{"op":"is_one_of","ref":"a","val":["x"]}`)
	if n.Op != OpIn {
		t.Errorf("op = %q, want canonical %q", n.Op, OpIn)
	}
	if _, err := Parse(`v2:{"op":"frob","ref":"a"}`, nil); err == nil {
		t.Error("unknown op must fail")
	}
}

func TestParseValidatesShape(t *testing.T) {
	for _, doc := range []string{
		`v2:{"op":"and","args":[]}`,
		`v2:{"op":"not","args":[{"op":"eq","ref":"a","val":"1"}]}`,
		`v2:{"op":"eq","val":"1"}`,
		`v2:{"op":"regex","ref":"a","val":"(["}`,
	} {
		if _, err := Parse(doc, nil); err == nil {
			t.Errorf("Parse(%q) should fail", doc)
		}
	}
	refused := false
	if _, err := Parse(`v2:{"op":"eq","ref":"bogus","val":"1"}`, func(r string) bool { return r == "ok" }); err != nil {
		refused = true
	}
	if !refused {
		t.Error("ref validator must reject unknown refs")
	}
}

func TestCanonicalRoundTrip(t *testing.T) {
	n := mustParse(t, `v2:{"op":"and","args":[{"op":"gte","ref":"data.score","val":"3","msg":"low"}]}`)
	m, err := Parse(n.Canonical(), nil)
	if err != nil {
		t.Fatalf("re-parse canonical: %v", err)
	}
	if m.Op != OpAnd || len(m.Args) != 1 || m.Args[0].Op != OpGte {
		t.Errorf("round trip = %+v", m)
	}
}

func TestEvaluateComparisons(t *testing.T) {
	resolve := resolverOf(map[string]any{
		"ticket.component": "glimmer/inputs/alert",
		"data.score":       "5",
		"data.patch":       "",
		"ticket.source":    "visual",
	})
	cases := []struct {
		node string
		want bool
	}{
		{`{"op":"not_empty","ref":"ticket.component"}`, true},
		{`{"op":"not_empty","ref":"data.patch"}`, false},
		{`{"op":"eq","ref":"ticket.component","val":"glimmer/inputs/alert"}`, true},
		{`{"op":"ne","ref":"ticket.component","val":"unknown"}`, true},
		{`{"op":"contains","ref":"ticket.component","val":"inputs"}`, true},
		{`{"op":"starts_with","ref":"ticket.component","val":"glimmer/"}`, true},
		{`{"op":"in","ref":"ticket.source","val":["runtime","visual"]}`, true},
		{`{"op":"not_in","ref":"ticket.source","val":["human"]}`, true},
		{`{"op":"gte","ref":"data.score","val":"3"}`, true},
		{`{"op":"lt","ref":"data.score","val":"3"}`, false},
		{`{"op":"empty","ref":"data.patch"}`, true},
		{`{"op":"regex","ref":"ticket.component","val":"^glimmer/"}`, true},
	}
	for _, tc := range cases {
		n, err := Parse("v2:"+tc.node, nil)
		if err != nil {
			t.Fatalf("parse %s: %v", tc.node, err)
		}
		if got, _ := Evaluate(n, resolve); got != tc.want {
			t.Errorf("eval %s = %v, want %v", tc.node, got, tc.want)
		}
	}
}

// TestEvaluateFoldsCaseAndTrims pins the two halves of the unified
// comparison: case folds and surrounding space is insignificant — the
// same comparison a compiled Program runs (docs/kb/field-conditions.md),
// so a spaced value equals its trimmed twin. Regex stays exact throughout.
func TestEvaluateFoldsCaseAndTrims(t *testing.T) {
	resolve := resolverOf(map[string]any{"ticket.component": "GLIMMER/INPUTS/Alert"})
	n := mustParse(t, `v2:{"op":"eq","ref":"ticket.component","val":"glimmer/inputs/alert"}`)
	if ok, _ := Evaluate(n, resolve); !ok {
		t.Error("eq should fold case")
	}
	n = mustParse(t, `v2:{"op":"contains","ref":"ticket.component","val":"INPUTS"}`)
	if ok, _ := Evaluate(n, resolve); !ok {
		t.Error("contains should fold case")
	}
	n = mustParse(t, `v2:{"op":"regex","ref":"ticket.component","val":"^glimmer/"}`)
	if ok, _ := Evaluate(n, resolve); ok {
		t.Error("regex must stay exact (patterns opt into (?i) themselves)")
	}
	n = mustParse(t, `v2:{"op":"regex","ref":"ticket.component","val":"(?i)^glimmer/"}`)
	if ok, _ := Evaluate(n, resolve); !ok {
		t.Error("regex with (?i) should match")
	}
	resolve = resolverOf(map[string]any{"data.n": "5"})
	n = mustParse(t, `v2:{"op":"eq","ref":"data.n","val":" 5 "}`)
	if ok, _ := Evaluate(n, resolve); !ok {
		t.Error("spaced eq must hold (comparison trims, matching Program)")
	}
}

func TestParseRejectsLegacyV1Envelope(t *testing.T) {
	if _, err := Parse(`v1:{"op":"eq","ref":"a","val":"1"}`, nil); err == nil {
		t.Error("legacy v1 envelope must fail since the migration completed")
	}
	n, err := Parse(`v2:{"op":"eq","ref":"a","val":"1"}`, nil)
	if err != nil || n.Op != OpEq {
		t.Errorf("v2 envelope must parse: %+v, %v", n, err)
	}
	if got := n.Canonical(); got != `v2:{"op":"eq","ref":"a","val":"1"}` {
		t.Errorf("canonical re-emits v2: %q", got)
	}
}

func TestEvaluateCombinatorsAndMessages(t *testing.T) {
	resolve := resolverOf(map[string]any{"a": "", "b": "x"})
	n := mustParse(t, `v2:{"op":"and","args":[{"op":"not_empty","ref":"a","msg":"need a"},{"op":"not_empty","ref":"b"}]}`)
	if ok, msg := Evaluate(n, resolve); ok || msg != "need a" {
		t.Errorf("and = (%v, %q), want (false, need a)", ok, msg)
	}
	n = mustParse(t, `v2:{"op":"or","msg":"nothing held","args":[{"op":"eq","ref":"a","val":"1"},{"op":"eq","ref":"b","val":"2"}]}`)
	if ok, msg := Evaluate(n, resolve); ok || msg != "nothing held" {
		t.Errorf("or = (%v, %q), want own msg", ok, msg)
	}
	n = mustParse(t, `v2:{"op":"not","arg":{"op":"empty","ref":"b"}}`)
	if ok, _ := Evaluate(n, resolve); !ok {
		t.Error("not empty b should allow (b is set)")
	}
	n = mustParse(t, `v2:{"op":"not","arg":{"op":"eq","ref":"b","val":"x"}}`)
	if ok, _ := Evaluate(n, resolve); ok {
		t.Error("not (b equals x) should deny")
	}
}

func TestEvaluateDeniesUnknownAndNilResolver(t *testing.T) {
	if ok, _ := Evaluate(Node{Op: "frob", Ref: "a"}, resolverOf(nil)); ok {
		t.Error("unknown op must deny")
	}
	if ok, _ := Evaluate(Node{Op: OpEq, Ref: "a", Val: "1"}, nil); ok {
		t.Error("nil resolver must deny")
	}
}

func TestDescribeRendersWords(t *testing.T) {
	n := mustParse(t, `v2:{"op":"and","args":[{"op":"not_empty","ref":"ticket.component","msg":"no component"},{"op":"in","ref":"ticket.source","val":["runtime","human"]}]}`)
	got := Describe(n)
	want := []string{
		"all of:",
		"  ticket.component must be set (no component)",
		`  ticket.source must be one of ["runtime", "human"]`,
	}
	if len(got) != len(want) {
		t.Fatalf("describe = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] || strings.Contains(got[i], "v1:{") {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}
