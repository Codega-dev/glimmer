package charts

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

// spaced builds n points a fixed gap apart along x, which is what a series of
// evenly spaced samples projects to.
func spaced(n int, gap float64) [][2]float64 {
	pts := make([][2]float64, n)
	for i := range pts {
		pts[i] = [2]float64{float64(i) * gap, 200}
	}
	return pts
}

// A line whose samples are two pixels apart projects into a band of ink, so
// its markers are dropped and the line carries the series alone.
func TestDenseLineDropsMarkers(t *testing.T) {
	if markersFit(spaced(200, 2), 3, 400) {
		t.Error("markersFit = true for samples 2px apart at radius 3px, want false: they merge into a band")
	}
}

// Eight points 80px apart are eight dots; eight 17px apart at radius 3px are
// not, since 17 is under the three-diameter (18px) gap.
func TestSparseLineKeepsMarkers(t *testing.T) {
	if !markersFit(spaced(8, 80), 3, 400) {
		t.Error("markersFit = false for samples 80px apart at radius 3px, want true")
	}
	if markersFit(spaced(8, 17), 3, 400) {
		t.Error("markersFit = true for samples 17px apart at radius 3px, want false (17 < 3 diameters = 18)")
	}
}

// The spacing rule is about lines. A scatter's marker per record IS the
// reading, so a dense cloud still paints its dots.
func TestScatterKeepsDots(t *testing.T) {
	tk := useStrokeTheme(t, false)
	col := tk.Primary

	// A cloud dense enough that a line over it would drop its markers, bound
	// as a scatter: two numeric columns.
	const n = 200
	xs := make([]float64, n)
	ys := make([]float64, n)
	for i := range xs {
		xs[i] = float64(i)
		ys[i] = math.Sin(float64(i) / 5)
	}
	c := NewChart("markers")
	c.Layers = []Layer{{Mark: MarkDot, X: "x", Y: "y"}}
	c.SetFrames(data.NewFrame("cloud",
		data.NumberField("x", xs),
		data.NumberField("y", ys),
	))
	// The count ceiling is not the scatter's rule either: with MaxDots pinned
	// low the line would drop its markers and the cloud would still be drawn.
	c.MaxDots = 1

	const w, h = 460, 420
	surf := canvas.NewCPUSurface(w, h)
	surf.FillRect(image.Rect(0, 0, w, h), tk.Surface)
	c.Layout(render.Rect{W: w, H: h})
	c.Draw(surf)

	if len(c.resolved) == 0 || len(c.resolved[0].xs) == 0 {
		t.Fatal("the scatter resolved no samples")
	}
	g := c.geometry()
	pr := projectSeries(c.resolved[0], g.xs, g.yFor(c.resolved[0].yAxis))
	if len(pr.dots) == 0 {
		t.Fatal("the scatter projected no dots")
	}

	img := surf.Image()
	found := false
	for _, d := range pr.dots {
		for ox := -1; ox <= 1 && !found; ox++ {
			for oy := -1; oy <= 1 && !found; oy++ {
				px, py := int(d[0])+ox, int(d[1])+oy
				if px < 0 || py < 0 || px >= img.Bounds().Dx() || py >= img.Bounds().Dy() {
					continue
				}
				got := img.RGBAAt(px, py)
				if nearColor(got, col) {
					found = true
				}
			}
		}
	}
	if !found {
		t.Errorf("no %v dot pixel near any of the %d projected points: the scatter lost its markers", col, len(pr.dots))
	}
}

// near reports whether got reads as col rather than as the panel behind it.
func nearColor(got, col color.RGBA) bool {
	const slack = 16
	d := func(a, b uint8) int {
		if a > b {
			return int(a) - int(b)
		}
		return int(b) - int(a)
	}
	return d(got.R, col.R) <= slack && d(got.G, col.G) <= slack && d(got.B, col.B) <= slack
}
