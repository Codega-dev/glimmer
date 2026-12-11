package canvas

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// strokeInk is the summed coverage (alpha/255) of a surface.
func strokeInk(img *image.RGBA) float64 {
	t := 0.0
	for i := 3; i < len(img.Pix); i += 4 {
		t += float64(img.Pix[i]) / 255
	}
	return t
}

var strokeBlack = color.RGBA{0, 0, 0, 255}

func within(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol*want {
		t.Errorf("%s: ink %.1f, want %.1f within %.0f%%", what, got, want, tol*100)
	}
}

// The stroke covers each edge pixel once: a ring's ink is its length times its
// width, not more (the old quad+disc union summed coverage at every vertex).
func TestStroke_CircleInkMatchesGeometry(t *testing.T) {
	for _, w := range []float64{1, 2, 3} {
		s := NewCPUSurface(120, 120)
		DrawCircleOutline(s, 60, 60, 40, w, strokeBlack)
		within(t, "circle", strokeInk(s.Image()), 2*math.Pi*40*w, 0.03)
	}
}

func TestStroke_RoundedOutlineInkMatchesGeometry(t *testing.T) {
	const W, H, r = 60, 40, 10
	for _, w := range []float64{1, 2} {
		s := NewCPUSurface(120, 120)
		DrawRoundedFrame(s, image.Rect(10, 10, 10+W, 10+H), r, int(w), strokeBlack)
		ideal := (2*(W-2*r) + 2*(H-2*r) + 2*math.Pi*(r-w/2)) * w
		within(t, "rounded frame", strokeInk(s.Image()), ideal, 0.03)
	}
}

// The closed path's start vertex (3 o'clock of Path.Circle) is no brighter
// than the opposite side of the ring.
func TestStroke_ClosedPathHasNoSeamAtItsStart(t *testing.T) {
	s := NewCPUSurface(120, 120)
	DrawCircleOutline(s, 60, 60, 40, 1, strokeBlack)
	img := s.Image()
	a := func(x, y int) int { return int(img.RGBAAt(x, y).A) }
	for _, row := range []int{59, 60} {
		for i := 15; i <= 24; i++ { // 9 o'clock columns, mirrored to 3 o'clock
			if d := a(i, row) - a(119-i, row); d > 4 || d < -4 {
				t.Errorf("row %d: col %d alpha %d vs mirrored col %d alpha %d", row, i, a(i, row), 119-i, a(119-i, row))
			}
		}
	}
	for _, col := range []int{59, 60} {
		for i := 15; i <= 24; i++ { // 12 o'clock rows, mirrored to 6 o'clock
			if d := a(col, i) - a(col, 119-i); d > 4 || d < -4 {
				t.Errorf("col %d: row %d alpha %d vs mirrored row %d alpha %d", col, i, a(col, i), 119-i, a(col, 119-i))
			}
		}
	}
}

// Along the 3 o'clock arc each pixel row's max alpha matches the same quarter
// rotated 90 degrees (the 6 o'clock arc): no beading at the start vertex or
// anywhere else.
func TestStroke_RingEdgeCoverageIsEven(t *testing.T) {
	s := NewCPUSurface(120, 120)
	DrawCircleOutline(s, 60, 60, 40, 1, strokeBlack)
	img := s.Image()
	for k := 40; k < 80; k++ { // rows 40..79 on the east side, cols on the south
		var east, south int
		for j := 60; j < 120; j++ {
			east = max(east, int(img.RGBAAt(j, k).A))
			south = max(south, int(img.RGBAAt(119-k, j).A))
		}
		if d := east - south; d > 4 || d < -4 {
			t.Errorf("row %d east max %d vs rotated south max %d", k, east, south)
		}
	}
}

func TestStroke_OpenPathKeepsRoundCaps(t *testing.T) {
	s := NewCPUSurface(120, 80)
	var p Path
	p.MoveTo(20, 40)
	p.LineTo(80, 40)
	s.Stroke(&p, 2, strokeBlack)
	img := s.Image()
	for _, y := range []int{39, 40} {
		for _, x := range []int{19, 80} {
			if a := img.RGBAAt(x, y).A; a == 0 || a == 255 {
				t.Errorf("cap pixel (%d,%d) alpha %d, want partial", x, y, a)
			}
		}
		for _, x := range []int{17, 82} {
			if a := img.RGBAAt(x, y).A; a != 0 {
				t.Errorf("pixel (%d,%d) beyond the cap alpha %d, want 0", x, y, a)
			}
		}
	}
}

func TestStroke_SharpCornerStillJoined(t *testing.T) {
	s := NewCPUSurface(80, 80)
	var p Path
	p.MoveTo(10, 20)
	p.LineTo(50, 20)
	p.LineTo(50, 60)
	s.Stroke(&p, 4, strokeBlack)
	img := s.Image()
	// Outer corner region (round join) and the inner corner are both inked.
	for _, q := range []image.Point{{50, 18}, {51, 19}} {
		if a := img.RGBAAt(q.X, q.Y).A; a < 200 {
			t.Errorf("outer round join %v alpha %d, want >= 200", q, a)
		}
	}
	if a := img.RGBAAt(48, 21).A; a != 255 {
		t.Errorf("inner corner (48,21) alpha %d, want 255", a)
	}
	if a := img.RGBAAt(50, 20).A; a != 255 {
		t.Errorf("vertex (50,20) alpha %d, want 255", a)
	}
}

// A path that reverses on itself keeps a round cap at the turn-back point.
func TestStroke_ReversalKeepsRoundTip(t *testing.T) {
	s := NewCPUSurface(120, 40)
	var p Path
	p.MoveTo(10, 20)
	p.LineTo(80, 20)
	p.LineTo(40, 20)
	s.Stroke(&p, 6, strokeBlack)
	if a := s.Image().RGBAAt(82, 20).A; a < 200 {
		t.Errorf("turn-back tip (82,20) alpha %d, want the round cap inked", a)
	}
}
