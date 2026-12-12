package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// A fitting string creates no tooltip: no allocation, no child hosted, no
// dropped state.
func TestOverflowTip_FittingCreatesNoTooltip(t *testing.T) {
	matrixTheme(t)
	anchor := core.NewBaseWidget("anchor")
	var o overflowTip
	if got := o.fitted(anchor, "hi", 500); got != "hi" {
		t.Errorf("fitted(fitting) = %q, want it back verbatim", got)
	}
	if o.tip != nil {
		t.Errorf("fitting string created a tooltip; want nil")
	}
	if o.droppedNow() {
		t.Errorf("droppedNow = true for a fitting string")
	}
	if n := len(anchor.Children()); n != 0 {
		t.Errorf("fitting string hosted %d children; want none", n)
	}
	// No width proves nothing about the fit: report the string as fitting
	// rather than dropping everything on a widget with no width yet.
	if got := o.fitted(anchor, "a long string with no width", 0); got != "a long string with no width" {
		t.Errorf("fitted with availW=0 = %q, want the full string", got)
	}
	if o.tip != nil {
		t.Errorf("availW=0 created a tooltip; want nil")
	}
}

// A dropped string hosts one tooltip beneath the anchor, shows the full text
// after the hover delay, and hides on leave.
func TestOverflowTip_DroppedShowsFullTextOnHover(t *testing.T) {
	matrixTheme(t)
	anchor := core.NewBaseWidget("anchor")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	var o overflowTip
	full := "a much longer string than ten pixels can hold"
	got := o.fitted(anchor, full, 10)
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("fitted(dropped) = %q, want an ellipsis tail", got)
	}
	if !o.droppedNow() {
		t.Fatalf("droppedNow = false after dropping text")
	}
	if o.tip == nil {
		t.Fatalf("dropped string created no tooltip")
	}
	if o.tip.Text != full {
		t.Errorf("tooltip text = %q, want the full %q", o.tip.Text, full)
	}
	hosted := false
	for _, ch := range anchor.Children() {
		if ch == core.Widget(o.tip) {
			hosted = true
		}
	}
	if !hosted {
		t.Errorf("tooltip is not hosted beneath the anchor")
	}
	// A second dropped fit must not host a second tooltip.
	o.fitted(anchor, full+" more", 10)
	if n := len(anchor.Children()); n != 1 {
		t.Errorf("second drop hosted %d children; want exactly 1", n)
	}
	if o.tip.Text != full+" more" {
		t.Errorf("tooltip text = %q, want it tracking the latest full string", o.tip.Text)
	}

	o.tip.HoverDelay = 1
	anchor.OnHover(&core.HoverEvent{Entered: true})
	o.tip.Update()
	if !o.tip.Visible() {
		t.Fatalf("tooltip should be visible after the hover delay")
	}
	anchor.OnHover(&core.HoverEvent{Entered: false})
	o.tip.Update()
	if o.tip.Visible() {
		t.Errorf("tooltip should hide on hover leave")
	}
}

// noteDropped records a composer's summary as dropped with no width to fit
// against; an empty summary clears back to fitting.
func TestOverflowTip_NoteDroppedTracksSummary(t *testing.T) {
	matrixTheme(t)
	anchor := core.NewBaseWidget("anchor")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	var o overflowTip
	o.noteDropped(anchor, "alpha, beta")
	if !o.droppedNow() {
		t.Fatalf("noteDropped should report dropped")
	}
	if o.tip == nil || o.tip.Text != "alpha, beta" {
		t.Fatalf("noteDropped should host a tooltip carrying the summary")
	}
	o.noteDropped(anchor, "")
	if o.droppedNow() {
		t.Errorf("empty summary should clear back to fitting")
	}
	if o.tip.Visible() {
		t.Errorf("empty summary should hide the tooltip")
	}
}

// fittedWith routes through the caller's fitter: the stub's result is
// returned verbatim, a differing string records a drop (and hosts the tooltip
// with the full text), and an identical string records a fit.
func TestOverflowFittedWithUsesGivenFitter(t *testing.T) {
	matrixTheme(t)
	anchor := core.NewBaseWidget("anchor")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	stub := func(s string, w int) string {
		if w < 100 {
			return "stub…"
		}
		return s
	}
	var o overflowTip
	if got := o.fittedWith(anchor, "a much longer string than ten pixels can hold", 10, stub); got != "stub…" {
		t.Errorf("fittedWith = %q, want the stub's result", got)
	}
	if !o.droppedNow() {
		t.Errorf("droppedNow = false after the stub dropped text")
	}
	if o.tip == nil || o.tip.Text != "a much longer string than ten pixels can hold" {
		t.Errorf("tooltip should carry the full string, got %v", o.tip)
	}
	var o2 overflowTip
	if got := o2.fittedWith(anchor, "hi", 500, stub); got != "hi" {
		t.Errorf("fittedWith(fitting) = %q, want it back verbatim", got)
	}
	if o2.droppedNow() {
		t.Errorf("droppedNow = true for a string the stub kept")
	}
	if o2.tip != nil {
		t.Errorf("a kept string created a tooltip; want nil")
	}
}

// Syncing a fitting string hides the tooltip but detaches nothing: the child
// stays hosted, invisibly, for the next drop.
func TestOverflowTip_SyncHidesAndDetachesNothing(t *testing.T) {
	matrixTheme(t)
	anchor := core.NewBaseWidget("anchor")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	var o overflowTip
	full := "a much longer string than ten pixels can hold"
	o.fitted(anchor, full, 10)
	o.tip.HoverDelay = 1
	anchor.OnHover(&core.HoverEvent{Entered: true})
	o.tip.Update()
	if !o.tip.Visible() {
		t.Fatalf("precondition: tooltip should be visible after hover")
	}
	o.sync("hi")
	if o.tip.Visible() {
		t.Errorf("sync(fitting) should hide the tooltip")
	}
	if o.tip.Text != "hi" {
		t.Errorf("tooltip text = %q, want it tracking %q", o.tip.Text, "hi")
	}
	if n := len(anchor.Children()); n != 1 {
		t.Errorf("sync detached the tooltip (%d children); want it still hosted", n)
	}
	if o.droppedNow() {
		t.Errorf("droppedNow = true after syncing a fitting string")
	}
}
