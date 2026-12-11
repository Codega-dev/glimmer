// AssertGoldenPNG / AssertPNGStructural are render-test helpers shared by
// glimmer packages that compare a rendered widget against a baseline. Both
// take an *image.RGBA the caller produced — typically via scenes.Render
// (the single draw path for a scene, shared by the shot harness and every
// scene test) or canvas.CPUSurface.Image() directly.
//
// The shots are drawn by the pure-Go CPU backend (canvas.NewCPUSurface) with
// embedded fonts: no GPU, no window, and no ebiten game loop is needed to
// produce or consume them. The same scene renders byte-identical pixels on
// every run, on every OS — the property the screenshot gate in
// cmd/widget-shots/gate_test.go enforces.
//
// AssertGoldenPNG allows a small per-pixel tolerance (channel delta ≤ 2) to
// absorb sub-pixel antialiasing drift between rasteriser versions. The
// screenshot gate compares exactly instead: because the render is
// deterministic, any pixel difference is a regression, not noise.
package testutil

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/imagediff"
)

// AssertGoldenPNG compares actual against the PNG file at goldenPath.
//
// On mismatch: writes the actual image alongside the golden as
// <goldenPath>.actual.png so the caller can eyeball the diff, then fails
// the test with a short summary (file path + pixel-mismatch count).
//
// On a missing golden: also writes the actual image to <goldenPath>.actual.png
// AND fails — golden files MUST be committed alongside the test, so a
// missing-on-disk scenario is treated as a regression, not as "seed me
// silently." To seed (or refresh) a golden, set GLIMMER_UPDATE_GOLDENS=1
// and re-run: that env var overwrites goldenPath with actual.Pix verbatim.
//
// A small per-pixel tolerance (channel delta ≤ 2) absorbs the run-to-run
// glyph antialiasing drift between rasteriser versions.
func AssertGoldenPNG(t *testing.T, actual *image.RGBA, goldenPath string) {
	t.Helper()
	if actual == nil {
		t.Fatalf("AssertGoldenPNG: actual is nil (golden=%s)", goldenPath)
	}

	if os.Getenv("GLIMMER_UPDATE_GOLDENS") == "1" {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatalf("mkdir for golden: %v", err)
		}
		if err := writePNG(goldenPath, actual); err != nil {
			t.Fatalf("write golden %s: %v", goldenPath, err)
		}
		t.Logf("GLIMMER_UPDATE_GOLDENS=1: wrote %s", goldenPath)
		return
	}

	const channelTolerance = 2
	rep, err := imagediff.CompareToGoldenFile(actual, goldenPath, imagediff.Tolerance{ChannelDelta: channelTolerance})
	if err != nil {
		if writeErr := writePNG(goldenPath+".actual.png", actual); writeErr != nil {
			t.Logf("also failed to write %s.actual.png: %v", goldenPath, writeErr)
		}
		t.Fatalf("AssertGoldenPNG: golden %s missing: %v\n"+
			"  → wrote actual to %s.actual.png\n"+
			"  → seed with: GLIMMER_UPDATE_GOLDENS=1 go test ./...",
			goldenPath, err, goldenPath)
	}
	if rep.SizeMismatch {
		_ = writePNG(goldenPath+".actual.png", actual)
		t.Fatalf("AssertGoldenPNG %s: dimensions differ — golden %dx%d, actual %dx%d",
			goldenPath, rep.GoldenW, rep.GoldenH, rep.ActualW, rep.ActualH)
	}
	if rep.Changed() {
		_ = writePNG(goldenPath+".actual.png", actual)
		t.Fatalf("AssertGoldenPNG %s: %d pixels differ beyond channel tolerance %d (max Δ %d)\n"+
			"  → wrote actual to %s.actual.png\n"+
			"  → refresh with: GLIMMER_UPDATE_GOLDENS=1 go test ./...",
			goldenPath, rep.ChangedPixels, channelTolerance, rep.MaxChannelDelta, goldenPath)
	}
}

// StructuralOpts configures AssertPNGStructural.
type StructuralOpts struct {
	// WantW, WantH are the expected dimensions. Zero means "skip the
	// dimension check" (use when only sampling colors).
	WantW, WantH int
	// Samples is a list of (point, expected color) checks. Each point's
	// pixel must match the expected color within ChannelTolerance per
	// channel. Useful for "header bg is SurfaceHighest" or
	// "row N has the selection fill" style assertions without committing
	// a whole golden PNG.
	Samples []PixelSample
	// ChannelTolerance is the per-channel slop (0-255) allowed when
	// comparing samples. Defaults to 2 when zero — absorbs the glyph
	// antialiasing drift between rasteriser versions.
	ChannelTolerance int
}

// PixelSample names a pixel-color expectation: at Point, the rendered
// color should match Want (within the opts' ChannelTolerance).
type PixelSample struct {
	Point image.Point
	Want  color.RGBA
	// Why is the human-readable reason this sample matters (e.g.,
	// "header bg = SurfaceHighest"). Surfaced in failure
	// messages so the test reads as a checklist, not a coord dump.
	Why string
}

// AssertPNGStructural runs cheap dimension + pixel-sample checks against
// actual per opts. Returns nil on success, fails the test on first miss
// with a Why-led message. Use when a state assertion can't catch the
// regression (e.g., "the column divider survives a selection overlay")
// but committing a golden is overkill.
func AssertPNGStructural(t *testing.T, actual *image.RGBA, opts StructuralOpts) {
	t.Helper()
	if actual == nil {
		t.Fatalf("AssertPNGStructural: actual is nil")
	}
	if opts.WantW > 0 && actual.Bounds().Dx() != opts.WantW {
		t.Fatalf("dimensions: want W=%d, got %d", opts.WantW, actual.Bounds().Dx())
	}
	if opts.WantH > 0 && actual.Bounds().Dy() != opts.WantH {
		t.Fatalf("dimensions: want H=%d, got %d", opts.WantH, actual.Bounds().Dy())
	}
	tol := opts.ChannelTolerance
	if tol == 0 {
		tol = 2
	}
	for _, s := range opts.Samples {
		got := actual.RGBAAt(s.Point.X, s.Point.Y)
		if absDeltaU8(got.R, s.Want.R) > tol ||
			absDeltaU8(got.G, s.Want.G) > tol ||
			absDeltaU8(got.B, s.Want.B) > tol ||
			absDeltaU8(got.A, s.Want.A) > tol {
			t.Errorf("sample %s at %v: want RGBA(%d,%d,%d,%d), got RGBA(%d,%d,%d,%d) (tol=%d)",
				s.Why, s.Point,
				s.Want.R, s.Want.G, s.Want.B, s.Want.A,
				got.R, got.G, got.B, got.A, tol)
		}
	}
}

func writePNG(path string, img *image.RGBA) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func absDeltaU8(a, b uint8) int {
	if a > b {
		return int(a) - int(b)
	}
	return int(b) - int(a)
}
