package numfmt

import (
	"math"
	"strconv"
	"strings"
)

// Kind is what a [Format] writes around a number.
type Kind int

const (
	// KindAuto leaves the value to the caller's own unit-based formatting;
	// this package treats it like [KindNumber].
	KindAuto Kind = iota
	KindNumber
	KindCurrency
	KindPercent
)

// String returns the kind's name, or "" for KindAuto.
func (k Kind) String() string {
	switch k {
	case KindNumber:
		return "number"
	case KindCurrency:
		return "currency"
	case KindPercent:
		return "percent"
	default:
		return ""
	}
}

// ParseKind is the inverse of [Kind.String]; any other string gives KindAuto.
func ParseKind(s string) Kind {
	switch s {
	case "number":
		return KindNumber
	case "currency":
		return KindCurrency
	case "percent":
		return KindPercent
	default:
		return KindAuto
	}
}

// Format describes how a number is written. It is pure data.
//
// A negative Decimals reads as 0. FromFraction multiplies by 100 before a
// percent is written, and is ignored by the other kinds.
type Format struct {
	Kind         Kind
	Decimals     int
	FromFraction bool
}

const (
	noValue  = "—"
	expLimit = 1e15
)

var units = []struct {
	div    float64
	suffix string
}{
	{1e3, "k"},
	{1e6, "M"},
	{1e9, "B"},
	{1e12, "T"},
}

func (f Format) decimals() int {
	if f.Decimals < 0 {
		return 0
	}
	return f.Decimals
}

func (f Format) value(v float64) float64 {
	if f.Kind == KindPercent && f.FromFraction {
		return v * 100
	}
	return v
}

// Full is the grouped, exact form for labels, readouts and value sinks.
func (f Format) Full(v float64) string {
	w := f.value(v)
	if math.IsNaN(w) || math.IsInf(w, 0) {
		return noValue
	}
	if math.Abs(w) >= expLimit {
		return f.exponent(w)
	}
	digits := group(strconv.FormatFloat(math.Abs(w), 'f', f.decimals(), 64))
	return f.decorate(w, digits, "")
}

// Compact is the short form for axis ticks.
func (f Format) Compact(v float64) string {
	w := f.value(v)
	if math.IsNaN(w) || math.IsInf(w, 0) {
		return noValue
	}
	abs := math.Abs(w)
	if abs >= expLimit {
		return f.exponent(w)
	}
	if roundTo(abs, f.decimals()) < 1000 {
		return f.Full(v)
	}
	div, suffix := units[0].div, units[0].suffix
	for _, u := range units {
		div, suffix = u.div, u.suffix
		if math.Round(abs/(u.div/10)) < 10000 {
			break
		}
	}
	scaled := math.Round(abs/(div/10)) / 10
	if scaled >= 1000 {
		return f.exponent(w)
	}
	return f.decorate(w, trimOne(scaled), suffix)
}

func (f Format) decorate(w float64, digits, suffix string) string {
	var b strings.Builder
	if w < 0 && hasNonZero(digits) {
		b.WriteByte('-')
	}
	if f.Kind == KindCurrency {
		b.WriteByte('$')
	}
	b.WriteString(digits)
	b.WriteString(suffix)
	if f.Kind == KindPercent {
		b.WriteByte('%')
	}
	return b.String()
}

func (f Format) exponent(w float64) string {
	s := strconv.FormatFloat(w, 'e', 1, 64)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	if f.Kind == KindCurrency {
		b.WriteByte('$')
	}
	b.WriteString(s)
	if f.Kind == KindPercent {
		b.WriteByte('%')
	}
	return b.String()
}

func group(s string) string {
	intPart, frac, hasFrac := strings.Cut(s, ".")
	var b strings.Builder
	n := len(intPart)
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(intPart[i])
	}
	if hasFrac {
		b.WriteByte('.')
		b.WriteString(frac)
	}
	return b.String()
}

func trimOne(v float64) string {
	return strings.TrimSuffix(strconv.FormatFloat(v, 'f', 1, 64), ".0")
}

func roundTo(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}

func hasNonZero(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= '1' && s[i] <= '9' {
			return true
		}
	}
	return false
}
