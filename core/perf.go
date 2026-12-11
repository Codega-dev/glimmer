package core

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

// Frame raster tracing. Off by default (zero overhead beyond one atomic
// load per mark/raster): the host enables it with --perf
// to find widgets that re-rasterize every frame — the usual shape of a
// mysteriously hot idle window is one small always-dirty widget, or a
// root that never settles.
//
// Counts live here (next to DrawCachedSelf, the only re-raster point) and
// marks live at the invalidation points (Repaint / RepaintSelf / SetBounds
// changes), so any host — the live window, page-render, widget shots —
// can sample without depending on the app shell.
var perfTracing atomic.Bool

// perfMu guards perfCounts and perfMarks; touched only while tracing.
var perfMu sync.Mutex
var perfCounts = map[string]int{}

// perfMark records how a widget got dirty, with the call stack that
// caused it. The stored stack refreshes every markRefresh marks so a
// per-frame invalidator (hundreds of marks per window) overwrites the
// stack from any one-off legitimate mark.
type perfMark struct {
	Kind  string // "repaint" | "self" | "bounds"
	Stack string
	Count int
}

var perfMarks = map[string]perfMark{}

// markRefresh re-captures the stack this often: a widget marked every
// frame lands here several times per sample window, so the stored stack
// converges on the frequent caller rather than the first mark.
const markRefresh = 128

// SetPerfTracing enables or disables frame raster tracing.
func SetPerfTracing(v bool) { perfTracing.Store(v) }

// noteRaster records one widget re-rasterization. Called from
// DrawCachedSelf's repaint branch; no-op unless tracing.
func noteRaster(id string) {
	if !perfTracing.Load() {
		return
	}
	perfMu.Lock()
	perfCounts[id]++
	perfMu.Unlock()
}

// noteMark records how id got dirty, with the call stack. Called from
// the invalidation points; no-op unless tracing. The stack names the
// invalidator — Repaint callers, bounds churn from Layout, etc. — which
// raster counts alone cannot show.
func noteMark(id, kind string) {
	if !perfTracing.Load() {
		return
	}
	perfMu.Lock()
	defer perfMu.Unlock()
	m := perfMarks[id]
	m.Count++
	m.Kind = kind
	if m.Count == 1 || m.Count%markRefresh == 0 {
		m.Stack = rasterStack()
	}
	perfMarks[id] = m
}

// rasterStack captures the current goroutine's stack, trimmed to the
// frames above the runtime. Called with the tracer lock held.
func rasterStack() string {
	const depth = 12
	pcs := make([]uintptr, depth)
	n := runtime.Callers(4, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var b strings.Builder
	for i := 0; i < depth; i++ {
		f, more := frames.Next()
		if f.Function == "" {
			break
		}
		fn := f.Function
		if idx := strings.LastIndex(fn, "/"); idx >= 0 {
			fn = fn[idx+1:]
		}
		fmt.Fprintf(&b, "%s:%d %s\n", f.File, f.Line, fn)
		if !more {
			break
		}
	}
	return b.String()
}

// PerfOffender is one widget's raster count within a sample window,
// plus how it got dirty (and how often it was marked).
type PerfOffender struct {
	ID    string
	Rasts int
	Mark  string
	Marks int
	Stack string
}

// PerfSample returns the raster counts accumulated since the last sample
// (or tracing start) and resets counts and marks. Top offenders first.
func PerfSample() []PerfOffender {
	perfMu.Lock()
	out := make([]PerfOffender, 0, len(perfCounts))
	for id, n := range perfCounts {
		o := PerfOffender{ID: id, Rasts: n}
		if m, ok := perfMarks[id]; ok {
			o.Mark = m.Kind
			o.Marks = m.Count
			o.Stack = m.Stack
		}
		out = append(out, o)
	}
	// Marks without a raster still keep the window drawing (each one moves the
	// frame generation), and an uncached widget never rasters at all, so
	// report marked-only widgets too.
	for id, m := range perfMarks {
		if _, ok := perfCounts[id]; ok {
			continue
		}
		out = append(out, PerfOffender{ID: id, Mark: m.Kind, Marks: m.Count, Stack: m.Stack})
	}
	perfCounts = map[string]int{}
	perfMarks = map[string]perfMark{}
	perfMu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].Rasts != out[j].Rasts {
			return out[i].Rasts > out[j].Rasts
		}
		return out[i].Marks > out[j].Marks
	})
	return out
}
