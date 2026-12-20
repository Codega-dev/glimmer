package diagram

import (
	"math"
	"strings"
	"testing"
)

func TestJSNumber(t *testing.T) {
	for in, want := range map[float64]string{
		0: "0", 1: "1", -2.5: "-2.5", 0.1: "0.1", 1e21: "1e+21", 1e-7: "1e-7", 0.000001: "0.000001",
		123456789012345680000: "123456789012345680000", 1.5e-9: "1.5e-9", -1e22: "-1e+22",
		math.Inf(1): "Infinity", math.Inf(-1): "-Infinity", math.NaN(): "NaN",
	} {
		if got := JSNumber(in); got != want {
			t.Errorf("JSNumber(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestSankey_NodesInTheOrderMet(t *testing.T) {
	s := &Sankey{Links: []*SankeyLink{{Source: "C", Target: "A"}, {Source: "B", Target: "C"}, {Source: "A", Target: "D"}, {Source: "D", Target: "D"}}}
	if got := strings.Join(s.Nodes(), " "); got != "C A B D" {
		t.Errorf("nodes %q", got)
	}
	if len((&Sankey{}).Nodes()) != 0 {
		t.Errorf("an empty sankey has nodes")
	}
}

// A chart built in code validates and clones like a parsed one: no shared memory
// in any slice, map or pointer the payload holds.
func TestCharts_CloneSharesNothing(t *testing.T) {
	half := 0.5
	yes := true
	pie := &Doc{Kind: KindPie, Pie: &Pie{Slices: []*PieSlice{{Label: "a", Value: 1}}, Settings: PieSettings{TextPosition: &half}}}
	xy := &Doc{Kind: KindXYChart, XY: &XYChart{
		XAxis:    XYAxis{XYAxisData: XYAxisData{Kind: XYAxisBand, Categories: []Text{{Raw: "a"}}}, Earlier: []XYAxisData{{Kind: XYAxisBand, Categories: []Text{{Raw: "z"}}}}},
		Series:   []*XYSeries{{Points: []XYPoint{{Value: 1}}}},
		Settings: XYSettings{ShowLegend: &yes},
	}}
	sk := &Doc{Kind: KindSankey, Sankey: &Sankey{Links: []*SankeyLink{{Source: "a", Target: "b", Value: 1}}, Settings: SankeySettings{ShowValues: &yes, NodeColors: map[string]string{"a": "red"}}}}
	for _, d := range []*Doc{pie, xy, sk} {
		if err := d.Validate(); err != nil {
			t.Fatalf("%s: %v", d.Kind, err)
		}
	}
	pc, xc, sc := pie.Clone(), xy.Clone(), sk.Clone()
	pc.Pie.Slices[0].Value, *pc.Pie.Settings.TextPosition = 9, 0.9
	xc.XY.XAxis.Categories[0].Raw, xc.XY.XAxis.Earlier[0].Categories[0].Raw, xc.XY.Series[0].Points[0].Value, *xc.XY.Settings.ShowLegend = "changed", "changed", 9, false
	sc.Sankey.Links[0].Value, *sc.Sankey.Settings.ShowValues, sc.Sankey.Settings.NodeColors["a"] = 9, false, "blue"
	if pie.Pie.Slices[0].Value != 1 || half != 0.5 || xy.XY.XAxis.Categories[0].Raw != "a" || xy.XY.XAxis.Earlier[0].Categories[0].Raw != "z" ||
		xy.XY.Series[0].Points[0].Value != 1 || !yes || sk.Sankey.Links[0].Value != 1 || sk.Sankey.Settings.NodeColors["a"] != "red" {
		t.Errorf("a clone shares memory with its original")
	}
}

func TestCharts_ValidateRejects(t *testing.T) {
	for name, d := range map[string]*Doc{
		"pie with a negative slice": {Kind: KindPie, Pie: &Pie{Slices: []*PieSlice{{Label: "a", Value: -1}}}},
		"pie with a repeated label": {Kind: KindPie, Pie: &Pie{Slices: []*PieSlice{{Label: "a"}, {Label: "a"}}}},
		"pie payload on a sankey":   {Kind: KindSankey, Pie: &Pie{}},
		"xychart with no payload":   {Kind: KindXYChart},
		"sankey with a NaN value":   {Kind: KindSankey, Sankey: &Sankey{Links: []*SankeyLink{{Source: "a", Target: "b", Value: math.NaN()}}}},
		"sankey with a repeated key": {Kind: KindSankey, Sankey: &Sankey{Links: []*SankeyLink{
			{Key: "l0", Source: "a", Target: "b"}, {Key: "l0", Source: "b", Target: "c"}}}},
	} {
		if d.Validate() == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
}
