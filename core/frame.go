package core

import (
	"sync/atomic"

	"github.com/ricochet2200/glimmer/internal/measured"
)

// Frame invalidation. The live window redraws only when something could have
// changed what is on screen, so an idle window costs the GPU nothing: the host
// compares FrameGeneration against the value it saw at its last draw and keeps
// the previous frame when they match.
//
// The counter is bumped from every invalidation point the widget model already
// has — Repaint, RepaintSelf, a SetBounds that moves the
// rect, visibility / enabled / child-list changes, a new cache layer — plus the
// places outside the widget tree that change pixels: the dispatcher when input
// arrives, focus changes, popups and overlays appearing or leaving.
//
// **invariant:** any change to what a widget paints reaches MarkFrameDirty,
// directly or through one of the calls above. A widget that animates (a caret,
// a spinner, a timed toast) marks itself on each frame it changes; a widget that
// paints straight from a field mutated elsewhere marks when the field moves.
// Breaking this leaves stale pixels on screen until the next input event.
//
// Atomic because data sources may invalidate from their fetch goroutines.
var frameGen atomic.Uint64

// ForgetMeasures makes every container measure its content afresh. A container gives an
// answer it gave before until something is invalidated or a size hint is set. Everything
// that marks a widget calls this already. It is for a change nothing marked: a host that
// measures by itself, or a widget that writes fields of what it holds to try one
// arrangement after another in a single Measure. It does not mark the frame.
func ForgetMeasures() { measured.Forget() }

// MarkFrameDirty records that the next frame may differ from the last one
// drawn. Cheap enough to call on every invalidation.
func MarkFrameDirty() {
	frameGen.Add(1)
	ForgetMeasures()
}

// FrameGeneration returns the invalidation count. Hosts snapshot it before
// laying out or drawing and redo the work only when it has moved since.
func FrameGeneration() uint64 { return frameGen.Load() }

// invalidate is the single bookkeeping point for widget invalidations: the
// frame counter for the host's redraw decision, and the perf tracer's mark
// with the call stack that caused it.
func invalidate(id, kind string) {
	ForgetMeasures()
	invalidatePlace(id, kind)
}

// invalidatePlace is invalidate for a widget that moved and kept its size: the frame
// differs, and every remembered measurement still holds (see internal/measured).
func invalidatePlace(id, kind string) {
	frameGen.Add(1)
	noteMark(id, kind)
}

// Shown reports whether w can be on screen this frame as far as the widget
// tree knows: it and every ancestor are visible and it has a non-empty rect
// (hidden children are collapsed to an empty one at layout). A widget that
// animates from Update — a spinner, a shimmer, a pulse — gates its per-frame
// invalidation on Shown, so a hidden one doesn't keep an idle window drawing.
// Inactive stacked pages never reach Update at all (the update walk follows
// Children, which exposes only the active page).
func Shown(w Widget) bool {
	if w == nil {
		return false
	}
	if b := w.Base().Bounds(); b.W <= 0 || b.H <= 0 {
		return false
	}
	for x := w; x != nil; x = x.Parent() {
		bw := x.Base()
		if bw == nil || !bw.IsVisible() {
			return false
		}
	}
	return true
}
