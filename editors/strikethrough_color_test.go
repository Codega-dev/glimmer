package editors

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// countInk returns how many opaque-ish pixels are magenta and how many are not.
func countInk(img *image.RGBA) (magenta, other int) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.A < 200 {
				continue
			}
			// The image is premultiplied: a pure magenta at alpha 200 is
			// (200, 0, 200, 200), so the channels are read back at full alpha
			// first. Compared as stored, it fell on the edge of "R > 200" and
			// counted as another colour at go-text/typesetting v0.3.5, where a
			// glyph edge lands on exactly alpha 200.
			r, g, bl := int(c.R)*255/int(c.A), int(c.G)*255/int(c.A), int(c.B)*255/int(c.A)
			if r > 200 && g < 80 && bl > 200 {
				magenta++
			} else {
				other++
			}
		}
	}
	return
}

// A struck run (the ~~del~~ mark) paints its glyphs and its line in
// EditorStyles.StrikethroughText when set, and in the run's own colour when
// zero.
func TestStrikethroughTextColour(t *testing.T) {
	installCodeTheme(t)
	const src = "~~struck out~~"

	m, o := countInk(paintCodeDoc(t, src))
	if m != 0 || o == 0 {
		t.Fatalf("zero StrikethroughText: magenta=%d other=%d, want the run colour only", m, o)
	}

	theme.Active().Editor.StrikethroughText = color.RGBA{R: 255, B: 255, A: 255}
	t.Cleanup(func() { theme.Active().Editor.StrikethroughText = color.RGBA{} })
	m, o = countInk(paintCodeDoc(t, src))
	if m == 0 {
		t.Fatalf("StrikethroughText set: no magenta pixels painted")
	}
	if o != 0 {
		t.Errorf("StrikethroughText set: %d non-magenta ink pixels remain (text and line should both recolour)", o)
	}
}
