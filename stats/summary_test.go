package stats

import (
	"math"
	"testing"
)

// approx fails unless got is within tol of want.
func approx(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v (tol %g)", name, got, want, tol)
	}
}

func mustNaN(t *testing.T, name string, got float64) {
	t.Helper()
	if !math.IsNaN(got) {
		t.Errorf("%s = %v, want NaN", name, got)
	}
}

func TestMean(t *testing.T) {
	approx(t, "Mean", Mean([]float64{1, 2, 3, 4}), 2.5, 1e-12)
	approx(t, "Mean with gap", Mean([]float64{1, math.NaN(), 3}), 2, 1e-12)
	mustNaN(t, "Mean(nil)", Mean(nil))
	mustNaN(t, "Mean(all NaN)", Mean([]float64{math.NaN(), math.NaN()}))
}

// TestStdDevIsSample pins the SAMPLE (n-1) denominator. For {2,4,4,4,5,5,7,9}
// the mean is 5 and the squared deviations sum to 32, so the population
// stddev is sqrt(32/8) = 2 exactly and the sample stddev is sqrt(32/7) =
// 2.13809. Reading 2.0 here would mean the population form crept in.
func TestStdDevIsSample(t *testing.T) {
	v := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	approx(t, "Variance", Variance(v), 32.0/7.0, 1e-12)
	approx(t, "StdDev", StdDev(v), 2.138089935299395, 1e-9)
	if math.Abs(StdDev(v)-2.0) < 1e-6 {
		t.Fatal("StdDev returned the population value; it must be the sample form")
	}

	// A NaN is a hole, not a zero: it must not drag the mean or the count.
	withGap := []float64{2, 4, 4, math.NaN(), 4, 5, 5, 7, 9}
	approx(t, "StdDev with gap", StdDev(withGap), 2.138089935299395, 1e-9)

	mustNaN(t, "StdDev(single)", StdDev([]float64{3}))
	mustNaN(t, "Variance(single)", Variance([]float64{3}))
	mustNaN(t, "StdDev(nil)", StdDev(nil))
}

func TestSEM(t *testing.T) {
	v := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	approx(t, "SEM", SEM(v), 2.138089935299395/math.Sqrt(8), 1e-9)
	mustNaN(t, "SEM(single)", SEM([]float64{1}))
}

func TestMinMaxSumCount(t *testing.T) {
	v := []float64{3, math.NaN(), -1, 7, 2}
	approx(t, "Min", Min(v), -1, 1e-12)
	approx(t, "Max", Max(v), 7, 1e-12)
	approx(t, "Sum", Sum(v), 11, 1e-12)
	if got := Count(v); got != 4 {
		t.Errorf("Count = %d, want 4", got)
	}
	if got := Count(nil); got != 0 {
		t.Errorf("Count(nil) = %d, want 0", got)
	}
	mustNaN(t, "Min(nil)", Min(nil))
	mustNaN(t, "Max(nil)", Max(nil))
	mustNaN(t, "Sum(nil)", Sum(nil))
	mustNaN(t, "Min(all NaN)", Min([]float64{math.NaN()}))
	mustNaN(t, "Sum(all NaN)", Sum([]float64{math.NaN(), math.NaN()}))
}

// TestQuantileType7 checks R's type 7 against 1..10, where the interpolation
// is easy to verify by hand: p25 lands at h = 9*0.25 = 2.25, i.e. a quarter of
// the way from the 3rd to the 4th order statistic, giving 3.25.
func TestQuantileType7(t *testing.T) {
	v := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	approx(t, "p0", Quantile(v, 0), 1, 1e-12)
	approx(t, "p25", Quantile(v, 0.25), 3.25, 1e-12)
	approx(t, "p50", Quantile(v, 0.5), 5.5, 1e-12)
	approx(t, "Median", Median(v), 5.5, 1e-12)
	approx(t, "p75", Quantile(v, 0.75), 7.75, 1e-12)
	approx(t, "p100", Quantile(v, 1), 10, 1e-12)

	// Out-of-range p clamps rather than exploding.
	approx(t, "p<0", Quantile(v, -1), 1, 1e-12)
	approx(t, "p>1", Quantile(v, 2), 10, 1e-12)
	mustNaN(t, "p NaN", Quantile(v, math.NaN()))
	mustNaN(t, "Quantile(nil)", Quantile(nil, 0.5))

	// Odd count: exact middle element.
	approx(t, "odd median", Median([]float64{5, 1, 3}), 3, 1e-12)
}

func TestQuantileSkipsNaNAndDoesNotMutate(t *testing.T) {
	v := []float64{10, math.NaN(), 2, 8, 4, math.NaN(), 6}
	approx(t, "median with gaps", Median(v), 6, 1e-12)

	// The unsorted order and the NaN positions must survive the call.
	want := []float64{10, math.NaN(), 2, 8, 4, math.NaN(), 6}
	for i := range v {
		if math.IsNaN(want[i]) {
			if !math.IsNaN(v[i]) {
				t.Fatalf("Quantile mutated input at %d: %v", i, v[i])
			}
			continue
		}
		if v[i] != want[i] {
			t.Fatalf("Quantile mutated input at %d: got %v want %v", i, v[i], want[i])
		}
	}
}

func TestCumSum(t *testing.T) {
	got := CumSum([]float64{1, 2, 3, 4})
	want := []float64{1, 3, 6, 10}
	for i := range want {
		approx(t, "CumSum", got[i], want[i], 1e-12)
	}

	// A gap adds nothing but still occupies its slot, so the result stays
	// index-aligned with the series.
	gapped := CumSum([]float64{1, math.NaN(), 3})
	if len(gapped) != 3 {
		t.Fatalf("CumSum length = %d, want 3", len(gapped))
	}
	for i, w := range []float64{1, 1, 4} {
		approx(t, "CumSum with gap", gapped[i], w, 1e-12)
	}

	if CumSum(nil) != nil {
		t.Error("CumSum(nil) should be nil")
	}
}
