package charts

import (
	"fmt"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func yTitleTestChart(n, w, h int) *Chart {
	times := make([]time.Time, 10)
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Hour)
	}
	fields := []data.Field{data.TimeField("time", times)}
	layers := make([]Layer, n)
	for s := 0; s < n; s++ {
		vals := make([]float64, 10)
		for i := range vals {
			vals[i] = float64(s+1)*10 + float64(i)
		}
		name := fmt.Sprintf("s%d", s)
		fields = append(fields, data.NumberField(name, vals))
		layers[s] = Layer{Mark: MarkLine, X: "time", Y: name, Label: name}
	}
	c := NewChart("yt")
	c.Layers = layers
	c.YTitle = "Value"
	c.SetFrames(data.NewFrame("f", fields...))
	c.Layout(render.Rect{W: w, H: h})
	return c
}

func TestYTitleClearsLegend(t *testing.T) {
	capH := render.UICapHeightSmall()
	lineH := render.UITextHeightSmall
	for _, sz := range []struct{ w, h int }{{500, 300}, {640, 360}} {
		for _, n := range []int{1, 3, 7} {
			c := yTitleTestChart(n, sz.w, sz.h)
			g := c.geometry()
			tk := theme.Active().Tokens
			tickLen := spaceOr(tk, c.TickLenMult, 1)
			tickGap := spaceOr(tk, c.TickGapMult, 1)

			titleRect := render.Rect{
				X: g.yTitleAt.X,
				Y: g.yTitleAt.Y - capH,
				W: render.MeasureUITextWidthSmall(c.YTitle),
				H: lineH,
			}

			b := c.Bounds()
			if titleRect.X < 0 || titleRect.Y < 0 ||
				titleRect.X+titleRect.W > b.W || titleRect.Y+titleRect.H > b.H {
				t.Errorf("%dx%d n=%d: title rect %+v outside bounds %+v", sz.w, sz.h, n, titleRect, b)
			}

			for _, e := range c.legendEntries(g) {
				if titleRect.Intersect(e.rect).W > 0 && titleRect.Intersect(e.rect).H > 0 {
					t.Errorf("%dx%d n=%d: title intersects legend entry %+v", sz.w, sz.h, n, e.rect)
				}
			}

			plot := g.plot
			var topTickTop int = 1 << 30
			for _, tick := range g.yTicks {
				y := g.ys.project(tick.value)
				if y < float64(plot.Y)-1 || y > float64(plot.Y+plot.H)+1 {
					continue
				}
				lw := render.MeasureUITextWidthSmall(tick.label)
				rect := render.Rect{
					X: plot.X - tickLen - tickGap - lw,
					Y: int(y) + capH/2 - capH,
					W: lw,
					H: lineH,
				}
				if titleRect.Intersect(rect).W > 0 && titleRect.Intersect(rect).H > 0 {
					t.Errorf("%dx%d n=%d: title intersects y tick label %+v", sz.w, sz.h, n, rect)
				}
				if rect.Y < topTickTop {
					topTickTop = rect.Y
				}
			}
			if topTickTop != 1<<30 {
				if topTickTop-titleRect.Y-titleRect.H < tickGap {
					t.Errorf("%dx%d n=%d: vertical gap %d < tickGap %d", sz.w, sz.h, n, topTickTop-titleRect.Y-titleRect.H, tickGap)
				}
			}
		}
	}
}

func TestYTitleReservesOneLine(t *testing.T) {
	capH := render.UICapHeightSmall()
	lineH := render.UITextHeightSmall
	tk := theme.Active().Tokens
	// tickGap from default theme
	tickGap := spaceOr(tk, 1, 1)
	// better: use a chart's TickGapMult (default 1)
	c0 := yTitleTestChart(1, 500, 300)
	tickGap = spaceOr(theme.Active().Tokens, c0.TickGapMult, 1)
	delta := lineH + tickGap + (capH+1)/2

	for _, sz := range []struct{ w, h int }{{500, 300}, {640, 360}} {
		for _, n := range []int{1, 3, 7} {
			c1 := yTitleTestChart(n, sz.w, sz.h)
			c2 := yTitleTestChart(n, sz.w, sz.h)
			c2.YTitle = ""
			c2.Layout(render.Rect{W: sz.w, H: sz.h})
			g1 := c1.geometry()
			g2 := c2.geometry()
			if g1.plot.Y-g2.plot.Y != delta {
				t.Errorf("%dx%d n=%d: plot.Y delta %d want %d", sz.w, sz.h, n, g1.plot.Y-g2.plot.Y, delta)
			}
		}
	}

	// ShowYAxis false: plot rect equals untitled one
	c1 := yTitleTestChart(1, 500, 300)
	c1.ShowYAxis = false
	c1.Layout(render.Rect{W: 500, H: 300})
	c2 := yTitleTestChart(1, 500, 300)
	c2.YTitle = ""
	c2.ShowYAxis = false
	c2.Layout(render.Rect{W: 500, H: 300})
	g1 := c1.geometry()
	g2 := c2.geometry()
	if g1.plot != g2.plot {
		t.Errorf("ShowYAxis false: plot %+v != %+v", g1.plot, g2.plot)
	}

	// Donut with YTitle lays out exactly as without
	d1 := arcChart("Donut", sheetFrame())
	d1.YTitle = "Value"
	d2 := arcChart("Donut", sheetFrame())
	d1.Layout(render.Rect{W: 500, H: 300})
	d2.Layout(render.Rect{W: 500, H: 300})
	gd1 := d1.geometry()
	gd2 := d2.geometry()
	if gd1.plot != gd2.plot || gd1.legend != gd2.legend {
		t.Errorf("Donut: layout differs with YTitle")
	}
}
