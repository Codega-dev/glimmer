package charts

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// sankeyPlacedFor lays the series' flow out in the plot. Paint and
// hover share it so the highlight tracks exactly what is drawn.
func sankeyPlacedFor(s series, g geom) (sankeyPlaced, bool) {
	if s.sankey == nil || len(s.sankey.nodes) == 0 {
		return sankeyPlaced{}, false
	}
	if s.sankey.general {
		return sankeyGeneralPlacedFor(s, g)
	}
	lyr := s.layer
	if !flowHasDwell(s) {
		lyr.ShowDwell = false
	}
	// The layout reserves the legend row the same way paint does, so
	// hover hit boxes move with the ribbons.
	layoutPlot := sankeyLayoutPlot(g.plot, render.UITextHeightSmall, theme.Active().Tokens.Space(1))
	placed := sankeyLayoutLayer(*s.sankey, layoutPlot, lyr)
	if len(placed.nodes) != len(s.sankey.nodes) {
		return sankeyPlaced{}, false
	}
	return placed, true
}

// sankeyDistToCenter is the hover reach: nearest distance from the
// cursor to a ribbon's centerline.
func sankeyDistToCenter(center [][2]float64, x, y float64) float64 {
	best := math.Inf(1)
	for i := 0; i+1 < len(center); i++ {
		best = math.Min(best, render.DistanceToSegment(x, y, center[i][0], center[i][1], center[i+1][0], center[i+1][1]))
	}
	return best
}

// sankeyCurveCenter samples the forward cubic: horizontal tangents at
// both edge anchors, the S a near-flat flow draws between columns.
func sankeyCurveCenter(x0, y0, x1, y1 float64) [][2]float64 {
	out := make([][2]float64, 0, sankeyCurveSteps+1)
	dx := (x1 - x0) / 2
	for i := 0; i <= sankeyCurveSteps; i++ {
		t := float64(i) / sankeyCurveSteps
		mt := 1 - t
		y := mt*mt*mt*y0 + 3*mt*mt*t*y0 + 3*mt*t*t*y1 + t*t*t*y1
		x := mt*mt*mt*x0 + 3*mt*mt*t*(x0+dx) + 3*mt*t*t*(x1-dx) + t*t*t*x1
		out = append(out, [2]float64{x, y})
	}
	return out
}

// sankeyCurvePoly widens a forward centerline vertically by w into its
// filled polygon. Vertical (not perpendicular) offsets keep the ribbon
// honest for the near-flat flows this diagram carries; steep dives
// belong in the return lane.
func sankeyCurvePoly(center [][2]float64, w float64) [][2]float64 {
	top := make([][2]float64, 0, len(center))
	bot := make([][2]float64, 0, len(center))
	for _, q := range center {
		top = append(top, [2]float64{q[0], q[1] - w/2})
		bot = append(bot, [2]float64{q[0], q[1] + w/2})
	}
	poly := make([][2]float64, 0, 2*len(center))
	poly = append(poly, top...)
	for i := len(bot) - 1; i >= 0; i-- {
		poly = append(poly, bot[i])
	}
	return poly
}

// truncateSmall shortens s with an ellipsis to fit maxW pixels in the
// small UI face, for node names that outrun their pillar. Rune-wise, so
// a multibyte name never splits mid-rune.
func truncateSmall(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if render.MeasureUITextWidthSmall(s) <= maxW {
		return s
	}
	rs := []rune(s)
	for len(rs) > 0 {
		rs = rs[:len(rs)-1]
		if t := string(rs) + "…"; render.MeasureUITextWidthSmall(t) <= maxW {
			return t
		}
	}
	return ""
}
