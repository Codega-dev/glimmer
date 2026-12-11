package scenes_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/scenes"
	_ "github.com/ricochet2200/glimmer/scenes/all"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestRenderIsDeterministic renders six scenes spanning kinds twice under the
// light theme and requires byte-identical pixels: Render draws no
// wall-clock state of its own.
func TestRenderIsDeterministic(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	for _, name := range []string{"textinput-outlined", "chat-transcript", "kanban-board", "backdrop", "drawer-permanent", "avatar-initials"} {
		s, ok := scenes.Lookup(name)
		if !ok {
			t.Fatalf("Lookup(%q) failed", name)
		}
		a := scenes.Render(s)
		b := scenes.Render(s)
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Errorf("%s: two renders differ", name)
		}
	}
}

// TestRenderTopPinsTheSubject builds a fixed 100x40 button on a 200x200
// canvas: with Top the first painted row is the 8px inset, without it the
// subject is centred near (200-40)/2.
func TestRenderTopPinsTheSubject(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	bg := theme.Active().Tokens.SurfaceDim
	if bg.A == 0 {
		bg = color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff}
	}
	make := func() core.Widget {
		b := inputs.NewButton("b", "Ok")
		b.SetVariant(theme.ButtonFilled)
		b.Base().SetFixedSize(100, 40)
		return b
	}
	firstRow := func(img *image.RGBA) int {
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if img.RGBAAt(x, y) != bg {
					return y
				}
			}
		}
		return -1
	}

	top := scenes.Render(scenes.Scene{Name: "top", W: 200, H: 200, Top: true, Make: make})
	if got := firstRow(top); got != 8 {
		t.Errorf("Top: first painted row = %d, want 8", got)
	}
	flat := scenes.Render(scenes.Scene{Name: "flat", W: 200, H: 200, Make: make})
	if got, want := firstRow(flat), (200-40)/2; got < want-2 || got > want+2 {
		t.Errorf("centred: first painted row = %d, want near %d", got, want)
	}
}

// TestTouchedEdges checks the edge-ring report: a left-column touch reports
// "L", an untouched canvas reports "".
func TestTouchedEdges(t *testing.T) {
	bg := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	fg := color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff}

	touched := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			touched.SetRGBA(x, y, bg)
		}
	}
	for y := 1; y < 9; y++ {
		touched.SetRGBA(0, y, fg)
	}
	if got := scenes.TouchedEdges(touched, bg); got != "L" {
		t.Errorf("TouchedEdges(left column) = %q, want %q", got, "L")
	}

	plain := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			plain.SetRGBA(x, y, bg)
		}
	}
	if got := scenes.TouchedEdges(plain, bg); got != "" {
		t.Errorf("TouchedEdges(plain) = %q, want %q", got, "")
	}
}
