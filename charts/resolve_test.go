package charts

import (
	"math"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/stats"
)

const eps = 1e-9

func timeCol(n int) []time.Time {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	out := make([]time.Time, n)
	for i := range out {
		out[i] = base.Add(time.Duration(i) * time.Minute)
	}
	return out
}

// twoValueFrame is a time frame carrying two numeric columns.
func twoValueFrame() data.Frame {
	return data.NewFrame("host-a",
		data.TimeField("time", timeCol(4)),
		data.NumberField("cpu", []float64{10, 20, 30, 40}),
		data.NumberField("mem", []float64{1, 2, 3, 4}),
	)
}

func TestResolveInfersChannels(t *testing.T) {
	got := resolveFrames([]data.Frame{twoValueFrame()}, []Layer{{Mark: MarkLine}}, nil)
	if len(got) != 2 {
		t.Fatalf("resolved %d series, want 2 — every numeric column that is not another channel becomes a series", len(got))
	}
	for _, s := range got {
		if s.len() != 4 {
			t.Errorf("series %q has %d samples, want 4", s.label, s.len())
		}
	}
	if got[0].label != "cpu" || got[1].label != "mem" {
		t.Errorf("labels = %q, %q; want the column names", got[0].label, got[1].label)
	}
}

func TestResolveExplicitYSelectsOneColumn(t *testing.T) {
	got := resolveFrames([]data.Frame{twoValueFrame()}, []Layer{{Mark: MarkLine, Y: "mem"}}, nil)
	if len(got) != 1 {
		t.Fatalf("resolved %d series, want 1", len(got))
	}
	// With a single y column the frame name is the more informative label.
	if got[0].label != "host-a" {
		t.Errorf("label = %q, want the frame name", got[0].label)
	}
	if got[0].ys[3] != 4 {
		t.Errorf("bound the wrong column: last value %v, want 4", got[0].ys[3])
	}
}

func TestResolveColorSplitsIntoSeries(t *testing.T) {
	fr := data.NewFrame("",
		data.NumberField("x", []float64{1, 2, 3, 4, 5, 6}),
		data.NumberField("y", []float64{10, 20, 30, 40, 50, 60}),
		data.StringField("region", []string{"west", "east", "west", "east", "west", "west"}),
	)
	got := resolveFrames([]data.Frame{fr}, []Layer{{Mark: MarkDot, X: "x", Y: "y", Color: "region"}}, nil)
	if len(got) != 2 {
		t.Fatalf("resolved %d series, want 2 — a series is emergent from the colour column", len(got))
	}
	// Sorted group order keeps the palette assignment deterministic.
	if got[0].label != "east" || got[1].label != "west" {
		t.Fatalf("labels = %q, %q; want sorted group values", got[0].label, got[1].label)
	}
	if got[0].len() != 2 || got[1].len() != 4 {
		t.Errorf("group sizes = %d, %d; want 2 and 4", got[0].len(), got[1].len())
	}
}

func TestExplicitBoundsWinOverUncertainty(t *testing.T) {
	fr := data.NewFrame("f",
		data.TimeField("time", timeCol(3)),
		data.NumberField("v", []float64{10, 20, 30}),
		data.NumberField("lo", []float64{5, 15, 25}),
		data.NumberField("hi", []float64{15, 25, 35}),
	)
	got := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, Y: "v", Lo: "lo", Hi: "hi",
		// A derived band would produce something else entirely; the explicit
		// columns must win, because a server that computed the interval knows
		// more than a client-side estimate can.
		Uncertainty: UncertaintyMinMax,
	}}, nil)
	if len(got) != 1 || !got[0].hasBand() {
		t.Fatal("expected one banded series")
	}
	for i, want := range []float64{5, 15, 25} {
		if got[0].los[i] != want {
			t.Errorf("lo[%d] = %v, want %v (the bound column, not a derived estimate)", i, got[0].los[i], want)
		}
	}
}

func TestSpreadColumnBands(t *testing.T) {
	fr := data.NewFrame("f",
		data.TimeField("time", timeCol(3)),
		data.NumberField("v", []float64{10, 20, 30}),
		data.NumberField("sd", []float64{2, 4, 6}),
		data.NumberField("n", []float64{4, 4, 4}),
	)

	sd := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, Y: "v", Spread: "sd", Uncertainty: UncertaintySD,
	}}, nil)
	if !sd[0].hasBand() {
		t.Fatal("SD with a bound spread column should band")
	}
	for i, wantHalf := range []float64{2, 4, 6} {
		gotHalf := (sd[0].his[i] - sd[0].los[i]) / 2
		if math.Abs(gotHalf-wantHalf) > eps {
			t.Errorf("SD half-width[%d] = %v, want %v", i, gotHalf, wantHalf)
		}
	}

	// SEM divides the spread by sqrt(n), so with n=4 it must be exactly half
	// the SD band. This is the arithmetic that makes the enum meaningful
	// rather than decorative.
	sem := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, Y: "v", Spread: "sd", Count: "n", Uncertainty: UncertaintySEM,
	}}, nil)
	for i, wantHalf := range []float64{1, 2, 3} {
		gotHalf := (sem[0].his[i] - sem[0].los[i]) / 2
		if math.Abs(gotHalf-wantHalf) > eps {
			t.Errorf("SEM half-width[%d] = %v, want %v", i, gotHalf, wantHalf)
		}
	}
}

