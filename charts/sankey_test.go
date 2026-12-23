package charts

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestMarkSankeyRoundTrip(t *testing.T) {
	if MarkSankey.String() != "sankey" {
		t.Errorf("MarkSankey.String() = %q, want sankey", MarkSankey.String())
	}
	if ParseMark("sankey") != MarkSankey {
		t.Error("ParseMark(sankey) did not return MarkSankey")
	}
}

// sankeyFixture mirrors a ticket workflow: three chain stages, three
// terminal states, forward flow plus one move back to an earlier stage
// (which leaves by the return lane straight home) and exits from two
// layers into the same terminal (which repeats per layer).
func sankeyFixture() (stages, links data.Frame) {
	stages = data.NewFrame("funnel",
		data.StringField("stage", []string{"a", "b", "c", "d", "e", "f"}),
		data.StringField("stateId", []string{"a", "b", "c", "d", "e", "f"}),
		data.StringField("kind", []string{"initial", "human", "terminal", "human", "terminal", "terminal"}),
		data.NumberField("count", []float64{100, 50, 30, 20, 5, 0}),
		data.NumberField("avgSecs", []float64{3600, 7200, math.NaN(), math.NaN(), 100, math.NaN()}),
	)
	links = data.NewFrame("funnel-links",
		data.StringField("from", []string{"a", "b", "a", "b", "b", "d", "d", "a"}),
		data.StringField("to", []string{"b", "a", "c", "c", "e", "ghost", "d", "e"}),
		data.NumberField("count", []float64{40, 5, 15, 10, 2, 9, 7, 0}),
	)
	return stages, links
}

func resolveSankeyFixture(t *testing.T) series {
	t.Helper()
	stages, links := sankeyFixture()
	got := resolveFrames([]data.Frame{stages, links}, []Layer{{Mark: MarkSankey}}, nil)
	if len(got) != 1 {
		t.Fatalf("resolved %d series, want 1", len(got))
	}
	return got[0]
}

func TestResolveSankeyExitsRepeatPerLayer(t *testing.T) {
	s := resolveSankeyFixture(t)
	flow := s.sankey
	if flow == nil {
		t.Fatal("sankey payload is nil")
	}
	// Chain a(0) b(1) d(2); exits: c after a (col 1) and after b (col
	// 2); e after b (col 2); the move back b→a leaves by the return
	// lane straight to a's home pillar — no second copy of the state;
	// settled f (no exit) in the final column. Kept links: a→b, b→a
	// (backward), a→c, b→c, b→e. Dropped: d→ghost (unknown), d→d
	// (self), a→e (zero).
	want := []sankeyNode{
		{name: "a", value: 100, col: 0},
		{name: "b", value: 50, col: 1},
		{name: "c", value: 30, col: 1, terminal: true},
		{name: "d", value: 20, col: 2},
		{name: "c", value: 30, col: 2, terminal: true},
		{name: "e", value: 5, col: 2, terminal: true},
		{name: "f", value: 0, col: 3, terminal: true},
	}
	if len(flow.nodes) != len(want) {
		t.Fatalf("nodes = %+v; want %d column-major nodes", flow.nodes, len(want))
	}
	for i, w := range want {
		g := flow.nodes[i]
		if g.name != w.name || g.value != w.value || g.col != w.col || g.terminal != w.terminal {
			t.Errorf("nodes[%d] = %+v, want %+v", i, g, w)
		}
	}
	if len(flow.links) != 5 {
		t.Fatalf("links = %+v; want 5 after drops", flow.links)
	}
	byEnds := map[[2]int]sankeyLink{}
	for _, fl := range flow.links {
		byEnds[[2]int{fl.from, fl.to}] = fl
	}
	// a(0)→b(1) forward; b(1)→a(0) backward down the return lane;
	// a(0)→c(2) dropout; b(1)→c(4) dropout repeat; b(1)→e(5) dropout.
	if adv, ok := byEnds[[2]int{0, 1}]; !ok || adv.dropout || adv.value != 40 {
		t.Errorf("a→b = %+v, want a plain forward flow of 40", adv)
	}
	if adv, ok := byEnds[[2]int{0, 1}]; ok && adv.outcome != OutcomeAdvanced {
		t.Errorf("a→b outcome = %v, want advanced", adv.outcome)
	}
	ret, ok := byEnds[[2]int{1, 0}]
	if !ok || ret.dropout {
		t.Fatalf("b→a = %+v; want the return lane home, not a dropout", ret)
	}
	if ret.outcome != OutcomeReopened || !ret.backward {
		t.Errorf("b→a = %+v; want a reopened return-lane move", ret)
	}
	d1, ok1 := byEnds[[2]int{0, 2}]
	d2, ok2 := byEnds[[2]int{1, 4}]
	if !ok1 || !ok2 || !d1.dropout || !d2.dropout {
		t.Errorf("exits = %+v / %+v; want c repeated at columns 1 and 2", d1, d2)
	}
	if d1.outcome != OutcomeExited || d2.outcome != OutcomeExited {
		t.Errorf("exits outcomes = %v / %v; want exited off non-final columns", d1.outcome, d2.outcome)
	}
	if len(s.cats) != 7 || s.cats[3] != "d" {
		t.Errorf("cats = %v, want the node names in column order", s.cats)
	}
	if len(s.ys) != 7 || s.ys[2] != 30 {
		t.Errorf("ys = %v, want inventory per node", s.ys)
	}
	// Dwell rides chain stages; exits carry NaN, never zero.
	if s.dwell[0] != 3600 || !math.IsNaN(s.dwell[2]) || !math.IsNaN(s.dwell[6]) {
		t.Errorf("dwell = %v, want measured chain dwell and NaN exits", s.dwell)
	}
	if s.label != "funnel" {
		t.Errorf("label = %q, want the stages frame name", s.label)
	}
}

