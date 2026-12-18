package charts

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// optPie is a pie over the given parts with options set on its one layer.
func optPie(labels []string, vals []float64, o ArcOptions) *Chart {
	c := NewChart("arc-opt")
	ApplyChartVariant(c, "Pie")
	c.Layers[0].Arc = o
	c.Layers[0].X, c.Layers[0].Y = "k", "v"
	c.ShowLegend = true
	c.SetFrames(data.NewFrame("f", data.StringField("k", labels), data.NumberField("v", vals)))
	return c
}

// The zero ArcOptions is the plain pie: every field's zero value changes nothing.
func TestArcOptions_ZeroValueIsThePlainPie(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		plain := arcChart("Pie", sheetFrame())
		zero := arcChart("Pie", sheetFrame())
		zero.Layers[0].Arc = ArcOptions{}
		a, b := renderChart(plain, 460, 420), renderChart(zero, 460, 420)
		if string(a.Pix) != string(b.Pix) {
			t.Error("a zero ArcOptions drew differently from none")
		}
	})
}

// RoundEach rounds each share on its own (a spreadsheet's rounding); without it
// the percents are made to sum to 100.
func TestArcOptions_RoundEach(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		labels := []string{"a", "b", "c"}
		vals := []float64{1, 1, 1} // thirds: 33.3% each
		pcts := func(c *Chart) []int {
			renderChart(c, 480, 240)
			var out []int
			for _, s := range c.arcLayoutFor(c.geometry()).sectors {
				out = append(out, s.pct)
			}
			return out
		}
		if got := pcts(optPie(labels, vals, ArcOptions{})); got[0]+got[1]+got[2] != 100 {
			t.Errorf("largest remainder gave %v, want a sum of 100", got)
		}
		if got := pcts(optPie(labels, vals, ArcOptions{RoundEach: true})); got[0] != 33 || got[1] != 33 || got[2] != 33 {
			t.Errorf("RoundEach gave %v, want 33 each", got)
		}
		// Halves round away from zero, as JavaScript's toFixed does for these.
		if got := pcts(optPie([]string{"a", "b"}, []float64{1, 7}, ArcOptions{RoundEach: true})); got[0] != 13 || got[1] != 88 {
			t.Errorf("12.5 and 87.5 gave %v, want 13 and 88", got)
		}
	})
}

// MinShare leaves a small sector undrawn, keeps its percent a share of the whole
// and lets the others share the turn; KeepParts keeps it in the legend with its
// own colour slot.
func TestArcOptions_MinShareAndKeepParts(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		c := optPie([]string{"big", "tiny", "zero", "mid"}, []float64{900, 4, 0, 96},
			ArcOptions{MinShare: 0.01, RoundEach: true, KeepParts: true})
		renderChart(c, 480, 300)
		l := c.arcLayoutFor(c.geometry())
		if len(l.sectors) != 2 || l.sectors[0].label != "big" || l.sectors[1].label != "mid" {
			t.Fatalf("sectors %+v, want big and mid", l.sectors)
		}
		sum := 0.0
		for _, s := range l.sectors {
			sum += s.sweep
		}
		if math.Abs(sum-2*math.Pi) > 1e-9 {
			t.Errorf("sweeps sum to %v, want a full turn", sum)
		}
		if got := l.sectors[0].sweep / (2 * math.Pi); math.Abs(got-900.0/996) > 1e-9 {
			t.Errorf("big covers %v of the turn, want its share of the drawn 996", got)
		}
		if l.sectors[0].pct != 90 || l.sectors[1].pct != 10 {
			t.Errorf("percents %d and %d, want shares of the whole 1000: 90 and 10", l.sectors[0].pct, l.sectors[1].pct)
		}
		if l.sectors[1].slot != 3 {
			t.Errorf("mid takes slot %d, want its position 3 among all the parts", l.sectors[1].slot)
		}
		var names []string
		for _, r := range l.rows {
			names = append(names, r.label)
		}
		if strings.Join(names, ",") != "big,tiny,zero,mid" {
			t.Errorf("legend rows %v, want every part in order", names)
		}
		if l.rows[1].sector != -1 || l.rows[2].sector != -1 || l.rows[3].sector != 1 {
			t.Errorf("row sectors %d %d %d, want -1 -1 1", l.rows[1].sector, l.rows[2].sector, l.rows[3].sector)
		}
		// Without KeepParts the same parts list only what is drawn.
		d := optPie([]string{"big", "tiny", "zero", "mid"}, []float64{900, 4, 0, 96}, ArcOptions{MinShare: 0.01})
		renderChart(d, 480, 300)
		if rows := d.arcLayoutFor(d.geometry()).rows; len(rows) != 2 {
			t.Errorf("%d rows without KeepParts, want 2", len(rows))
		}
	})
}

