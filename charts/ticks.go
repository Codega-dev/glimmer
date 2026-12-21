package charts

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/numfmt"
	"github.com/ricochet2200/glimmer/render"
)

// tick is one axis gradation: where it sits in data space and what it reads.
type tick struct {
	value float64
	label string
	// major marks a tick that carries extra weight — a day boundary on a
	// clock-time axis, a decade on a log axis — so the axis can show context
	// without a second row of labels.
	major bool
}

// ── Time ticks ──────────────────────────────────────────────────────────────

// timeStep is one rung of the time interval ladder: a spacing plus the label
// format to use at that spacing.
//
// A time axis is the feature most often gotten wrong, and the reason is that
// time is not decimal — 1/2/5×10ⁿ steps produce ticks every 20 or 50 seconds,
// which nobody reads. The ladder below is the calendar's own vocabulary, so
// ticks land on the boundaries a reader is already looking for.
type timeStep struct {
	d      time.Duration
	format string
	// months and years step by calendar unit rather than a fixed duration,
	// because neither has a constant length.
	months int
	years  int
}

var timeLadder = []timeStep{
	{d: time.Millisecond, format: "15:04:05.000"},
	{d: 10 * time.Millisecond, format: "15:04:05.00"},
	{d: 100 * time.Millisecond, format: "15:04:05.0"},
	{d: time.Second, format: "15:04:05"},
	{d: 5 * time.Second, format: "15:04:05"},
	{d: 15 * time.Second, format: "15:04:05"},
	{d: 30 * time.Second, format: "15:04:05"},
	{d: time.Minute, format: "15:04"},
	{d: 5 * time.Minute, format: "15:04"},
	{d: 15 * time.Minute, format: "15:04"},
	{d: 30 * time.Minute, format: "15:04"},
	{d: time.Hour, format: "15:04"},
	{d: 3 * time.Hour, format: "15:04"},
	{d: 6 * time.Hour, format: "2 Jan 15:04"},
	{d: 12 * time.Hour, format: "2 Jan 15:04"},
	{d: 24 * time.Hour, format: "2 Jan"},
	{d: 48 * time.Hour, format: "2 Jan"},
	{d: 7 * 24 * time.Hour, format: "2 Jan"},
	{months: 1, format: "2006-01"},
	{months: 3, format: "2006-01"},
	{months: 6, format: "2006-01"},
	{years: 1, format: "2006"},
	{years: 5, format: "2006"},
	{years: 10, format: "2006"},
}

// timeTicks generates calendar-aligned ticks across [from,to], aiming for
// roughly target of them.
//
// Stepping walks the calendar rather than adding a fixed duration, so a daily
// tick stays at local midnight across a daylight-saving transition instead of
// drifting an hour — the classic time-axis bug, and one that only shows up in
// the two weeks a year when it is most embarrassing.
func timeTicks(from, to time.Time, target int, loc *time.Location) []tick {
	if !to.After(from) || target < 1 {
		return nil
	}
	if loc == nil {
		loc = time.Local
	}
	span := to.Sub(from)
	want := span / time.Duration(target)

	step := timeLadder[len(timeLadder)-1]
	for _, s := range timeLadder {
		if s.approx() >= want {
			step = s
			break
		}
	}

	var out []tick
	// Advance to the first aligned instant at or after `from`, then walk.
	// The guard caps runaway generation if a caller hands in an absurd range.
	const maxTicks = 512
	for t := step.floor(from.In(loc), loc); !t.After(to); t = step.next(t, loc) {
		if t.Before(from) {
			continue
		}
		out = append(out, tick{
			value: float64(t.UnixMilli()),
			label: t.Format(step.format),
			major: step.isMajor(t),
		})
		if len(out) >= maxTicks {
			break
		}
	}
	return out
}

// approx is the step's nominal length, used only to pick a rung.
func (s timeStep) approx() time.Duration {
	switch {
	case s.years > 0:
		return time.Duration(s.years) * 365 * 24 * time.Hour
	case s.months > 0:
		return time.Duration(s.months) * 30 * 24 * time.Hour
	}
	return s.d
}

