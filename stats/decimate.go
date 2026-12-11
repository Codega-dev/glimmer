package stats

import (
	"math"
	"sort"
)

// LTTB downsamples to at most threshold points by the Largest-Triangle-
// Three-Buckets algorithm (Steinarsson 2013), returning the indices of the
// samples to keep in ascending order. The first and last point are always
// kept. When len(x) <= threshold or threshold < 3 every index is returned.
//
// LTTB divides the series into threshold-2 buckets and, from each, keeps the
// point forming the largest triangle with the previously kept point and the
// mean of the next bucket. That criterion is what makes it preserve the
// *shape* of a line — the visual silhouette survives where a naive
// every-Nth-sample stride would alias it away. It is not an envelope
// guarantee though: for data where a single outlying sample must never be
// lost, use MinMaxDecimate.
//
// Points where either coordinate is NaN cannot contribute a triangle, so they
// are passed over unless a whole bucket is missing, in which case the
// bucket's first index is kept and the gap survives into the output.
func LTTB(x, y []float64, threshold int) []int {
	n := pairLen(x, y)
	if n == 0 {
		return nil
	}
	if threshold < 3 || n <= threshold {
		return allIndices(n)
	}

	ok := func(i int) bool { return !math.IsNaN(x[i]) && !math.IsNaN(y[i]) }

	out := make([]int, 0, threshold)
	out = append(out, 0)

	// every is the fractional bucket width over the interior points; the
	// floor() arithmetic below spreads the rounding evenly instead of letting
	// the last bucket absorb it.
	every := float64(n-2) / float64(threshold-2)

	a := 0
	if !ok(a) {
		a = firstValid(ok, 0, n)
	}
	for i := 0; i < threshold-2; i++ {
		avgStart := int(math.Floor(float64(i+1)*every)) + 1
		avgEnd := int(math.Floor(float64(i+2)*every)) + 1
		if avgEnd > n {
			avgEnd = n
		}
		avgX, avgY, cnt := 0.0, 0.0, 0
		for j := avgStart; j < avgEnd; j++ {
			if ok(j) {
				avgX += x[j]
				avgY += y[j]
				cnt++
			}
		}
		if cnt > 0 {
			avgX /= float64(cnt)
			avgY /= float64(cnt)
		}

		rangeFrom := int(math.Floor(float64(i)*every)) + 1
		rangeTo := int(math.Floor(float64(i+1)*every)) + 1
		if rangeTo > n-1 {
			rangeTo = n - 1
		}

		best := rangeFrom
		if cnt > 0 && a >= 0 && ok(a) {
			ax, ay := x[a], y[a]
			maxArea := -1.0
			for j := rangeFrom; j < rangeTo; j++ {
				if !ok(j) {
					continue
				}
				area := math.Abs((ax-avgX)*(y[j]-ay)-(ax-x[j])*(avgY-ay)) * 0.5
				if area > maxArea {
					maxArea = area
					best = j
				}
			}
		} else if v := firstValid(ok, rangeFrom, rangeTo); v >= 0 {
			best = v
		}
		out = append(out, best)
		// Only a real point can anchor the next triangle; a gap keeps the
		// previous anchor rather than blinding the criterion.
		if ok(best) {
			a = best
		}
	}
	out = append(out, n-1)
	return out
}

// MinMaxDecimate splits the index range into buckets equal spans and keeps
// the minimum and maximum sample of each, plus the first and last index of
// the series. The result is ascending and de-duplicated.
//
// Unlike LTTB this preserves the exact vertical envelope: a one-sample spike
// is by definition the maximum of its bucket, so it can never vanish. That
// makes it the right choice for signals where an outlier is the point of the
// chart, at the cost of drawing a band rather than a faithful line shape.
//
// buckets < 1, or a series of two points or fewer, returns every index.
func MinMaxDecimate(x, y []float64, buckets int) []int {
	n := pairLen(x, y)
	if n == 0 {
		return nil
	}
	if buckets < 1 || n <= 2 {
		return allIndices(n)
	}

	ok := func(i int) bool { return !math.IsNaN(x[i]) && !math.IsNaN(y[i]) }

	keep := make([]int, 0, 2*buckets+2)
	keep = append(keep, 0, n-1)
	for b := 0; b < buckets; b++ {
		start := b * n / buckets
		end := (b + 1) * n / buckets
		if start >= end {
			continue
		}
		lo, hi := -1, -1
		for j := start; j < end; j++ {
			if !ok(j) {
				continue
			}
			if lo < 0 || y[j] < y[lo] {
				lo = j
			}
			if hi < 0 || y[j] > y[hi] {
				hi = j
			}
		}
		if lo < 0 {
			// An all-missing bucket still needs a representative, or the gap
			// would silently close up.
			keep = append(keep, start)
			continue
		}
		keep = append(keep, lo, hi)
	}

	sort.Ints(keep)
	out := make([]int, 0, len(keep))
	for i, idx := range keep {
		if i == 0 || idx != keep[i-1] {
			out = append(out, idx)
		}
	}
	return out
}

// pairLen is the number of index positions both slices cover.
func pairLen(x, y []float64) int {
	if len(y) < len(x) {
		return len(y)
	}
	return len(x)
}

func allIndices(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// firstValid returns the first index in [from,to) that ok accepts, or -1.
func firstValid(ok func(int) bool, from, to int) int {
	for j := from; j < to; j++ {
		if ok(j) {
			return j
		}
	}
	return -1
}
