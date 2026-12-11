// Package noleaf verifies the material PNG fallbacks without the icons/svg
// leaf linked. This test binary must never import icons/svg (directly or
// otherwise): the leaf's absence is what proves the pre-rasterized mask
// under assets_png carries the icon on its own.
package noleaf

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/icons/material"
)

// TestWidgetsResolvesWithoutSVGLeaf pins the fetch-icons contract for the
// widgets icon: Get resolves it from the pre-rasterized PNG mask alone, so
// glimmer's own tests and shots (which never link the svg leaf) can draw it.
func TestWidgetsResolvesWithoutSVGLeaf(t *testing.T) {
	img := material.Get("widgets", 24)
	if img == nil {
		t.Fatal(`Get("widgets", 24) returned nil without the svg leaf — is assets_png/widgets.png missing?`)
	}
	if dx, dy := img.Bounds().Dx(), img.Bounds().Dy(); dx != 24 || dy != 24 {
		t.Errorf(`Get("widgets", 24) = %dx%d, want 24x24`, dx, dy)
	}
}

// TestStatusDotsAreARingAndItsFilledForm pins the status-dot pair: both
// resolve from their PNG masks alone, the filled form is solid at its centre
// and the plain one is hollow there, and the two are the same diameter, so a
// column can read on/off as a solid dot against an empty one of equal size.
// The filled form is not the mirror's default file for the symbol: a fetch
// that fell back to the outlined glyph would ship two identical rings.
func TestStatusDotsAreARingAndItsFilledForm(t *testing.T) {
	const size = 48
	ring := material.Get(material.FiberManualRecord, size)
	dot := material.Get(material.FiberManualRecordFill, size)
	if ring == nil || dot == nil {
		t.Fatalf("status dots without the svg leaf: ring=%v dot=%v — are their assets_png masks missing?", ring != nil, dot != nil)
	}
	alpha := func(img interface {
		At(x, y int) color.Color
	}, x, y int) uint32 {
		_, _, _, a := img.At(x, y).RGBA()
		return a
	}
	c := size / 2
	if a := alpha(dot, c, c); a < 0xf000 {
		t.Errorf("filled dot centre alpha = %#x, want solid", a)
	}
	if a := alpha(ring, c, c); a > 0x1000 {
		t.Errorf("ring centre alpha = %#x, want hollow", a)
	}
	// Same outer diameter: scan the middle row for the inked extent.
	extent := func(img interface {
		At(x, y int) color.Color
	}) (lo, hi int) {
		lo, hi = -1, -1
		for x := 0; x < size; x++ {
			if alpha(img, x, c) > 0x8000 {
				if lo < 0 {
					lo = x
				}
				hi = x
			}
		}
		return lo, hi
	}
	rl, rh := extent(ring)
	dl, dh := extent(dot)
	if rl != dl || rh != dh {
		t.Errorf("ring spans x=%d..%d, filled dot x=%d..%d; want one diameter", rl, rh, dl, dh)
	}
	if rl < 0 || rh-rl < size/3 {
		t.Errorf("ring spans x=%d..%d of %d, want a dot of a visible size", rl, rh, size)
	}
}

// TestNewIconsResolveWithoutSVGLeaf proves every name in the curated set
// resolves from its pre-rasterized PNG mask alone: this test binary never
// links the icons/svg leaf, so a name without a mask resolves to nil.
func TestNewIconsResolveWithoutSVGLeaf(t *testing.T) {
	for _, name := range material.Names() {
		img := material.Get(name, 24)
		if img == nil {
			t.Errorf("Get(%q, 24) returned nil without the svg leaf — is its assets_png mask missing?", name)
			continue
		}
		if dx, dy := img.Bounds().Dx(), img.Bounds().Dy(); dx != 24 || dy != 24 {
			t.Errorf("Get(%q, 24) = %dx%d, want 24x24", name, dx, dy)
		}
	}
}

// TestStarFillIsSolid pins the filled-form contract for the favourite
// toggle: star_fill is the solid form, so it holds more opaque pixels than
// the outlined star. A fetch that fell back to the outlined file would
// ship two identical stars and fail here.
func TestStarFillIsSolid(t *testing.T) {
	const size = 48
	outlined := material.Get(material.Star, size)
	solid := material.Get(material.StarFill, size)
	if outlined == nil || solid == nil {
		t.Fatalf("star pair without the svg leaf: outlined=%v solid=%v", outlined != nil, solid != nil)
	}
	opaque := func(img interface {
		At(x, y int) color.Color
	}) int {
		n := 0
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a > 0x8000 {
					n++
				}
			}
		}
		return n
	}
	lo, hi := opaque(outlined), opaque(solid)
	if hi <= lo {
		t.Errorf("star_fill opaque pixels = %d, star = %d; want the filled form solid", hi, lo)
	}
}