// floor rounds t down to the step's alignment.
func (s timeStep) floor(t time.Time, loc *time.Location) time.Time {
	switch {
	case s.years > 0:
		y := t.Year() - t.Year()%s.years
		return time.Date(y, time.January, 1, 0, 0, 0, 0, loc)
	case s.months > 0:
		m := int(t.Month()) - 1
		m -= m % s.months
		return time.Date(t.Year(), time.Month(m+1), 1, 0, 0, 0, 0, loc)
	case s.d >= 24*time.Hour:
		// Day-and-longer steps align to local midnight, which is what makes
		// them DST-safe: the wall-clock date is the anchor, not an offset
		// from the epoch.
		day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
		if days := int(s.d / (24 * time.Hour)); days > 1 {
			// Align multi-day steps to the epoch day grid so the phase is
			// stable as the visible range pans. Both divisions floor: Go's
			// % truncates toward zero, which puts pre-1970 midnights a day
			// past the instant being floored.
			ord := render.FloorDiv(day.Unix(), 86400)
			day = day.AddDate(0, 0, -floorMod(ord, days))
		}
		return day
	}
	// Sub-day steps align within the local day so an hourly tick lands on the
	// hour even in a zone with a fractional UTC offset.
	midnight := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	since := t.Sub(midnight)
	return midnight.Add(since / s.d * s.d)
}

// floorMod is the floored counterpart to Go's truncating % on negative
// dividends: the epoch day grid extends before 1970, and a truncated
// remainder puts a pre-1970 floor a day past its input.
func floorMod(a, days int) int {
	m := a % days
	if m < 0 {
		m += days
	}
	return m
}

// next advances one step from t.
func (s timeStep) next(t time.Time, loc *time.Location) time.Time {
	switch {
	case s.years > 0:
		return t.AddDate(s.years, 0, 0)
	case s.months > 0:
		return t.AddDate(0, s.months, 0)
	case s.d >= 24*time.Hour:
		// AddDate keeps the wall-clock time across a DST shift; adding a raw
		// 24h would slide the tick by an hour.
		return t.AddDate(0, 0, int(s.d/(24*time.Hour)))
	}
	next := t.Add(s.d)
	return next.In(loc)
}

// isMajor marks the boundaries worth emphasising at this step: midnight for
// sub-day steps, the first of the month for day steps, January for month
// steps.
func (s timeStep) isMajor(t time.Time) bool {
	switch {
	case s.years > 0:
		return false
	case s.months > 0:
		return t.Month() == time.January
	case s.d >= 24*time.Hour:
		return t.Day() == 1
	}
	return t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0
}

// timeContextLabel names the visible range as a whole — the date a clock-time
// axis is showing, which the per-tick labels omit to stay short. Empty when
// the range spans more than a day, where the ticks already carry dates.
func timeContextLabel(from, to time.Time, loc *time.Location) string {
	if loc == nil {
		loc = time.Local
	}
	f, t := from.In(loc), to.In(loc)
	if t.Sub(f) > 36*time.Hour {
		return ""
	}
	if f.Year() == t.Year() && f.YearDay() == t.YearDay() {
		return f.Format("Mon 2 Jan 2006")
	}
	return f.Format("2 Jan") + " – " + t.Format("2 Jan 2006")
}

// ── Value ticks ─────────────────────────────────────────────────────────────

// linearTicks generates evenly spaced round-number ticks.
func linearTicks(lo, hi float64, target int, unit string) []tick {
	// An infinite edge has no meaningful linear gradations; without this the
	// loop below never advances (Inf + step is still Inf) and hangs.
	if math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		return nil
	}
	l, h, step := niceAxis(lo, hi, target)
	if step <= 0 {
		return nil
	}
	// Ticks are held strictly inside the domain, with only enough slack to
	// absorb float error. Letting them spill and relying on the painter to
	// clip would mean a gridline drawn into the axis gutter whenever a caller
	// paints ticks without that clip.
	slack := step * 1e-9
	var out []tick
	// The cap bounds iterations, not appends: a stuck v (Inf from overflowed
	// nice bounds, or a step absorbed by a huge magnitude) takes the continue
	// path without appending, so counting appends would still hang.
	const maxLinearTicks = 4096
	for v, n := l, 0; v <= h+slack && n < maxLinearTicks; v, n = v+step, n+1 {
		if v < lo-slack || v > hi+slack {
			continue
		}
		out = append(out, tick{value: v, label: FormatValue(v, unit), major: v == 0})
	}
	return out
}

