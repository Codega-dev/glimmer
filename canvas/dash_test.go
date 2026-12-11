package canvas

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// subpaths lists each open subpath of p as its points.
func subpaths(p *Path) [][][2]float32 {
	var out [][][2]float32
	p.Each(func(op Op, pts []float32) {
		switch op {
		case OpMove:
			out = append(out, [][2]float32{{pts[0], pts[1]}})
		case OpLine:
			out[len(out)-1] = append(out[len(out)-1], [2]float32{pts[0], pts[1]})
		}
	})
	return out
}

func ptNear(a, b [2]float32) bool {
	return math.Abs(float64(a[0]-b[0])) < 1e-4 && math.Abs(float64(a[1]-b[1])) < 1e-4
}

func TestDashPathContinuesAcrossVertices(t *testing.T) {
	var p Path
	p.MoveTo(0, 0)
	p.LineTo(10, 0)
	p.LineTo(10, 10)
	subs := subpaths(DashPath(&p, []float64{4, 4}, 0))
	if len(subs) < 3 {
		t.Fatalf("got %d dashes, want at least 3: %v", len(subs), subs)
	}
	want := [][2]float32{{8, 0}, {10, 0}, {10, 2}}
	got := subs[1]
	if len(got) != len(want) {
		t.Fatalf("second-on-pattern dash (8..12) = %v, want %v", got, want)
	}
	for i := range want {
		if !ptNear(got[i], want[i]) {
			t.Fatalf("second-on-pattern dash (8..12) = %v, want %v", got, want)
		}
	}
}

func TestDashPathDotIsTinySegment(t *testing.T) {
	var p Path
	p.MoveTo(0, 0)
	p.LineTo(20, 0)
	subs := subpaths(DashPath(&p, []float64{0, 5}, 0))
	if len(subs) < 4 {
		t.Fatalf("got %d dots, want at least 4", len(subs))
	}
	for i, s := range subs[:4] {
		if len(s) != 2 {
			t.Fatalf("dot %d = %v, want one segment", i, s)
		}
		if l := math.Hypot(float64(s[1][0]-s[0][0]), float64(s[1][1]-s[0][1])); math.Abs(l-dotEpsilon) > 1e-4 {
			t.Errorf("dot %d length %v, want %v", i, l, dotEpsilon)
		}
		if math.Abs(float64(s[0][0])-float64(5*i)) > 1e-4 {
			t.Errorf("dot %d at x=%v, want %v", i, s[0][0], 5*i)
		}
	}
}

func TestDashPathInvalidPatternIsSolid(t *testing.T) {
	var p Path
	p.MoveTo(0, 0)
	p.LineTo(10, 0)
	for _, pat := range [][]float64{nil, {3}, {3, -1}, {0, 0}} {
		if DashPath(&p, pat, 0) != &p {
			t.Errorf("pattern %v did not return the input path", pat)
		}
	}
}

func TestDashPathRestartsPerSubpath(t *testing.T) {
	var p Path
	p.MoveTo(0, 0)
	p.LineTo(6, 0)
	p.MoveTo(0, 10)
	p.LineTo(6, 10)
	subs := subpaths(DashPath(&p, []float64{4, 4}, 0))
	if len(subs) != 2 {
		t.Fatalf("got %v, want one dash per subpath", subs)
	}
	if !ptNear(subs[0][0], [2]float32{0, 0}) || !ptNear(subs[1][0], [2]float32{0, 10}) {
		t.Errorf("dashes start at %v and %v, want each subpath to start on", subs[0][0], subs[1][0])
	}
}

type strokeRecorder struct {
	Surface
	paths []*Path
}

func (r *strokeRecorder) Stroke(p *Path, _ float64, _ color.Color) { r.paths = append(r.paths, p) }

func TestDashedPolylineIsOneStroke(t *testing.T) {
	r := &strokeRecorder{}
	DrawAADashedPolyline(r, [][2]float64{{0, 0}, {30, 0}, {30, 30}}, 2, []float64{4, 4}, color.RGBA{A: 255})
	if len(r.paths) != 1 {
		t.Fatalf("%d Stroke calls, want 1", len(r.paths))
	}
	if n := len(subpaths(r.paths[0])); n < 4 {
		t.Errorf("stroked path has %d subpaths, want the dashes", n)
	}
}

func TestDashedPolylineCoverage(t *testing.T) {
	for _, ink := range []color.RGBA{{20, 20, 30, 255}, {230, 230, 240, 255}} {
		ground := color.RGBA{255 - ink.R, 255 - ink.G, 255 - ink.B, 255}
		s := NewCPUSurface(80, 60)
		s.FillRect(image.Rect(0, 0, 80, 60), ground)
		// 8 on, 4 off along y=10 then down x=70.
		pts := [][2]float64{{4, 10.25}, {70.5, 10.25}, {70.5, 50}}
		DrawAADashedPolyline(s, pts, 3, []float64{8, 4}, ink)
		img := s.Image()
		// Along the first leg the centre line alternates; count transitions.
		trans, prevOn := 0, false
		for x := 8; x < 66; x++ {
			on := img.RGBAAt(x, 10) == ink
			if x > 8 && on != prevOn {
				trans++
			}
			prevOn = on
		}
		// Period 12 over ~58px → about 9-10 transitions (on caps lengthen dashes).
		if trans < 8 || trans > 12 {
			t.Errorf("ink %v: %d ink/ground transitions along the leg", ink, trans)
		}
		// Edge pixel above the stroke is partial.
		if e := img.RGBAAt(8, 8); e == ground || e == ink {
			t.Errorf("edge pixel %v not anti-aliased", e)
		}
	}

	// A translucent dash through a vertex is covered once.
	ink := color.RGBA{0, 0, 0, 128}
	s := NewCPUSurface(60, 60)
	s.FillRect(image.Rect(0, 0, 60, 60), color.RGBA{255, 255, 255, 255})
	DrawAADashedPolyline(s, [][2]float64{{10, 20}, {30, 20}, {30, 40}}, 4, []float64{40, 4}, ink)
	img := s.Image()
	mid, corner := img.RGBAAt(20, 20).R, img.RGBAAt(30, 20).R
	if d := int(mid) - int(corner); d < -2 || d > 2 {
		t.Errorf("alpha at vertex %d vs mid-dash %d: not covered once", corner, mid)
	}
}
