package canvas

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestCPUSurfaceRendersCard renders the canonical "Container with a Label" — a
// page background, a rounded card with a hairline border (drawn as a
// border-coloured rounded rect with the fill inset over it, exactly as
// DrawBackgroundBorder layers a filled background) and a measured, centred
// label — entirely through the pure-Go CPU backend, and asserts the composite.
// It writes the PNG to the OS temp dir for eyeball review. No ebiten, no cgo:
// this is the proof the render seam produces correct pixels off the GPU.
func TestCPUSurfaceRendersCard(t *testing.T) {
	const W, H = 480, 200
	s := NewCPUSurface(W, H)

	bg := color.RGBA{0x1e, 0x1e, 0x22, 0xff}
	border := color.RGBA{0x54, 0x57, 0x62, 0xff}
	fill := color.RGBA{0x2a, 0x2c, 0x33, 0xff}

	s.FillRect(image.Rect(0, 0, W, H), bg)

	card := image.Rect(40, 56, W-40, H-56)
	var bp, fp Path
	bp.RoundedRect(card, 16)
	s.Fill(&bp, border)
	fp.RoundedRect(card.Inset(2), 14)
	s.Fill(&fp, fill)

	// A stroked focus ring just outside the card (the case Stroke exists for).
	var ring Path
	ring.RoundedRect(card.Inset(-6), 20)
	s.Stroke(&ring, 2, color.RGBA{0x7a, 0x8c, 0xff, 0xff})

	face := NewUIFace(18)
	label := "Container + Label"
	adv := face.Advance(label)
	tx := card.Min.X + (card.Dx()-adv)/2
	ty := card.Min.Y + (card.Dy()-face.Height())/2 + face.Ascent()
	s.DrawText(label, face, image.Pt(tx, ty), color.RGBA{0xe8, 0xe8, 0xec, 0xff})

	// Background shows through outside the card...
	if got := s.Image().RGBAAt(4, 4); got != bg {
		t.Errorf("background corner: got %v, want %v", got, bg)
	}
	// ...and the opaque fill covers the card interior. Sample the left-interior
	// (not the exact centre, which sits inside the centred label's band).
	if got := s.Image().RGBAAt(card.Min.X+16, H/2); got != fill {
		t.Errorf("card interior: got %v, want %v", got, fill)
	}
	// The label band differs from the flat fill somewhere (text actually drew).
	if !rowDiffersFrom(s.Image(), ty-face.Ascent(), ty, tx, tx+adv, fill) {
		t.Error("no text pixels found in the label band")
	}

	out := filepath.Join(os.TempDir(), "glimmer_canvas_card.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, s.Image()); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s (%dx%d)", out, W, H)
}

// TestCPUSurfaceStroke pins the stroker with a robust check: a thick horizontal
// line's centerline pixels are fully covered, so they must equal the (opaque)
// stroke color exactly — no reliance on fragile AA-edge coordinates.
func TestCPUSurfaceStroke(t *testing.T) {
	const W, H = 240, 100
	s := NewCPUSurface(W, H)
	bg := color.RGBA{0x10, 0x10, 0x14, 0xff}
	stroke := color.RGBA{0xd0, 0x50, 0x50, 0xff}
	s.FillRect(image.Rect(0, 0, W, H), bg)

	var line Path
	line.MoveTo(40, 50)
	line.LineTo(200, 50)
	s.Stroke(&line, 6, stroke)

	// A point on the centerline, away from the round caps, is fully inside the
	// stroke → exactly the stroke color.
	if got := s.Image().RGBAAt(120, 50); got != stroke {
		t.Errorf("stroke centerline: got %v, want %v", got, stroke)
	}
	// Well above the 6px-wide line the background is untouched.
	if got := s.Image().RGBAAt(120, 20); got != bg {
		t.Errorf("outside stroke: got %v, want %v", got, bg)
	}
}

// TestCPUFaceWeightIsReal proves the go-text CPU engine honours the variable
// wght axis: the same string at weight 700 lays down strictly more ink than at
// 400. The retired x/image/opentype face rendered both identically (no
// variable-axis API), so this pins the restored bold cut on the headless
// backend. It compares coverage, not exact pixels, so it stays robust to AA.
func TestCPUFaceWeightIsReal(t *testing.T) {
	const W, H = 300, 60
	bg := color.RGBA{0, 0, 0, 0xff}
	fg := color.RGBA{0xff, 0xff, 0xff, 0xff}
	const label = "Weighty Ghijkl 123"

	ink := func(weight int) int {
		s := NewCPUSurface(W, H)
		s.FillRect(image.Rect(0, 0, W, H), bg)
		face := s.NewFace(FamilySans, 28, weight, false)
		s.DrawText(label, face, image.Pt(10, 40), fg)
		n := 0
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				if s.Image().RGBAAt(x, y) != bg {
					n++
				}
			}
		}
		return n
	}

	regular, bold := ink(400), ink(700)
	if regular == 0 {
		t.Fatal("regular weight drew no ink")
	}
	if bold <= regular {
		t.Errorf("bold ink %d not greater than regular ink %d — wght axis not applied", bold, regular)
	}
}

// TestDualFaceDrawsCPUHalf proves a canvas.DualFace draws on a CPU surface via
// its CPU half (so a host-registry custom font renders its real face headless),
// and that its metrics delegate to that half. The GPU half is nil here — the
// headless shape — which must be harmless.
func TestDualFaceDrawsCPUHalf(t *testing.T) {
	const W, H = 200, 60
	bg := color.RGBA{0, 0, 0, 0xff}
	fg := color.RGBA{0xff, 0xff, 0xff, 0xff}
	const label = "Real face"

	cpu := cpuFaceFor(FamilySans, 28, 400, false)
	dual := &DualFace{CPU: cpu} // GPU nil = headless

	if dual.Advance(label) != cpu.Advance(label) || dual.Height() != cpu.Height() {
		t.Errorf("DualFace metrics must delegate to the CPU half")
	}

	s := NewCPUSurface(W, H)
	s.FillRect(image.Rect(0, 0, W, H), bg)
	s.DrawText(label, dual, image.Pt(10, 40), fg)
	ink := 0
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if s.Image().RGBAAt(x, y) != bg {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Fatal("DualFace drew no ink on the CPU surface — CPU half not unwrapped")
	}
}

// rowDiffersFrom reports whether any pixel in the band differs from want — used
// to confirm text rendered without asserting fragile per-glyph coordinates.
func rowDiffersFrom(img *image.RGBA, y0, y1, x0, x1 int, want color.RGBA) bool {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != want {
				return true
			}
		}
	}
	return false
}