func TestLinRegFitsAndBandsWaist(t *testing.T) {
	n := 40
	xs := make([]float64, n)
	ys := make([]float64, n)
	for i := range xs {
		xs[i] = float64(i)
		// Exactly linear, so the fit is exact and R² is 1 — any deviation
		// means the regression path is wired wrong, not merely imprecise.
		ys[i] = 3*float64(i) + 7
	}
	fr := data.NewFrame("f", data.NumberField("x", xs), data.NumberField("y", ys))

	got := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, X: "x", Y: "y", Stat: StatLinReg,
		Uncertainty: UncertaintyCI, Level: 0.95,
	}}, nil)
	if len(got) != 1 || got[0].fit == nil {
		t.Fatal("expected one fitted series carrying its Fit")
	}
	f := got[0].fit
	if math.Abs(f.Slope-3) > 1e-6 || math.Abs(f.Intercept-7) > 1e-6 {
		t.Errorf("fit = %.6fx + %.6f, want 3x + 7", f.Slope, f.Intercept)
	}
	if math.Abs(f.R2-1) > 1e-9 {
		t.Errorf("R² = %v, want 1", f.R2)
	}

	// An exact fit has no residual variance, so its confidence band collapses
	// to the line. That is the correct answer, not a missing feature: there is
	// genuinely no uncertainty about a relationship the data determines
	// perfectly.
	s := got[0]
	if !s.hasBand() {
		t.Fatal("CI uncertainty produced no band")
	}
	for i := range s.xs {
		if math.Abs(s.his[i]-s.los[i]) > 1e-6 {
			t.Fatalf("exact fit banded at index %d with width %v, want ~0", i, s.his[i]-s.los[i])
		}
	}
}

// The confidence band for a mean response is narrowest at the mean of x and
// flares toward both ends. That hourglass is the whole visual point of a CI
// band — a constant-width ribbon would be a different, and wrong, statistic.
func TestLinRegConfidenceBandHasWaist(t *testing.T) {
	n := 60
	xs := make([]float64, n)
	ys := make([]float64, n)
	// Deterministic scatter around the line, so the fit has real residual
	// variance and the band has real width.
	seed := uint32(99)
	next := func() float64 {
		seed = seed*1664525 + 1013904223
		return float64(seed%1000)/1000 - 0.5
	}
	for i := range xs {
		xs[i] = float64(i)
		ys[i] = 3*float64(i) + 7 + next()*20
	}
	fr := data.NewFrame("f", data.NumberField("x", xs), data.NumberField("y", ys))

	got := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, X: "x", Y: "y", Stat: StatLinReg,
		Uncertainty: UncertaintyCI, Level: 0.95,
	}}, nil)
	s := got[0]
	if !s.hasBand() {
		t.Fatal("CI uncertainty produced no band")
	}
	width := func(i int) float64 { return s.his[i] - s.los[i] }
	mid := len(s.xs) / 2
	if width(mid) >= width(0) || width(mid) >= width(len(s.xs)-1) {
		t.Errorf("band is not narrowest at the middle: widths %v (start) %v (mid) %v (end)",
			width(0), width(mid), width(len(s.xs)-1))
	}
	if width(0) <= 0 {
		t.Error("band has no width at the extremes")
	}

	// A prediction interval covers a new observation rather than the mean
	// response, so it is strictly wider everywhere.
	pi := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, X: "x", Y: "y", Stat: StatLinReg,
		Uncertainty: UncertaintyPI, Level: 0.95,
	}}, nil)[0]
	for i := range s.xs {
		if pi.his[i]-pi.los[i] <= width(i) {
			t.Fatalf("prediction interval at %d is not wider than the confidence interval (%v vs %v)",
				i, pi.his[i]-pi.los[i], width(i))
		}
	}
}

