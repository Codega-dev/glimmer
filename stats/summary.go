package stats

import (
	"math"
	"sort"
)

// Mean is the arithmetic mean of the non-NaN samples, or NaN when there are
// none.
func Mean(v []float64) float64 {
	sum, n := 0.0, 0
	for _, x := range v {
		if math.IsNaN(x) {
			continue
		}
		sum += x
		n++
	}
	if n == 0 {
		return math.NaN()
	}
	return sum / float64(n)
}

// Variance is the sample variance (n-1 denominator) of the non-NaN samples,
// or NaN when fewer than two are valid.
//
// The two-pass form (mean first, then squared deviations) is used rather than
// the sum-of-squares shortcut because the shortcut loses most of its
// significant digits on series whose values are large relative to their
// spread — timestamps and sensor readings, exactly what charts plot.
func Variance(v []float64) float64 {
	m := Mean(v)
	if math.IsNaN(m) {
		return math.NaN()
	}
	ss, n := 0.0, 0
	for _, x := range v {
		if math.IsNaN(x) {
			continue
		}
		d := x - m
		ss += d * d
		n++
	}
	if n < 2 {
		return math.NaN()
	}
	return ss / float64(n-1)
}

// StdDev is the sample standard deviation (n-1 denominator), or NaN when
// fewer than two samples are valid.
func StdDev(v []float64) float64 {
	return math.Sqrt(Variance(v))
}

// SEM is the standard error of the mean: StdDev divided by the square root of
// the number of valid samples.
func SEM(v []float64) float64 {
	n := Count(v)
	if n < 2 {
		return math.NaN()
	}
	return StdDev(v) / math.Sqrt(float64(n))
}

// Min is the smallest non-NaN sample, or NaN when there are none.
func Min(v []float64) float64 {
	out := math.NaN()
	for _, x := range v {
		if math.IsNaN(x) {
			continue
		}
		if math.IsNaN(out) || x < out {
			out = x
		}
	}
	return out
}

// Max is the largest non-NaN sample, or NaN when there are none.
func Max(v []float64) float64 {
	out := math.NaN()
	for _, x := range v {
		if math.IsNaN(x) {
			continue
		}
		if math.IsNaN(out) || x > out {
			out = x
		}
	}
	return out
}

// Sum totals the non-NaN samples, returning NaN when there are none — an
// empty sum reports "no data" rather than a zero that would plot as a real
// value.
func Sum(v []float64) float64 {
	sum, n := 0.0, 0
	for _, x := range v {
		if math.IsNaN(x) {
			continue
		}
		sum += x
		n++
	}
	if n == 0 {
		return math.NaN()
	}
	return sum
}

// Count is the number of non-NaN samples.
func Count(v []float64) int {
	n := 0
	for _, x := range v {
		if !math.IsNaN(x) {
			n++
		}
	}
	return n
}

// Median is the 0.5 quantile.
func Median(v []float64) float64 {
	return Quantile(v, 0.5)
}

// Quantile is the p-quantile of the non-NaN samples using linear
// interpolation between order statistics — R's type 7, the default in R,
// NumPy and most spreadsheets. p is clamped to [0,1]; the input is copied
// before sorting, never reordered in place. Returns NaN when no sample is
// valid or p is NaN.
func Quantile(v []float64, p float64) float64 {
	if math.IsNaN(p) {
		return math.NaN()
	}
	s := valid(v)
	if len(s) == 0 {
		return math.NaN()
	}
	sort.Float64s(s)
	return quantileSorted(s, p)
}

// CumSum is the running total, one output per input. A NaN input contributes
// nothing to the total but still gets a slot carrying the total so far, so
// the result stays index-aligned with the series it came from.
func CumSum(v []float64) []float64 {
	if len(v) == 0 {
		return nil
	}
	out := make([]float64, len(v))
	total := 0.0
	for i, x := range v {
		if !math.IsNaN(x) {
			total += x
		}
		out[i] = total
	}
	return out
}

// valid returns a fresh slice holding only the non-NaN samples.
func valid(v []float64) []float64 {
	out := make([]float64, 0, len(v))
	for _, x := range v {
		if !math.IsNaN(x) {
			out = append(out, x)
		}
	}
	return out
}
