package stats

import (
	"math"
	"sort"
)

// BinRule names a strategy for choosing how many histogram bins a sample
// deserves.
type BinRule int

const (
	// BinAuto is NumPy's "auto": the larger of Sturges and Freedman-Diaconis.
	// Sturges keeps small samples from being shattered into noise; FD keeps
	// large or heavy-tailed samples from being flattened.
	BinAuto BinRule = iota
	BinSturges
	BinFreedmanDiaconis
	BinScott
	// BinFixed uses the explicit count passed to Bins.
	BinFixed
)

// String is the lowercase wire name of the rule, suitable for serialisation
// and for display in a picker.
func (r BinRule) String() string {
	switch r {
	case BinAuto:
		return "auto"
	case BinSturges:
		return "sturges"
	case BinFreedmanDiaconis:
		return "freedman-diaconis"
	case BinScott:
		return "scott"
	case BinFixed:
		return "fixed"
	}
	return "unknown"
}

// Bin is one histogram bucket. The interval is [Lo,Hi) except for the last
// bin of a histogram, which is closed so the maximum sample has a home.
type Bin struct {
	Lo, Hi float64
	Count  int
}

// maxBins caps every computed rule. Freedman-Diaconis on a spiky sample with
// a near-zero IQR can ask for millions of bins; a chart cannot draw them and
// the allocation would be the visible failure, so the cap turns a pathological
// sample into a coarse-but-finite histogram.
const maxBins = 10000

// Bins histograms v. NaN samples are ignored. n is honoured only for
// BinFixed, and as the fallback when a width-based rule degenerates (an IQR
// or standard deviation of zero). Bin edges are evenly spaced across the
// range of the data; the returned slice is nil for an input with no valid
// samples, and holds a single bin when every sample is identical.
func Bins(v []float64, rule BinRule, n int) []Bin {
	s := valid(v)
	if len(s) == 0 {
		return nil
	}
	sort.Float64s(s)
	count := binCountSorted(s, rule, n)
	lo, hi := s[0], s[len(s)-1]
	if count <= 1 || hi <= lo {
		return []Bin{{Lo: lo, Hi: hi, Count: len(s)}}
	}

	width := (hi - lo) / float64(count)
	out := make([]Bin, count)
	for i := range out {
		out[i].Lo = lo + float64(i)*width
		out[i].Hi = lo + float64(i+1)*width
	}
	// Recompute the final edge from the data rather than from the accumulated
	// width, so the largest sample is never rounded outside its own histogram.
	out[count-1].Hi = hi

	for _, x := range s {
		idx := int((x - lo) / width)
		if idx < 0 {
			idx = 0
		}
		if idx >= count {
			idx = count - 1
		}
		out[idx].Count++
	}
	return out
}

// BinCount is the number of bins the rule would choose, without building the
// histogram — for showing the choice in a UI, or sizing a buffer. Zero when
// no sample is valid.
func BinCount(v []float64, rule BinRule, n int) int {
	s := valid(v)
	if len(s) == 0 {
		return 0
	}
	sort.Float64s(s)
	return binCountSorted(s, rule, n)
}

// binCountSorted expects a NaN-free, ascending slice of at least one element.
func binCountSorted(s []float64, rule BinRule, n int) int {
	if rule == BinFixed {
		return clampBins(n)
	}
	span := s[len(s)-1] - s[0]
	if span <= 0 {
		return 1
	}
	sturges := int(math.Ceil(math.Log2(float64(len(s))))) + 1

	switch rule {
	case BinSturges:
		return clampBins(sturges)
	case BinFreedmanDiaconis:
		if c := countForWidth(fdWidth(s), span); c > 0 {
			return clampBins(c)
		}
		return clampBins(degenerateBins(n, sturges))
	case BinScott:
		if c := countForWidth(scottWidth(s), span); c > 0 {
			return clampBins(c)
		}
		return clampBins(degenerateBins(n, sturges))
	}

	// BinAuto: Sturges always yields a usable count, so a degenerate FD just
	// leaves Sturges standing rather than needing the caller's n.
	fd := countForWidth(fdWidth(s), span)
	if fd > sturges {
		return clampBins(fd)
	}
	return clampBins(sturges)
}

// fdWidth is the Freedman-Diaconis bin width, 2*IQR*n^(-1/3). Zero when the
// interquartile range collapses.
func fdWidth(s []float64) float64 {
	iqr := quantileSorted(s, 0.75) - quantileSorted(s, 0.25)
	if iqr <= 0 {
		return 0
	}
	return 2 * iqr * math.Pow(float64(len(s)), -1.0/3.0)
}

// scottWidth is Scott's bin width, 3.49*sigma*n^(-1/3). Zero when the sample
// has no spread.
func scottWidth(s []float64) float64 {
	sd := StdDev(s)
	if math.IsNaN(sd) || sd <= 0 {
		return 0
	}
	return 3.49 * sd * math.Pow(float64(len(s)), -1.0/3.0)
}

func countForWidth(width, span float64) int {
	if width <= 0 || math.IsNaN(width) || math.IsInf(width, 0) {
		return 0
	}
	c := int(math.Ceil(span / width))
	if c < 1 {
		return 1
	}
	return c
}

func degenerateBins(n, sturges int) int {
	if n > 0 {
		return n
	}
	return sturges
}

func clampBins(c int) int {
	if c < 1 {
		return 1
	}
	if c > maxBins {
		return maxBins
	}
	return c
}

// quantileSorted is Quantile's core over an already-sorted, NaN-free slice.
func quantileSorted(s []float64, p float64) float64 {
	if len(s) == 0 {
		return math.NaN()
	}
	if p <= 0 {
		return s[0]
	}
	if p >= 1 {
		return s[len(s)-1]
	}
	h := float64(len(s)-1) * p
	lo := int(math.Floor(h))
	if lo >= len(s)-1 {
		return s[len(s)-1]
	}
	return s[lo] + (h-float64(lo))*(s[lo+1]-s[lo])
}
