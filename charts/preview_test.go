package charts

import (
	"testing"

	"github.com/ricochet2200/glimmer/data"
)

func fieldNames(fr data.Frame) []string {
	out := make([]string, len(fr.Fields))
	for i, f := range fr.Fields {
		out[i] = f.Name
	}
	return out
}

// A chart configured against a server the designer can't reach still has to
// show its own composition. The generic sample names its value column "value",
// so a layer bound to a server aggregate ("avg") resolved to nothing and the
// canvas rendered an empty pair of axes — which reads as a broken binding
// rather than as an absent server.
func TestPreviewTakesTheLayersOwnColumnNames(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkLine, X: "time", Y: "avg", Spread: "stddev", Count: "count", Uncertainty: UncertaintySD}}
	c.Preview()

	frames := c.Frames()
	if len(frames) != 1 {
		t.Fatalf("previewed %d frames, want 1", len(frames))
	}
	for _, want := range []string{"time", "avg", "stddev", "count"} {
		if frames[0].FieldIndex(want) < 0 {
			t.Errorf("preview frame has no %q column; fields are %v", want, fieldNames(frames[0]))
		}
	}
	// The band must actually resolve, not merely have its columns present.
	if len(c.resolved) == 0 {
		t.Fatal("preview resolved no series")
	}
	if !c.resolved[0].hasBand() {
		t.Error("a layer with a spread column and an SD uncertainty should preview with its band")
	}
}

// Explicit interval bounds preview as a ribbon too, bracketing the value.
func TestPreviewBracketsExplicitBounds(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkLine, X: "t", Y: "mean", Lo: "p5", Hi: "p95"}}
	c.Preview()

	fr := c.Frames()[0]
	lo, hi, mid := fr.FieldIndex("p5"), fr.FieldIndex("p95"), fr.FieldIndex("mean")
	if lo < 0 || hi < 0 || mid < 0 {
		t.Fatalf("preview frame fields are %v", fieldNames(fr))
	}
	for i := 0; i < fr.Len(); i++ {
		l, h, m := fr.Fields[lo].Num(i), fr.Fields[hi].Num(i), fr.Fields[mid].Num(i)
		if !(l < m && m < h) {
			t.Fatalf("sample %d: bounds %v..%v do not bracket the value %v", i, l, h, m)
		}
	}
}

// A chart nobody has configured keeps the generic two-series sample.
func TestPreviewFallsBackToTheGenericSample(t *testing.T) {
	c := NewChart("c")
	c.Preview()
	if got := len(c.Frames()); got != 2 {
		t.Fatalf("unbound preview produced %d frames, want the generic pair", got)
	}
}
