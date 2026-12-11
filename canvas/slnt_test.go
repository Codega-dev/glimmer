package canvas

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/render/fonts"
)

// slntTestBytes returns Roboto Flex bytes — whose file carries an fvar
// slant axis — from garnish's bundled fonts. The sibling-checkout read
// mirrors fontstore's italic_test reaching into glimmer's fonts; skipped
// when the layout differs.
func slntTestBytes(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "garnish", "app", "fonts", "roboto-flex.ttf"))
	if err != nil || len(b) == 0 {
		t.Skipf("sibling Roboto Flex unavailable: %v", err)
	}
	return b
}

// TestSlntRange_Probe pins the fvar walk: Roboto Flex advertises a slant
// axis with a negative minimum (full slant), while the bundled upright
// Geist carries none — and garbage never reports one.
func TestSlntRange_Probe(t *testing.T) {
	raw := slntTestBytes(t)
	min, ok := SlntRange(raw)
	if !ok {
		t.Fatal("Roboto Flex: slnt axis not found")
	}
	if min >= 0 {
		t.Errorf("slnt minimum = %v, want negative (full slant)", min)
	}
	upright := fonts.Optional("Geist-Variable.ttf")
	if len(upright) == 0 {
		t.Skip("bundled Geist unavailable")
	}
	if _, ok := SlntRange(upright); ok {
		t.Error("upright Geist reports slnt: probe must stay silent without the axis")
	}
	garbage := make([]byte, 64)
	for i := range garbage {
		garbage[i] = byte(i)
	}
	for name, bad := range map[string][]byte{
		"empty":   {},
		"short":   {0, 1, 2},
		"ttcf":    []byte("ttcf........"),
		"garbage": garbage,
	} {
		if _, ok := SlntRange(bad); ok {
			t.Errorf("%s bytes report slnt", name)
		}
	}
}

// TestSlantedFace_ShapesSlanted proves the axis reaches pixels: the same
// string through the slanted face covers a different pixel set than
// upright, while advances stay identical — the file's own slant keeps
// the pen unmoved exactly like shear synthesis does, so the caret stays
// aligned under either mechanism.
func TestSlantedFace_ShapesSlanted(t *testing.T) {
	raw := slntTestBytes(t)
	min, ok := SlntRange(raw)
	if !ok {
		t.Fatal("Roboto Flex: slnt axis not found")
	}
	slntSrc, err := ParseFaceSource(raw)
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	paint := func(slanted bool) (pixels int, advance int, topMean float64) {
		var face Face
		if slanted {
			face = slntSrc.SlantedFace(32, 400, min)
		} else {
			face = slntSrc.Face(32, 400, false)
		}
		s := NewCPUSurface(400, 100)
		const probe = "fledge"
		const baseline = 70
		s.DrawText(probe, face, image.Pt(20, baseline), color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
		advance = face.Advance(probe)
		img := s.Image()
		b := img.Bounds()
		var topSum, topN int
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a > 0x8000 {
					pixels++
					// Ascender band only: descenders lean the other
					// way under any rightward slant, so a whole-ink
					// mean would confound the direction check.
					if y < baseline-15 {
						topSum += x
						topN++
					}
				}
			}
		}
		if topN > 0 {
			topMean = float64(topSum) / float64(topN)
		}
		return pixels, advance, topMean
	}
	plainPixels, plainAdv, plainTop := paint(false)
	slantPixels, slantAdv, slantTop := paint(true)
	if plainPixels == 0 || slantPixels == 0 {
		t.Fatalf("nothing painted (upright=%d slanted=%d)", plainPixels, slantPixels)
	}
	if slantPixels == plainPixels {
		t.Error("slanted pixels identical to upright: slnt variation not shaping")
	}
	if slantAdv != plainAdv {
		t.Errorf("slanted advance %d != upright %d: slant must not move the pen", slantAdv, plainAdv)
	}
	if slantTop <= plainTop {
		t.Errorf("slanted ascender mean x=%v <= upright %v: slant must lean right", slantTop, plainTop)
	}
}
