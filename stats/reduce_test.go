package stats

import (
	"math"
	"testing"
)

func TestReducerString(t *testing.T) {
	cases := map[Reducer]string{
		ReduceMean:   "mean",
		ReduceMin:    "min",
		ReduceMax:    "max",
		ReduceSum:    "sum",
		ReduceCount:  "count",
		ReduceStdDev: "stddev",
		ReduceMedian: "median",
		ReduceFirst:  "first",
		ReduceLast:   "last",
	}
	for r, want := range cases {
		if got := r.String(); got != want {
			t.Errorf("Reducer(%d).String() = %q, want %q", int(r), got, want)
		}
	}
	if got := Reducer(99).String(); got != "unknown" {
		t.Errorf("unknown reducer = %q, want %q", got, "unknown")
	}
}

func TestReduce(t *testing.T) {
	v := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	approx(t, "mean", Reduce(v, ReduceMean), 5, 1e-12)
	approx(t, "min", Reduce(v, ReduceMin), 2, 1e-12)
	approx(t, "max", Reduce(v, ReduceMax), 9, 1e-12)
	approx(t, "sum", Reduce(v, ReduceSum), 40, 1e-12)
	approx(t, "count", Reduce(v, ReduceCount), 8, 1e-12)
	approx(t, "stddev", Reduce(v, ReduceStdDev), 2.138089935299395, 1e-9)
	approx(t, "median", Reduce(v, ReduceMedian), 4.5, 1e-12)
	approx(t, "first", Reduce(v, ReduceFirst), 2, 1e-12)
	approx(t, "last", Reduce(v, ReduceLast), 9, 1e-12)
	approx(t, "unknown falls back to mean", Reduce(v, Reducer(99)), 5, 1e-12)
}

// TestReduceFirstLastSkipGaps pins that First/Last mean "first/last real
// sample", not "element 0 / element n-1" — a series that opens or closes with
// a gap still reports a value.
func TestReduceFirstLastSkipGaps(t *testing.T) {
	v := []float64{math.NaN(), 3, 5, math.NaN()}
	approx(t, "first", Reduce(v, ReduceFirst), 3, 1e-12)
	approx(t, "last", Reduce(v, ReduceLast), 5, 1e-12)
}

func TestReduceEmptyAndAllNaN(t *testing.T) {
	allNaN := []float64{math.NaN(), math.NaN()}
	for _, r := range []Reducer{
		ReduceMean, ReduceMin, ReduceMax, ReduceSum,
		ReduceStdDev, ReduceMedian, ReduceFirst, ReduceLast,
	} {
		mustNaN(t, "Reduce(nil, "+r.String()+")", Reduce(nil, r))
		mustNaN(t, "Reduce(allNaN, "+r.String()+")", Reduce(allNaN, r))
	}
	// Count is the exception: zero really is the count.
	approx(t, "count(nil)", Reduce(nil, ReduceCount), 0, 0)
	approx(t, "count(allNaN)", Reduce(allNaN, ReduceCount), 0, 0)
}