// A chart whose every part is zero draws its outline and legend, not "No data".
func TestArcOptions_AllZerosKeepsOutlineAndLegend(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		c := optPie([]string{"a", "b"}, []float64{0, 0}, ArcOptions{KeepParts: true, Outline: true, Legend: ArcLegendNames})
		img := renderChart(c, 400, 240)
		l := c.arcLayoutFor(c.geometry())
		if len(l.sectors) != 0 || len(l.rows) != 2 || l.ro <= 0 {
			t.Fatalf("sectors %d rows %d ro %v, want 0 / 2 / >0", len(l.sectors), len(l.rows), l.ro)
		}
		tk := theme.Active().Tokens
		x, y := arcPolar(l.cx, l.cy, l.ro, 0)
		found := false
		for dx := -3; dx <= 3 && !found; dx++ {
			found = img.RGBAAt(int(x)+dx, int(y)) == tk.Outline
		}
		if !found {
			t.Error("no outline pixel on the ring's edge")
		}
		// And with no parts at all the outline still draws, alone.
		e := optPie(nil, nil, ArcOptions{KeepParts: true, Outline: true})
		renderChart(e, 400, 240)
		if l := e.arcLayoutFor(e.geometry()); l.ro <= 0 || len(l.rows) != 0 {
			t.Errorf("empty pie: ro %v rows %d, want a ring and no rows", l.ro, len(l.rows))
		}
	})
}

// A single sector is a whole ring and its label reads 100%.
func TestArcOptions_OneSector(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		c := optPie([]string{"only"}, []float64{5}, ArcOptions{SectorLabels: true, RoundEach: true})
		renderChart(c, 400, 240)
		l := c.arcLayoutFor(c.geometry())
		labels := c.arcLabelsFor(l, theme.Active().Tokens)
		if len(l.sectors) != 1 || len(labels) != 1 || labels[0].text != "100%" {
			t.Fatalf("sectors %d labels %+v, want one sector labelled 100%%", len(l.sectors), labels)
		}
	})
}

