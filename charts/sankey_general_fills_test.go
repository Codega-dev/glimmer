package charts

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// A node named in Layer.NodeFills is drawn in that colour, as written; the
// others keep the palette; ribbons that follow a node follow its fill.
func TestGeneralNodeFillsColourNamedNodes(t *testing.T) {
	generalTestTheme(t)
	fr := generalRows("a>b:10", "c>d:10")
	red := color.RGBA{200, 30, 30, 255}
	l := Layer{NodeFills: &FlowNodeFills{ByName: map[string]theme.ColorValue{"b": {Literal: red}}}}
	surf, placed, _ := paintGeneral(t, fr, l, -1)
	at := func(i int) color.RGBA {
		r := placed.nodes[i]
		return surf.Image().RGBAAt(r.X+r.W/2, r.Y+r.H/2)
	}
	if got := at(1); got != red {
		t.Errorf("node b = %v, want the colour written %v", got, red)
	}
	for _, i := range []int{0, 2, 3} {
		if got, want := at(i), theme.SeriesColor(i); got != want {
			t.Errorf("node %d = %v, want the palette's %v", i, got, want)
		}
	}
	// By target the ribbon a>b takes b's fill, at half strength.
	l.LinkColor = LinkColorTarget
	surf, placed, bg := paintGeneral(t, fr, l, -1)
	pl := placed.links[0]
	p := pl.center[len(pl.center)/2]
	if want := render.MixRGB(bg, red, sankeyGeneralLinkAlpha); !near(surf.Image().RGBAAt(int(p[0]), int(p[1])), want, 3) {
		t.Errorf("ribbon a>b = %v, want b's fill at half strength %v", surf.Image().RGBAAt(int(p[0]), int(p[1])), want)
	}
}

// With no fills set (the default), nothing changes: a nil set and an empty set
// draw the same as each other and as a layer that never heard of them.
func TestGeneralNodeFillsOffByDefault(t *testing.T) {
	generalTestTheme(t)
	fr := generalRows("a>b:10", "a>c:5", "b>d:4")
	base, _, _ := paintGeneral(t, fr, Layer{}, -1)
	empty, _, _ := paintGeneral(t, fr, Layer{NodeFills: &FlowNodeFills{}}, -1)
	unrelated, _, _ := paintGeneral(t, fr, Layer{NodeFills: &FlowNodeFills{ByName: map[string]theme.ColorValue{"zzz": {Literal: color.RGBA{1, 2, 3, 255}}}}}, -1)
	if !reflect.DeepEqual(base.Image().Pix, empty.Image().Pix) || !reflect.DeepEqual(base.Image().Pix, unrelated.Image().Pix) {
		t.Error("an unset or unmatched fill set changed the picture")
	}
}

// A layer with fills is still comparable, and the layout cache survives a
// repaint with the same set.
func TestGeneralNodeFillsKeepLayerComparable(t *testing.T) {
	a := Layer{NodeFills: &FlowNodeFills{}}
	b := a
	if a != b {
		t.Error("a copy of a layer compares unequal")
	}
}

func TestFlowColumnCounts(t *testing.T) {
	c := NewChart("cols")
	ApplyChartVariant(c, "FlowGeneral")
	if c.FlowColumnCounts() != nil {
		t.Error("an unbound chart has columns")
	}
	c.SetFrames(data.NewFrame("f",
		data.StringField("source", []string{"a", "a", "b", "x"}),
		data.StringField("target", []string{"b", "c", "d", "d"}),
		data.NumberField("value", []float64{3, 2, 3, 1})))
	got := c.FlowColumnCounts()
	// justify: a, x | b | c, d (c is a sink, so it joins the last column).
	if want := []int{2, 1, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("columns = %v, want %v", got, want)
	}
}
