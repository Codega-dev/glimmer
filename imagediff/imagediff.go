package imagediff

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"os"
	"path/filepath"
)

// Tolerance tunes what counts as "changed". It has two modes.
//
// The default (the zero value) is the tolerant mode: both fields default
// sanely from the zero value via Compare, so a zero Tolerance means "channel
// slop 2, no noise floor" — the strictest setting that still absorbs a
// rasteriser's antialiasing drift.
//
// Exact mode (Exact: true) reports any difference at all: any channel of any
// pixel that is not equal, and any size difference. ChannelDelta,
// NoiseFloor and the noise floor Report.Changed applies are ignored, so a
// single one-step colour regression trips. This is the mode for an image that
// must be reproducible bit for bit — a CPU-rasterised render, a determinism
// check — where there is no drift to absorb.
type Tolerance struct {
	// Exact compares with no slop and no noise floor: any difference in any
	// channel of any pixel, or any size difference, is reported. It makes the
	// two fields below inert.
	Exact bool
	// ChannelDelta is the per-channel slop (0-255) below which two pixels count
	// as equal. Absorbs the sub-pixel antialiasing drift a rasteriser produces.
	// Defaults to 2 when zero, and ignored in Exact mode.
	ChannelDelta int
	// NoiseFloor is the changed-pixel count at or below which Report.Changed
	// reports false — the per-component "variance that isn't bad" knob. A 1px
	// reflow or a few stray AA pixels stay below it and file nothing. Defaults
	// to 0 (any change trips), and ignored in Exact mode.
	NoiseFloor int
}

// Report is the outcome of a Compare. It carries metrics for a ticket and a
// rendered Diff image for a human to eyeball, never a pass/fail verdict beyond
// the mechanical Changed().
//
// **invariant:** Changed is true whenever SizeMismatch is, and otherwise only
// when ChangedPixels exceeds the noise floor Compare was given; the zero
// Report reports no change.
type Report struct {
	ActualW, ActualH int
	GoldenW, GoldenH int
	// SizeMismatch is true when the two images differ in dimensions; the pixel
	// fields are then zero and Diff is nil.
	SizeMismatch bool
	// ChangedPixels is the count of pixels whose channel delta exceeded
	// ChannelDelta. TotalPixels is the image area, for a ratio.
	ChangedPixels int
	TotalPixels   int
	// MaxChannelDelta is the largest single-channel difference seen (0-255) —
	// distinguishes a faint shift (small) from a structural change (large).
	MaxChannelDelta int
	// DiffBBox bounds the changed pixels (empty when none changed) so a viewer
	// or an AI judge can crop to just what moved.
	DiffBBox image.Rectangle
	// Diff highlights changed pixels (magenta) over a faded copy of actual.
	// Nil on SizeMismatch. Attach it to the ticket.
	Diff *image.RGBA

	noiseFloor int
}

// Changed reports whether the images differ beyond the tolerance's noise floor.
// A size change always counts as changed.
func (r Report) Changed() bool { return r.SizeMismatch || r.ChangedPixels > r.noiseFloor }

// ChangedRatio is ChangedPixels / TotalPixels in [0,1] (0 on a size mismatch).
func (r Report) ChangedRatio() float64 {
	if r.TotalPixels == 0 {
		return 0
	}
	return float64(r.ChangedPixels) / float64(r.TotalPixels)
}

var highlight = color.RGBA{R: 0xFF, G: 0x00, B: 0xFF, A: 0xFF}

