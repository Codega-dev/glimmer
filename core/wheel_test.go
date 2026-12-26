package core

import (
	"math"
	"testing"
)

func TestWheelStepsKeepFractions(t *testing.T) {
	var w WheelSteps
	got := 0
	for range 10 {
		got += w.Take(0.4)
	}
	if got != 4 {
		t.Errorf("ten times 0.4 gave %d steps, want 4", got)
	}
	if n := w.Take(-3.2); n != -3 {
		t.Errorf("Take(-3.2) = %d, want -3", n)
	}
	// Turning round starts from nothing, not from the fraction left over.
	if n := w.Take(1); n != 1 {
		t.Errorf("Take(1) after turning round = %d, want 1", n)
	}
}

func TestWheelStepsNeverDrift(t *testing.T) {
	for _, step := range []float64{0.1, 0.3, 1.0 / 3, 0.99, 1.7, 12.25} {
		var w WheelSteps
		asked, moved := 0.0, 0
		for range 1000 {
			asked += step
			moved += w.Take(step)
			if math.Abs(asked-float64(moved)) >= 1+1e-3 {
				t.Fatalf("step %v: asked %v, moved %d", step, asked, moved)
			}
		}
	}
}

// A view in the middle takes every movement, however small; one at its end
// takes none, so the scroll around it moves instead of both.
func TestWheelStepsScrollGivesUpAtTheEnds(t *testing.T) {
	var w WheelSteps
	offset, used := 0, false
	for i, tc := range []struct {
		delta float64
		want  int
		used  bool
	}{
		{0.4, 0, true}, {0.4, 0, true}, {0.4, 1, true}, // on the way
		{20, 10, true}, {0.4, 10, false}, {5, 10, false}, // the end
		{-0.4, 10, true}, {-0.6, 9, true}, {-30, 0, true}, {-0.4, 0, false},
	} {
		if offset, used = w.Scroll(offset, 10, tc.delta); offset != tc.want || used != tc.used {
			t.Errorf("step %d (%v): offset %d used %v, want %d %v", i, tc.delta, offset, used, tc.want, tc.used)
		}
	}
	if _, used := w.Scroll(0, -5, 3); used {
		t.Error("a view that fits its content used the wheel")
	}
}

// A broken event moves nothing and leaves nothing behind for the next one; a
// huge one goes to the end it points at.
func TestWheelStepsTakesOddEvents(t *testing.T) {
	for _, tc := range []struct {
		delta float64
		want  int
	}{
		{math.NaN(), 50}, {math.Inf(1), 50}, {math.Inf(-1), 50},
		{1e300, 100}, {-1e300, 0}, {1e19, 100}, {-1e19, 0},
	} {
		var w WheelSteps
		if got, _ := w.Scroll(50, 100, tc.delta); got != tc.want {
			t.Errorf("a wheel of %v scrolled from 50 to %d, want %d", tc.delta, got, tc.want)
		}
		if got, _ := w.Scroll(50, 100, 10); got != 60 {
			t.Errorf("10 more after a wheel of %v went to %d, want 60", tc.delta, got)
		}
	}
}
