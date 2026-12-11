package charts

import (
	"math"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestTimeTicksPickAReadableLadderRung(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name     string
		span     time.Duration
		minGap   time.Duration
		maxGap   time.Duration
		wantSome bool
	}{
		{"one hour", time.Hour, time.Minute, 30 * time.Minute, true},
		{"one day", 24 * time.Hour, time.Hour, 12 * time.Hour, true},
		{"one year", 365 * 24 * time.Hour, 20 * 24 * time.Hour, 200 * 24 * time.Hour, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ticks := timeTicks(base, base.Add(c.span), 6, time.UTC)
			if len(ticks) < 2 {
				t.Fatalf("got %d ticks, want at least 2", len(ticks))
			}
			for i := 1; i < len(ticks); i++ {
				if ticks[i].value <= ticks[i-1].value {
					t.Fatalf("ticks not ascending at %d", i)
				}
			}
			// Ticks must stay inside the requested window; one outside would
			// paint a gridline in the axis gutter.
			lo := float64(base.UnixMilli())
			hi := float64(base.Add(c.span).UnixMilli())
			for _, tk := range ticks {
				if tk.value < lo || tk.value > hi {
					t.Errorf("tick %v outside [%v, %v]", tk.value, lo, hi)
				}
			}
			gap := time.Duration(ticks[1].value-ticks[0].value) * time.Millisecond
			if gap < c.minGap || gap > c.maxGap {
				t.Errorf("tick spacing %v outside the expected band [%v, %v] — the ladder picked the wrong rung",
					gap, c.minGap, c.maxGap)
			}
			for _, tk := range ticks {
				if tk.label == "" {
					t.Error("tick with no label")
				}
			}
		})
	}
}

// The classic time-axis bug: stepping a "day" by adding 24 hours slides every
// tick by an hour once a daylight-saving transition is crossed, and it only
// shows up in the two weeks a year when it is most embarrassing. Stepping by
// calendar unit is what prevents it, so this asserts the outcome directly.
func TestTimeTicksAreDSTSafe(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("zone data unavailable: %v", err)
	}
	// US spring-forward 2026 is 8 March; span a fortnight around it.
	from := time.Date(2026, time.March, 1, 0, 0, 0, 0, ny)
	to := from.AddDate(0, 0, 14)

	ticks := timeTicks(from, to, 14, ny)
	if len(ticks) < 5 {
		t.Fatalf("got %d ticks across a fortnight, want a daily-ish ladder", len(ticks))
	}
	crossed := false
	for _, tk := range ticks {
		local := time.UnixMilli(int64(tk.value)).In(ny)
		if local.Hour() != 0 || local.Minute() != 0 {
			t.Errorf("tick at %v is not local midnight — a DST transition slid the ladder", local)
		}
		if local.Month() == time.March && local.Day() > 8 {
			crossed = true
		}
	}
	if !crossed {
		t.Error("test did not actually span the transition")
	}
}

func TestTimeContextLabel(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	if got := timeContextLabel(base, base.Add(6*time.Hour), time.UTC); !strings.Contains(got, "2026") {
		t.Errorf("same-day context = %q, want the full date the short tick labels omit", got)
	}
	if got := timeContextLabel(base, base.Add(90*24*time.Hour), time.UTC); got != "" {
		t.Errorf("multi-month context = %q, want empty — the ticks already carry dates", got)
	}
}

func TestFormatValue(t *testing.T) {
	cases := []struct {
		v    float64
		unit string
		want string
	}{
		{1536, "bytes", "1.5 KB"},
		{512, "bytes", "512 B"},
		{1073741824, "B", "1 GB"},
		{1500, "", "1.5k"},
		{2500000, "", "2.5M"},
		{42, "", "42"},
		{0, "", "0"},
		{-1500, "", "-1.5k"},
		{93, "%", "93%"},
		{250, "ms", "250ms"},
		{1.5, "s", "1.5s"},
		{90, "s", "1.5m"},
		{7, "req/s", "7 req/s"},
	}
	for _, c := range cases {
		if got := FormatValue(c.v, c.unit); got != c.want {
			t.Errorf("FormatValue(%v, %q) = %q, want %q", c.v, c.unit, got, c.want)
		}
	}
	if got := FormatValue(math.NaN(), ""); got != "—" {
		t.Errorf("NaN formatted as %q, want an em dash so a hole reads as a hole", got)
	}
}

