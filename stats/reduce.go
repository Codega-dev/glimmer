package stats

import "math"

// Reducer names an aggregate that collapses a slice of samples to one value.
// It exists so a caller (a chart's axis binding, a rolling window, a
// group-by) can carry the choice of aggregate as data instead of a function
// pointer, which keeps it serialisable.
type Reducer int

const (
	ReduceMean Reducer = iota
	ReduceMin
	ReduceMax
	ReduceSum
	ReduceCount
	ReduceStdDev
	ReduceMedian
	ReduceFirst
	ReduceLast
)

// String is the lowercase wire name of the reducer, suitable for
// serialisation and for display in a picker.
func (r Reducer) String() string {
	switch r {
	case ReduceMean:
		return "mean"
	case ReduceMin:
		return "min"
	case ReduceMax:
		return "max"
	case ReduceSum:
		return "sum"
	case ReduceCount:
		return "count"
	case ReduceStdDev:
		return "stddev"
	case ReduceMedian:
		return "median"
	case ReduceFirst:
		return "first"
	case ReduceLast:
		return "last"
	}
	return "unknown"
}

// Reduce applies r to v. ReduceFirst and ReduceLast pick the first and last
// *valid* sample, so a series that opens or closes with a gap still reports a
// real value. ReduceCount is the only reducer that answers 0 rather than NaN
// for an empty input, because zero really is the count. An unrecognised
// Reducer falls back to the mean.
func Reduce(v []float64, r Reducer) float64 {
	switch r {
	case ReduceMin:
		return Min(v)
	case ReduceMax:
		return Max(v)
	case ReduceSum:
		return Sum(v)
	case ReduceCount:
		return float64(Count(v))
	case ReduceStdDev:
		return StdDev(v)
	case ReduceMedian:
		return Median(v)
	case ReduceFirst:
		for _, x := range v {
			if !math.IsNaN(x) {
				return x
			}
		}
		return math.NaN()
	case ReduceLast:
		for i := len(v) - 1; i >= 0; i-- {
			if !math.IsNaN(v[i]) {
				return v[i]
			}
		}
		return math.NaN()
	}
	return Mean(v)
}