// Compare walks actual against golden and returns a Report. Neither image is
// modified. A nil argument or a size mismatch yields a Report with
// SizeMismatch=true (Changed()==true) rather than an error, so a caller can
// treat "the widget resized" as just another kind of change to triage.
func Compare(actual, golden image.Image, tol Tolerance) Report {
	if tol.Exact {
		// Exact mode: no slop, no noise floor. A one-channel, one-pixel,
		// one-step difference is a difference.
		tol.ChannelDelta, tol.NoiseFloor = 0, 0
	} else if tol.ChannelDelta == 0 {
		tol.ChannelDelta = 2
	}
	r := Report{noiseFloor: tol.NoiseFloor}
	if actual == nil || golden == nil {
		r.SizeMismatch = true
		return r
	}
	a := toRGBA(actual)
	g := toRGBA(golden)
	ab, gb := a.Bounds(), g.Bounds()
	r.ActualW, r.ActualH = ab.Dx(), ab.Dy()
	r.GoldenW, r.GoldenH = gb.Dx(), gb.Dy()
	if ab.Dx() != gb.Dx() || ab.Dy() != gb.Dy() {
		r.SizeMismatch = true
		return r
	}

	w, h := ab.Dx(), ab.Dy()
	r.TotalPixels = w * h
	diff := image.NewRGBA(image.Rect(0, 0, w, h))
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ap := a.RGBAAt(ab.Min.X+x, ab.Min.Y+y)
			gp := g.RGBAAt(gb.Min.X+x, gb.Min.Y+y)
			d := maxDelta(ap, gp)
			if d > tol.ChannelDelta {
				r.ChangedPixels++
				if d > r.MaxChannelDelta {
					r.MaxChannelDelta = d
				}
				diff.SetRGBA(x, y, highlight)
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			} else {
				diff.SetRGBA(x, y, fade(ap))
			}
		}
	}
	if maxX >= 0 {
		r.DiffBBox = image.Rect(minX, minY, maxX+1, maxY+1)
	}
	r.Diff = diff
	return r
}

// CompareToGoldenFile loads the PNG at goldenPath and compares actual to it. A
// missing golden returns a Report with SizeMismatch=true and os.ErrNotExist, so
// the caller can seed it (see WriteGolden) rather than crash — an unseeded
// component is "everything changed", to be blessed, not a hard error.
func CompareToGoldenFile(actual image.Image, goldenPath string, tol Tolerance) (Report, error) {
	golden, err := LoadPNG(goldenPath)
	if err != nil {
		return Report{SizeMismatch: true, noiseFloor: tol.NoiseFloor}, err
	}
	return Compare(actual, golden, tol), nil
}

// LoadPNG reads a PNG file into an *image.RGBA.
func LoadPNG(path string) (*image.RGBA, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return toRGBA(img), nil
}

// WriteGolden writes img as a PNG at path, creating parent dirs. This is the
// seed/re-bless operation: a human blesses the current render as the new
// baseline (the sweep's -update path).
//
// The file is closed explicitly and its error reported, so a failed flush —
// a full disk, a short write — is an error rather than a truncated golden
// left behind to be blessed or compared. On any failure the path is removed,
// so a re-bless either lands whole or leaves nothing.
func WriteGolden(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := newGoldenFile(path)
	if err != nil {
		return err
	}
	if err := EncodePNG(f, img); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return err
	}
	return nil
}

// newGoldenFile is the seam the golden writer opens its output through: it
// returns the WriteCloser the PNG is encoded to. A package var so a test can
// inject a failing close or create.
var newGoldenFile = func(path string) (io.WriteCloser, error) { return os.Create(path) }

// EncodePNG writes img to w as PNG (for attaching a Diff to a ticket comment).
func EncodePNG(w io.Writer, img image.Image) error { return png.Encode(w, img) }

func toRGBA(img image.Image) *image.RGBA {
	if r, ok := img.(*image.RGBA); ok {
		return r
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst
}

func maxDelta(a, b color.RGBA) int {
	d := absU8(a.R, b.R)
	if v := absU8(a.G, b.G); v > d {
		d = v
	}
	if v := absU8(a.B, b.B); v > d {
		d = v
	}
	if v := absU8(a.A, b.A); v > d {
		d = v
	}
	return d
}

// fade renders an unchanged pixel as a lightened greyscale so the magenta
// changed pixels read against a legible ghost of the original.
func fade(c color.RGBA) color.RGBA {
	l := uint8((int(c.R) + int(c.G) + int(c.B)) / 3)
	v := uint8(160 + int(l)/4) // compress toward light grey
	return color.RGBA{R: v, G: v, B: v, A: 0xFF}
}

func absU8(a, b uint8) int {
	if a > b {
		return int(a) - int(b)
	}
	return int(b) - int(a)
}