func TestLinearTicksStayInRange(t *testing.T) {
	ticks := linearTicks(3, 97, 5, "")
	if len(ticks) < 3 {
		t.Fatalf("got %d ticks, want several", len(ticks))
	}
	for _, tk := range ticks {
		if tk.value < 3-1e-9 || tk.value > 97+1e-9 {
			t.Errorf("tick %v outside the domain [3, 97]", tk.value)
		}
	}
	for i := 1; i < len(ticks); i++ {
		if ticks[i].value <= ticks[i-1].value {
			t.Fatal("ticks not ascending")
		}
	}
}

func TestLogTicks(t *testing.T) {
	// A narrow span gets the 2× and 5× intermediates; a wide one would be
	// unreadable with them, so it gets decades only.
	narrow := logTicks(1, 100, "")
	if len(narrow) < 6 {
		t.Errorf("got %d ticks over two decades, want intermediates too", len(narrow))
	}
	wide := logTicks(1, 1e8, "")
	majors := 0
	for _, tk := range wide {
		if tk.major {
			majors++
		}
	}
	if majors != len(wide) {
		t.Errorf("a wide log axis should be decades only, got %d of %d marked major", majors, len(wide))
	}
	if got := logTicks(0, 100, ""); got != nil {
		t.Error("log ticks over a non-positive floor should be empty, not invented")
	}
}

func TestSymlogTicksIncludeZero(t *testing.T) {
	ticks := symlogTicks(-1000, 1000, 1, "")
	found := false
	for _, tk := range ticks {
		if tk.value == 0 {
			found = true
		}
	}
	if !found {
		t.Error("symlog ticks must include zero — including zero is the entire reason to choose symlog over log")
	}
	for i := 1; i < len(ticks); i++ {
		if ticks[i].value <= ticks[i-1].value {
			t.Fatalf("symlog ticks not ascending at %d", i)
		}
	}
}

// A 2-day range at the 6h rung reads day-month, never month/day: the ticks
// share the axis caption's and the readout's "2 Jan" vocabulary.
func TestTimeTickLabelsUseDayMonth(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	ticks := timeTicks(base, base.Add(48*time.Hour), 8, time.UTC)
	if len(ticks) < 2 {
		t.Fatalf("got %d ticks, want a 6h ladder over two days", len(ticks))
	}
	gap := time.Duration(ticks[1].value-ticks[0].value) * time.Millisecond
	if gap != 6*time.Hour {
		t.Fatalf("tick spacing %v, want the 6h rung", gap)
	}
	pat := regexp.MustCompile(`^\d{1,2} [A-Z][a-z]{2} \d\d:\d\d$`)
	for _, tk := range ticks {
		if !pat.MatchString(tk.label) {
			t.Errorf("tick label %q does not read like '2 Mar 06:00'", tk.label)
		}
		if strings.Contains(tk.label, "/") {
			t.Errorf("tick label %q still uses the old month/day form", tk.label)
		}
	}
}

// 1.4 to 1100 spans 2.9 real decades, so the 2x/5x intermediates fit even
// though the integer decade bounds span 4.
func TestLogTicksIntermediatesOnShortSpan(t *testing.T) {
	ticks := logTicks(1.4, 1100, "")
	has := func(want float64) (tick, bool) {
		for _, tk := range ticks {
			if math.Abs(tk.value-want) <= 1e-9*math.Max(1, math.Abs(want)) {
				return tk, true
			}
		}
		return tick{}, false
	}
	for _, want := range []float64{2, 5, 20, 50, 200, 500} {
		tk, ok := has(want)
		if !ok {
			t.Errorf("log ticks over [1.4, 1100] miss intermediate %v", want)
			continue
		}
		if tk.major {
			t.Errorf("intermediate %v marked major; only decades are", want)
		}
	}
	for _, want := range []float64{10, 100, 1000} {
		tk, ok := has(want)
		if !ok {
			t.Errorf("log ticks over [1.4, 1100] miss decade %v", want)
			continue
		}
		if !tk.major {
			t.Errorf("decade %v not marked major", want)
		}
	}
	for _, tk := range ticks {
		if tk.value < 1.4 || tk.value > 1100 {
			t.Errorf("tick %v outside the domain [1.4, 1100]", tk.value)
		}
	}
}

// Six decades have no room for intermediates: decades only.
func TestLogTicksDecadesOnlyOnLongSpan(t *testing.T) {
	ticks := logTicks(1, 1e6, "")
	if len(ticks) == 0 {
		t.Fatal("no ticks over [1, 1e6]")
	}
	for _, tk := range ticks {
		if !tk.major {
			t.Errorf("non-decade tick %v on a six-decade span", tk.value)
		}
		if tk.value < 1 || tk.value > 1e6 {
			t.Errorf("tick %v outside the domain [1, 1e6]", tk.value)
		}
	}
}
