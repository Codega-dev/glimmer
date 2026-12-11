package charts

import (
	"math"
)

// ScaleKind is how a data domain maps onto pixels.
type ScaleKind int

const (
	// ScaleLinear is a proportional mapping.
	ScaleLinear ScaleKind = iota
	// ScaleLog is base-10 logarithmic. Values at or below zero have no
	// position on it and are dropped.
	ScaleLog
	// ScaleSymlog is logarithmic outside a linear region around zero, so a
	// series that legitimately crosses or touches zero — which is most
	// monitoring data — can still be read across several orders of
	// magnitude. This is the scale people actually reach for when they say
	// "log", and its absence is why log axes so often disappoint.
	ScaleSymlog
	// ScaleTime is linear over Unix milliseconds, with calendar-aware ticks.
	ScaleTime
	// ScaleBand assigns each distinct category an equal slice of the range —
	// the bar-chart and histogram x scale.
	ScaleBand
)

// String returns the lowercase scale name used in serialized specs.
func (k ScaleKind) String() string {
	switch k {
	case ScaleLog:
		return "log"
	case ScaleSymlog:
		return "symlog"
	case ScaleTime:
		return "time"
	case ScaleBand:
		return "band"
	}
	return "linear"
}

// ParseScaleKind maps a serialized scale name back to its value.
func ParseScaleKind(s string) ScaleKind {
	switch s {
	case "log":
		return ScaleLog
	case "symlog":
		return ScaleSymlog
	case "time":
		return ScaleTime
	case "band":
		return ScaleBand
	}
	return ScaleLinear
}

// scale projects a data domain onto a pixel range.
//
// px0 is the pixel of Lo and px1 the pixel of Hi, so a y scale is built with
// px0 at the plot's bottom edge and px1 at its top — the inversion lives in
// the pixel range rather than in every projection call.
//
// linThresh is the half-width of ScaleSymlog's linear region. Inside it the
// mapping is proportional; outside, logarithmic.
type scale struct {
	kind       ScaleKind
	lo, hi     float64
	px0, px1   float64
	linThresh  float64
	categories []string
	// bandPad is the fraction of each band left as gutter, so adjacent bars
	// read as separate marks.
	bandPad float64
}

// span is the pixel extent of the scale, always positive.
func (s scale) span() float64 { return math.Abs(s.px1 - s.px0) }

// valid reports whether the scale can project anything.
func (s scale) valid() bool {
	if s.kind == ScaleBand {
		return len(s.categories) > 0 && s.px1 != s.px0
	}
	return s.hi > s.lo && s.px1 != s.px0
}

// project maps a data value to its pixel. A value with no position on the
// scale (non-positive on log, NaN anywhere) returns NaN, which every painter
// treats as a break rather than drawing to a bogus coordinate.
func (s scale) project(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return math.NaN()
	}
	t, ok := s.norm(v)
	if !ok {
		return math.NaN()
	}
	return s.px0 + t*(s.px1-s.px0)
}

// norm maps a data value to its position in [0,1] across the domain.
func (s scale) norm(v float64) (float64, bool) {
	switch s.kind {
	case ScaleLog:
		if v <= 0 || s.lo <= 0 || s.hi <= 0 {
			return 0, false
		}
		lo, hi := math.Log10(s.lo), math.Log10(s.hi)
		if hi <= lo {
			return 0, false
		}
		return (math.Log10(v) - lo) / (hi - lo), true
	case ScaleSymlog:
		lo, hi := s.symlog(s.lo), s.symlog(s.hi)
		if hi <= lo {
			return 0, false
		}
		return (s.symlog(v) - lo) / (hi - lo), true
	}
	if s.hi <= s.lo {
		return 0, false
	}
	return (v - s.lo) / (s.hi - s.lo), true
}

// symlog is the signed log transform: linear within ±linThresh, logarithmic
// beyond, and continuous at the join.
func (s scale) symlog(v float64) float64 {
	t := s.linThresh
	if t <= 0 {
		t = 1
	}
	a := math.Abs(v)
	if a <= t {
		return v / t
	}
	return math.Copysign(1+math.Log10(a/t), v)
}