func TestResolveSankeyTop3OtherPoolsMinorExits(t *testing.T) {
	stages := data.NewFrame("funnel",
		data.StringField("stage", []string{"a", "b", "c", "d", "e", "f", "g"}),
		data.StringField("kind", []string{"initial", "terminal", "terminal", "terminal", "terminal", "terminal", "terminal"}),
		data.NumberField("count", []float64{100, 50, 30, 20, 10, 5, 1}),
	)
	links := data.NewFrame("funnel-links",
		data.StringField("from", []string{"a", "a", "a", "a", "a", "a"}),
		data.StringField("to", []string{"b", "c", "d", "e", "f", "g"}),
		data.NumberField("count", []float64{50, 30, 20, 10, 5, 1}),
	)
	got := resolveFrames([]data.Frame{stages, links}, []Layer{{Mark: MarkSankey, Branches: BranchTop3Other}}, nil)
	if len(got) != 1 {
		t.Fatalf("resolved %d series, want 1", len(got))
	}
	flow := got[0].sankey
	// Six exits in column 1: the top three keep their pillars, the rest
	// pool into one grey Other with the summed stock.
	var other *sankeyNode
	kept := map[string]bool{}
	for i := range flow.nodes {
		nd := &flow.nodes[i]
		if nd.terminal && nd.col == 1 {
			if nd.name == "Other" {
				other = nd
			} else {
				kept[nd.name] = true
			}
		}
	}
	for _, want := range []string{"b", "c", "d"} {
		if !kept[want] {
			t.Errorf("kept exits = %v; want top-3 b/c/d kept", kept)
			break
		}
	}
	if other == nil {
		t.Fatalf("nodes = %+v; want a pooled Other exit", flow.nodes)
	}
	if other.value != 16 {
		t.Errorf("Other stock = %v, want 10+5+1", other.value)
	}
	for _, fl := range flow.links {
		if flow.nodes[fl.to].name == "Other" && fl.outcome != OutcomeOther {
			t.Errorf("link into Other outcome = %v, want Other (grey)", fl.outcome)
		}
	}
}

func TestResolveSankeySettledEndColumn(t *testing.T) {
	stages := data.NewFrame("funnel",
		data.StringField("stage", []string{"a", "b", "z"}),
		data.StringField("kind", []string{"initial", "human", "terminal"}),
		data.NumberField("count", []float64{10, 4, 7}),
	)
	got := resolveFrames([]data.Frame{stages}, []Layer{{Mark: MarkSankey}}, nil)
	if len(got) != 1 {
		t.Fatalf("resolved %d series, want 1", len(got))
	}
	flow := got[0].sankey
	// No links, so the terminal settles in a final column rather than
	// vanishing: stock with no window exit still reads.
	if len(flow.nodes) != 3 {
		t.Fatalf("nodes = %+v; want chain plus settled", flow.nodes)
	}
	last := flow.nodes[2]
	if last.name != "z" || !last.terminal || last.col != 2 || last.value != 7 {
		t.Errorf("settled = %+v; want z with its stock in the final column", last)
	}
	if len(flow.links) != 0 {
		t.Errorf("links = %+v, want none without the links frame", flow.links)
	}
}

func TestResolveSankeyNoStages(t *testing.T) {
	_, links := sankeyFixture()
	if got := resolveFrames([]data.Frame{links}, []Layer{{Mark: MarkSankey}}, nil); len(got) != 0 {
		t.Errorf("links-only resolved %d series, want none", len(got))
	}
	if got := resolveFrames(nil, []Layer{{Mark: MarkSankey}}, nil); len(got) != 0 {
		t.Errorf("frameless resolved %d series, want none", len(got))
	}
}