// logTicks generates one tick per decade, adding the 2× and 5× intermediates
// when a range spans few enough decades to have room for them.
func logTicks(lo, hi float64, unit string) []tick {
	if lo <= 0 || hi <= lo {
		return nil
	}
	loE := math.Floor(math.Log10(lo))
	hiE := math.Ceil(math.Log10(hi))
	// The room for intermediates is the real span, not the integer bounds:
	// 1.4 to 1100 spans 2.9 decades but integer bounds give 4, which would
	// drop the 2x/5x ticks a 110px-per-decade plot has room for.
	span := math.Log10(hi) - math.Log10(lo)
	subs := []float64{1}
	if span <= 3.2 {
		subs = []float64{1, 2, 5}
	}
	var out []tick
	for e := loE; e <= hiE; e++ {
		base := math.Pow(10, e)
		for _, m := range subs {
			v := base * m
			if v < lo || v > hi {
				continue
			}
			out = append(out, tick{value: v, label: FormatValue(v, unit), major: m == 1})
		}
	}
	return out
}

// symlogTicks generates ticks over a signed log scale: decades either side of
// zero plus zero itself, which is the value a symlog axis exists to include.
func symlogTicks(lo, hi, linThresh float64, unit string) []tick {
	if hi <= lo {
		return nil
	}
	if linThresh <= 0 {
		linThresh = 1
	}
	seen := map[float64]bool{}
	var out []tick
	add := func(v float64, major bool) {
		if v < lo || v > hi || seen[v] {
			return
		}
		seen[v] = true
		out = append(out, tick{value: v, label: FormatValue(v, unit), major: major})
	}
	add(0, true)
	maxAbs := math.Max(math.Abs(lo), math.Abs(hi))
	if maxAbs <= 0 {
		return out
	}
	for _, sign := range []float64{1, -1} {
		for e := math.Floor(math.Log10(linThresh)); e <= math.Ceil(math.Log10(maxAbs)); e++ {
			add(sign*math.Pow(10, e), true)
		}
	}
	sortTicks(out)
	return out
}

// sortTicks orders ticks ascending by value — symlog builds them outward from
// zero, so they need a pass before an axis walks them.
func sortTicks(ts []tick) {
	for i := 1; i < len(ts); i++ {
		for j := i; j > 0 && ts[j].value < ts[j-1].value; j-- {
			ts[j], ts[j-1] = ts[j-1], ts[j]
		}
	}
}

// ── Value formatting ────────────────────────────────────────────────────────

// formatFull renders a value using the field's structured format when one is
// set, falling back to the unit-aware formatter otherwise. Auto (the zero
// value) keeps the historical unit-based output byte-identical.
func formatFull(f numfmt.Format, v float64, unit string) string {
	if f.Kind == numfmt.KindAuto {
		return FormatValue(v, unit)
	}
	return f.Full(v)
}

// formatTick renders a value for an axis tick using the field's structured
// format when one is set, falling back to the unit-aware formatter otherwise.
func formatTick(f numfmt.Format, v float64, unit string) string {
	if f.Kind == numfmt.KindAuto {
		return FormatValue(v, unit)
	}
	return f.Compact(v)
}

// relabelTicks rewrites an axis' tick labels in place using a field's structured
// format. Auto (the zero value) leaves ts untouched.
//
// Ticks gain decimals when the tick step needs them: d is the smallest number
// of decimals 0..6 for which every gap between consecutive written values is a
// whole number at that scale. When compact labels would collide under a k/M/B/T
// suffix, every label falls back to the full grouped figure. Known limit:
// written tick steps below 1e-6 can still repeat labels.
func relabelTicks(ts []tick, f numfmt.Format) {
	if f.Kind == numfmt.KindAuto {
		return
	}
	written := make([]float64, len(ts))
	for i, t := range ts {
		if f.Kind == numfmt.KindPercent && f.FromFraction {
			written[i] = t.value * 100
		} else {
			written[i] = t.value
		}
	}
	d := 0
	if len(ts) >= 2 {
		d = 6
		for cand := 0; cand <= 6; cand++ {
			ok := true
			for i := 0; i+1 < len(ts); i++ {
				g := written[i+1] - written[i]
				scaled := g * math.Pow(10, float64(cand))
				rounded := math.Round(scaled)
				if math.Abs(scaled-rounded) > 1e-6*math.Max(1, math.Abs(scaled)) {
					ok = false
					break
				}
			}
			if ok {
				d = cand
				break
			}
		}
	}
	f2 := f
	if f.Decimals > d {
		f2.Decimals = f.Decimals
	} else {
		f2.Decimals = d
	}
	for i := range ts {
		ts[i].label = f2.Compact(ts[i].value)
	}
	for i := 0; i+1 < len(ts); i++ {
		if ts[i].label == ts[i+1].label {
			for j := range ts {
				ts[j].label = f2.Full(ts[j].value)
			}
			return
		}
	}
}

