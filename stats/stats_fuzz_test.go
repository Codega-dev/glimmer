package stats

// Fuzz targets for the statistics core feeding every chart. Seed corpora run
// under plain `go test`; `-fuzz` campaigns hunt for index escapes, NaN leaks
// and non-termination with real teeth.

import (
	"math"
	"testing"
)

func fuzzVals() []float64 {
	return []float64{0, 1, -1, 0.1, 1e100, -1e100, 1e-300,
		math.Inf(1), math.Inf(-1), math.NaN()}
}

func checkIndices(t *testing.T, name string, keep []int, n, budget int) {
	t.Helper()
	seen := map[int]bool{}
	prev := -1
	for _, k := range keep {
		if k < 0 || k >= n {
			t.Fatalf("%s: index %d escapes [0,%d)", name, k, n)
		}
		if k < prev {
			t.Fatalf("%s: indices not ascending: %v", name, keep)
		}
		if seen[k] {
			t.Fatalf("%s: duplicate index %d: %v", name, k, keep)
		}
		seen[k] = true
		prev = k
	}
	if budget > 0 && n > budget && len(keep) > budget+2 {
		t.Fatalf("%s: kept %d of %d with budget %d", name, len(keep), n, budget)
	}
}

func FuzzMinMaxIndices(f *testing.F) {
	f.Add(50, 10)
	f.Add(3, 1)
	f.Add(100, 3)
	f.Fuzz(func(t *testing.T, n, buckets int) {
		if n < 0 || n > 500 || buckets < 0 || buckets > 500 {
			t.Skip()
		}
		x := make([]float64, n)
		y := make([]float64, n)
		vals := fuzzVals()
		for i := range x {
			x[i] = float64(i) + vals[i%len(vals)]*0
			y[i] = vals[(i*7)%len(vals)]
		}
		keep := MinMaxDecimate(x, y, buckets)
		checkIndices(t, "MinMax", keep, n, 2*buckets+2)
	})
}

func FuzzLTTBIndices(f *testing.F) {
	f.Add(50, 10)
	f.Add(4, 3)
	f.Add(100, 99)
	f.Fuzz(func(t *testing.T, n, threshold int) {
		if n < 0 || n > 500 || threshold < 0 || threshold > 500 {
			t.Skip()
		}
		x := make([]float64, n)
		y := make([]float64, n)
		vals := fuzzVals()
		for i := range x {
			x[i] = float64(i)
			y[i] = vals[(i*7)%len(vals)]
		}
		keep := LTTB(x, y, threshold)
		checkIndices(t, "LTTB", keep, n, threshold)
		if n > 0 && len(keep) > 0 && (keep[0] != 0 || keep[len(keep)-1] != n-1) {
			t.Fatalf("LTTB dropped an endpoint: %v (n=%d)", keep, n)
		}
	})
}

func FuzzLinRegFinite(f *testing.F) {
	f.Add(int64(10), 0)
	f.Add(int64(3), 1)
	f.Fuzz(func(t *testing.T, n int64, shape int) {
		if n < 0 || n > 100 {
			t.Skip()
		}
		vals := fuzzVals()
		x := make([]float64, n)
		y := make([]float64, n)
		for i := range x {
			x[i] = float64(i) + float64(shape)*0.25
			y[i] = vals[(i*3+shape)%len(vals)]
		}
		fit, ok := LinReg(x, y)
		if !ok {
			return
		}
		if math.IsNaN(fit.Slope) || math.IsNaN(fit.Intercept) ||
			math.IsInf(fit.Slope, 0) || math.IsInf(fit.Intercept, 0) {
			t.Fatalf("non-finite fit from n=%d: %+v", n, fit)
		}
		if math.IsNaN(fit.R2) || fit.R2 < -1e-9 || fit.R2 > 1+1e-9 {
			t.Fatalf("R2 out of [0,1]: %v (n=%d)", fit.R2, n)
		}
		for _, xv := range []float64{-1e6, 0, 1e6} {
			if got := fit.At(xv); math.IsNaN(got) {
				t.Fatalf("At(%v) is NaN for %+v", xv, fit)
			}
		}
	})
}

func FuzzWindowsLength(f *testing.F) {
	f.Add(int64(10), 3, 4)
	f.Add(int64(1), 1, 9)
	f.Fuzz(func(t *testing.T, n int64, k int, shape int) {
		if n < 0 || n > 200 || k < 0 || k > 200 {
			t.Skip()
		}
		vals := fuzzVals()
		v := make([]float64, n)
		for i := range v {
			v[i] = vals[(i+shape)%len(vals)]
		}
		if out := Rolling(v, k, ReduceMean); out != nil && len(out) != len(v) {
			t.Fatalf("Rolling len %d != %d", len(out), len(v))
		}
		if out := EWMA(v, 0.5); len(out) != len(v) {
			t.Fatalf("EWMA len %d != %d", len(out), len(v))
		}
		if out := CumSum(v); len(out) != len(v) {
			t.Fatalf("CumSum len %d != %d", len(out), len(v))
		}
	})
}