func TestResolveSankeyChainLinksWithoutTerminalSignal(t *testing.T) {
	// No kind/category columns: every stage chains, every link is a
	// chain move, nothing is invented.
	stages := data.NewFrame("funnel",
		data.StringField("stage", []string{"a", "b"}),
		data.NumberField("count", []float64{9, 3}),
	)
	links := data.NewFrame("funnel-links",
		data.StringField("from", []string{"a"}),
		data.StringField("to", []string{"b"}),
		data.NumberField("count", []float64{4}),
	)
	got := resolveFrames([]data.Frame{stages, links}, []Layer{{Mark: MarkSankey}}, nil)
	if len(got) != 1 {
		t.Fatalf("resolved %d series, want 1", len(got))
	}
	flow := got[0].sankey
	if len(flow.nodes) != 2 || len(flow.links) != 1 {
		t.Fatalf("flow = %+v; want two chain nodes and one link", flow)
	}
	if fl := flow.links[0]; fl.dropout {
		t.Errorf("link = %+v; want a plain forward chain move", fl)
	}
}

func TestSankeyLayoutHeaderShrinksWithoutDwell(t *testing.T) {
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 400}
	// Same stages with and without a dwell column, under a layer that
	// wants dwell bars: the header reserves room only when data can
	// fill it, returning ~28px to the band otherwise.
	mkStages := func(withDwell bool) data.Frame {
		fields := []data.Field{
			data.StringField("stage", []string{"a", "b"}),
			data.StringField("stateId", []string{"a", "b"}),
			data.NumberField("count", []float64{10, 4}),
		}
		if withDwell {
			fields = append(fields, data.NumberField("avgSecs", []float64{60, 120}))
		}
		return data.NewFrame("funnel", fields...)
	}
	links := data.NewFrame("funnel-links",
		data.StringField("from", []string{"a"}),
		data.StringField("to", []string{"b"}),
		data.NumberField("count", []float64{4}),
	)
	layer := Layer{Mark: MarkSankey, ShowDwell: true}
	place := func(stages data.Frame) sankeyPlaced {
		t.Helper()
		got := resolveFrames([]data.Frame{stages, links}, []Layer{layer}, nil)
		if len(got) != 1 {
			t.Fatalf("resolved %d series, want 1", len(got))
		}
		placed, ok := sankeyPlacedFor(got[0], geom{plot: plot})
		if !ok {
			t.Fatal("no placement")
		}
		return placed
	}
	with := place(mkStages(true))
	without := place(mkStages(false))
	if d := with.geom.bandTop - without.geom.bandTop; d < 20 || d > 36 {
		t.Errorf("header shrink = %v, want ~28px returned to the band", d)
	}
}

