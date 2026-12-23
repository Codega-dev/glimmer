package imagediff

import (
	"errors"
	"image"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// errFake is the sentinel the fake closer below fails with.
var errFake = errors.New("fake write failure")

// fakeCloser stands in for the golden file: writes succeed, Close fails.
// It records whether it was closed so the test can prove the writer did try.
type fakeCloser struct {
	f      *os.File
	closed bool
}

func (c *fakeCloser) Write(p []byte) (int, error) { return c.f.Write(p) }
func (c *fakeCloser) Close() error                { c.closed = true; return errFake }

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

var (
	white = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	black = color.RGBA{0x00, 0x00, 0x00, 0xFF}
)

func TestCompare_Identical(t *testing.T) {
	a := solid(20, 10, white)
	b := solid(20, 10, white)
	r := Compare(a, b, Tolerance{})
	if r.Changed() {
		t.Fatalf("identical images reported changed: %+v", r)
	}
	if r.ChangedPixels != 0 || r.TotalPixels != 200 {
		t.Fatalf("changed=%d total=%d, want 0/200", r.ChangedPixels, r.TotalPixels)
	}
}

func TestCompare_OnePixel(t *testing.T) {
	a := solid(20, 10, white)
	b := solid(20, 10, white)
	b.SetRGBA(5, 3, black)
	r := Compare(a, b, Tolerance{})
	if !r.Changed() {
		t.Fatal("one-pixel change not reported changed")
	}
	if r.ChangedPixels != 1 {
		t.Fatalf("ChangedPixels=%d, want 1", r.ChangedPixels)
	}
	if r.MaxChannelDelta != 255 {
		t.Fatalf("MaxChannelDelta=%d, want 255", r.MaxChannelDelta)
	}
	if want := image.Rect(5, 3, 6, 4); r.DiffBBox != want {
		t.Fatalf("DiffBBox=%v, want %v", r.DiffBBox, want)
	}
}

func TestCompare_WithinChannelTolerance(t *testing.T) {
	a := solid(8, 8, color.RGBA{100, 100, 100, 255})
	b := solid(8, 8, color.RGBA{101, 99, 100, 255}) // ±1, under default slop 2
	r := Compare(a, b, Tolerance{})
	if r.Changed() {
		t.Fatalf("sub-tolerance drift reported changed: %+v", r)
	}
}

func TestCompare_NoiseFloor(t *testing.T) {
	a := solid(10, 10, white)
	b := solid(10, 10, white)
	b.SetRGBA(0, 0, black)
	b.SetRGBA(1, 1, black) // 2 changed pixels
	r := Compare(a, b, Tolerance{NoiseFloor: 2})
	if r.Changed() {
		t.Fatalf("2 changed pixels at NoiseFloor=2 should not trip: %+v", r)
	}
	if r.ChangedPixels != 2 {
		t.Fatalf("ChangedPixels=%d, want 2 (count is raw, floor only affects Changed())", r.ChangedPixels)
	}
	r3 := Compare(a, b, Tolerance{NoiseFloor: 1})
	if !r3.Changed() {
		t.Fatal("2 changed pixels at NoiseFloor=1 should trip")
	}
}

func TestCompare_SizeMismatch(t *testing.T) {
	r := Compare(solid(20, 10, white), solid(21, 10, white), Tolerance{})
	if !r.SizeMismatch || !r.Changed() {
		t.Fatalf("size mismatch not flagged: %+v", r)
	}
	if r.Diff != nil {
		t.Fatal("Diff should be nil on size mismatch")
	}
}

func TestCompareExact(t *testing.T) {
	a := solid(8, 8, color.RGBA{100, 100, 100, 255})
	b := solid(8, 8, color.RGBA{100, 100, 100, 255})
	b.SetRGBA(3, 2, color.RGBA{101, 100, 100, 255}) // one step in one channel, one pixel
	if r := Compare(a, b, Tolerance{}); r.Changed() {
		t.Fatalf("default mode reported a one-step drift changed: %+v (MaxChannelDelta=%d)", r, r.MaxChannelDelta)
	}
	r := Compare(a, b, Tolerance{Exact: true})
	if !r.Changed() {
		t.Fatal("exact mode did not report a one-step, one-channel, one-pixel difference")
	}
	if r.ChangedPixels != 1 || r.MaxChannelDelta != 1 {
		t.Fatalf("exact changed=%d maxDelta=%d, want 1/1", r.ChangedPixels, r.MaxChannelDelta)
	}
	// Exact ignores the noise floor and size differences are reported too.
	n := solid(8, 8, color.RGBA{100, 100, 100, 255})
	n.SetRGBA(7, 7, color.RGBA{101, 100, 100, 255})
	if c := Compare(a, n, Tolerance{Exact: true, NoiseFloor: 5}); !c.Changed() {
		t.Fatal("exact mode honoured a noise floor")
	}
	if c := Compare(solid(8, 8, white), solid(8, 9, white), Tolerance{Exact: true}); !c.Changed() || !c.SizeMismatch {
		t.Fatalf("exact mode missed a size difference: %+v", c)
	}
	// Identical images still report no change in exact mode.
	if c := Compare(a, a, Tolerance{Exact: true}); c.Changed() {
		t.Fatalf("exact mode reported identical images changed: %+v", c)
	}
}

// TestWriteGoldenReportsCloseError drives the newGoldenFile seam with a writer
// whose Close fails, and checks WriteGolden returns that close error rather
// than reporting success for a golden that never flushed. It also checks the
// truncated file is removed so a re-bless cannot land on a broken golden.
func TestWriteGoldenReportsCloseError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "golden.png")

	// Back the fake with a real file so we can prove WriteGolden removes it
	// after a failed close.
	real, err := os.Create(path)
	if err != nil {
		t.Fatalf("create backing file: %v", err)
	}
	fc := &fakeCloser{f: real}

	orig := newGoldenFile
	newGoldenFile = func(string) (io.WriteCloser, error) { return fc, nil }
	t.Cleanup(func() { newGoldenFile = orig; real.Close() })

	if err := WriteGolden(path, solid(2, 2, white)); err == nil {
		t.Fatal("WriteGolden reported success despite a failed Close")
	} else if !errors.Is(err, errFake) {
		t.Fatalf("WriteGolden returned %v, want the close error %v", err, errFake)
	}
	if !fc.closed {
		t.Fatal("WriteGolden did not close the file")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("truncated golden left behind: stat err=%v", err)
	}
}