func TestStatBinsCountsEverySample(t *testing.T) {
	vals := make([]float64, 200)
	for i := range vals {
		vals[i] = math.Sin(float64(i)/7) * 50
	}
	vals = append(vals, math.NaN()) // a hole must not be counted
	fr := data.NewFrame("f",
		data.NumberField("i", make([]float64, len(vals))),
		data.NumberField("v", vals),
	)
	got := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkBar, Y: "v", Stat: StatBins, BinRule: stats.BinAuto,
	}}, nil)
	if len(got) != 1 || got[0].len() == 0 {
		t.Fatal("expected one binned series")
	}
	total := 0.0
	for _, c := range got[0].ys {
		total += c
	}
	if int(total) != 200 {
		t.Errorf("bin counts sum to %v, want 200 (the finite samples)", total)
	}
	if got[0].unit != "" {
		t.Errorf("binned counts carry unit %q; a count has no unit whatever the observations were measured in", got[0].unit)
	}
}

func TestRollingCumSumEWMA(t *testing.T) {
	fr := data.NewFrame("f",
		data.NumberField("x", []float64{0, 1, 2, 3}),
		data.NumberField("y", []float64{1, 2, 3, 4}),
	)
	roll := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, X: "x", Y: "y", Stat: StatRolling, Window: 2, Reducer: stats.ReduceMean,
	}}, nil)
	// Trailing window of two: [1], [1,2], [2,3], [3,4].
	for i, want := range []float64{1, 1.5, 2.5, 3.5} {
		if math.Abs(roll[0].ys[i]-want) > eps {
			t.Errorf("rolling mean[%d] = %v, want %v", i, roll[0].ys[i], want)
		}
	}

	cum := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, X: "x", Y: "y", Stat: StatCumSum,
	}}, nil)
	for i, want := range []float64{1, 3, 6, 10} {
		if math.Abs(cum[0].ys[i]-want) > eps {
			t.Errorf("cumsum[%d] = %v, want %v", i, cum[0].ys[i], want)
		}
	}

	ew := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, X: "x", Y: "y", Stat: StatEWMA, Alpha: 0.5,
	}}, nil)
	if len(ew[0].ys) != 4 {
		t.Fatalf("EWMA length = %d, want 4", len(ew[0].ys))
	}
	// An EWMA lags a rising series, so every point after the first sits below
	// the raw value it smooths.
	for i := 1; i < 4; i++ {
		if ew[0].ys[i] >= float64(i+1) {
			t.Errorf("EWMA[%d] = %v should lag the raw value %v", i, ew[0].ys[i], float64(i+1))
		}
	}
}

func TestNullPolicies(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	// x gaps: 1min, 1min, then 30min — so a 5-minute threshold closes the
	// first hole and keeps the second.
	times := []time.Time{
		base,
		base.Add(1 * time.Minute),
		base.Add(2 * time.Minute),
		base.Add(32 * time.Minute),
		base.Add(33 * time.Minute),
	}
	vals := []float64{1, math.NaN(), 3, math.NaN(), 5}
	mk := func() data.Frame {
		return data.NewFrame("f",
			data.TimeField("time", times),
			data.NumberField("v", append([]float64(nil), vals...)),
		)
	}

	gap := resolveFrames([]data.Frame{mk()}, []Layer{{Mark: MarkLine, Y: "v", Nulls: NullGap}}, nil)
	if gap[0].len() != 5 || !math.IsNaN(gap[0].ys[1]) {
		t.Error("NullGap should leave holes in place — NaN is what tells a painter to break the line")
	}

	conn := resolveFrames([]data.Frame{mk()}, []Layer{{Mark: MarkLine, Y: "v", Nulls: NullConnect}}, nil)
	if conn[0].len() != 3 {
		t.Errorf("NullConnect kept %d samples, want 3", conn[0].len())
	}

	zero := resolveFrames([]data.Frame{mk()}, []Layer{{Mark: MarkLine, Y: "v", Nulls: NullZero}}, nil)
	if zero[0].ys[1] != 0 || zero[0].len() != 5 {
		t.Error("NullZero should substitute zero in place")
	}

	// The refinement that distinguishes a missed scrape from a real outage.
	under := resolveFrames([]data.Frame{mk()}, []Layer{{
		Mark: MarkLine, Y: "v", Nulls: NullConnectUnder, ConnectUnder: 5 * time.Minute,
	}}, nil)
	if under[0].len() != 4 {
		t.Fatalf("NullConnectUnder kept %d samples, want 4 (short hole closed, long hole kept)", under[0].len())
	}
	holes := 0
	for _, v := range under[0].ys {
		if math.IsNaN(v) {
			holes++
		}
	}
	if holes != 1 {
		t.Errorf("kept %d holes, want exactly 1 — the long gap must survive so an outage stays visible", holes)
	}
}

