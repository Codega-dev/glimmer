package stats

import (
	"math"
	"testing"
)

// assertIndexSet checks the two structural guarantees both decimators make:
// strictly ascending, and every index inside the series.
func assertIndexSet(t *testing.T, name string, idx []int, n int) {
	t.Helper()
	for i, v := range idx {
		if v < 0 || v >= n {
			t.Fatalf("%s: index %d out of range [0,%d)", name, v, n)
		}
		if i > 0 && v <= idx[i-1] {
			t.Fatalf("%s: index %d (%d) not above the previous (%d)", name, i, v, idx[i-1])
		}
	}
}

func contains(idx []int, want int) bool {
	for _, v := range idx {
		if v == want {
			return true
		}
	}
	return false
}

// ramp builds a straight-line series of n points.
func ramp(n int) (x, y []float64) {
	x = make([]float64, n)
	y = make([]float64, n)
	for i := range x {
		x[i] = float64(i)
		y[i] = math.Sin(float64(i) / 20)
	}
	return x, y
}

func TestLTTBHitsThresholdExactly(t *testing.T) {
	x, y := ramp(5000)
	for _, threshold := range []int{3, 10, 100, 999, 4999} {
		idx := LTTB(x, y, threshold)
		if len(idx) != threshold {
			t.Errorf("LTTB(threshold=%d) returned %d indices", threshold, len(idx))
		}
		assertIndexSet(t, "LTTB", idx, len(x))
		if idx[0] != 0 {
			t.Errorf("LTTB(threshold=%d) dropped the first point", threshold)
		}
		if idx[len(idx)-1] != len(x)-1 {
			t.Errorf("LTTB(threshold=%d) dropped the last point", threshold)
		}
	}
}

func TestLTTBPassesThroughSmallInput(t *testing.T) {
	x, y := ramp(50)
	if got := LTTB(x, y, 50); len(got) != 50 {
		t.Errorf("threshold == len returned %d indices, want 50", len(got))
	}
	if got := LTTB(x, y, 500); len(got) != 50 {
		t.Errorf("threshold > len returned %d indices, want 50", len(got))
	}
	// A threshold below 3 has no interior buckets to work with, so the whole
	// series comes back rather than a meaningless two-point line.
	if got := LTTB(x, y, 2); len(got) != 50 {
		t.Errorf("threshold < 3 returned %d indices, want 50", len(got))
	}
	if LTTB(nil, nil, 10) != nil {
		t.Error("LTTB(nil) should be nil")
	}
	// Mismatched lengths cover only the shared prefix.
	if got := LTTB(make([]float64, 10), make([]float64, 4), 100); len(got) != 4 {
		t.Errorf("mismatched lengths returned %d indices, want 4", len(got))
	}
}

// TestLTTBKeepsSpike: a flat line with one huge sample. Any bucket containing
// the spike forms a far larger triangle with it than with its flat
// neighbours, so the spike must be the point LTTB keeps there.
func TestLTTBKeepsSpike(t *testing.T) {
	const n, spikeAt = 1000, 500
	x := make([]float64, n)
	y := make([]float64, n)
	for i := range x {
		x[i] = float64(i)
	}
	y[spikeAt] = 1000

	idx := LTTB(x, y, 100)
	assertIndexSet(t, "LTTB", idx, n)
	if !contains(idx, spikeAt) {
		t.Errorf("LTTB dropped the spike at %d; kept %v", spikeAt, idx)
	}
}

// TestLTTBWithGaps: a series pockmarked with NaN must still produce a valid,
// ascending index set of the requested size rather than collapsing on the
// NaN comparisons (every triangle area involving a NaN is itself NaN, and
// NaN > max is false).
func TestLTTBWithGaps(t *testing.T) {
	const n = 2000
	x := make([]float64, n)
	y := make([]float64, n)
	for i := range x {
		x[i] = float64(i)
		y[i] = math.Sin(float64(i) / 30)
		if i%7 == 0 {
			y[i] = math.NaN()
		}
	}
	// A long solid run of missing data, the shape a real outage leaves.
	for i := 800; i < 900; i++ {
		y[i] = math.NaN()
	}

	idx := LTTB(x, y, 200)
	if len(idx) != 200 {
		t.Fatalf("LTTB returned %d indices, want 200", len(idx))
	}
	assertIndexSet(t, "LTTB", idx, n)

	// The outage must still be represented; if every index skipped it the
	// gap would close up in the drawn line.
	inGap := 0
	for _, v := range idx {
		if v >= 800 && v < 900 {
			inGap++
		}
	}
	if inGap == 0 {
		t.Error("LTTB dropped the entire outage window")
	}
}

