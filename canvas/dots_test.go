package canvas

import (
	"bytes"
	"image/color"
	"testing"
)

// dotRecorder is a CPU surface that takes dots as a batch.
type dotRecorder struct {
	*CPUSurface
	got []Dot
}

func (d *dotRecorder) FillDots(dots []Dot) { d.got = append(d.got, dots...) }

func testDots() []Dot {
	red, blue := color.RGBA{R: 0xff, A: 0xff}, color.RGBA{B: 0xff, A: 0x80}
	return []Dot{{X: 10, Y: 10, R: 5, Color: red}, {X: 13, Y: 10, R: 5, Color: blue}, {X: 30, Y: 10, Color: red}}
}

// TestDrawDotsPaintsCirclesInOrder checks the path every backend without a
// batch takes: the same pixels as one circle per dot, later over earlier, and
// nothing for a dot with no radius.
func TestDrawDotsPaintsCirclesInOrder(t *testing.T) {
	got, want := NewCPUSurface(40, 20), NewCPUSurface(40, 20)
	DrawDots(got, testDots())
	for _, d := range testDots()[:2] {
		DrawFilledCircle(want, float64(d.X), float64(d.Y), float64(d.R), d.Color)
	}
	if !bytes.Equal(got.Image().Pix, want.Image().Pix) {
		t.Error("dots differ from one circle each, in order")
	}
	if c := got.Image().RGBAAt(12, 10); c.B == 0 || c.R == 0 {
		t.Errorf("overlap = %v, want the translucent later dot over the earlier one", c)
	}
	if c := got.Image().RGBAAt(30, 10); c.A != 0 {
		t.Errorf("a dot with no radius painted %v", c)
	}
}

// TestDrawDotsHandsOverTheBatch checks that a surface that takes batches gets
// the whole one.
func TestDrawDotsHandsOverTheBatch(t *testing.T) {
	s := &dotRecorder{CPUSurface: NewCPUSurface(40, 20)}
	DrawDots(s, testDots())
	if len(s.got) != 3 {
		t.Errorf("batch of %d dots, want 3", len(s.got))
	}
	if c := s.Image().RGBAAt(10, 10); c.A != 0 {
		t.Error("the batch was painted a second time as paths")
	}
}