// FormatValue renders a number for an axis label or tooltip, honouring the
// field's unit. Unit-aware formatting is a small feature with a large payoff:
// an axis reading "1.5 GB" instead of "1610612736" is the difference between a
// chart that answers a question and one that poses another.
//
// Recognised units: "bytes"/"B"/"byte" (binary multiples), "s"/"ms"/"us"/"ns"
// (durations), "%"/"percent", "" (plain compact). Anything else is appended as
// a suffix after compact formatting, so an unknown unit still reads correctly.
func FormatValue(v float64, unit string) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	switch strings.ToLower(unit) {
	case "bytes", "byte", "b":
		return formatBytes(v)
	case "s", "sec", "secs", "seconds":
		return formatDuration(v * float64(time.Second))
	case "ms", "millisecond", "milliseconds":
		return formatDuration(v * float64(time.Millisecond))
	case "us", "µs", "microsecond", "microseconds":
		return formatDuration(v * float64(time.Microsecond))
	case "ns", "nanosecond", "nanoseconds":
		return formatDuration(v)
	case "%", "percent", "pct":
		return formatCompact(v) + "%"
	case "":
		return formatCompact(v)
	}
	return formatCompact(v) + " " + unit
}

// formatCompact renders a value with a k/M/B/T suffix for large magnitudes and
// a trimmed decimal otherwise, so labels stay short enough to fit a gutter.
// Beyond 1e15 the fixed-notation trim would emit hundreds of digits (blowing
// the axis gutter out of the plot), so those fall back to exponent notation.
func formatCompact(v float64) string {
	abs := math.Abs(v)
	switch {
	case abs >= 1e15:
		return strconv.FormatFloat(v, 'e', 1, 64)
	case abs >= 1e12:
		return trimFloat(v/1e12, 1) + "T"
	case abs >= 1e9:
		return trimFloat(v/1e9, 1) + "B"
	case abs >= 1e6:
		return trimFloat(v/1e6, 1) + "M"
	case abs >= 1e3:
		return trimFloat(v/1e3, 1) + "k"
	case abs == 0:
		return "0"
	case abs < 0.001:
		return strconv.FormatFloat(v, 'g', 3, 64)
	case v == math.Trunc(v):
		return strconv.FormatFloat(v, 'f', 0, 64)
	case abs < 1:
		return trimFloat(v, 3)
	default:
		return trimFloat(v, 2)
	}
}

// formatBytes renders a byte count in binary multiples. Past petabytes there
// is no larger unit on the ladder; exponent notation keeps the label short
// instead of a 300-digit fixed trim blowing the axis gutter.
func formatBytes(v float64) string {
	orig := v
	abs := math.Abs(v)
	units := []string{"B", "KB", "MB", "GB", "TB", "PB"}
	i := 0
	for abs >= 1024 && i < len(units)-1 {
		v /= 1024
		abs /= 1024
		i++
	}
	if abs >= 1024 {
		return strconv.FormatFloat(orig, 'e', 1, 64) + " B"
	}
	if i == 0 {
		return trimFloat(v, 0) + " B"
	}
	return trimFloat(v, 1) + " " + units[i]
}

// formatDuration renders a nanosecond count in the largest unit that keeps the
// number small.
func formatDuration(ns float64) string {
	if math.IsNaN(ns) || math.IsInf(ns, 0) {
		return "—"
	}
	abs := math.Abs(ns)
	switch {
	case abs == 0:
		return "0"
	case abs < 1000:
		return trimFloat(ns, 0) + "ns"
	case abs < 1e6:
		return trimFloat(ns/1e3, 1) + "µs"
	case abs < 1e9:
		return trimFloat(ns/1e6, 1) + "ms"
	case abs < 60e9:
		return trimFloat(ns/1e9, 2) + "s"
	case abs < 3600e9:
		return trimFloat(ns/60e9, 1) + "m"
	case abs < 86400e9:
		return trimFloat(ns/3600e9, 1) + "h"
	default:
		if d := ns / 86400e9; math.Abs(d) >= 1e15 {
			return strconv.FormatFloat(ns, 'e', 1, 64) + "ns"
		} else {
			return trimFloat(d, 1) + "d"
		}
	}
}

// trimFloat formats v with at most prec decimals, dropping trailing zeros.
func trimFloat(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	if prec == 0 || !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}
