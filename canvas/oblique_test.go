package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render/fonts"
)

// obliqueTestBytes returns the bundled upright variable font both the
// plain and the oblique face shape from, so any pixel difference is the
// shear alone.
func obliqueTestBytes(t *testing.T) []byte {
	t.Helper()
	b := fonts.Optional("Geist-Variable.ttf")
	if len(b) == 0 {
		t.Skip("bundled Geist-Variable.ttf unavailable")
	}
	return b
}

// TestObliqueFace_AdvancesEqual pins the load-bearing synthesis property:
// shearing must not move the pen. Measure (Advance, CaretOffsets) reads
// un-sheared advances, so caret, wrapping, and selection geometry stay
// pixel-aligned with the slanted paint.
func TestObliqueFace_AdvancesEqual(t *testing.T) {
	raw := obliqueTestBytes(t)
	src, err := ParseFaceSource(raw)
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	plain := src.Face(16, 400, false)
	oblique := src.ObliqueFace(16, 400)
	const probe = "fledge widget"
	if plain.Advance(probe) != oblique.Advance(probe) {
		t.Errorf("Advance differs: plain=%d oblique=%d (shear must not move the pen)",
			plain.Advance(probe), oblique.Advance(probe))
	}
	po, oo := plain.CaretOffsets(probe), oblique.CaretOffsets(probe)
	if len(po) != len(oo) {
		t.Fatalf("caret offset lengths differ: %d vs %d", len(po), len(oo))
	}
	for i := range po {
		if po[i] != oo[i] {
			t.Fatalf("caret offset %d differs: plain=%d oblique=%d", i, po[i], oo[i])
		}
	}
}

// opaquePixels counts painted pixels on s.
func opaquePixels(s *CPUSurface) int {
	n := 0
	b := s.Image().Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := s.Image().At(x, y).RGBA()
			if a > 0x8000 {
				n++
			}
		}
	}
	return n
}

// TestObliqueFace_PaintsSlanted proves the shear reaches pixels: the same
// string through the oblique face covers a different pixel set than
// through the upright face.
func TestObliqueFace_PaintsSlanted(t *testing.T) {
	raw := obliqueTestBytes(t)
	src, err := ParseFaceSource(raw)
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	paint := func(oblique bool) *CPUSurface {
		var face Face
		if oblique {
			face = src.ObliqueFace(32, 400)
		} else {
			face = src.Face(32, 400, false)
		}
		s := NewCPUSurface(400, 100)
		s.DrawText("fledge", face, image.Pt(20, 70), color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
		return s
	}
	plain, slanted := paint(false), paint(true)
	if opaquePixels(plain) == 0 {
		t.Fatal("upright control painted nothing")
	}
	if opaquePixels(slanted) == 0 {
		t.Fatal("oblique face painted nothing")
	}
	if samePixels(plain, slanted) {
		t.Error("oblique pixels identical to upright: shear not reaching the raster")
	}
}

// samePixels reports whether two surfaces carry identical alpha masks.
func samePixels(a, b *CPUSurface) bool {
	ba, bb := a.Image().Bounds(), b.Image().Bounds()
	if ba != bb {
		return false
	}
	for y := ba.Min.Y; y < ba.Max.Y; y++ {
		for x := ba.Min.X; x < ba.Max.X; x++ {
			_, _, _, aa := a.Image().At(x, y).RGBA()
			_, _, _, ab := b.Image().At(x, y).RGBA()
			if (aa > 0x8000) != (ab > 0x8000) {
				return false
			}
		}
	}
	return true
}
