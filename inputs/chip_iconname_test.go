package inputs

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// paintChipAt lays c out at w×h from the origin and draws it headlessly.
func paintChipAt(c *Chip, w, h int) *image.RGBA {
	c.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	c.Draw(s)
	return s.Image()
}

// chipInk reports the bounding box of every opaque pixel in img.
func chipInk(img *image.RGBA) (render.Rect, bool) {
	minX, minY, maxX, maxY := 1<<30, 1<<30, -1, -1
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y).A != 0 {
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
			}
		}
	}
	if maxX < 0 {
		return render.Rect{}, false
	}
	return render.Rect{X: minX, Y: minY, W: maxX - minX + 1, H: maxY - minY + 1}, true
}

// imagesEqual reports whether two same-sized images are pixel-identical.
func imagesEqual(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := 0; y < a.Rect.Max.Y; y++ {
		for x := 0; x < a.Rect.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return false
			}
		}
	}
	return true
}

// TestChip_IconNameAdoptedAsIcon asserts a name written to the embedded
// Button (SetIconName) is adopted into Chip.Icon: the chip measures wider
// than an identical label-only chip by about an icon plus its gap, and the
// glyph is drawn in the left slot.
func TestChip_IconNameAdoptedAsIcon(t *testing.T) {
	installSelectionTheme(t)
	plain := NewChip("c", "Paid")
	plainSz := plain.Measure(render.Constraints{})

	c := NewChip("c", "Paid")
	c.SetIconName("check")
	sz := c.Measure(render.Constraints{})
	if got := c.Icon; got != "check" {
		t.Fatalf("IconName not adopted: Icon=%q, want %q", got, "check")
	}
	c.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
	s := canvas.NewCPUSurface(sz.W, sz.H)
	c.Draw(s)

	// The chip must be wider than the label-only chip by about an icon plus
	// its gap — the same dims() the chip itself uses, not literals.
	d := c.dims()
	wantWider := d.iconSize + c.Label.iconGap()
	if got := sz.W - plainSz.W; !within1(got, wantWider) {
		t.Errorf("icon chip width delta = %d, want icon + gap = %d (plain=%d icon=%d)", got, wantWider, plainSz.W, sz.W)
	}

	// The drawn pixels differ from the label-only chip inside the left slot:
	// the glyph occupies the leading slot the plain chip leaves for text.
	plainImg := paintChipAt(plain, plainSz.W, plainSz.H)
	slot := render.Rect{X: c.padLeft(), Y: (sz.H - d.iconSize) / 2, W: d.iconSize, H: d.iconSize}
	differ := 0
	for y := slot.Y; y < slot.Bottom(); y++ {
		for x := slot.X; x < slot.Right(); x++ {
			if s.Image().RGBAAt(x, y) != plainImg.RGBAAt(x, y) {
				differ++
			}
		}
	}
	if differ == 0 {
		t.Errorf("left slot pixels identical to the label-only chip; the glyph was not drawn")
	}

	// The ink is wider by about an icon plus its gap.
	ink, ok := chipInk(s.Image())
	if !ok {
		t.Fatal("icon chip painted no ink")
	}
	plainInk, ok := chipInk(plainImg)
	if !ok {
		t.Fatal("label-only chip painted no ink")
	}
	if got := ink.W - plainInk.W; !within1(got, wantWider) {
		t.Errorf("ink width delta = %d, want icon + gap = %d", got, wantWider)
	}
}

// TestChip_IconAndIconNameAgree asserts a chip built with Icon and one built
// with the embedded Button's IconName measure the same width and draw
// identical pixels.
func TestChip_IconAndIconNameAgree(t *testing.T) {
	installSelectionTheme(t)
	byField := NewChip("c", "Paid")
	byField.Icon = "check"
	f := byField.Measure(render.Constraints{})

	byName := NewChip("c", "Paid")
	byName.IconName = "check"
	n := byName.Measure(render.Constraints{})

	if f != n {
		t.Fatalf("Icon and IconName chips measured differently: %+v vs %+v", f, n)
	}
	fImg := paintChipAt(byField, f.W, f.H)
	nImg := paintChipAt(byName, n.W, n.H)
	if !imagesEqual(fImg, nImg) {
		t.Errorf("Icon and IconName chips drew different pixels")
	}
}

// TestChip_IconNameSetAfterFirstFrame asserts a chip that already drew a
// label-only frame adopts a later SetIconName on the next frame: the restyle
// memo must not hide the glyph.
func TestChip_IconNameSetAfterFirstFrame(t *testing.T) {
	installSelectionTheme(t)
	c := NewChip("c", "Paid")
	sz := c.Measure(render.Constraints{})
	first := paintChipAt(c, sz.W, sz.H)

	c.SetIconName("check")
	sz2 := c.Measure(render.Constraints{})
	if got := c.Icon; got != "check" {
		t.Fatalf("IconName not adopted after the first frame: Icon=%q, want %q", got, "check")
	}
	second := paintChipAt(c, sz2.W, sz2.H)

	if imagesEqual(first, second) {
		t.Fatal("second frame identical to the label-only frame; the icon never appeared")
	}
	firstInk, ok := chipInk(first)
	if !ok {
		t.Fatal("first frame painted no ink")
	}
	secondInk, ok := chipInk(second)
	if !ok {
		t.Fatal("second frame painted no ink")
	}
	d := c.dims()
	wantWider := d.iconSize + c.Label.iconGap()
	if got := secondInk.W - firstInk.W; !within1(got, wantWider) {
		t.Errorf("second-frame ink width delta = %d, want icon + gap = %d", got, wantWider)
	}
}
