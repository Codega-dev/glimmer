package canvas

import (
	"image"
	"image/color"
	"testing"
)

func TestTintImageFastPathsMatchGeneric(t *testing.T) {
	rgba := image.NewRGBA(image.Rect(0, 0, 5, 4))
	nrgba := image.NewNRGBA(image.Rect(0, 0, 5, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 5; x++ {
			c := color.NRGBA{uint8(x * 50), uint8(y * 60), uint8(x*y*20 + 7), uint8(255 - x*40)}
			nrgba.SetNRGBA(x, y, c)
			rgba.Set(x, y, c)
		}
	}
	tint := color.NRGBA{200, 100, 50, 180}
	for name, img := range map[string]image.Image{"rgba": rgba, "nrgba": nrgba} {
		got := tintImage(img, tint)
		want := tintImage(struct{ image.Image }{img}, tint) // hides the concrete type
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[i] {
				t.Fatalf("%s: pix %d = %d, want %d", name, i, got.Pix[i], want.Pix[i])
			}
		}
	}
}

func TestDrawSurfaceClippedConfinedToRegion(t *testing.T) {
	dst := NewCPUSurface(100, 100)
	src := NewCPUSurface(20, 20)
	src.FillRect(image.Rect(0, 0, 20, 20), color.RGBA{255, 0, 0, 255})
	p := &Path{}
	p.MoveTo(40, 40)
	p.LineTo(60, 40)
	p.LineTo(60, 60)
	p.LineTo(40, 60)
	p.Close()
	dst.DrawSurfaceClipped(src, image.Pt(45, 45), p)
	if got := dst.Image().RGBAAt(50, 50); got.R != 255 {
		t.Errorf("inside = %v, want red", got)
	}
	if got := dst.Image().RGBAAt(62, 62); got.A != 0 {
		t.Errorf("outside clip = %v, want transparent", got)
	}
	if got := dst.Image().RGBAAt(42, 42); got.A != 0 {
		t.Errorf("outside src = %v, want transparent", got)
	}
}
