package docx

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
)

// TestOpenDocxKeepsEachDocumentsImages pins the one-flavor-one-document
// rule: two archives holding different images under the same media part
// name stay separately resolvable through the flavors OpenDocx returned.
func TestOpenDocxKeepsEachDocumentsImages(t *testing.T) {
	solid := func(r, g, b uint8) func(string) image.Image {
		return func(string) image.Image {
			img := image.NewRGBA(image.Rect(0, 0, 4, 4))
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
				}
			}
			return img
		}
	}
	save := func(loader func(string) image.Image, alt string) []byte {
		t.Helper()
		fl := DocxFlavor{MarkdownFlavor: editors.MarkdownFlavor{OnLoadImage: loader}}
		data, err := fl.SaveDocx(fl.Parse("![" + alt + "](pic.png)"))
		if err != nil {
			t.Fatalf("SaveDocx(%s): %v", alt, err)
		}
		return data
	}
	red := save(solid(200, 0, 0), "red")
	blue := save(solid(0, 0, 200), "blue")

	redFlavor, redDoc, err := OpenDocx(red)
	if err != nil {
		t.Fatalf("OpenDocx(red): %v", err)
	}
	blueFlavor, blueDoc, err := OpenDocx(blue)
	if err != nil {
		t.Fatalf("OpenDocx(blue): %v", err)
	}

	check := func(name string, fl *DocxFlavor, doc editors.Node, want color.RGBA) {
		t.Helper()
		saw := false
		for _, leaf := range editors.LeavesInOrder(doc) {
			eb, ok := leaf.(*editors.EmbedNode)
			if !ok || eb.Kind() != "image" {
				continue
			}
			saw = true
			url := urlOf(eb)
			img := fl.loadMedia(url)
			if img == nil {
				t.Fatalf("%s: loadMedia(%q) = nil", name, url)
			}
			got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
			if got != want {
				t.Errorf("%s: image pixel = %v, want %v", name, got, want)
			}
		}
		if !saw {
			t.Fatalf("%s: no image embed in %q", name, fl.Serialize(doc))
		}
	}
	check("red", redFlavor, redDoc, color.RGBA{R: 200, A: 255})
	check("blue", blueFlavor, blueDoc, color.RGBA{B: 200, A: 255})
}