// invert maps a pixel back to a data value — the basis of drag-to-zoom, where
// the user selects pixels and the chart must translate that into a time range.
func (s scale) invert(px float64) float64 {
	if s.px1 == s.px0 {
		return s.lo
	}
	t := (px - s.px0) / (s.px1 - s.px0)
	switch s.kind {
	case ScaleLog:
		if s.lo <= 0 || s.hi <= 0 {
			return s.lo
		}
		lo, hi := math.Log10(s.lo), math.Log10(s.hi)
		return math.Pow(10, lo+t*(hi-lo))
	case ScaleSymlog:
		lo, hi := s.symlog(s.lo), s.symlog(s.hi)
		return s.symlogInv(lo + t*(hi-lo))
	}
	return s.lo + t*(s.hi-s.lo)
}

// symlogInv is the inverse of symlog.
func (s scale) symlogInv(y float64) float64 {
	t := s.linThresh
	if t <= 0 {
		t = 1
	}
	a := math.Abs(y)
	if a <= 1 {
		return y * t
	}
	return math.Copysign(t*math.Pow(10, a-1), y)
}

// bandWidth is the pixel width of one category slot, gutter included.
func (s scale) bandWidth() float64 {
	if len(s.categories) == 0 {
		return 0
	}
	return s.span() / float64(len(s.categories))
}

// bandCenter is the pixel centre of category i.
func (s scale) bandCenter(i int) float64 {
	w := s.bandWidth()
	dir := 1.0
	if s.px1 < s.px0 {
		dir = -1
	}
	return s.px0 + dir*(float64(i)+0.5)*w
}

// bandExtent is the drawable pixel span of category i, inset by the gutter.
func (s scale) bandExtent(i int) (lo, hi float64) {
	w := s.bandWidth()
	pad := w * s.bandPad
	c := s.bandCenter(i)
	half := (w - pad) / 2
	return c - half, c + half
}

// categoryIndex finds a category's slot, or -1.
func (s scale) categoryIndex(v string) int {
	for i, c := range s.categories {
		if c == v {
			return i
		}
	}
	return -1
}

// expandDomain widens [lo,hi] so the data does not touch the plot edges and a
// flat series still has a drawable extent. pad is a fraction of the span.
func expandDomain(lo, hi, pad float64) (float64, float64) {
	if math.IsNaN(lo) || math.IsNaN(hi) {
		return 0, 1
	}
	if hi < lo {
		lo, hi = hi, lo
	}
	if hi == lo {
		// A flat series has no span to pad. Grow by a proportion of the value
		// itself so a line at 1000 does not get a ±1 axis, and fall back to a
		// unit range at exactly zero.
		mag := math.Abs(lo)
		if mag == 0 {
			return -1, 1
		}
		d := mag * 0.1
		return lo - d, hi + d
	}
	d := (hi - lo) * pad
	return lo - d, hi + d
}

// niceNum returns a "nice" number near x — a 1/2/5×10ⁿ value. round picks the
// nearest; otherwise it rounds outward so a range fully contains x.
func niceNum(x float64, round bool) float64 {
	if x <= 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return 1
	}
	exp := math.Floor(math.Log10(x))
	f := x / math.Pow(10, exp)
	var nf float64
	switch {
	case round && f < 1.5:
		nf = 1
	case round && f < 3:
		nf = 2
	case round && f < 7:
		nf = 5
	case round:
		nf = 10
	case f <= 1:
		nf = 1
	case f <= 2:
		nf = 2
	case f <= 5:
		nf = 5
	default:
		nf = 10
	}
	return nf * math.Pow(10, exp)
}

// niceAxis expands [min,max] to round bounds and returns the per-tick step, so
// an axis of roughly target ticks lands on human-friendly numbers.
func niceAxis(min, max float64, target int) (lo, hi, step float64) {
	if target < 2 {
		target = 2
	}
	if math.IsNaN(min) || math.IsNaN(max) {
		return 0, 1, 1
	}
	if max <= min {
		max = min + 1
	}
	rng := niceNum(max-min, false)
	step = niceNum(rng/float64(target-1), true)
	if step <= 0 {
		step = 1
	}
	lo = math.Floor(min/step) * step
	hi = math.Ceil(max/step) * step
	return lo, hi, step
}