// Sector labels sit on their sectors at LabelAt of the radius, none overlap, and
// a sector too narrow for its text carries none.
func TestArcOptions_SectorLabels(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		labels := make([]string, 12)
		vals := make([]float64, 12)
		for i := range labels {
			labels[i], vals[i] = string(rune('a'+i)), 1
		}
		c := optPie(labels, vals, ArcOptions{SectorLabels: true, RoundEach: true, LabelAt: 0.8})
		renderChart(c, 500, 420)
		l := c.arcLayoutFor(c.geometry())
		got := c.arcLabelsFor(l, theme.Active().Tokens)
		if len(got) == 0 {
			t.Fatal("no labels")
		}
		for i, a := range got {
			s := l.sectors[a.sector]
			cx, cy := float64(a.rect.X)+float64(a.rect.W)/2, float64(a.rect.Y)+float64(a.rect.H)/2
			r := math.Hypot(cx-l.cx, cy-l.cy)
			if math.Abs(r-l.ro*0.8) > 2 {
				t.Errorf("label %q at radius %.1f, want %.1f", a.text, r, l.ro*0.8)
			}
			ang := math.Mod(math.Atan2(cy-l.cy, cx-l.cx)-arcStartAngle+4*math.Pi, 2*math.Pi)
			if mid := s.start - arcStartAngle + s.sweep/2; math.Abs(ang-mid) > 0.1 {
				t.Errorf("label %q at angle %.2f, want its sector's middle %.2f", a.text, ang, mid)
			}
			for _, b := range got[i+1:] {
				if a.rect.Overlaps(b.rect) {
					t.Errorf("labels %q and %q overlap: %v %v", a.text, b.text, a.rect, b.rect)
				}
			}
		}
		// A sliver carries no label even where nothing else is near.
		d := optPie([]string{"huge", "sliver"}, []float64{1000, 3}, ArcOptions{SectorLabels: true, RoundEach: true})
		renderChart(d, 500, 420)
		ls := d.arcLabelsFor(d.arcLayoutFor(d.geometry()), theme.Active().Tokens)
		if len(ls) != 1 || ls[0].sector != 0 {
			t.Errorf("labels %+v, want only the huge sector's", ls)
		}
	})
}

// Two labels that would meet: the wider sector keeps its label, and on equal
// sweeps the earlier one. A label too wide for its sector is dropped before any
// collision is considered, so the case needs a ring smaller than its text.
func TestArcOptions_CollidingLabelsKeepTheEarlierOfEqualSectors(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		c := optPie([]string{"a", "b"}, []float64{1, 1}, ArcOptions{SectorLabels: true})
		renderChart(c, 500, 420)
		// A ring so small that both labels land on the same spot: halves are wide
		// enough to carry a label by the chord rule, so only the overlap decides.
		l := arcLayout{cx: 100, cy: 100, ro: 2, sectors: []arcSector{
			{label: "a", pct: 50, start: arcStartAngle, sweep: math.Pi},
			{label: "b", pct: 50, start: arcStartAngle + math.Pi, sweep: math.Pi},
		}}
		ls := c.arcLabelsFor(l, theme.Active().Tokens)
		if len(ls) != 1 || ls[0].sector != 0 {
			t.Errorf("labels %+v, want only sector 0's", ls)
		}
	})
}

// The highlighted sector stands proud of the ring.
func TestArcOptions_Highlight(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		plain := optPie([]string{"a", "b"}, []float64{1, 1}, ArcOptions{})
		hl := optPie([]string{"a", "b"}, []float64{1, 1}, ArcOptions{Highlight: "b"})
		a, b := renderChart(plain, 400, 300), renderChart(hl, 400, 300)
		l := hl.arcLayoutFor(hl.geometry())
		// Just past the rim at the middle of sector b (the left half).
		mid := l.sectors[1].start + l.sectors[1].sweep/2
		px, py := arcPolar(l.cx, l.cy, l.ro+3, mid)
		if a.RGBAAt(int(px), int(py)) == b.RGBAAt(int(px), int(py)) {
			t.Error("the highlighted sector did not grow past the rim")
		}
		// The other half is unchanged at the same radius.
		qx, qy := arcPolar(l.cx, l.cy, l.ro+3, l.sectors[0].start+l.sectors[0].sweep/2)
		if a.RGBAAt(int(qx), int(qy)) != b.RGBAAt(int(qx), int(qy)) {
			t.Error("the other sector changed")
		}
	})
}

