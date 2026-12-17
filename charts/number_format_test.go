package charts

import (
	"math"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/numfmt"
	"github.com/ricochet2200/glimmer/render"
)

func TestAxisUsesFieldFormat(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkBar, Y: "v"}}
	c.XScale = ScaleLinear
	c.SetFrames(data.NewFrame("f",
		data.NumberField("i", []float64{0, 1, 2, 3}),
		data.NumberField("v", []float64{1, 2, 3, 4}).WithFormat(numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 1}),
	))
	c.Layout(render.Rect{W: 400, H: 240})
	g := c.geometry()
	if len(g.yTicks) == 0 || !strings.HasPrefix(g.yTicks[0].label, "$") {
		t.Fatalf("first y tick = %q, want $ prefix", tickLabel(g.yTicks))
	}
}

func TestReadoutUsesFieldFormat(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkLine, Y: "v"}}
	c.XScale = ScaleLinear
	c.SetFrames(data.NewFrame("f",
		data.NumberField("i", []float64{0, 1, 2}),
		data.NumberField("v", []float64{10, 12.5, 14}).WithFormat(numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 2}),
	))
	c.Layout(render.Rect{W: 400, H: 240})
	c.SetHoveredSample(0, 1)
	rows := c.readoutRows(c.geometry())
	if len(rows) == 0 {
		t.Fatal("no readout rows")
	}
	if rows[0].value != "$12.50" {
		t.Fatalf("readout value = %q, want $12.50", rows[0].value)
	}
}

func TestMixedFormatsFallBackToAuto(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkLine}} // binds all numeric y columns
	c.XScale = ScaleLinear
	c.SetFrames(data.NewFrame("f",
		data.NumberField("i", []float64{0, 1, 2}),
		data.NumberField("a", []float64{1, 2, 3}).WithFormat(numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 1}),
		data.NumberField("b", []float64{4, 5, 6}).WithFormat(numfmt.Format{Kind: numfmt.KindNumber, Decimals: 1}),
	))
	c.Layout(render.Rect{W: 400, H: 240})
	g := c.geometry()
	if len(g.yTicks) == 0 {
		t.Fatal("no ticks")
	}
	for _, tk := range g.yTicks {
		if strings.HasPrefix(tk.label, "$") {
			t.Fatalf("mixed-format axis tick %q still has $", tk.label)
		}
	}
	// Plain FormatValue output.
	if g.yTicks[0].label != FormatValue(g.yTicks[0].value, "") {
		t.Fatalf("tick %q != FormatValue %q", g.yTicks[0].label, FormatValue(g.yTicks[0].value, ""))
	}
}

func TestRuleDoesNotResetAxisFormat(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{
		{Mark: MarkBar, Y: "v"},
		{Mark: MarkRule, Value: 5, Label: "goal"},
	}
	c.XScale = ScaleLinear
	c.SetFrames(data.NewFrame("f",
		data.NumberField("i", []float64{0, 1, 2, 3}),
		data.NumberField("v", []float64{1, 2, 3, 4}).WithFormat(numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 0}),
	))
	c.Layout(render.Rect{W: 400, H: 240})
	g := c.geometry()
	if len(g.yTicks) == 0 || !strings.HasPrefix(g.yTicks[0].label, "$") {
		t.Fatalf("first y tick = %q, want $ prefix", tickLabel(g.yTicks))
	}
}

func TestTicksKeepStepPrecision(t *testing.T) {
	cases := []struct {
		name   string
		vals   []float64
		format numfmt.Format
		want   string
	}{
		{"currency-half", []float64{0, 0.5, 1, 1.5, 2}, numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 1}, "$0.0 $0.5 $1.0 $1.5 $2.0"},
		{"percent-20", []float64{0, 0.2, 0.4, 0.6, 0.8, 1}, numfmt.Format{Kind: numfmt.KindPercent, Decimals: 0, FromFraction: true}, "0% 20% 40% 60% 80% 100%"},
		{"percent-25", []float64{0, 0.25, 0.5, 0.75, 1}, numfmt.Format{Kind: numfmt.KindPercent, Decimals: 0, FromFraction: true}, "0% 25% 50% 75% 100%"},
		{"number-thousands", []float64{1000, 1050, 1100}, numfmt.Format{Kind: numfmt.KindNumber, Decimals: 0}, "1,000 1,050 1,100"},
		{"currency-k", []float64{0, 5000, 10000}, numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 0}, "$0 $5k $10k"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := make([]tick, len(tc.vals))
			for i, v := range tc.vals {
				ts[i] = tick{value: v}
			}
			relabelTicks(ts, tc.format)
			got := make([]string, len(ts))
			for i, tk := range ts {
				got[i] = tk.label
			}
			if strings.Join(got, " ") != tc.want {
				t.Fatalf("got %q, want %q", strings.Join(got, " "), tc.want)
			}
		})
	}
}

