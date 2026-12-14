package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

type recordProbe struct {
	starts  int
	cancels int
	stops   []time.Duration
}

// newProbedRecordButton wires a RecordButton to a fake clock and counters.
// advance moves the clock; the widget never sleeps in tests.
func newProbedRecordButton(t *testing.T) (*RecordButton, *recordProbe, func(time.Duration)) {
	t.Helper()
	cur := time.Unix(1000, 0)
	t.Cleanup(clock.Set(clock.Fixed(cur)))
	rb := NewRecordButton("rec")
	p := &recordProbe{}
	rb.SubscribeRecordStart(func() { p.starts++ })
	rb.SubscribeRecordStop(func(held time.Duration) { p.stops = append(p.stops, held) })
	rb.SubscribeRecordCancel(func() { p.cancels++ })
	return rb, p, func(d time.Duration) { cur = cur.Add(d); clock.Set(clock.Fixed(cur)) }
}

func pressRecord(rb *RecordButton, pos render.Point) {
	rb.Base().OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pos})
}

func releaseRecord(rb *RecordButton, pos render.Point) {
	rb.Base().OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pos})
}

func TestRecordButtonHoldFiresStartThenStop(t *testing.T) {
	rb, p, advance := newProbedRecordButton(t)
	rb.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})

	pressRecord(rb, render.Point{X: 5, Y: 5})
	if p.starts != 1 {
		t.Fatalf("starts after press = %d, want 1", p.starts)
	}
	if !rb.Recording() {
		t.Fatal("Recording() = false while held, want true")
	}

	advance(2 * time.Second)
	releaseRecord(rb, render.Point{X: 5, Y: 5})
	if rb.Recording() {
		t.Fatal("Recording() = true after release, want false")
	}
	if len(p.stops) != 1 || p.stops[0] != 2*time.Second {
		t.Fatalf("stops = %v, want [2s]", p.stops)
	}
	if p.cancels != 0 {
		t.Fatalf("cancels = %d, want 0", p.cancels)
	}

	// Exactly one terminal event per start: a stray second release is a no-op.
	releaseRecord(rb, render.Point{X: 5, Y: 5})
	if p.starts != 1 || len(p.stops) != 1 || p.cancels != 0 {
		t.Fatalf("after stray release: starts=%d stops=%v cancels=%d, want 1/[2s]/0",
			p.starts, p.stops, p.cancels)
	}
}

func TestRecordButtonShortTapCancels(t *testing.T) {
	rb, p, advance := newProbedRecordButton(t)
	rb.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})

	pressRecord(rb, render.Point{X: 5, Y: 5})
	advance(100 * time.Millisecond) // < MotionDurationMedium (~250ms)
	releaseRecord(rb, render.Point{X: 5, Y: 5})

	if p.starts != 1 {
		t.Fatalf("starts = %d, want 1", p.starts)
	}
	if p.cancels != 1 {
		t.Fatalf("cancels = %d, want 1", p.cancels)
	}
	if len(p.stops) != 0 {
		t.Fatalf("stops = %v, want none", p.stops)
	}
}

func TestRecordButtonDragOffReleaseStillStops(t *testing.T) {
	rb, p, advance := newProbedRecordButton(t)
	rb.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})

	pressRecord(rb, render.Point{X: 5, Y: 5})
	advance(time.Second)
	// Cursor drags off the button: hover ends, but the dispatcher still
	// routes the release to the mouse-down target. The recording must end
	// with a Stop (losing audio is worse than an accidental capture).
	rb.Base().OnHover(&core.HoverEvent{Entered: false})
	releaseRecord(rb, render.Point{X: -100, Y: -100})

	if len(p.stops) != 1 || p.stops[0] != time.Second {
		t.Fatalf("stops = %v, want [1s]", p.stops)
	}
	if p.cancels != 0 {
		t.Fatalf("cancels = %d, want 0", p.cancels)
	}
}

func TestRecordButtonUnsubscribe(t *testing.T) {
	cur := time.Unix(1000, 0)
	t.Cleanup(clock.Set(clock.Fixed(cur)))
	rb := NewRecordButton("rec")

	calls := 0
	unsubStart := rb.SubscribeRecordStart(func() { calls++ })
	unsubStop := rb.SubscribeRecordStop(func(time.Duration) { calls++ })
	unsubCancel := rb.SubscribeRecordCancel(func() { calls++ })
	unsubStart()
	unsubStop()
	unsubCancel()

	pressRecord(rb, render.Point{X: 5, Y: 5})
	cur = cur.Add(time.Second)
	clock.Set(clock.Fixed(cur))
	releaseRecord(rb, render.Point{X: 5, Y: 5})
	pressRecord(rb, render.Point{X: 5, Y: 5})
	releaseRecord(rb, render.Point{X: 5, Y: 5}) // short tap → cancel path

	if calls != 0 {
		t.Fatalf("unsubscribed handlers fired %d times, want 0", calls)
	}
}

func TestRecordButtonElapsedLabelTicks(t *testing.T) {
	rb, _, advance := newProbedRecordButton(t)
	rb.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})

	pressRecord(rb, render.Point{X: 5, Y: 5})
	if rb.Label.Text != "00:00" {
		t.Fatalf("label at start = %q, want %q", rb.Label.Text, "00:00")
	}
	advance(65 * time.Second)
	rb.Update()
	if rb.Label.Text != "01:05" {
		t.Fatalf("label after 65s = %q, want %q", rb.Label.Text, "01:05")
	}
	releaseRecord(rb, render.Point{X: 5, Y: 5})
	if rb.Label.Text != "" {
		t.Fatalf("label after release = %q, want empty", rb.Label.Text)
	}
}

func TestRecordButtonBoundsContainment(t *testing.T) {
	rb := NewRecordButton("rec")
	root := testutil.NewFakeContainer("root", rb)
	root.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 120})
	testutil.AssertBoundsContainment(t, root)
}