func TestStacking(t *testing.T) {
	fr := data.NewFrame("",
		data.NumberField("x", []float64{0, 1}),
		data.NumberField("a", []float64{10, 20}),
		data.NumberField("b", []float64{30, 30}),
	)
	got := resolveFrames([]data.Frame{fr}, []Layer{
		{Mark: MarkArea, X: "x", Y: "a", Stack: StackNormal},
		{Mark: MarkArea, X: "x", Y: "b", Stack: StackNormal},
	}, nil)
	if len(got) != 2 {
		t.Fatalf("resolved %d series, want 2", len(got))
	}
	if got[0].ys[0] != 10 || got[1].ys[0] != 40 {
		t.Errorf("stacked tops = %v, %v; want 10 and 40 (the cumulative total)", got[0].ys[0], got[1].ys[0])
	}
	if got[1].baseline == nil || got[1].baseline[0] != 10 {
		t.Errorf("second series baseline = %v, want the first series' top", got[1].baseline)
	}

	pct := resolveFrames([]data.Frame{fr}, []Layer{
		{Mark: MarkArea, X: "x", Y: "a", Stack: StackPercent},
		{Mark: MarkArea, X: "x", Y: "b", Stack: StackPercent},
	}, nil)
	if math.Abs(pct[1].ys[0]-100) > eps {
		t.Errorf("percent-stacked top = %v, want 100", pct[1].ys[0])
	}
	if math.Abs(pct[0].ys[0]-25) > eps {
		t.Errorf("percent-stacked first = %v, want 25 (10 of 40)", pct[0].ys[0])
	}
	if pct[0].unit != "%" {
		t.Errorf("percent stacking should relabel the unit, got %q", pct[0].unit)
	}
}

// Identity must be stable across refreshes: a series' palette slot and its
// legend toggle both key off srcKey, so a key that shifted with the response
// would make colours flicker and un-hide series as data arrived.
func TestSeriesIdentityIsStableAcrossResolves(t *testing.T) {
	layers := []Layer{{Mark: MarkLine}}
	first := resolveFrames([]data.Frame{twoValueFrame()}, layers, nil)
	second := resolveFrames([]data.Frame{twoValueFrame()}, layers, nil)
	if len(first) != len(second) {
		t.Fatalf("series count changed: %d then %d", len(first), len(second))
	}
	for i := range first {
		if first[i].srcKey != second[i].srcKey {
			t.Errorf("series %d key changed: %q then %q", i, first[i].srcKey, second[i].srcKey)
		}
		if first[i].colorIdx != second[i].colorIdx {
			t.Errorf("series %d palette slot changed: %d then %d", i, first[i].colorIdx, second[i].colorIdx)
		}
	}

	hidden := map[string]bool{first[0].srcKey: true}
	withHidden := resolveFrames([]data.Frame{twoValueFrame()}, layers, hidden)
	if !withHidden[0].hidden {
		t.Error("hidden map did not take effect")
	}
	if withHidden[1].srcKey != first[1].srcKey || withHidden[1].colorIdx != first[1].colorIdx {
		t.Error("hiding one series must not renumber the others — otherwise toggling one series recolours the rest")
	}
}

func TestRuleLayerNeedsNoData(t *testing.T) {
	got := resolveFrames([]data.Frame{twoValueFrame()},
		[]Layer{{Mark: MarkRule, Value: 25, Label: "SLO"}}, nil)
	if len(got) != 1 {
		t.Fatalf("resolved %d series, want 1", len(got))
	}
	if got[0].label != "SLO" {
		t.Errorf("label = %q, want %q", got[0].label, "SLO")
	}
}

// The alignment guarantee the renderer relies on: every parallel channel of a
// resolved series has the same length as its x channel.
func TestResolvedSeriesChannelsStayAligned(t *testing.T) {
	fr := data.NewFrame("f",
		data.TimeField("time", timeCol(6)),
		data.NumberField("v", []float64{1, 2, 3, 4, 5, 6}),
		data.NumberField("sd", []float64{1, 1, 1, 1, 1, 1}),
	)
	for _, l := range []Layer{
		{Mark: MarkLine, Y: "v"},
		{Mark: MarkLine, Y: "v", Spread: "sd", Uncertainty: UncertaintySD},
		{Mark: MarkLine, Y: "v", Uncertainty: UncertaintyMinMax},
		{Mark: MarkArea, Y: "v", Stack: StackNormal},
	} {
		for _, s := range resolveFrames([]data.Frame{fr}, []Layer{l}, nil) {
			if len(s.xs) != len(s.ys) {
				t.Errorf("%v: xs/ys lengths %d/%d", l.Mark, len(s.xs), len(s.ys))
			}
			if s.hasBand() && (len(s.los) != len(s.xs) || len(s.his) != len(s.xs)) {
				t.Errorf("%v: band lengths %d/%d against %d samples", l.Mark, len(s.los), len(s.his), len(s.xs))
			}
			if s.baseline != nil && len(s.baseline) != len(s.xs) {
				t.Errorf("%v: baseline length %d against %d samples", l.Mark, len(s.baseline), len(s.xs))
			}
		}
	}
}
