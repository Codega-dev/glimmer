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
