package stats

import "math"

// Rolling applies r over a trailing window of k samples ending at each index:
// out[i] reduces v[max(0,i-k+1) : i+1]. The first k-1 outputs therefore reduce
// a short window rather than being blanked, which keeps the result aligned
// with the input and plottable from index 0. Returns nil when k < 1 or the
// input is empty.
func Rolling(v []float64, k int, r Reducer) []float64 {
	if k < 1 || len(v) == 0 {
		return nil
	}
	out := make([]float64, len(v))
	for i := range v {
		lo := i - k + 1
		if lo < 0 {
			lo = 0
		}
		out[i] = Reduce(v[lo:i+1], r)
	}
	return out
}

// RollingCentered applies r over a window centred on each index:
// out[i] reduces v[i-k/2 : i+k/2+1], clamped to the ends of the series. Note
// that the window is k/2 samples on each side, so an even k spans k+1 samples
// — the centred form has no way to be symmetric otherwise. Returns nil when
// k < 1 or the input is empty.
func RollingCentered(v []float64, k int, r Reducer) []float64 {
	if k < 1 || len(v) == 0 {
		return nil
	}
	half := k / 2
	out := make([]float64, len(v))
	for i := range v {
		lo := i - half
		if lo < 0 {
			lo = 0
		}
		hi := i + half + 1
		if hi > len(v) {
			hi = len(v)
		}
		out[i] = Reduce(v[lo:hi], r)
	}
	return out
}

// EWMA is the exponentially weighted moving average with smoothing factor
// alpha in (0,1]: out[i] = alpha*v[i] + (1-alpha)*out[i-1], seeded with the
// first valid sample. A NaN input carries the previous value forward rather
// than resetting the filter, so a short gap dents the smoothed line instead
// of breaking it; indices before the first valid sample are NaN, since there
// is nothing yet to carry. Returns nil for an empty input or an alpha outside
// (0,1].
func EWMA(v []float64, alpha float64) []float64 {
	if len(v) == 0 || math.IsNaN(alpha) || alpha <= 0 || alpha > 1 {
		return nil
	}
	out := make([]float64, len(v))
	s := math.NaN()
	for i, x := range v {
		switch {
		case math.IsNaN(x):
			// carry forward (still NaN before the first valid sample)
		case math.IsNaN(s):
			s = x
		default:
			s = alpha*x + (1-alpha)*s
		}
		out[i] = s
	}
	return out
}
