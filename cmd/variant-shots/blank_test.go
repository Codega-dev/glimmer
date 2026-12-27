package main

import (
	"image"
	"image/color"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/cmd/variant-shots/shots"
)

// TestBasePicturesAreNotBlank renders the base combo of every page and
// fails for a blank page not in shots.BlankByDesign. It skips under
// -short because it draws.
func TestBasePicturesAreNotBlank(t *testing.T) {
	if testing.Short() {
		t.Skip("renders screenshots through the CPU rasteriser")
	}
	restore := shots.PinEnvironment()
	defer restore()

	dir := t.TempDir()
	for _, p := range shots.BuildPages("") {
		p := p
		key := p.Dir() + "/" + shots.VariantSlug(p.Variant)
		var base *shots.Combo
		for i := range p.Combos {
			if p.Combos[i].Name == "base" {
				base = &p.Combos[i]
				break
			}
		}
		if base == nil {
			t.Errorf("%s: no base combo", key)
			continue
		}
		out := filepath.Join(dir, filepath.FromSlash(key)+".png")
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := renderCombo(&p, *base, out); err != nil {
			t.Errorf("%s: render base: %v", key, err)
			continue
		}
		f, err := os.Open(out)
		if err != nil {
			t.Fatal(err)
		}
		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: decode: %v", key, err)
		}
		blank := isBlank(img)
		rel := p.AssetDir() + "/base.png"
		if blank && !shots.IsBlankByDesign(rel) {
			t.Errorf("%s: base picture is blank but not in shots.BlankByDesign", key)
		}
		if !blank && shots.IsBlankByDesign(rel) {
			t.Errorf("%s: in shots.BlankByDesign but no longer blank", key)
		}
	}
}

func isBlank(img image.Image) bool {
	first := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); c != first {
				return false
			}
		}
	}
	return true
}
