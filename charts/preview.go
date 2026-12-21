package charts

import (
	"math"
	"time"

	"github.com/ricochet2200/glimmer/data"
)

// previewEpoch anchors the synthesized sample so a preview renders identically
// on every run — a screenshot harness diffing two builds must not see a
// difference that is only the clock moving.
var previewEpoch = time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)

// previewFrames synthesizes a plausible two-series sample for an unbound
// chart. A placed-but-unbound chart showing its actual shape is the difference
// between a host canvas you can compose against and a grid of grey boxes.
func previewFrames() []data.Frame {
	const n = 48
	times := make([]time.Time, n)
	a := make([]float64, n)
	b := make([]float64, n)
	spread := make([]float64, n)
	for i := 0; i < n; i++ {
		times[i] = previewEpoch.Add(time.Duration(i) * 30 * time.Minute)
		t := float64(i)
		// A gentle trend under two out-of-phase cycles reads as real
		// telemetry rather than as a test pattern.
		a[i] = 60 + 18*math.Sin(t/6) + 6*math.Sin(t/2.3) + t*0.35
		b[i] = 42 + 12*math.Cos(t/7.5) + 4*math.Sin(t/1.7)
		spread[i] = 4 + 2*math.Abs(math.Sin(t/5))
	}
	// The spread column lives on its own frame rather than beside the value:
	// an unbound layer plots every numeric column it finds, so a spread
	// sitting next to the value it describes would render as a third series
	// rather than as the band it is meant to become.
	return []data.Frame{
		data.NewFrame("requests",
			data.TimeField("time", times),
			data.NumberField("value", a).WithLabel("requests"),
		),
		data.NewFrame("errors",
			data.TimeField("time", times),
			data.NumberField("value", b).WithLabel("errors"),
		),
	}
}

// PreviewFrames exposes the synthesized sample so shot harnesses and tests can
// bind the same deterministic data a host preview shows.
func PreviewFrames() []data.Frame { return previewFrames() }

// previewFixtureFor returns a shape-correct sample for a chart whose layers
// name no channels: a funnel over the generic time sample would draw
// trapezoids of telemetry, and a sankey over it resolves nothing at all, so
// both get the frame shape their mark actually reads. variantName resolves
// through LookupChartVariant to its recipe's first layer, so this keys on
// the resolved Mark rather than on variantName itself — every alias of
// Funnel or Sankey/Flow gets the right fixture with no name to list here.
// Nil means the generic composer below applies.
func previewFixtureFor(variantName string) []data.Frame {
	v, ok := LookupChartVariant(variantName)
	if !ok || len(v.Layers) == 0 {
		return nil
	}
	switch v.Layers[0].Mark {
	case MarkFunnel:
		return []data.Frame{data.NewFrame("stages",
			data.StringField("stage", []string{"Visit", "Signup", "Trial", "Paid"}),
			data.NumberField("count", []float64{1000, 620, 310, 120}),
		)}
	case MarkSankey:
		if v.Layers[0].FlowMode == FlowGeneral {
			return []data.Frame{previewGeneralFlowFrame()}
		}
		return []data.Frame{
			data.NewFrame("funnel",
				data.StringField("stage", []string{"open", "review", "done"}),
				data.NumberField("count", []float64{12, 7, 5}),
				data.StringField("stateId", []string{"open", "review", "done"}),
			),
			data.NewFrame("funnel-links",
				data.StringField("from", []string{"open", "review"}),
				data.StringField("to", []string{"review", "done"}),
				data.NumberField("count", []float64{7, 5}),
			),
		}
	case MarkDot:
		return []data.Frame{previewScatterFrame()}
	case MarkArc:
		return []data.Frame{data.NewFrame("visits",
			data.StringField("channel", []string{"Direct", "Search", "Social", "Email", "Other"}),
			data.NumberField("visits", []float64{420, 315, 268, 190, 96}),
		)}
	}
	return nil
}

// layersNameChannels reports whether any layer already binds its columns — a
// chart configured against an unreachable server previews THAT composition,
// not the variant default.
func layersNameChannels(layers []Layer) bool {
	for _, l := range layers {
		if l.X != "" || l.Y != "" {
			return true
		}
	}
	return false
}

