package stats

import (
	"math"
	"testing"
)

func TestBinRuleString(t *testing.T) {
	cases := map[BinRule]string{
		BinAuto:             "auto",
		BinSturges:          "sturges",
		BinFreedmanDiaconis: "freedman-diaconis",
		BinScott:            "scott",
		BinFixed:            "fixed",
	}
	for r, want := range cases {
		if got := r.String(); got != want {
			t.Errorf("BinRule(%d).String() = %q, want %q", int(r), got, want)
		}
	}
	if got := BinRule(99).String(); got != "unknown" {
		t.Errorf("unknown rule = %q, want %q", got, "unknown")
	}
}

// seq returns lo, lo+1, ... hi as float64.
func seq(lo, hi int) []float64 {
	out := make([]float64, 0, hi-lo+1)
	for i := lo; i <= hi; i++ {
		out = append(out, float64(i))
	}
	return out
}

// TestSturgesCount: ceil(log2(n)) + 1. For n=100 that is ceil(6.644)+1 = 8,
// the value the task specifies.
func TestSturgesCount(t *testing.T) {
	cases := []struct {
		n, want int
	}{
		{1, 1},   // ceil(log2 1) = 0
		{2, 2},   // ceil(1) + 1
		{8, 4},   // ceil(3) + 1
		{100, 8}, // ceil(6.644) + 1
		{1000, 11},
	}
	for _, c := range cases {
		v := seq(1, c.n)
		if got := BinCount(v, BinSturges, 0); got != c.want {
			t.Errorf("Sturges(n=%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

// TestFreedmanDiaconisCount works 1..100 through by hand:
//
//	type-7 p25 = 25.75, p75 = 75.25 -> IQR = 49.5
//	width = 2 * 49.5 * 100^(-1/3) = 99 / 4.641589 = 21.3288
//	span  = 99 -> ceil(99 / 21.3288) = ceil(4.6416) = 5
//
// Sturges on the same data is 8, so BinAuto must report the larger, 8.
func TestFreedmanDiaconisAndAuto(t *testing.T) {
	v := seq(1, 100)
	if got := BinCount(v, BinFreedmanDiaconis, 0); got != 5 {
		t.Errorf("FD = %d, want 5", got)
	}
	if got := BinCount(v, BinSturges, 0); got != 8 {
		t.Errorf("Sturges = %d, want 8", got)
	}
	if got := BinCount(v, BinAuto, 0); got != 8 {
		t.Errorf("Auto = %d, want 8 (the max of the two)", got)
	}

	// Scott's width on 1..100: sd = sqrt(100*101/12) = 29.0115, so
	// 3.49 * 29.0115 * 100^(-1/3) = 21.814 and ceil(99/21.814) = 5.
	if got := BinCount(v, BinScott, 0); got != 5 {
		t.Errorf("Scott = %d, want 5", got)
	}
}

// TestAutoPrefersFDOnLargeSamples: with enough points FD overtakes Sturges,
// which is the whole reason "auto" takes the max.
func TestAutoPrefersFD(t *testing.T) {
	v := seq(1, 100000)
	fd := BinCount(v, BinFreedmanDiaconis, 0)
	sturges := BinCount(v, BinSturges, 0)
	if fd <= sturges {
		t.Fatalf("expected FD (%d) to exceed Sturges (%d) at n=100000", fd, sturges)
	}
	if got := BinCount(v, BinAuto, 0); got != fd {
		t.Errorf("Auto = %d, want the FD count %d", got, fd)
	}
}

func TestBinFixed(t *testing.T) {
	v := seq(1, 100)
	if got := BinCount(v, BinFixed, 12); got != 12 {
		t.Errorf("Fixed(12) = %d, want 12", got)
	}
	bins := Bins(v, BinFixed, 10)
	if len(bins) != 10 {
		t.Fatalf("len(Bins) = %d, want 10", len(bins))
	}
	// A fixed count of 0 or less still has to produce a drawable histogram.
	if got := BinCount(v, BinFixed, 0); got != 1 {
		t.Errorf("Fixed(0) = %d, want 1", got)
	}
	// And a runaway count is capped rather than allocated.
	if got := BinCount(v, BinFixed, 1<<30); got != maxBins {
		t.Errorf("Fixed(2^30) = %d, want the cap %d", got, maxBins)
	}
}

// TestBinsEdgesAndCounts: 1..100 into 10 fixed bins gives edges every 9.9,
// every sample lands in exactly one bin, and the last bin is closed so 100
// is counted rather than falling off the end.
func TestBinsEdgesAndCounts(t *testing.T) {
	v := seq(1, 100)
	bins := Bins(v, BinFixed, 10)
	if len(bins) != 10 {
		t.Fatalf("len(Bins) = %d, want 10", len(bins))
	}
	approx(t, "first Lo", bins[0].Lo, 1, 1e-12)
	approx(t, "last Hi", bins[9].Hi, 100, 1e-12)

	total := 0
	for i, b := range bins {
		total += b.Count
		if b.Hi <= b.Lo {
			t.Errorf("bin %d has non-positive width: %+v", i, b)
		}
		if i > 0 && math.Abs(b.Lo-bins[i-1].Hi) > 1e-9 {
			t.Errorf("bin %d does not abut bin %d: %v vs %v", i, i-1, b.Lo, bins[i-1].Hi)
		}
	}
	if total != 100 {
		t.Errorf("bin counts sum to %d, want 100", total)
	}
}

func TestBinsDegenerate(t *testing.T) {
	if Bins(nil, BinAuto, 0) != nil {
		t.Error("Bins(nil) should be nil")
	}
	if Bins([]float64{math.NaN(), math.NaN()}, BinAuto, 0) != nil {
		t.Error("Bins over an all-NaN input should be nil")
	}
	if got := BinCount(nil, BinAuto, 10); got != 0 {
		t.Errorf("BinCount(nil) = %d, want 0", got)
	}

	// Every sample identical: one bin holding everything, zero width.
	bins := Bins([]float64{5, 5, 5, 5}, BinAuto, 0)
	if len(bins) != 1 {
		t.Fatalf("len(Bins) = %d, want 1", len(bins))
	}
	if bins[0].Count != 4 || bins[0].Lo != 5 || bins[0].Hi != 5 {
		t.Errorf("degenerate bin = %+v, want {5 5 4}", bins[0])
	}
}

// TestBinsDegenerateRuleFallsBackToN: a sample whose middle half is a single
// repeated value has a zero IQR, so Freedman-Diaconis has no width to work
// with and the explicit n takes over.
func TestBinsDegenerateRuleFallsBackToN(t *testing.T) {
	v := []float64{0}
	for i := 0; i < 50; i++ {
		v = append(v, 7)
	}
	v = append(v, 100)

	if got := BinCount(v, BinFreedmanDiaconis, 6); got != 6 {
		t.Errorf("degenerate FD with n=6 = %d, want 6", got)
	}
	// With no n to fall back on, Sturges stands in.
	sturges := BinCount(v, BinSturges, 0)
	if got := BinCount(v, BinFreedmanDiaconis, 0); got != sturges {
		t.Errorf("degenerate FD with n=0 = %d, want the Sturges count %d", got, sturges)
	}
	// Auto never needs the fallback: Sturges always yields something.
	if got := BinCount(v, BinAuto, 0); got != sturges {
		t.Errorf("degenerate Auto = %d, want %d", got, sturges)
	}
}

// TestBinsSkipNaN: holes are not samples. They must not be binned, and they
// must not shift the range.
func TestBinsSkipNaN(t *testing.T) {
	v := []float64{1, math.NaN(), 2, 3, math.NaN(), 4}
	bins := Bins(v, BinFixed, 3)
	total := 0
	for _, b := range bins {
		total += b.Count
	}
	if total != 4 {
		t.Errorf("bin counts sum to %d, want 4 valid samples", total)
	}
	approx(t, "range Lo", bins[0].Lo, 1, 1e-12)
	approx(t, "range Hi", bins[len(bins)-1].Hi, 4, 1e-12)

	if got := BinCount(v, BinSturges, 0); got != BinCount([]float64{1, 2, 3, 4}, BinSturges, 0) {
		t.Error("NaN samples changed the Sturges count")
	}
}