// Legend columns and sides.
func TestArcOptions_LegendColumnsAndSides(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		labels, vals := []string{"Direct", "Search", "Social"}, []float64{420, 315, 268}
		rows := func(o ArcOptions) []arcRow {
			c := optPie(labels, vals, o)
			renderChart(c, 600, 320)
			return c.arcLayoutFor(c.geometry()).rows
		}
		if r := rows(ArcOptions{}); r[0].value == "" || r[0].pct == "" {
			t.Errorf("default legend row %+v, want value and percent", r[0])
		}
		if r := rows(ArcOptions{Legend: ArcLegendValue}); r[0].value != "420" || r[0].pct != "" {
			t.Errorf("value legend row %+v, want the value only", r[0])
		}
		if r := rows(ArcOptions{Legend: ArcLegendNames}); r[0].value != "" || r[0].pct != "" {
			t.Errorf("names legend row %+v, want neither", r[0])
		}
		ringAndLegend := func(side LegendSide) (arcLayout, render.Rect) {
			c := optPie(labels, vals, ArcOptions{Side: side})
			renderChart(c, 600, 480)
			l := c.arcLayoutFor(c.geometry())
			ring := render.Rect{X: int(l.cx - l.ro), Y: int(l.cy - l.ro), W: int(2 * l.ro), H: int(2 * l.ro)}
			return l, ring
		}
		l, ring := ringAndLegend(LegendRight)
		if l.legend.X < ring.X+ring.W {
			t.Errorf("right: legend %v not right of ring %v", l.legend, ring)
		}
		l, ring = ringAndLegend(LegendLeft)
		if l.legend.X+l.legend.W > ring.X {
			t.Errorf("left: legend %v not left of ring %v", l.legend, ring)
		}
		l, ring = ringAndLegend(LegendTop)
		if l.legend.Y+l.legend.H > ring.Y {
			t.Errorf("top: legend %v not above ring %v", l.legend, ring)
		}
		l, ring = ringAndLegend(LegendBottom)
		if l.legend.Y < ring.Y+ring.H {
			t.Errorf("bottom: legend %v not below ring %v", l.legend, ring)
		}
		l, ring = ringAndLegend(LegendCenter)
		if !l.panel || !ring.ContainsRect(l.legend) {
			t.Errorf("center: legend %v not inside ring %v (panel %v)", l.legend, ring, l.panel)
		}
	})
}

// A legend wider than the room is cut with an ellipsis and stays inside the plot.
func TestArcOptions_LongNamesAreCut(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		long := strings.Repeat("very long name ", 8)
		for _, side := range []LegendSide{LegendRight, LegendLeft, LegendBottom, LegendTop, LegendCenter} {
			c := optPie([]string{long, "short"}, []float64{1, 1}, ArcOptions{Side: side})
			renderChart(c, 360, 420)
			g := c.geometry()
			l := c.arcLayoutFor(g)
			if l.legend.X < g.plot.X || l.legend.X+l.legend.W > g.plot.X+g.plot.W {
				t.Errorf("side %d: legend %v leaves the plot %v", side, l.legend, g.plot)
			}
			if !strings.HasSuffix(l.rows[0].label, "…") {
				t.Errorf("side %d: first label %q not cut", side, l.rows[0].label)
			}
			if l.rows[1].label != "short" {
				t.Errorf("side %d: short label became %q", side, l.rows[1].label)
			}
		}
	})
}

// HideTotal keeps the donut's hole empty.
func TestArcOptions_HideTotal(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		mk := func(hide bool) *Chart {
			c := optPie([]string{"a", "b"}, []float64{1, 1}, ArcOptions{HideTotal: hide})
			c.Layers[0].InnerRadius = 0.7
			return c
		}
		with, without := mk(false), mk(true)
		a, b := renderChart(with, 400, 300), renderChart(without, 400, 300)
		l := with.arcLayoutFor(with.geometry())
		cx, cy, r := int(l.cx), int(l.cy), int(l.ri*0.7)
		differs := false
		for y := cy - r; y <= cy+r; y++ {
			for x := cx - r; x <= cx+r; x++ {
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					differs = true
				}
			}
		}
		if !differs {
			t.Error("hiding the total left the hole as it was")
		}
	})
}

