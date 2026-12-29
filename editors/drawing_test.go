package editors_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	. "github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func drawingOf(src string, width int, o DrawingOptions) *Drawing {
	fl := MarkdownFlavor{OnLoadImage: func(string) image.Image {
		img := image.NewRGBA(image.Rect(0, 0, 200, 100))
		for i := range img.Pix {
			img.Pix[i] = 0xff
		}
		return img
	}}
	return NewDrawing(fl.Parse(src), fl, width, o)
}

// inked is the box of everything d paints.
func inked(d *Drawing, width int) image.Rectangle {
	s := canvas.NewCPUSurface(width, d.Size().H+40)
	d.Paint(s, render.Point{})
	img := s.Image()
	var out image.Rectangle
	for y := range img.Rect.Dy() {
		for x := range width {
			if img.RGBAAt(x, y) != (color.RGBA{}) {
				out = out.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return out
}

func TestDrawingAlignsLinesAndPictures(t *testing.T) {
	was := theme.Active()
	defer theme.SetTheme(was)
	theme.SetTheme(themes.Light())
	const width = 600
	for _, src := range []string{"Boats at noon", "# Boats", "![b](b.png)"} {
		start := inked(drawingOf(src, width, DrawingOptions{}), width)
		mid := inked(drawingOf(src, width, DrawingOptions{Align: AlignCenter}), width)
		end := inked(drawingOf(src, width, DrawingOptions{Align: AlignEnd}), width)
		if start.Min.X > 8 || start.Max.X > width*2/3 {
			t.Errorf("%q at the start spans %v", src, start)
		}
		if off := mid.Min.X + mid.Max.X - width; off < -8 || off > 8 {
			t.Errorf("%q centred spans %v", src, mid)
		}
		if end.Max.X < width-8 || end.Dx() < start.Dx()-2 {
			t.Errorf("%q at the end spans %v", src, end)
		}
	}
}

func TestDrawingSizesPicturesByTheirFile(t *testing.T) {
	size := func(src string, o DrawingOptions) image.Point {
		return inked(drawingOf(src, 900, o), 900).Size()
	}
	if got := size("![b](b.png)", DrawingOptions{FilePx: 2}); got != image.Pt(400, 200) {
		t.Errorf("two pixels for one of the file: %v", got)
	}
	if got := size("![b](b.png)", DrawingOptions{FilePx: 2, MaxPictureH: 100}); got != image.Pt(200, 100) {
		t.Errorf("no taller than 100: %v", got)
	}
}

func TestDrawingSetsCaptions(t *testing.T) {
	plain := drawingOf("![b](b.png)\n*The old pier*", 600, DrawingOptions{})
	captioned := drawingOf("![b](b.png)\n*The old pier*", 600, DrawingOptions{Captions: true})
	apart := drawingOf("![b](b.png)\n\n*The old pier*", 600, DrawingOptions{Captions: true})
	if captioned.Size() != apart.Size() {
		t.Errorf("a caption on the next line is %v, one a line further %v", captioned.Size(), apart.Size())
	}
	if captioned.Size() == plain.Size() {
		t.Error("the caption is set like any other text")
	}
	text := func(src string) int { return drawingOf(src, 600, DrawingOptions{Captions: true}).Size().H }
	if text("![b](b.png)\n\nThe *old* pier") == text("![b](b.png)\n\n*The old pier*") {
		t.Error("text that is partly italic was taken for a caption")
	}
}

func TestDrawingLinks(t *testing.T) {
	d := drawingOf("Go to [the pier](/pier/) today.\n\n- or [the market](/market/)\n", 600, DrawingOptions{Align: AlignCenter})
	links := d.Links()
	if len(links) != 2 || links[0].Href != "/pier/" || links[1].Href != "/market/" {
		t.Fatalf("links %+v", links)
	}
	if r := links[0].Rect; r.X < 150 || r.Right() > 450 || r.H == 0 || links[1].Rect.Y <= r.Y {
		t.Errorf("a centred line's link is at %v, the list's at %v", r, links[1].Rect)
	}
}

func TestDrawingLeavesTheDocument(t *testing.T) {
	src := "> A *quote*\n\n![b](b.png \"=50x\")\n*text*\n\n| a | b |\n| --- | --- |\n| 1 | 2 |"
	fl := MarkdownFlavor{}
	doc := fl.Parse(src)
	before := fl.Serialize(doc)
	d := NewDrawing(doc, fl, 500, DrawingOptions{Captions: true, FullWidth: true, Quote: &QuoteLook{Chrome: NewBlockquoteNode().Chrome, Italic: true}})
	if got := fl.Serialize(doc); got != before {
		t.Errorf("the document became %q", got)
	}
	if d.Size().W != 500 {
		t.Errorf("a full width table is %d wide", d.Size().W)
	}
	if empty := drawingOf(strings.Repeat("\n", 3), 500, DrawingOptions{}); empty.Size().H > drawingOf("x", 500, DrawingOptions{}).Size().H {
		t.Errorf("nothing takes %v", empty.Size())
	}
}
