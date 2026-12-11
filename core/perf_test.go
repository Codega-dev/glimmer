package core

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// TestPerfSampleCountsRasters pins the tracing contract the hot-idle
// diagnostic relies on: with tracing on, each re-rasterization is
// counted once under the widget id; a settled widget contributes nothing
// further; sampling drains the counters.
func TestPerfSampleCountsRasters(t *testing.T) {
	SetPerfTracing(true)
	defer SetPerfTracing(false)
	PerfSample() // drain anything left over by other tests

	w := NewBaseWidget("w")
	w.SetBounds(render.Rect{X: 0, Y: 0, W: 10, H: 10})
	s := canvas.NewCPUSurface(10, 10)

	// First draw rasters (fresh widget): exactly one count.
	w.DrawCachedSelf(s, nil)
	if got := PerfSample(); len(got) != 1 || got[0].ID != "w" || got[0].Rasts != 1 {
		t.Fatalf("sample = %+v, want one raster for w", got)
	}

	// Settled draws are cache hits: no counts, so an idle tree is silent.
	w.DrawCachedSelf(s, nil)
	w.DrawCachedSelf(s, nil)
	if got := PerfSample(); len(got) != 0 {
		t.Fatalf("sample = %+v, want nothing for settled draws", got)
	}

	// Repaint re-arms exactly one raster.
	w.Repaint()
	w.DrawCachedSelf(s, nil)
	if got := PerfSample(); len(got) != 1 || got[0].Rasts != 1 {
		t.Fatalf("sample = %+v, want one raster after Repaint", got)
	}
}

// TestPerfTraceOffIsSilent pins the zero-cost default: untraced draws
// record nothing.
func TestPerfTraceOffIsSilent(t *testing.T) {
	SetPerfTracing(false)
	w := NewBaseWidget("w-off")
	w.SetBounds(render.Rect{X: 0, Y: 0, W: 10, H: 10})
	s := canvas.NewCPUSurface(10, 10)
	w.DrawCachedSelf(s, nil)
	if got := PerfSample(); len(got) != 0 {
		t.Fatalf("sample = %+v, want nothing while tracing is off", got)
	}
}

// TestPerfSampleNamesTheInvalidator pins the mark capture: a bounds
// change records kind=bounds with a stack pointing at the caller, and
// sampling clears marks as well as counts.
func TestPerfSampleNamesTheInvalidator(t *testing.T) {
	SetPerfTracing(true)
	defer SetPerfTracing(false)
	PerfSample() // drain anything left over by other tests
	w := NewBaseWidget("w-mark")
	w.SetBounds(render.Rect{X: 0, Y: 0, W: 10, H: 10})
	s := canvas.NewCPUSurface(10, 10)
	w.DrawCachedSelf(s, nil)
	got := PerfSample()
	if len(got) != 1 || got[0].Mark != "bounds" {
		t.Fatalf("sample = %+v, want one bounds-marked raster", got)
	}
	if !strings.Contains(got[0].Stack, "TestPerfSampleNamesTheInvalidator") {
		t.Fatalf("stack = %q, want this test as the invalidator", got[0].Stack)
	}
	w.DrawCachedSelf(s, nil)
	if got := PerfSample(); len(got) != 0 {
		t.Fatalf("sample after drain = %+v, want empty (counts and marks reset)", got)
	}
}
