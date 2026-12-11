package charts

import (
	"math"
	"testing"
)

func TestScaleProjectInvertRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		s      scale
		sample []float64
	}{
		{"linear", scale{kind: ScaleLinear, lo: 0, hi: 100, px0: 10, px1: 210}, []float64{0, 25, 50, 100}},
		{"linear inverted", scale{kind: ScaleLinear, lo: 0, hi: 100, px0: 210, px1: 10}, []float64{0, 33, 100}},
		{"log", scale{kind: ScaleLog, lo: 1, hi: 1000, px0: 0, px1: 300}, []float64{1, 10, 100, 1000}},
		{"symlog", scale{kind: ScaleSymlog, lo: -1000, hi: 1000, px0: 0, px1: 400, linThresh: 1}, []float64{-1000, -10, 0, 10, 1000}},
		{"time", scale{kind: ScaleTime, lo: 1e12, hi: 1e12 + 3600000, px0: 0, px1: 500}, []float64{1e12, 1e12 + 1800000}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, v := range c.sample {
				px := c.s.project(v)
				if math.IsNaN(px) {
					t.Fatalf("project(%v) = NaN", v)
				}
				back := c.s.invert(px)
				// Tolerance is relative: a time scale works in values near
				// 1e12, where absolute epsilon is meaningless.
				tol := math.Max(1e-6, math.Abs(v)*1e-9)
				if math.Abs(back-v) > tol {
					t.Errorf("round trip of %v gave %v (px %v)", v, back, px)
				}
			}
		})
	}
}

func TestLogScaleRejectsNonPositive(t *testing.T) {
	s := scale{kind: ScaleLog, lo: 1, hi: 100, px0: 0, px1: 100}
	for _, v := range []float64{0, -1, -100} {
		if !math.IsNaN(s.project(v)) {
			t.Errorf("log scale projected %v to %v; a non-positive value has no position on it, and NaN is what tells the painter to break", v, s.project(v))
		}
	}
}

// Symlog exists so a series that touches or crosses zero can still be read
// across orders of magnitude. That only works if the transform is continuous
// and monotonic through zero.
func TestSymlogIsMonotonicThroughZero(t *testing.T) {
	s := scale{kind: ScaleSymlog, lo: -1000, hi: 1000, px0: 0, px1: 400, linThresh: 1}
	if s.symlog(0) != 0 {
		t.Errorf("symlog(0) = %v, want 0", s.symlog(0))
	}
	prev := math.Inf(-1)
	for v := -1000.0; v <= 1000; v += 3.7 {
		got := s.symlog(v)
		if got <= prev {
			t.Fatalf("symlog not monotonic at %v: %v after %v", v, got, prev)
		}
		prev = got
	}
	// The inverse must undo it, including inside the linear region.
	for _, v := range []float64{-500, -1, -0.25, 0, 0.25, 1, 500} {
		back := s.symlogInv(s.symlog(v))
		if math.Abs(back-v) > 1e-9 {
			t.Errorf("symlogInv(symlog(%v)) = %v", v, back)
		}
	}
}

func TestExpandDomainHandlesFlatSeries(t *testing.T) {
	// A flat series has no span to pad; growing by a proportion of the value
	// keeps a line at 1000 from getting a ±1 axis it would look glued to.
	lo, hi := expandDomain(1000, 1000, 0.05)
	if !(lo < 1000 && hi > 1000) {
		t.Errorf("flat domain not expanded: [%v, %v]", lo, hi)
	}
	if hi-lo < 100 {
		t.Errorf("flat domain expanded by only %v; should scale with the value", hi-lo)
	}

	lo, hi = expandDomain(0, 0, 0.05)
	if lo != -1 || hi != 1 {
		t.Errorf("flat zero domain = [%v, %v], want [-1, 1]", lo, hi)
	}

	lo, hi = expandDomain(10, 0, 0.05)
	if lo >= hi {
		t.Errorf("reversed input not normalised: [%v, %v]", lo, hi)
	}
}

func TestNiceNumbers(t *testing.T) {
	// Every "nice" value must be 1, 2, 5 or 10 times a power of ten — that is
	// what makes an axis label readable rather than merely correct.
	for _, x := range []float64{0.3, 1, 3.7, 42, 137, 9999, 1e6} {
		got := niceNum(x, true)
		m := got / math.Pow(10, math.Floor(math.Log10(got)))
		if math.Abs(m-1) > 1e-9 && math.Abs(m-2) > 1e-9 && math.Abs(m-5) > 1e-9 && math.Abs(m-10) > 1e-9 {
			t.Errorf("niceNum(%v) = %v, mantissa %v is not 1/2/5/10", x, got, m)
		}
	}

	lo, hi, step := niceAxis(3, 97, 5)
	if lo > 3 || hi < 97 {
		t.Errorf("niceAxis([3,97]) = [%v,%v]; must contain the data", lo, hi)
	}
	if step <= 0 {
		t.Fatalf("step = %v", step)
	}
	if math.Abs(math.Mod(lo, step)) > 1e-9 {
		t.Errorf("lower bound %v is not a multiple of the step %v", lo, step)
	}
}

func TestBandScaleSlots(t *testing.T) {
	s := scale{
		kind: ScaleBand, px0: 0, px1: 300, bandPad: 0.2,
		categories: []string{"a", "b", "c"},
	}
	if got := s.bandWidth(); math.Abs(got-100) > 1e-9 {
		t.Errorf("bandWidth = %v, want 100", got)
	}
	if got := s.bandCenter(0); math.Abs(got-50) > 1e-9 {
		t.Errorf("bandCenter(0) = %v, want 50", got)
	}
	if got := s.bandCenter(2); math.Abs(got-250) > 1e-9 {
		t.Errorf("bandCenter(2) = %v, want 250", got)
	}
	lo, hi := s.bandExtent(1)
	if hi-lo >= s.bandWidth() {
		t.Error("bandExtent should inset by the gutter so adjacent bars read as separate marks")
	}
	if s.categoryIndex("b") != 1 || s.categoryIndex("nope") != -1 {
		t.Error("categoryIndex lookup wrong")
	}
}

func TestScaleValidity(t *testing.T) {
	if (scale{kind: ScaleLinear, lo: 1, hi: 1, px0: 0, px1: 10}).valid() {
		t.Error("a zero-span domain is not projectable")
	}
	if (scale{kind: ScaleBand, px0: 0, px1: 10}).valid() {
		t.Error("a band scale with no categories is not projectable")
	}
	if !(scale{kind: ScaleBand, px0: 0, px1: 10, categories: []string{"a"}}).valid() {
		t.Error("a band scale with categories should be valid")
	}
}
