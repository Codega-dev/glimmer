package charts

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// A percent-stacked area on a log y axis used to panic in the rasterizer:
// the first series' baseline sits at zero, which a log scale cannot project,
// and the fill closed against the unprojectable baseline. The chart now
// draws (breaking runs where the baseline has no position) instead.
func TestPaintAreaPercentStackOnLogAxis(t *testing.T) {
	r3theme(t)
	for _, v := range []string{"PercentArea", "StackedArea"} {
		c := NewChart("logarea-" + v)
		if !ApplyChartVariant(c, v) {
			t.Fatalf("ApplyChartVariant(%q) failed", v)
		}
		c.Preview()
		c.YScale = ScaleLog
		c.rebuild()
		c.Layout(render.Rect{X: 0, Y: 0, W: 344, H: 184})
		c.Draw(canvas.NewCPUSurface(360, 200))
	}
}
