package canvas

import (
	"image"
	"image/color"
	"testing"
)

// The split must paint what the single path paints: over a table of
// rectangles, in an opaque and a half-transparent colour over a non-white
// background, render once through the DrawRounded* helper (which builds one
// path on CPUSurface — it does not implement RoundedRectSurface) and once
// through the Parts function, and compare every pixel. The largest channel
// difference must be at most 2; 0 is expected away from the corner arcs.

var (
	splitBG          = color.RGBA{238, 232, 240, 255}
	splitOpaque      = color.RGBA{60, 110, 200, 255}
	splitTranslucent = color.RGBA{60, 110, 200, 128}
)

func absDiff(a, b uint8) int {
	d := int(a) - int(b)
	if d < 0 {
		return -d
	}
	return d
}

// maxChannelDiff returns the largest single-channel (R, G, B or A) absolute
// difference between two same-size images, and where it first occurs.
func maxChannelDiff(a, b *image.RGBA) (int, image.Point) {
	worst, at := 0, image.Point{}
	bnds := a.Bounds()
	for y := bnds.Min.Y; y < bnds.Max.Y; y++ {
		for x := bnds.Min.X; x < bnds.Max.X; x++ {
			pa, pb := a.RGBAAt(x, y), b.RGBAAt(x, y)
			for _, d := range []int{
				absDiff(pa.R, pb.R), absDiff(pa.G, pb.G),
				absDiff(pa.B, pb.B), absDiff(pa.A, pb.A),
			} {
				if d > worst {
					worst, at = d, image.Pt(x, y)
				}
			}
		}
	}
	return worst, at
}

func paintBG(s *CPUSurface) {
	s.FillRect(s.Bounds(), splitBG)
}

func TestRoundedSplitMatchesSinglePath(t *testing.T) {
	fills := []struct {
		name  string
		w, h  int
		radii [4]int
	}{
		{"300x300 r12", 300, 300, [4]int{12, 12, 12, 12}},
		{"1840x994 r28", 1840, 994, [4]int{28, 28, 28, 28}},
		{"400x120 r60", 400, 120, [4]int{60, 60, 60, 60}},
		{"300x300 TL+TR", 300, 300, [4]int{16, 16, 0, 0}},
		{"300x300 TR+BR", 300, 300, [4]int{0, 24, 8, 0}},
	}
	frames := []struct {
		name          string
		w, h          int
		radius, width int
	}{
		{"300x300 r0 w1", 300, 300, 0, 1},
		{"300x300 r0 w2", 300, 300, 0, 2},
		{"300x300 r0 w3", 300, 300, 0, 3},
		{"300x300 r10 w1", 300, 300, 10, 1},
		{"300x300 r10 w2", 300, 300, 10, 2},
		{"300x300 r10 w3", 300, 300, 10, 3},
		{"300x300 r28 w1", 300, 300, 28, 1},
		{"300x300 r28 w2", 300, 300, 28, 2},
		{"300x300 r28 w3", 300, 300, 28, 3},
		{"1840x994 r28 w2", 1840, 994, 28, 2},
	}
	cols := []struct {
		name string
		c    color.Color
	}{
		{"opaque", splitOpaque},
		{"half-transparent", splitTranslucent},
	}
	overall := 0
	for _, f := range fills {
		r := image.Rect(0, 0, f.w, f.h)
		for _, col := range cols {
			single := NewCPUSurface(f.w, f.h)
			paintBG(single)
			if f.radii[0] == f.radii[1] && f.radii[1] == f.radii[2] && f.radii[2] == f.radii[3] {
				DrawRoundedFilled(single, r, f.radii[0], col.c)
			} else {
				DrawRoundedFilledCornersAA(single, r, f.radii[0], f.radii[1], f.radii[2], f.radii[3], col.c)
			}
			split := NewCPUSurface(f.w, f.h)
			paintBG(split)
			if !FillRoundedRectParts(split, r, f.radii, col.c) {
				t.Fatalf("fill %s %s: Parts declined a table case", f.name, col.name)
			}
			d, at := maxChannelDiff(single.Image(), split.Image())
			t.Logf("fill %s %s: largest channel difference %d at %v", f.name, col.name, d, at)
			if d > overall {
				overall = d
			}
			if d > 2 {
				t.Fatalf("fill %s %s: largest channel difference %d at %v, want at most 2", f.name, col.name, d, at)
			}
		}
	}
	for _, f := range frames {
		r := image.Rect(0, 0, f.w, f.h)
		for _, col := range cols {
			single := NewCPUSurface(f.w, f.h)
			paintBG(single)
			DrawRoundedFrame(single, r, f.radius, f.width, col.c)
			split := NewCPUSurface(f.w, f.h)
			paintBG(split)
			if !StrokeRoundedFrameParts(split, r, f.radius, f.width, col.c) {
				t.Fatalf("frame %s %s: Parts declined a table case", f.name, col.name)
			}
			d, at := maxChannelDiff(single.Image(), split.Image())
			t.Logf("frame %s %s: largest channel difference %d at %v", f.name, col.name, d, at)
			if d > overall {
				overall = d
			}
			if d > 2 {
				t.Fatalf("frame %s %s: largest channel difference %d at %v, want at most 2", f.name, col.name, d, at)
			}
		}
	}
	t.Logf("rounded split overall largest channel difference: %d", overall)
}