func TestSankeyLayoutLinearPillars(t *testing.T) {
	s := resolveSankeyFixture(t)
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 400}
	placed := sankeyLayoutLayer(*s.sankey, plot, s.layer)
	if len(placed.nodes) != 7 {
		t.Fatalf("placed %d nodes, want 7", len(placed.nodes))
	}
	if placed.colW != 150 {
		t.Errorf("colW = %v, want 600/4 columns", placed.colW)
	}
	// Columns justify across the full band: every column ends together
	// at the band bottom while the tallest starts at its top. Integer
	// rects truncate fractions, so a few pixels of slack is honest.
	bandTop := placed.geom.bandTop
	tops := map[int]int{}
	bottoms := map[int]int{}
	for c := 0; c < 4; c++ {
		top, bottom := -1, 0
		for i, nd := range s.sankey.nodes {
			if nd.col != c {
				continue
			}
			r := placed.nodes[i]
			if top < 0 || r.Y < top {
				top = r.Y
			}
			if r.Y+r.H > bottom {
				bottom = r.Y + r.H
			}
		}
		tops[c], bottoms[c] = top, bottom
	}
	for c := 1; c < 3; c++ {
		if d := bottoms[0] - bottoms[c]; d < -3 || d > 8 {
			t.Errorf("column %d bottom = %d, want it ending with column 0 at %d", c, bottoms[c], bottoms[0])
		}
	}
	if tops[0] != int(bandTop) {
		t.Errorf("tallest column top = %d, want the band top %v", tops[0], bandTop)
	}
	// The singleton hairline centers on its slack instead of ending
	// with the band: top and bottom margins agree.
	bandEnd := placed.geom.bandTop + placed.geom.bandH
	if topM, botM := float64(tops[3])-bandTop, bandEnd-float64(bottoms[3]); math.Abs(topM-botM) > 8 {
		t.Errorf("singleton margins = %v/%v, want it centered", topM, botM)
	}
	// Linear shared scale: a is 100 vs d's 20 (5x stock) so ~5x height —
	// bands into a pillar sum to its height and the eye can audit it.
	ha := float64(placed.nodes[0].H)
	hd := float64(placed.nodes[3].H)
	if ratio := ha / hd; ratio < 4 || ratio > 6 {
		t.Errorf("a/d height ratio = %v, want linear (~5), not sqrt (~2.2)", ratio)
	}
	// Ribbons: 4 forward curves plus the reopened return lane, all on
	// the shared linear scale — the backward move leaves by the return
	// lane straight home, with no second copy of the state.
	if len(placed.links) != 5 {
		t.Fatalf("placed %d ribbons, want 5", len(placed.links))
	}
	for _, pl := range placed.links {
		if pl.backward {
			// The lane strokes round from its 4-point centerline; it
			// carries no fill polygon.
			if len(pl.poly) != 0 || len(pl.center) != 4 {
				t.Errorf("return lane has %d poly / %d center points, want no poly plus the U path", len(pl.poly), len(pl.center))
			}
			continue
		}
		if len(pl.poly) != 2*(sankeyCurveSteps+1) || len(pl.center) != sankeyCurveSteps+1 {
			t.Errorf("ribbon has %d poly / %d center points, want tessellated edges plus hit path",
				len(pl.poly), len(pl.center))
		}
	}
	// Ribbon widths share the pillar scale, so ratios follow counts.
	got := map[float64]float64{}
	for i, l := range s.sankey.links {
		got[l.value] = placed.links[i].width
	}
	if r := got[15] / got[5]; math.Abs(r-3) > 0.3 {
		t.Errorf("w(15)/w(5) = %v, want 3 — widths share the linear scale", r)
	}
	if got[2] < 2 {
		t.Errorf("w(2) = %v, want at least the 2px trace floor", got[2])
	}
}

func TestSankeyCurveAnchors(t *testing.T) {
	poly := sankeyCurvePoly(sankeyCurveCenter(10, 100, 110, 60), 8)
	if len(poly) != 2*(sankeyCurveSteps+1) {
		t.Fatalf("points = %d, want top edge plus reversed bottom", len(poly))
	}
	if poly[0][0] != 10 || poly[0][1] != 96 {
		t.Errorf("ribbon starts at %v, want the top of the source anchor (10,96)", poly[0])
	}
	last := poly[len(poly)-1]
	if last[0] != 10 || last[1] != 104 {
		t.Errorf("ribbon ends at %v, want the bottom of the source anchor (10,104)", last)
	}
	for _, q := range poly {
		if q[0] < 10 || q[0] > 110 {
			t.Errorf("point %v leaves the anchor span", q)
		}
	}
}

func TestSankeyLinkedFlags(t *testing.T) {
	s := resolveSankeyFixture(t)
	byName := map[string]sankeyNode{}
	for _, nd := range s.sankey.nodes {
		// First registration wins: home pillars outrank later repeats.
		if _, ok := byName[nd.name]; !ok {
			byName[nd.name] = nd
		}
	}
	// d's only links were dropped (unknown target, self-loop): stocked
	// but unlinked — its pillar still labels inside, it just earns no
	// overflow caption.
	if byName["d"].linked {
		t.Error("d is linked, want unlinked (both its links were dropped)")
	}
	if !byName["a"].linked || !byName["c"].linked {
		t.Error("a/c are unlinked, want linked (kept flows touch them)")
	}
	if byName["f"].linked {
		t.Error("settled f is linked, want unlinked (no flow touches it)")
	}
}

func TestNeedsOutsideLabel(t *testing.T) {
	for name, tc := range map[string]struct {
		nd   sankeyNode
		want bool
	}{
		"stock":   {sankeyNode{value: 5}, true},
		"flow":    {sankeyNode{linked: true}, true},
		"neither": {sankeyNode{}, false},
		"nan":     {sankeyNode{value: math.NaN()}, false},
	} {
		if got := tc.nd.needsOutsideLabel(); got != tc.want {
			t.Errorf("%s: needsOutsideLabel = %v, want %v", name, got, tc.want)
		}
	}
}

