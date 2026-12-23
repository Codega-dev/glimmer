package predicate

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/timefmt"
)

func TestZoneUTCEvaluateUnchanged(t *testing.T) {
	saved := time.Local
	time.Local = time.FixedZone("shift", -4*3600)
	t.Cleanup(func() { time.Local = saved })

	n := Node{Op: OpBefore, Ref: "v", Val: "2024-01-02T00:00:00Z"}
	resolve := Resolver(func(string) any { return "2024-01-01" })
	got, _ := Evaluate(n, resolve)
	if !got {
		t.Errorf("Evaluate = %v, want true (UTC unchanged)", got)
	}
	// EvaluateIn with UTC matches.
	got2, _ := EvaluateIn(n, resolve, time.UTC)
	if got2 != got {
		t.Errorf("EvaluateIn UTC = %v, want %v", got2, got)
	}
}

func TestZoneCompileInOrdersRows(t *testing.T) {
	saved := time.Local
	time.Local = time.FixedZone("shift", -4*3600)
	t.Cleanup(func() { time.Local = saved })

	n := Node{Op: OpAnd, Args: []Node{
		{Op: OpAfter, Ref: "v", Val: "2026-03-01 09:30:00"},
		{Op: OpBefore, Ref: "v", Val: "2026-03-01T14:30:00Z"},
	}}
	p, err := CompileIn(n, time.Local)
	if err != nil {
		t.Fatal(err)
	}
	resolve := Resolver(func(ref string) any { return "2026-03-01 10:00:00" })
	if !p.Match(resolve) {
		t.Fatal("row should be after 09:30 local and before 14:30Z")
	}
	ok, msg := EvaluateIn(n, resolve, time.Local)
	if !ok {
		t.Fatalf("EvaluateIn = false: %s", msg)
	}

	// The instant equals the one Detect returns.
	v, dok := timefmt.Detect("2026-03-01 10:00:00")
	if !dok {
		t.Fatal("Detect failed")
	}
	rt, rok := timefmt.ParseTimeIn("2026-03-01 10:00:00", time.Local)
	if !rok {
		t.Fatal("ParseTimeIn failed")
	}
	if !rt.Equal(v.T) {
		t.Fatalf("instant mismatch: %v vs %v", rt, v.T)
	}
}

func TestZoneMatchAllocatesNothing(t *testing.T) {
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
