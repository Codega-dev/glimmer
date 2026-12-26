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

// knownBlank lists base-combo pages allowed to render blank, keyed by
// "<category>/<kebab widget>/<variant slug>". It only shrinks: a blank
// page not listed fails, and a listed page that no longer renders blank
// fails too.
var knownBlank = map[string]bool{
	"dialogs/dialog/anchor-bottom":          true,
	"dialogs/dialog/anchor-top":             true,
	"dialogs/dialog/basic":                  true,
	"dialogs/dialog/full-screen":            true,
	"inputs/menu/complete":                  true,
	"inputs/menu/dense":                     true,
	"inputs/menu/standard":                  true,
	"display/tool-tip/plain":                true,
	"display/tool-tip/rich":                 true,
	"inputs/open-file-dialog/dirs-only":     true,
	"inputs/open-file-dialog/files-only":    true,
	"inputs/open-file-dialog/files-or-dirs": true,
	"inputs/image-dialog/default":           true,
	"inputs/link-dialog/default":            true,
	"containers/drawer/persistent":          true,
	"containers/drawer/temporary":           true,
	"display/backdrop/dimmed":               true,
	"display/backdrop/invisible":            true,
	"display/spacer/default":                true,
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

// TestBasePicturesAreNotBlank renders the base combo of every page and
// fails for a blank page not in knownBlank, and for a listed page that
// is no longer blank. It skips under -short because it draws.
func TestBasePicturesAreNotBlank(t *testing.T) {
	if testing.Short() {
		t.Skip("renders screenshots through the CPU rasteriser")
	}
	restore := shots.PinEnvironment()
	defer restore()

	dir := t.TempDir()
	seen := map[string]bool{}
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
		if blank && !knownBlank[key] {
			t.Errorf("%s: base picture is blank but not in knownBlank", key)
		}
		if !blank && knownBlank[key] {
			t.Errorf("%s: listed in knownBlank but no longer blank", key)
		}
		seen[key] = true
	}
	for key := range knownBlank {
		if !seen[key] {
			t.Errorf("knownBlank key %s has no page", key)
		}
	}
}