// previewFramesFor synthesizes a sample carrying the columns the layers
// actually bind to, so a configured-but-offline chart previews its own
// composition. Layers that name nothing fall back to the generic sample.
func previewFramesFor(layers []Layer) []data.Frame {
	var xName string
	var ys, spreads, counts, los, his []string
	seen := map[string]bool{}
	add := func(dst *[]string, n string) {
		if n == "" || seen[n] {
			return
		}
		seen[n] = true
		*dst = append(*dst, n)
	}
	for _, l := range layers {
		if xName == "" {
			xName = l.X
		}
		add(&ys, l.Y)
		add(&spreads, l.Spread)
		add(&counts, l.Count)
		add(&los, l.Lo)
		add(&his, l.Hi)
	}
	if len(ys) == 0 {
		return previewFrames()
	}
	if xName == "" {
		xName = "time"
	}

	const n = 48
	times := make([]time.Time, n)
	for i := range times {
		times[i] = previewEpoch.Add(time.Duration(i) * 30 * time.Minute)
	}
	// Named for the value it carries, so the legend reads as the binding
	// rather than as "sample".
	fr := data.NewFrame(ys[0], data.TimeField(xName, times))
	// Each value column gets its own phase so several bound values read as
	// distinct series rather than as one line drawn repeatedly.
	for vi, name := range ys {
		vals := make([]float64, n)
		for i := range vals {
			vals[i] = previewValueAt(float64(i), vi)
		}
		fr.AddField(data.NumberField(name, vals).WithLabel(name))
	}
	for _, name := range spreads {
		vals := make([]float64, n)
		for i := range vals {
			vals[i] = previewSpreadAt(float64(i))
		}
		fr.AddField(data.NumberField(name, vals))
	}
	for _, name := range counts {
		vals := make([]float64, n)
		for i := range vals {
			// A bucket count that varies is what makes a standard-error band
			// narrow where the data is dense, which is the point of showing it.
			vals[i] = 20 + math.Round(12*math.Abs(math.Sin(float64(i)/9)))
		}
		fr.AddField(data.NumberField(name, vals))
	}
	// Explicit bounds bracket the first value column, so a layer bound to
	// Lo/Hi rather than a spread previews the same ribbon.
	for bi, name := range los {
		fr.AddField(data.NumberField(name, previewBound(n, bi, -1)))
	}
	for bi, name := range his {
		fr.AddField(data.NumberField(name, previewBound(n, bi, +1)))
	}
	return []data.Frame{fr}
}

// previewValueAt is the sample's value curve: a gentle trend under two
// out-of-phase cycles, which reads as real telemetry rather than a test
// pattern. series shifts the phase so several columns stay distinguishable.
func previewValueAt(t float64, series int) float64 {
	off := float64(series) * 1.9
	return 60 + 18*math.Sin((t+off)/6) + 6*math.Sin((t+off)/2.3) + t*0.35 - float64(series)*14
}

func previewSpreadAt(t float64) float64 { return 4 + 2*math.Abs(math.Sin(t/5)) }

// previewBound brackets the value curve by its spread, on the given side.
func previewBound(n, series, side int) []float64 {
	out := make([]float64, n)
	for i := range out {
		t := float64(i)
		out[i] = previewValueAt(t, series) + float64(side)*previewSpreadAt(t)
	}
	return out
}

// PreviewBandedFrame is the same leading series with its per-sample spread
// alongside, for scenes and tests that exercise an error band fed by a bound
// spread column — the shape a multi-aggregate server query returns.
func PreviewBandedFrame() data.Frame {
	const n = 48
	times := make([]time.Time, n)
	a := make([]float64, n)
	spread := make([]float64, n)
	for i := 0; i < n; i++ {
		times[i] = previewEpoch.Add(time.Duration(i) * 30 * time.Minute)
		t := float64(i)
		a[i] = 60 + 18*math.Sin(t/6) + 6*math.Sin(t/2.3) + t*0.35
		spread[i] = 4 + 2*math.Abs(math.Sin(t/5))
	}
	return data.NewFrame("requests",
		data.TimeField("time", times),
		data.NumberField("value", a).WithLabel("requests"),
		data.NumberField("stddev", spread),
	)
}

// previewScatterFrame synthesizes a correlated cloud for the scatter and
// regression variants, where a time series would show nothing interesting.
func previewScatterFrame() data.Frame {
	const n = 90
	xs := make([]float64, n)
	ys := make([]float64, n)
	// A fixed linear congruential sequence keeps the cloud deterministic
	// without pulling in a seeded RNG the caller could disturb.
	seed := uint32(12345)
	next := func() float64 {
		seed = seed*1664525 + 1013904223
		return float64(seed%10000)/10000 - 0.5
	}
	for i := 0; i < n; i++ {
		x := float64(i) * 0.8
		xs[i] = x + next()*2
		ys[i] = 12 + 0.62*x + next()*14
	}
	return data.NewFrame("samples",
		data.NumberField("x", xs),
		data.NumberField("y", ys),
	)
}

// PreviewScatterFrame exposes the synthesized scatter cloud.
func PreviewScatterFrame() data.Frame { return previewScatterFrame() }
