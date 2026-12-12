package conformance

import "testing"

func TestRunSortsAndSkipsDisabled(t *testing.T) {
	ruleA := Rule{Name: "a", Severity: Blocking, Check: func(Config) []Finding {
		return []Finding{
			{File: "b.go", Line: 5, Rule: "a", Message: "b5"},
			{File: "a.go", Line: 9, Rule: "a", Message: "a9"},
			{File: "a.go", Line: 2, Rule: "a", Message: "a2"},
		}
	}}
	ruleB := Rule{Name: "b", Severity: Advisory, Check: func(Config) []Finding {
		return []Finding{
			{File: "a.go", Line: 2, Rule: "b", Message: "a2b"},
			{File: "c.go", Line: 1, Rule: "b", Message: "c1"},
		}
	}}
	both := []Rule{ruleA, ruleB}

	got := Run(Config{}, both)
	want := []Finding{
		{File: "a.go", Line: 2, Rule: "a", Message: "a2"},
		{File: "a.go", Line: 2, Rule: "b", Message: "a2b"},
		{File: "a.go", Line: 9, Rule: "a", Message: "a9"},
		{File: "b.go", Line: 5, Rule: "a", Message: "b5"},
		{File: "c.go", Line: 1, Rule: "b", Message: "c1"},
	}
	assertFindingsEqual(t, got, want)

	got = Run(Config{Enabled: map[string]bool{"b": false}}, both)
	want = []Finding{
		{File: "a.go", Line: 2, Rule: "a", Message: "a2"},
		{File: "a.go", Line: 9, Rule: "a", Message: "a9"},
		{File: "b.go", Line: 5, Rule: "a", Message: "b5"},
	}
	assertFindingsEqual(t, got, want)
}

func assertFindingsEqual(t *testing.T, got, want []Finding) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d findings, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("finding %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}
