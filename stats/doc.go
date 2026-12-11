// Package stats provides the descriptive statistics, regression fits,
// binning rules and decimation algorithms a chart engine needs, in plain
// Go with no dependency beyond the standard library.
//
// It is deliberately a leaf: nothing here imports another glimmer package,
// so the math can be exercised (and reused) without dragging in a widget
// tree, a renderer or a theme.
//
// The currency is []float64. Series arrive from user data with holes in
// them, so NaN is the explicit "missing sample" marker: every aggregate
// skips NaN inputs rather than poisoning its result, and returns NaN only
// when there was no usable data at all. Callers therefore test the result
// with math.IsNaN instead of carrying a parallel mask.
//
// **invariant:** NaN means "missing". Every function skips NaN inputs; an
// aggregate returns NaN only when it had no valid sample to work with (or,
// for the sample moments, fewer than the two samples the n-1 denominator
// needs). Count, BinCount and the decimators return 0 / nil instead, since
// they answer "how many", not "what value".
//
// **invariant:** no function mutates a slice its caller passed in. Functions
// that need sorted data (Quantile, Median, the IQR-based bin rules) copy
// first; functions that return a slice always return a freshly allocated one.
//
// **invariant:** functions that return a []float64 parallel to their input
// (CumSum, Rolling, RollingCentered, EWMA) return a slice of exactly the same
// length, so index i of the result always describes index i of the input.
//
// **invariant:** functions that return []int indices (LTTB, MinMaxDecimate)
// return them in strictly ascending order, every index in range for the
// input, with no duplicates.
package stats
