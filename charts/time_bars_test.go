package charts

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

func makeBarTimes(n int, irregular bool) []time.Time {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	out := make([]time.Time, n)
	if irregular && n == 10 {
		gaps := []int{0, 1, 2, 3, 4, 5, 10, 11, 12, 13}
		for i := range out {
			out[i] = base.Add(time.Duration(gaps[i]) * time.Hour)
		}
		return out
	}
	for i := range out {
		out[i] = base.Add(time.Duration(i) * time.Hour)
	}
	return out
}

func checkBarsInside(t *testing.T, c *Chart) {
	t.Helper()
	g := c.geometry()
	plot := g.plot
	groupCount, barIndex := c.barGrouping()
	for _, s := range c.resolved {
		if s.layer.Mark != MarkBar {
			continue
		}
		gi := barIndex[s.srcKey]
		ys := g.yFor(s.yAxis)
		rects := barRects(s, g.xs, ys, gi, groupCount, c.BarPad)
		for _, r := range rects {
			if r.X < plot.X {
				t.Errorf("bar rect X=%d < plot.X=%d", r.X, plot.X)
			}
			if r.X+r.W > plot.X+plot.W {
				t.Errorf("bar rect X+W=%d > plot right=%d", r.X+r.W, plot.X+plot.W)
			}
		}
	}
}

func TestTimeAxisBarsStayInsidePlot(t *testing.T) {
	for _, n := range []int{1, 2, 10} {
		irreg := n == 10
		for _, sc := range []int{1, 3} {
			t.Run("", func(t *testing.T) {
				times := makeBarTimes(n, irreg)
				c := NewChart("t")
				c.Layers = []Layer{{Mark: MarkBar}}
				frames := make([]data.Frame, sc)
				for si := 0; si < sc; si++ {
					vals := make([]float64, n)
					for i := range vals {
						vals[i] = float64(i+1) + float64(si)*0.5
					}
					frames[si] = data.NewFrame(
						string(rune('a'+si)),
						data.TimeField("time", times),
						data.NumberField("value", vals),
					)
				}
				c.SetFrames(frames...)
				c.Layout(render.Rect{W: 640, H: 360})
				checkBarsInside(t, c)
			})
		}
	}

	t.Run("three-one-sample", func(t *testing.T) {
		base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
		c := NewChart("t")
		c.Layers = []Layer{{Mark: MarkBar}}
		frames := make([]data.Frame, 3)
		for si := 0; si < 3; si++ {
			tm := base.Add(time.Duration(si*3) * time.Hour)
			frames[si] = data.NewFrame(
				string(rune('a'+si)),
				data.TimeField("time", []time.Time{tm}),
				data.NumberField("value", []float64{float64(si + 1)}),
			)
		}
		c.SetFrames(frames...)
		c.Layout(render.Rect{W: 640, H: 360})
		checkBarsInside(t, c)
	})

	t.Run("line-covering-bars", func(t *testing.T) {
		base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
		lineTimes := make([]time.Time, 10)
		for i := range lineTimes {
			lineTimes[i] = base.Add(time.Duration(i*3) * 24 * time.Hour)
		}
		lineVals := make([]float64, 10)
		for i := range lineVals {
			lineVals[i] = float64(i + 1)
		}
		barTimes := make([]time.Time, 10)
		for i := range barTimes {
			barTimes[i] = base.Add(time.Duration(i+1) * 24 * time.Hour)
		}
		barVals := make([]float64, 10)
		for i := range barVals {
			barVals[i] = float64(i + 1)
		}
		lf := data.NewFrame("line", data.TimeField("time", lineTimes), data.NumberField("value", lineVals))
		bf := data.NewFrame("bar", data.TimeField("time", barTimes), data.NumberField("value", barVals))
		c := NewChart("t")
		c.Layers = []Layer{{Mark: MarkLine}, {Mark: MarkBar}}
		c.SetFrames(lf, bf)
		c.Layout(render.Rect{W: 640, H: 360})
		checkBarsInside(t, c)
	})
}

func TestTimeAxisLineDomainUnpadded(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	times := make([]time.Time, 5)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Hour)
	}
	vals := make([]float64, 5)
	for i := range vals {
		vals[i] = float64(i + 1)
	}
	c := NewChart("t")
	c.Layers = []Layer{{Mark: MarkLine}}
	c.SetFrames(data.NewFrame("f", data.TimeField("time", times), data.NumberField("value", vals)))
	ss := c.visibleSeries()
	lo, hi := c.xDomainFor(ss)
	if lo != float64(times[0].UnixMilli()) {
		t.Errorf("lo=%v want %v", lo, float64(times[0].UnixMilli()))
	}
	if hi != float64(times[len(times)-1].UnixMilli()) {
		t.Errorf("hi=%v want %v", hi, float64(times[len(times)-1].UnixMilli()))
	}
}

func TestTimeAxisPadOnlyWidens(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	lineTimes := make([]time.Time, 31)
	for i := range lineTimes {
		lineTimes[i] = base.Add(time.Duration(i) * 24 * time.Hour)
	}
	lineVals := make([]float64, 31)
	for i := range lineVals {
		lineVals[i] = float64(i + 1)
	}
	barTime := base.Add(15 * 24 * time.Hour)
	c := NewChart("t")
	c.Layers = []Layer{{Mark: MarkLine}, {Mark: MarkBar}}
	c.SetFrames(
		data.NewFrame("line", data.TimeField("time", lineTimes), data.NumberField("value", lineVals)),
		data.NewFrame("bar", data.TimeField("time", []time.Time{barTime}), data.NumberField("value", []float64{5})),
	)
	ss := c.visibleSeries()
	lo, hi := c.xDomainFor(ss)
	lineLo := float64(lineTimes[0].UnixMilli())
	lineHi := float64(lineTimes[len(lineTimes)-1].UnixMilli())
	if lo > lineLo {
		t.Errorf("lo=%v > line lo=%v (domain cut left)", lo, lineLo)
	}
	if hi < lineHi {
		t.Errorf("hi=%v < line hi=%v (domain cut right)", hi, lineHi)
	}
}

func TestTimeAxisZoomKeepsDomain(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	times := make([]time.Time, 5)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Hour)
	}
	vals := make([]float64, 5)
	for i := range vals {
		vals[i] = float64(i + 1)
	}
	c := NewChart("t")
	c.Layers = []Layer{{Mark: MarkBar}}
	c.SetFrames(data.NewFrame("f", data.TimeField("time", times), data.NumberField("value", vals)))
	zoomLo := float64(times[1].UnixMilli())
	zoomHi := float64(times[3].UnixMilli())
	c.xDomain = &[2]float64{zoomLo, zoomHi}
	ss := c.visibleSeries()
	lo, hi := c.xDomainFor(ss)
	if lo != zoomLo || hi != zoomHi {
		t.Errorf("zoom not preserved: got %v %v want %v %v", lo, hi, zoomLo, zoomHi)
	}
}
