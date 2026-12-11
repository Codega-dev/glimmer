package stats

import (
	"math"
	"testing"
)

func assertSeries(t *testing.T, name string, got, want []float64, tol float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s length = %d, want %d (%v)", name, len(got), len(want), got)
	}
	for i := range want {
		if math.IsNaN(want[i]) {
			if !math.IsNaN(got[i]) {
				t.Errorf("%s[%d] = %v, want NaN", name, i, got[i])
			}
			continue
		}
		if math.IsNaN(got[i]) || math.Abs(got[i]-want[i]) > tol {
			t.Errorf("%s[%d] = %v, want %v", name, i, got[i], want[i])
		}
	}
}

// TestRollingTrailing walks the trailing window by hand: index 0 reduces just
// {1}, index 1 reduces {1,2}, and from index 2 on the window is full.
func TestRollingTrailing(t *testing.T) {
	v := []float64{1, 2, 3, 4, 5}
	assertSeries(t, "Rolling mean k=3", Rolling(v, 3, ReduceMean),
		[]float64{1, 1.5, 2, 3, 4}, 1e-12)
	assertSeries(t, "Rolling max k=2", Rolling(v, 2, ReduceMax),
		[]float64{1, 2, 3, 4, 5}, 1e-12)
	assertSeries(t, "Rolling sum k=2", Rolling(v, 2, ReduceSum),
		[]float64{1, 3, 5, 7, 9}, 1e-12)
	assertSeries(t, "Rolling k=1", Rolling(v, 1, ReduceMean), v, 1e-12)

	if Rolling(v, 0, ReduceMean) != nil {
		t.Error("Rolling with k=0 should be nil")
	}
	if Rolling(nil, 3, ReduceMean) != nil {
		t.Error("Rolling(nil) should be nil")
	}
}

// TestRollingCentered: with k=3 the half-width is 1, so index i reduces
// v[i-1 .. i+1] clamped to the ends.
func TestRollingCentered(t *testing.T) {
	v := []float64{1, 2, 3, 4, 5}
	assertSeries(t, "RollingCentered mean k=3", RollingCentered(v, 3, ReduceMean),
		[]float64{1.5, 2, 3, 4, 4.5}, 1e-12)

	// k=5 -> half 2 -> v[i-2 .. i+2].
	assertSeries(t, "RollingCentered mean k=5", RollingCentered(v, 5, ReduceMean),
		[]float64{2, 2.5, 3, 3.5, 4}, 1e-12)

	if RollingCentered(v, 0, ReduceMean) != nil {
		t.Error("RollingCentered with k=0 should be nil")
	}
}

// TestRollingGaps: a window whose samples are all missing must report NaN
// (a gap in the smoothed line), not silently borrow neighbouring data.
func TestRollingGaps(t *testing.T) {
	v := []float64{1, math.NaN(), math.NaN(), 4}
	assertSeries(t, "Rolling mean k=2 with gaps", Rolling(v, 2, ReduceMean),
		[]float64{1, 1, math.NaN(), 4}, 1e-12)
	assertSeries(t, "Rolling count k=2 with gaps", Rolling(v, 2, ReduceCount),
		[]float64{1, 1, 0, 1}, 1e-12)
}

// TestEWMA works the recurrence by hand at alpha=0.5:
// out0 = 1, out1 = .5*2 + .5*1 = 1.5, out2 = .5*3 + .5*1.5 = 2.25.
func TestEWMA(t *testing.T) {
	assertSeries(t, "EWMA a=0.5", EWMA([]float64{1, 2, 3}, 0.5),
		[]float64{1, 1.5, 2.25}, 1e-12)

	// alpha=1 is a pass-through.
	assertSeries(t, "EWMA a=1", EWMA([]float64{1, 2, 3}, 1),
		[]float64{1, 2, 3}, 1e-12)

	if EWMA([]float64{1, 2}, 0) != nil {
		t.Error("EWMA with alpha=0 should be nil")
	}
	if EWMA([]float64{1, 2}, 1.5) != nil {
		t.Error("EWMA with alpha>1 should be nil")
	}
	if EWMA(nil, 0.5) != nil {
		t.Error("EWMA(nil) should be nil")
	}
}

// TestEWMAGaps: a hole carries the previous value forward (out[1] = 1), and
// the next real sample resumes from that carried state
// (out[2] = .5*3 + .5*1 = 2). Leading holes stay NaN because there is nothing
// to carry yet.
func TestEWMAGaps(t *testing.T) {
	assertSeries(t, "EWMA carries forward", EWMA([]float64{1, math.NaN(), 3}, 0.5),
		[]float64{1, 1, 2}, 1e-12)
	assertSeries(t, "EWMA leading gap", EWMA([]float64{math.NaN(), math.NaN(), 4, 6}, 0.5),
		[]float64{math.NaN(), math.NaN(), 4, 5}, 1e-12)
	assertSeries(t, "EWMA all gaps", EWMA([]float64{math.NaN(), math.NaN()}, 0.5),
		[]float64{math.NaN(), math.NaN()}, 1e-12)
}