func TestPercentStackKeepsDecimals(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkArea, Y: "a", Stack: StackPercent}, {Mark: MarkArea, Y: "b", Stack: StackPercent}}
	c.XScale = ScaleLinear
	c.SetFrames(data.NewFrame("f",
		data.NumberField("i", []float64{0, 1}),
		data.NumberField("a", []float64{1, 1}).WithFormat(numfmt.Format{Kind: numfmt.KindNumber, Decimals: 2}),
		data.NumberField("b", []float64{2, 2}).WithFormat(numfmt.Format{Kind: numfmt.KindNumber, Decimals: 2}),
	))
	c.Layout(render.Rect{W: 400, H: 240})
	c.SetHoveredSample(0, 0)
	rows := c.readoutRows(c.geometry())
	found := false
	for _, r := range rows {
		if strings.Contains(r.value, "33.33%") {
			found = true
		}
	}
	if !found {
		t.Fatalf("rows = %#v, want one containing 33.33%%", rows)
	}
}

func TestHistogramCountsIgnoreFormat(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkBar, Y: "v", Stat: StatBins}}
	c.XScale = ScaleLinear
	c.SetFrames(data.NewFrame("f",
		data.NumberField("v", []float64{1, 2, 3, 4, 5, 6, 7, 8}).WithFormat(numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 2}),
	))
	c.Layout(render.Rect{W: 400, H: 240})
	g := c.geometry()
	if len(g.yTicks) == 0 {
		t.Fatal("no ticks")
	}
	for _, tk := range g.yTicks {
		if strings.HasPrefix(tk.label, "$") {
			t.Fatalf("count tick %q has $", tk.label)
		}
	}
	if len(c.resolved) == 0 || len(c.resolved[0].cats) == 0 {
		t.Fatal("no bins")
	}
	if !strings.Contains(c.resolved[0].cats[0], "$") {
		t.Fatalf("bin label %q missing $", c.resolved[0].cats[0])
	}
}

func TestArcUsesFieldFormat(t *testing.T) {
	fr := data.NewFrame("visits",
		data.StringField("channel", []string{"Direct", "Search", "Social", "Email", "Other"}),
		data.NumberField("visits", []float64{400, 300, 150, 100, 0.5}).WithFormat(numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 2}),
	)
	c := arcChart("Donut", fr)
	if !strings.Contains(c.TextSummary(), "$950.50") {
		t.Fatalf("summary = %q, want $950.50", c.TextSummary())
	}
}

func TestAutoFormatUnchanged(t *testing.T) {
	values := []float64{
		-math.Pi, -100.5, -1, -0.001, 0, 0.001, 0.5, 1, 2.5, 999,
		1000, 1000000, 1e9, 1e12, 1e15, math.NaN(), math.Inf(1), math.Inf(-1),
		42, 7.25, 0.1 + 0.2,
	}
	units := []string{"", "%", "ms", "bytes", "$"}
	for _, u := range units {
		for _, v := range values {
			if got, want := formatFull(numfmt.Format{}, v, u), FormatValue(v, u); got != want {
				t.Fatalf("formatFull auto %q != %q for %v %s", got, want, v, u)
			}
			if got, want := formatTick(numfmt.Format{}, v, u), FormatValue(v, u); got != want {
				t.Fatalf("formatTick auto %q != %q for %v %s", got, want, v, u)
			}
		}
	}
	// relabelTicks Auto leaves labels unchanged.
	ts := []tick{{value: 1, label: "x"}, {value: 2, label: "y"}}
	orig := []string{ts[0].label, ts[1].label}
	relabelTicks(ts, numfmt.Format{})
	if ts[0].label != orig[0] || ts[1].label != orig[1] {
		t.Fatalf("relabelTicks auto changed labels: %v", ts)
	}
	// arc helper Auto equals arcFormat.
	c := NewChart("arc")
	c.Layers = []Layer{{Mark: MarkArc, Y: "visits"}}
	c.SetFrames(data.NewFrame("visits",
		data.StringField("channel", []string{"A", "B"}),
		data.NumberField("visits", []float64{10, 20}),
	))
	for _, v := range []float64{0, 1, 1000, 1234.5, math.NaN()} {
		if got, want := c.arcFormatValue(v), arcFormat(v, c.arcUnit()); got != want {
			t.Fatalf("arc helper auto %q != arcFormat %q for %v", got, want, v)
		}
	}
}

func tickLabel(ts []tick) string {
	if len(ts) == 0 {
		return ""
	}
	return ts[0].label
}