func TestSankeyCullOutside(t *testing.T) {
	mk := func(x, base, w int, text string) sankeyOutsideLabel {
		return sankeyOutsideLabel{x: x, base: base, w: w, text: text}
	}
	// Disjoint captions all survive.
	in := []sankeyOutsideLabel{mk(0, 20, 40, "a"), mk(60, 20, 40, "b"), mk(0, 60, 40, "c")}
	if got := sankeyCullOutside(in, 12); len(got) != 3 {
		t.Errorf("disjoint cull kept %d, want 3", len(got))
	}
	// Overlaps resolve in flow order: the later caption yields, so a
	// duplicated name reads once, at home.
	in = []sankeyOutsideLabel{mk(0, 20, 60, "applied"), mk(40, 20, 60, "applied")}
	got := sankeyCullOutside(in, 12)
	if len(got) != 1 || got[0].text != "applied" {
		t.Errorf("overlap cull = %+v; want the first caption only", got)
	}
	// Same x, stacked rows: vertical separation saves both.
	in = []sankeyOutsideLabel{mk(0, 20, 60, "a"), mk(0, 60, 60, "b")}
	if got := sankeyCullOutside(in, 12); len(got) != 2 {
		t.Errorf("stacked cull kept %d, want 2", len(got))
	}
	// The 2px grace band bites just inside it, and clears just outside.
	in = []sankeyOutsideLabel{mk(0, 20, 60, "a"), mk(61, 20, 60, "b")}
	if got := sankeyCullOutside(in, 12); len(got) != 1 {
		t.Errorf("graced cull kept %d, want 1 (61 is inside 60+2)", len(got))
	}
	in = []sankeyOutsideLabel{mk(0, 20, 60, "a"), mk(62, 20, 60, "b")}
	if got := sankeyCullOutside(in, 12); len(got) != 2 {
		t.Errorf("clear cull kept %d, want 2", len(got))
	}
}

func TestTruncateSmall(t *testing.T) {
	if got := truncateSmall("abc", 0); got != "" {
		t.Errorf("zero width = %q, want empty", got)
	}
	full := "confirmed"
	w := render.MeasureUITextWidthSmall(full)
	if got := truncateSmall(full, w); got != full {
		t.Errorf("fitting name = %q, want it untouched", got)
	}
	small := truncateSmall("changes_requested", render.MeasureUITextWidthSmall("changes_"))
	// The cut is exact per go-text/typesetting release: the ellipsis is wider
	// than the underscore the budget was measured with at v0.3.5, so one more
	// letter gives way there (internal/typesetting).
	if want := typesetting.Pick(map[string]string{"v0.3.0": "changes…", "v0.3.5": "change…"}); small != want {
		t.Errorf("truncated = %q, want %q", small, want)
	}
	if mw := render.MeasureUITextWidthSmall(small); mw > render.MeasureUITextWidthSmall("changes_") {
		t.Errorf("truncated width %d overruns the budget", mw)
	}
}

func TestChart_SankeyRecipe(t *testing.T) {
	v, ok := LookupChartVariant("Sankey")
	if !ok {
		t.Fatalf("LookupChartVariant(Sankey) should succeed")
	}
	if len(v.Layers) != 1 || v.Layers[0].Mark != MarkSankey {
		t.Fatalf("Sankey recipe should be a single sankey layer, got %+v", v.Layers)
	}
	c := NewChart("c")
	if !ApplyChartVariant(c, "Sankey") {
		t.Fatalf("ApplyChartVariant(Sankey) should succeed")
	}
	if got, ok := c.Variant(); !ok || got.Name != "Sankey" {
		t.Fatalf("Variant after apply = %+v, want Sankey", got)
	}
	if c.ShowXAxis || c.ShowYAxis || c.ShowGrid {
		t.Error("Sankey axes/grid should stay hidden: position carries no meaning, counts ride as labels")
	}
	// A flow diagram has no position to track and no series to key: the
	// crosshair would pin a meaningless instant, the readout card would
	// list node stocks as samples at it, and a one-entry legend names
	// nothing the title does not.
	if c.ShowCrosshair || c.ShowTooltip || c.ShowLegend {
		t.Error("Sankey crosshair/tooltip/legend should stay off: a flow diagram is read, not probed")
	}
	found := false
	for _, name := range ChartVariants() {
		if name == "Sankey" {
			found = true
		}
	}
	if !found {
		t.Errorf("ChartVariants() = %v, want Sankey listed", ChartVariants())
	}
}

func TestChart_FlowRecipesCarryUnifiedLook(t *testing.T) {
	if _, ok := LookupChartVariant("SanKEY"); ok {
		t.Error("LookupChartVariant(SanKEY) succeeded; the skin variant is deleted, its geometry lives on the flow recipes")
	}
	for _, name := range []string{"Sankey", "Flow", "WorkflowFlow"} {
		v, ok := LookupChartVariant(name)
		if !ok {
			t.Fatalf("LookupChartVariant(%s) should succeed", name)
		}
		l := v.Layers[0]
		if l.Mark != MarkSankey || l.NodeWidthFrac != 0.3 || !l.SquareNodes || !l.ShowColumnLines {
			t.Errorf("%s recipe = %+v; want chunky square pillars with column guides", name, l)
		}
	}
}

