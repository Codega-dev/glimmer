package charts

import (
	"github.com/ricochet2200/glimmer/stats"
)

// decimateSeries reduces a series to at most budget samples before it is
// drawn. Decimation is on by default and invisible: nobody should ever be able
// to make this widget render a million points naively, and a chart that only
// performs well on small data is a chart nobody trusts with real data.
//
// Min/max decimation is the default because it preserves the envelope exactly
// — for each pixel bucket it keeps the extremes, so a one-sample latency spike
// survives at any zoom level. Shape-preserving alternatives such as LTTB look
// smoother but can drop exactly the outlier a monitoring chart exists to show;
// LTTB is used only where the shape is the point and the extremes are not,
// which is a fitted or smoothed layer.
func decimateSeries(s series, budget int) series {
	n := s.len()
	if budget <= 0 || n <= budget {
		return s
	}
	var keep []int
	if useShapePreserving(s) {
		keep = stats.LTTB(s.xs, s.ys, budget)
	} else {
		// Each bucket contributes both extremes, and the first and last
		// samples are always kept on top of that — so the bucket count has to
		// leave room for them or the budget is a suggestion rather than a cap.
		buckets := (budget - 2) / 2
		if buckets < 1 {
			buckets = 1
		}
		keep = stats.MinMaxDecimate(s.xs, s.ys, buckets)
	}
	if len(keep) == 0 || len(keep) >= n {
		return s
	}
	return pickSamples(s, keep)
}

// useShapePreserving reports whether a layer's meaning is its curve rather
// than its extremes.
func useShapePreserving(s series) bool {
	switch s.layer.Stat {
	case StatLinReg, StatRolling, StatEWMA:
		return true
	}
	return false
}

// pickSamples rebuilds a series from the chosen indices, carrying every
// parallel channel along so a band stays aligned with the line it bounds.
func pickSamples(s series, keep []int) series {
	out := s
	out.xs = make([]float64, len(keep))
	out.ys = make([]float64, len(keep))
	if s.hasBand() {
		out.los = make([]float64, len(keep))
		out.his = make([]float64, len(keep))
	} else {
		out.los, out.his = nil, nil
	}
	if s.cats != nil {
		out.cats = make([]string, len(keep))
	}
	if s.baseline != nil {
		out.baseline = make([]float64, len(keep))
	}
	for i, j := range keep {
		if j < 0 || j >= len(s.xs) {
			continue
		}
		out.xs[i] = s.xs[j]
		out.ys[i] = s.ys[j]
		if out.los != nil {
			out.los[i] = s.los[j]
			out.his[i] = s.his[j]
		}
		if out.cats != nil {
			out.cats[i] = s.cats[j]
		}
		if out.baseline != nil {
			out.baseline[i] = s.baseline[j]
		}
	}
	return out
}