// HeightForWidth: a ring beside its legend is as tall as the ring; a legend
// below or above adds its rows; any other chart gives its preferred height.
func TestHeightForWidth(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		labels, vals := []string{"Direct", "Search", "Social", "Email"}, []float64{4, 3, 2, 1}
		beside := optPie(labels, vals, ArcOptions{}).HeightForWidth(640)
		below := optPie(labels, vals, ArcOptions{Side: LegendBottom}).HeightForWidth(640)
		narrow := optPie(labels, vals, ArcOptions{}).HeightForWidth(200)
		if below <= beside {
			t.Errorf("legend below %d not taller than beside %d", below, beside)
		}
		if narrow >= beside+200 || narrow < 200 {
			t.Errorf("narrow height %d odd (beside %d)", narrow, beside)
		}
		// A height that fits is a height that draws the ring whole.
		c := optPie(labels, vals, ArcOptions{Side: LegendBottom})
		h := c.HeightForWidth(640)
		renderChart(c, 640, h)
		l := c.arcLayoutFor(c.geometry())
		if l.ro < float64(theme.Active().Tokens.Space(arcRingMult))/2-2 {
			t.Errorf("ring radius %.1f at the natural height, want %d", l.ro, theme.Active().Tokens.Space(arcRingMult)/2)
		}
		plain := NewChart("p")
		if got := plain.HeightForWidth(500); got != chartNaturalHeight {
			t.Errorf("a time series reports %d, want %d", got, chartNaturalHeight)
		}
		plain.Hints.Preferred.H = 321
		if got := plain.HeightForWidth(500); got != 321 {
			t.Errorf("preferred height not honoured: %d", got)
		}
	})
}

// The second cycle of the palette is deeper shades of the first, so the eleventh
// part is told from the first; a third cycle repeats, and NameRepeats then writes the
// name on the sector where it fits.
func TestArcFillCyclesAndNameRepeats(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		n := theme.CategoricalCount
		for i := 0; i < n; i++ {
			if arcFill(i) != theme.SeriesColor(i) {
				t.Errorf("slot %d is not the strong tone", i)
			}
			if arcFill(n+i) == arcFill(i) {
				t.Errorf("slot %d repeats slot %d", n+i, i)
			}
			page := theme.Active().Tokens.Surface
			if r := render.ContrastRatio(arcFill(n+i), page); r < render.MarkContrastMin {
				t.Errorf("slot %d is %.2f against the page, want a mark's %.1f", n+i, r, render.MarkContrastMin)
			}
			for j := 0; j < n+i; j++ {
				if d := channelGap(arcFill(n+i), arcFill(j)); d < 24 {
					t.Errorf("slots %d and %d are %d apart, too close to tell apart", n+i, j, d)
				}
			}
			if arcFill(2*n+i) != arcFill(i) {
				t.Errorf("a third cycle should repeat the first at %d", i)
			}
		}
		labels := make([]string, 3*n)
		vals := make([]float64, 3*n)
		for i := range labels {
			labels[i], vals[i] = "p"+string(rune('a'+i%26))+string(rune('a'+i/26)), 1
		}
		for _, named := range []bool{false, true} {
			c := optPie(labels, vals, ArcOptions{SectorLabels: true, RoundEach: true, KeepParts: true, NameRepeats: named, LabelAt: 0.9})
			renderChart(c, 700, 600)
			l := c.arcLayoutFor(c.geometry())
			got := false
			for _, lb := range c.arcLabelsFor(l, theme.Active().Tokens) {
				if l.sectors[lb.sector].slot >= 2*n && strings.Contains(lb.text, l.sectors[lb.sector].label) {
					got = true
				}
				if l.sectors[lb.sector].slot < 2*n && strings.Contains(lb.text, l.sectors[lb.sector].label) {
					t.Errorf("sector %d (slot %d) is named but its colour is not a repeat", lb.sector, l.sectors[lb.sector].slot)
				}
			}
			if got != named {
				t.Errorf("NameRepeats=%v: a repeated sector named = %v", named, got)
			}
		}
	})
}

// channelGap is how far two colours lie apart, summed over the channels.
func channelGap(a, b color.RGBA) int {
	d := func(x, y uint8) int { return max(int(x), int(y)) - min(int(x), int(y)) }
	return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
}