func TestSankeyLayoutFractionWidth(t *testing.T) {
	s := resolveSankeyFixture(t)
	s.layer.NodeWidthFrac = 0.3
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 400}
	placed := sankeyLayoutLayer(*s.sankey, plot, s.layer)
	if len(placed.nodes) != 7 {
		t.Fatalf("placed %d nodes, want 7", len(placed.nodes))
	}
	// 600/4 columns at a 0.3 share: pillars go chunky.
	if want := int(150 * 0.3); placed.nodes[0].W != want {
		t.Errorf("pillar width = %d, want %d (0.3 of the 150px column)", placed.nodes[0].W, want)
	}
}

func TestPaintSankeyNodePixels(t *testing.T) {
	s := resolveSankeyFixture(t)
	c := NewChart("sankey-paint")
	ApplyChartVariant(c, "Sankey")
	// The test binary carries no theme; paint reads live tokens, so
	// install a hand-built one with the slots paintSankey reads (the
	// themes package would close an import cycle here) and restore
	// afterwards.
	prev := theme.Active()
	defer theme.SetTheme(prev)
	opaque := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4, Primary: opaque(80, 60, 180), Error: opaque(176, 0, 32),
		Warning: opaque(150, 110, 0), Outline: opaque(120, 120, 128),
		SurfaceVariant: opaque(230, 225, 235), Surface: opaque(250, 250, 252),
		OnPrimary: opaque(255, 255, 255), OnError: opaque(255, 255, 255),
		OnSurface: opaque(28, 27, 31), OnSurfaceVariant: opaque(73, 69, 79),
	}})
	tk := theme.Active().Tokens
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 400}
	placed := sankeyLayoutLayer(*s.sankey, plot, s.layer)

	const w, h = 600, 400
	surf := canvas.NewCPUSurface(w, h)
	ground := color.RGBA{240, 240, 240, 255}
	surf.FillRect(image.Rect(0, 0, w, h), ground)
	col := color.RGBA{60, 90, 200, 255}
	c.paintSankey(painter{s: surf}, geom{plot: plot}, s, col)

	// Chain and exit pillars paint the same grey — the captions name
	// the states, so no outcome tint survives. Probed at quarter height,
	// clear of band labels.
	heart := func(r render.Rect) color.RGBA {
		return surf.Image().RGBAAt(r.X+r.W/2, r.Y+r.H/4)
	}
	a := placed.nodes[0]
	if got := heart(a); got != tk.Outline {
		t.Errorf("chain heart = %v, want the uniform grey %v", got, tk.Outline)
	}
	exit := placed.nodes[2]
	if got := heart(exit); got != tk.Outline {
		t.Errorf("exit heart = %v, want the uniform grey %v", got, tk.Outline)
	}
	// Something flowed between the first two columns, at the source
	// pillar's heart height where its ribbons leave.
	midX := placed.nodes[0].X + placed.nodes[0].W + 10
	midY := a.Y + a.H/2
	if got := surf.Image().RGBAAt(midX, midY); got == ground {
		t.Errorf("inter-column pixel %+v is untouched ground; want ribbon tint", got)
	}
}

// sankeyHoverChart builds a laid-out Sankey chart over the fixture, the
// way a cursor would meet it.
func sankeyHoverChart(t *testing.T) (*Chart, geom) {
	t.Helper()
	stages, links := sankeyFixture()
	c := NewChart("sankey-hover")
	ApplyChartVariant(c, "Sankey")
	c.Layers = []Layer{{Mark: MarkSankey}}
	c.SetFrames(stages, links)
	drawInto(t, c, 600, 300)
	if len(c.resolved) != 1 {
		t.Fatalf("resolved %d series, want the one sankey", len(c.resolved))
	}
	return c, c.geometry()
}