func TestRoundedSplitDeclines(t *testing.T) {
	r := image.Rect(0, 0, 300, 300)
	// Fill declines when n <= 0, when any radius is negative, or when 2*n
	// exceeds the width or the height — and draws nothing either way.
	for _, tc := range []struct {
		name  string
		radii [4]int
		rect  image.Rectangle
	}{
		{"all zero", [4]int{0, 0, 0, 0}, r},
		{"negative corner", [4]int{12, -1, 12, 12}, r},
		{"2n exceeds width", [4]int{200, 200, 200, 200}, r},
		{"2n exceeds height", [4]int{12, 12, 200, 12}, image.Rect(0, 0, 500, 300)},
	} {
		s := NewCPUSurface(500, 300)
		paintBG(s)
		if FillRoundedRectParts(s, tc.rect, tc.radii, splitOpaque) {
			t.Fatalf("fill %s: Parts accepted, want decline", tc.name)
		}
		if d, _ := maxChannelDiff(s.Image(), bgImage(500, 300)); d != 0 {
			t.Fatalf("fill %s: declined but painted (diff %d)", tc.name, d)
		}
	}
	// The boundary accepts: 2*n == width and == height.
	s := NewCPUSurface(400, 120)
	paintBG(s)
	if !FillRoundedRectParts(s, image.Rect(0, 0, 400, 120), [4]int{60, 60, 60, 60}, splitOpaque) {
		t.Fatal("fill 400x120 r60: Parts declined the 2*n == size boundary")
	}
	// Frame declines when 2*(box+width) exceeds the width or the height, or
	// for a degenerate target — and draws nothing either way.
	fr := image.Rect(0, 0, 100, 100)
	for _, tc := range []struct {
		name          string
		rect          image.Rectangle
		radius, width int
	}{
		{"2run exceeds size", fr, 40, 11},
		{"empty rect", image.Rectangle{}, 10, 1},
		{"zero width", fr, 10, 0},
	} {
		s := NewCPUSurface(100, 100)
		paintBG(s)
		if StrokeRoundedFrameParts(s, tc.rect, tc.radius, tc.width, splitOpaque) {
			t.Fatalf("frame %s: Parts accepted, want decline", tc.name)
		}
		if d, _ := maxChannelDiff(s.Image(), bgImage(100, 100)); d != 0 {
			t.Fatalf("frame %s: declined but painted (diff %d)", tc.name, d)
		}
	}
	// The boundary accepts: 2*run == size.
	s = NewCPUSurface(100, 100)
	paintBG(s)
	if !StrokeRoundedFrameParts(s, fr, 40, 10, splitOpaque) {
		t.Fatal("frame 100x100 r40 w10: Parts declined the 2*run == size boundary")
	}
}

func bgImage(w, h int) *image.RGBA {
	s := NewCPUSurface(w, h)
	paintBG(s)
	return s.Image()
}
