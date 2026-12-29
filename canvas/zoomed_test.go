package canvas

import (
	"image"
	"image/color"
	"testing"
)

var zoomInk = color.RGBA{R: 0xd0, G: 0x30, B: 0x30, A: 0xff}

// inkBox is the smallest rectangle holding every painted pixel.
func inkBox(s *CPUSurface) image.Rectangle {
	var out image.Rectangle
	img := s.Image()
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if img.RGBAAt(x, y).A > 0x40 {
				out = out.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return out
}

func TestZoomedPlacesWhatIsDrawn(t *testing.T) {
	for name, draw := range map[string]func(Surface){
		"rect": func(s Surface) { s.FillRect(image.Rect(10, 20, 30, 40), zoomInk) },
		"path": func(s Surface) {
			p := &Path{}
			p.MoveTo(10, 20)
			p.LineTo(30, 20)
			p.LineTo(30, 40)
			p.LineTo(10, 40)
			p.Close()
			s.Fill(p, zoomInk)
		},
		"layer": func(s Surface) {
			l := s.NewLayer(20, 20)
			l.FillRect(image.Rect(0, 0, 20, 20), zoomInk)
			s.DrawSurface(l, image.Pt(10, 20))
		},
		"image": func(s Surface) {
			img := image.NewRGBA(image.Rect(0, 0, 1, 1))
			img.SetRGBA(0, 0, zoomInk)
			s.DrawImageRect(img, image.Rect(10, 20, 30, 40))
		},
	} {
		s := NewCPUSurface(200, 200)
		draw(Zoomed(s, 2, image.Pt(5, 7)))
		if got, want := inkBox(s), image.Rect(25, 47, 65, 87); got != want {
			t.Errorf("%s: painted %v, want %v", name, got, want)
		}
	}
}

func TestZoomedClipsInItsOwnUnits(t *testing.T) {
	s := NewCPUSurface(100, 100)
	z := Zoomed(s, 0.5, image.Pt(10, 10))
	if got, want := z.Bounds(), image.Rect(-20, -20, 180, 180); got != want {
		t.Errorf("bounds %v, want %v", got, want)
	}
	z.SubSurface(image.Rect(0, 0, 40, 40)).FillRect(image.Rect(0, 0, 100, 100), zoomInk)
	if got, want := inkBox(s), image.Rect(10, 10, 30, 30); got != want {
		t.Errorf("painted %v, want %v", got, want)
	}
}

// A line of text takes the width it was laid out with, at every zoom: the
// face measures at its own size and draws at the final one.
func TestZoomedTextKeepsItsMeasure(t *testing.T) {
	const str = "Every slide the same"
	for _, k := range []float64{0.3, 1, 2.5} {
		s := NewCPUSurface(1200, 200)
		z := Zoomed(s, k, image.Point{})
		f := z.NewFace(FamilySans, 40, 400, false)
		if plain := s.NewFace(FamilySans, 40, 400, false); f.Advance(str) != plain.Advance(str) {
			t.Fatalf("zoom %v changed the measure: %v, want %v", k, f.Advance(str), plain.Advance(str))
		}
		z.DrawText(str, f, image.Pt(0, 50), zoomInk)
		got, want := float64(inkBox(s).Dx()), k*float64(f.Advance(str))
		if got < want*0.96-3 || got > want+2 {
			t.Errorf("zoom %v: ink is %.0f wide, want about %.0f", k, got, want)
		}
		// A face made elsewhere is drawn from its outlines at the same place.
		o := NewCPUSurface(1200, 200)
		Zoomed(o, k, image.Point{}).DrawText(str, o.NewFace(FamilySans, 40, 400, false), image.Pt(0, 50), zoomInk)
		if a, b := inkBox(s), inkBox(o); absInt(a.Dx()-b.Dx()) > 3 || absInt(a.Min.Y-b.Min.Y) > 2 {
			t.Errorf("zoom %v: own face painted %v, another's %v", k, a, b)
		}
	}
}

func TestZoomedKeepsLinksOnPDF(t *testing.T) {
	if _, ok := Zoomed(NewCPUSurface(1, 1), 1, image.Point{}).(Annotator); ok {
		t.Error("a raster target takes no links")
	}
	if _, ok := Zoomed(NewPDFDocument(100, 100, 96).AddPage(), 1, image.Point{}).SubSurface(image.Rect(0, 0, 9, 9)).(Annotator); !ok {
		t.Error("a PDF target lost its links")
	}
}

func absInt(v int) int { return max(v, -v) }