func TestSankeyHoverTracksRibbon(t *testing.T) {
	c, g := sankeyHoverChart(t)
	placed, ok := sankeyPlacedFor(c.resolved[0], g)
	if !ok {
		t.Fatal("no placement for the hover chart")
	}
	// Mid-span of the widest forward ribbon: on link 0 exactly, clear
	// of every node and every other ribbon.
	center := placed.links[0].center
	mid := center[len(center)/2]
	if !c.updateSankeyHot(int(mid[0]), int(mid[1])) {
		t.Fatal("hover over a ribbon reported no change")
	}
	if c.sankeyHotSeries != 0 || c.sankeyHot != 0 {
		t.Errorf("hot = %d/%d, want series 0 link 0", c.sankeyHotSeries, c.sankeyHot)
	}
	// Holding still reports no change.
	if c.updateSankeyHot(int(mid[0]), int(mid[1])) {
		t.Error("unmoved hover reported a change")
	}
	// A pillar occludes the flows beneath it: the cursor probes no
	// ribbon there.
	a := placed.nodes[0]
	if !c.updateSankeyHot(a.X+a.W/2, a.Y+a.H/2) {
		t.Error("moving onto a pillar reported no change")
	}
	if c.sankeyHotSeries != -1 || c.sankeyHot != -1 {
		t.Errorf("hot = %d/%d over a pillar, want cleared", c.sankeyHotSeries, c.sankeyHot)
	}
	// Outside the plot stays cleared without a change report.
	if c.updateSankeyHot(0, 0) {
		t.Error("hover outside the plot reported a change")
	}
}

func TestPaintSankeyBandsAreGrey(t *testing.T) {
	s := resolveSankeyFixture(t)
	c := NewChart("sankey-grey-paint")
	ApplyChartVariant(c, "Sankey")
	prev := theme.Active()
	defer theme.SetTheme(prev)
	opaque := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4, Primary: opaque(80, 60, 180), Error: opaque(176, 0, 32),
		Warning: opaque(150, 110, 0), Outline: opaque(120, 120, 128),
		SurfaceVariant: opaque(230, 225, 235), Surface: opaque(250, 250, 252),
		OnPrimary: opaque(255, 255, 255), OnError: opaque(255, 255, 255),
		OnSurface: opaque(28, 27, 31), OnSurfaceVariant: opaque(73, 69, 79),
	}})
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 400}
	placed, ok := sankeyPlacedFor(s, geom{plot: plot})
	if !ok {
		t.Fatal("no placement")
	}
	// Mid-span of the widest forward ribbon, clear of every node.
	center := placed.links[0].center
	mid := center[len(center)/2]
	px, py := int(mid[0]), int(mid[1])
	surf := canvas.NewCPUSurface(600, 400)
	ground := color.RGBA{240, 240, 240, 255}
	surf.FillRect(image.Rect(0, 0, 600, 400), ground)
	c.paintSankeyAt(painter{s: surf}, geom{plot: plot}, s, color.RGBA{}, -1)
	got := surf.Image().RGBAAt(px, py)
	// Translucent grey (120/128 at 0.45) over ground 240 reads ~186:
	// between ground and solid grey, never either.
	if got == ground || got == opaque(120, 120, 128) {
		t.Errorf("band pixel = %v, want translucent grey, not ground or solid", got)
	}
	if d := int(got.R) - 186; d < -5 || d > 5 {
		t.Errorf("band red = %d, want ~186 (grey at 0.45 over 240)", got.R)
	}
}

func TestPaintSankeyHoverBrightens(t *testing.T) {
	s := resolveSankeyFixture(t)
	c := NewChart("sankey-hover-paint")
	ApplyChartVariant(c, "Sankey")
	prev := theme.Active()
	defer theme.SetTheme(prev)
	opaque := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4, Primary: opaque(80, 60, 180), Error: opaque(176, 0, 32),
		Warning: opaque(150, 110, 0), Outline: opaque(120, 120, 128),
		SurfaceVariant: opaque(230, 225, 235), Surface: opaque(250, 250, 252),
		OnPrimary: opaque(255, 255, 255), OnError: opaque(255, 255, 255),
		OnSurface: opaque(28, 27, 31), OnSurfaceVariant: opaque(73, 69, 79),
	}})
	tk := theme.Active().Tokens
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 400}
	placed, ok := sankeyPlacedFor(s, geom{plot: plot})
	if !ok {
		t.Fatal("no placement")
	}
	center := placed.links[0].center
	mid := center[len(center)/2]
	px, py := int(mid[0]), int(mid[1])

	paint := func(hot int) color.RGBA {
		surf := canvas.NewCPUSurface(600, 400)
		surf.FillRect(image.Rect(0, 0, 600, 400), color.RGBA{240, 240, 240, 255})
		c.paintSankeyAt(painter{s: surf}, geom{plot: plot}, s, tk.Primary, hot)
		return surf.Image().RGBAAt(px, py)
	}
	// Translucent grey (120/128 at 0.45) over ground 240 reads ~186.
	resting := 186
	ground := color.RGBA{240, 240, 240, 255}
	if cold := paint(-1); cold == ground || cold == opaque(120, 120, 128) {
		t.Errorf("cold ribbon pixel = %v, want translucent grey, not ground or solid", cold)
	} else if d := int(cold.R) - resting; d < -5 || d > 5 {
		t.Errorf("cold ribbon red = %d, want ~%d (grey at 0.45 over 240)", cold.R, resting)
	}
	if hot := paint(0); hot != tk.Outline {
		t.Errorf("hovered ribbon pixel = %v, want the solid grey %v", hot, tk.Outline)
	}
	// The dimmed band fades toward the surface, so the pixel reads
	// blended toward it — what matters is it moved off the resting
	// grey toward the ground, not to it.
	dimmed := paint(1)
	if dimmed == ground {
		t.Errorf("unhovered ribbon pixel is untouched ground; want the dimmed band")
	}
	if dimmed.R <= uint8(resting) {
		t.Errorf("unhovered ribbon pixel = %v, want it lightened past resting %d", dimmed, resting)
	}
}

