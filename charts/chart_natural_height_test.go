package charts

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// TestChartReportsNaturalHeight pins the layout contract: Measure states the
// chart's own size and never claims the whole offered height. The host hands
// out extra room through vertical stretch weights instead.
func TestChartReportsNaturalHeight(t *testing.T) {
	c := NewChart("c")
	got := c.Measure(render.Constraints{MaxW: 600, MaxH: 2000})
	if got.H != chartNaturalHeight {
		t.Fatalf("Measure MaxH 2000: got H=%d, want natural %d", got.H, chartNaturalHeight)
	}
	capped := NewChart("c2").Measure(render.Constraints{MaxW: 600, MaxH: 100})
	want := 100
	if want < chartMinHeight {
		want = chartMinHeight
	}
	if capped.H != want {
		t.Fatalf("Measure MaxH 100: got H=%d, want %d (100 raised to the minimum)", capped.H, want)
	}
}

// TestTwoStretchedChartsSplitAStack pins the fill rule: two charts with a
// vertical stretch weight share a 1000px stack evenly.
func TestTwoStretchedChartsSplitAStack(t *testing.T) {
	a := NewChart("a")
	b := NewChart("b")
	a.SetStretch(0, 1)
	b.SetStretch(0, 1)
	host := core.NewBaseWidget("host")
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(a)
	host.AddChild(b)
	host.Layout(render.Rect{W: 600, H: 1000})
	if a.Bounds().H != 500 || b.Bounds().H != 500 {
		t.Fatalf("stretched charts: got heights %d/%d, want 500/500", a.Bounds().H, b.Bounds().H)
	}
}

// TestUnstretchedChartKeepsNaturalHeight pins the default: without a stretch
// weight each chart keeps its natural height and stacks below the last.
func TestUnstretchedChartKeepsNaturalHeight(t *testing.T) {
	a := NewChart("a")
	b := NewChart("b")
	host := core.NewBaseWidget("host")
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(a)
	host.AddChild(b)
	host.Layout(render.Rect{W: 600, H: 1000})
	if a.Bounds().H != chartNaturalHeight || b.Bounds().H != chartNaturalHeight {
		t.Fatalf("unstretched charts: got heights %d/%d, want %d/%d", a.Bounds().H, b.Bounds().H, chartNaturalHeight, chartNaturalHeight)
	}
	if b.Bounds().Y != chartNaturalHeight {
		t.Fatalf("second chart: got Y=%d, want %d", b.Bounds().Y, chartNaturalHeight)
	}
}