// TestLTTBAllNaN: nothing usable at all still yields a well-formed result.
func TestLTTBAllNaN(t *testing.T) {
	n := 500
	x := make([]float64, n)
	y := make([]float64, n)
	for i := range x {
		x[i] = float64(i)
		y[i] = math.NaN()
	}
	idx := LTTB(x, y, 50)
	if len(idx) != 50 {
		t.Fatalf("LTTB returned %d indices, want 50", len(idx))
	}
	assertIndexSet(t, "LTTB", idx, n)
}

// TestMinMaxDecimateKeepsSpike is the guarantee that separates this from
// LTTB: the extreme sample of each bucket is kept by construction, so a
// one-sample spike cannot be lost no matter how it is bracketed.
func TestMinMaxDecimateKeepsSpike(t *testing.T) {
	const n = 10000
	x := make([]float64, n)
	y := make([]float64, n)
	for i := range x {
		x[i] = float64(i)
		y[i] = math.Sin(float64(i) / 50)
	}
	const spikeUp, spikeDown = 4321, 7654
	y[spikeUp] = 500
	y[spikeDown] = -500

	idx := MinMaxDecimate(x, y, 200)
	assertIndexSet(t, "MinMaxDecimate", idx, n)
	if !contains(idx, spikeUp) {
		t.Errorf("MinMaxDecimate dropped the positive spike at %d", spikeUp)
	}
	if !contains(idx, spikeDown) {
		t.Errorf("MinMaxDecimate dropped the negative spike at %d", spikeDown)
	}
	if idx[0] != 0 || idx[len(idx)-1] != n-1 {
		t.Errorf("MinMaxDecimate must keep the endpoints, got %d..%d", idx[0], idx[len(idx)-1])
	}
	// Two per bucket plus the endpoints is the ceiling.
	if len(idx) > 2*200+2 {
		t.Errorf("MinMaxDecimate returned %d indices, more than 2 per bucket", len(idx))
	}
}

func TestMinMaxDecimateEdges(t *testing.T) {
	x, y := ramp(100)
	if got := MinMaxDecimate(x, y, 0); len(got) != 100 {
		t.Errorf("buckets=0 returned %d indices, want all 100", len(got))
	}
	if got := MinMaxDecimate(x, y, -3); len(got) != 100 {
		t.Errorf("negative buckets returned %d indices, want all 100", len(got))
	}
	if MinMaxDecimate(nil, nil, 10) != nil {
		t.Error("MinMaxDecimate(nil) should be nil")
	}
	if got := MinMaxDecimate([]float64{0, 1}, []float64{5, 6}, 10); len(got) != 2 {
		t.Errorf("two-point series returned %d indices, want 2", len(got))
	}
	// More buckets than points: everything survives, de-duplicated.
	got := MinMaxDecimate(x, y, 1000)
	assertIndexSet(t, "MinMaxDecimate", got, 100)
	if len(got) != 100 {
		t.Errorf("buckets > n returned %d indices, want 100", len(got))
	}
}

// TestMinMaxDecimateWithGaps: an all-missing bucket still contributes a
// representative index so the outage survives into the drawn line.
func TestMinMaxDecimateWithGaps(t *testing.T) {
	const n = 1000
	x := make([]float64, n)
	y := make([]float64, n)
	for i := range x {
		x[i] = float64(i)
		y[i] = float64(i % 17)
	}
	for i := 400; i < 600; i++ {
		y[i] = math.NaN()
	}
	y[750] = 9999

	idx := MinMaxDecimate(x, y, 50)
	assertIndexSet(t, "MinMaxDecimate", idx, n)
	if !contains(idx, 750) {
		t.Error("MinMaxDecimate dropped the spike")
	}
	inGap := 0
	for _, v := range idx {
		if v >= 400 && v < 600 {
			inGap++
		}
	}
	if inGap == 0 {
		t.Error("MinMaxDecimate dropped the entire outage window")
	}
}