// The legend paints in its own row at the plot bottom, below the area the
// ribbons, pillars and captions lay out in — never over them. At plot
// heights without a legend the layout is the full-plot layout.
func TestSankeyLegendClearOfRibbons(t *testing.T) {
	tk := funnelTestTheme(t)
	s := resolveSankeyFixture(t)
	lineH := render.UITextHeightSmall
	gap := tk.Space(1)

	plot := render.Rect{X: 0, Y: 0, W: 600, H: 300}
	placed, ok := sankeyPlacedFor(s, geom{plot: plot})
	if !ok {
		t.Fatal("no placement for the legend plot")
	}
	// The legend row occupies the bottom lineH+gap of the plot.
	legendTop := float64(plot.Y + plot.H - lineH - gap)
	for i, r := range placed.nodes {
		if bottom := float64(r.Y + r.H); bottom > legendTop {
			t.Errorf("node %d bottom = %v, want above the legend row at %v", i, bottom, legendTop)
		}
	}
	for li, pl := range placed.links {
		for _, q := range pl.poly {
			if q[1] > legendTop {
				t.Errorf("link %d polygon point %v reaches into the legend row at %v", li, q, legendTop)
				break
			}
		}
		for _, q := range pl.center {
			if q[1] > legendTop {
				t.Errorf("link %d center point %v reaches into the legend row at %v", li, q, legendTop)
				break
			}
		}
	}

	// Below the legend's visibility threshold the layout is the old
	// full-plot layout: the same nodes, ribbons and column width as a
	// direct layout in the untouched plot.
	small := render.Rect{X: 0, Y: 0, W: 600, H: 150}
	got, ok := sankeyPlacedFor(s, geom{plot: small})
	if !ok {
		t.Fatal("no placement for the small plot")
	}
	lyr := s.layer
	if !flowHasDwell(s) {
		lyr.ShowDwell = false
	}
	want := sankeyLayoutLayer(*s.sankey, small, lyr)
	if !sankeyPlacedEqual(got, want) {
		t.Errorf("small-plot placement = %+v, want the full-plot layout %+v", got, want)
	}

	// At legend height the reduction is actually applied: the band ends
	// exactly the legend strip (lineH+2*gap) above where the full-plot
	// layout would put it, so the row below it stays clear.
	full := sankeyLayoutLayer(*s.sankey, plot, lyr)
	wantBottom := full.geom.bandTop + full.geom.bandH - float64(lineH+2*gap)
	if bottom := placed.geom.bandTop + placed.geom.bandH; bottom != wantBottom {
		t.Errorf("reduced band bottom = %v, want %v (the full-plot bottom %v minus the legend strip)",
			bottom, wantBottom, full.geom.bandTop+full.geom.bandH)
	}
}

// sankeyPlacedEqual reports whether two placements agree pixel for pixel.
// reflect.DeepEqual would do, except link medians are NaN when unmeasured
// and NaN != NaN.
func sankeyPlacedEqual(a, b sankeyPlaced) bool {
	if a.colW != b.colW || a.geom != b.geom {
		return false
	}
	if len(a.nodes) != len(b.nodes) || len(a.links) != len(b.links) {
		return false
	}
	for i := range a.nodes {
		if a.nodes[i] != b.nodes[i] {
			return false
		}
	}
	for i := range a.links {
		x, y := a.links[i], b.links[i]
		if x.width != y.width || x.outcome != y.outcome || x.backward != y.backward ||
			x.dropout != y.dropout || x.value != y.value || x.from != y.from || x.to != y.to {
			return false
		}
		if !(x.median == y.median || (math.IsNaN(x.median) && math.IsNaN(y.median))) {
			return false
		}
		if len(x.poly) != len(y.poly) || len(x.center) != len(y.center) {
			return false
		}
		for j := range x.poly {
			if x.poly[j] != y.poly[j] {
				return false
			}
		}
		for j := range x.center {
			if x.center[j] != y.center[j] {
				return false
			}
		}
	}
	return true
}
