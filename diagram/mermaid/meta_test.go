package mermaid

import (
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

func TestMeta_PosLineRoundTrip(t *testing.T) {
	for _, id := range []string{"A", "n1", "Idle (no scan)", `say "hi"`, `back\slash`, "a,b", "e.f", "ünï"} {
		line := posLine(id, diagram.Point{X: -12, Y: 40})
		got, ok := parseGlimmerPos(line)
		if !ok || got.id != id || got.at != (diagram.Point{X: -12, Y: 40}) {
			t.Errorf("%q -> %q -> %+v %v", id, line, got, ok)
		}
	}
	if got := posLine("A", diagram.Point{X: 120, Y: 40}); got != "%% glimmer: pos A 120,40" {
		t.Errorf("plain id: %q", got)
	}
	if got := posLine("Idle (no scan)", diagram.Point{X: 300, Y: 40}); got != `%% glimmer: pos "Idle (no scan)" 300,40` {
		t.Errorf("quoted id: %q", got)
	}
	for _, bad := range []string{"%% glimmer: pos A", "%% glimmer: pos A 1;2", `%% glimmer: pos "A 1,2`, "%% glimmer: via A 1,2", "%% glimmer: pos  3,4", "%% glimmer: pos A x,2"} {
		if _, ok := parseGlimmerPos(bad); ok {
			t.Errorf("%q must not parse", bad)
		}
	}
}

func TestMeta_ReadsPositions(t *testing.T) {
	src := "flowchart TD\n" +
		"  A --> B\n" +
		"  C[\"Idle (no scan)\"]\n" +
		"%% glimmer: pos A 120,40\n" +
		"%% glimmer: pos \"Idle (no scan)\" 300,40\n" + // a label is not an id: stale
		"%% glimmer: pos C 5,6\n" +
		"%% glimmer: pos C 7,8\n" + // the last record for an id wins
		"%% glimmer: pos GONE 1,1\n" + // no such node: ignored
		"%% glimmer: via A B 1,2 3,4\n" + // a record this reader does not know
		"%% glimmer: pos B oops\n" +
		"%% plain comment\n"
	d := mustParse(t, src)
	if got := nodeOf(t, d, "A").Pos; got == nil || *got != (diagram.Point{X: 120, Y: 40}) {
		t.Errorf("A.Pos = %v", got)
	}
	if got := nodeOf(t, d, "C").Pos; got == nil || *got != (diagram.Point{X: 7, Y: 8}) {
		t.Errorf("C.Pos = %v", got)
	}
	if nodeOf(t, d, "B").Pos != nil {
		t.Error("B has no valid record")
	}
	var kinds []string
	for _, st := range d.Source.Stmts[3:] {
		kinds = append(kinds, st.Kind)
	}
	want := []string{"glimmer", "glimmer", "glimmer", "glimmer", "glimmer", "glimmer", "glimmer", "comment"}
	if len(kinds) != len(want) {
		t.Fatalf("kinds %v", kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Errorf("stmt %d kind %s, want %s", i+3, kinds[i], want[i])
		}
	}
	if r := d.Source.Stmts[3].Refs; len(r) != 1 || r[0] != (diagram.Ref{Elem: "node:A", Part: "pos"}) {
		t.Errorf("refs of a position: %v", r)
	}
	if r := d.Source.Stmts[4].Refs; len(r) != 1 || r[0] != (diagram.Ref{Elem: "doc", Part: "glimmer"}) {
		t.Errorf("a stale record is kept as a doc record: %v", r)
	}
	if len(d.Raw) != 0 {
		t.Errorf("metadata lines are not raw: %q", rawTexts(d))
	}
}

func TestMeta_AnywhereAndNonGraph(t *testing.T) {
	// Positions may sit anywhere: Mermaid reads every one as a comment.
	d := mustParse(t, "%% glimmer: pos A 1,2\nflowchart TD\nA\n")
	if p := nodeOf(t, d, "A").Pos; p == nil || *p != (diagram.Point{X: 1, Y: 2}) {
		t.Errorf("A.Pos = %v", p)
	}
	// A diagram kind with no graph keeps the line without applying it.
	d = mustParse(t, "timeline\n  title x\n%% glimmer: pos A 1,2\n")
	if d.Kind != diagram.KindUnsupported {
		t.Fatalf("kind %s", d.Kind)
	}
}
