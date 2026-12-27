package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/cmd/variant-shots/shots"
)

// TestChartBasePicturesShowAPlot renders the base combo of every Chart page
// once through renderCombo (with the catalog Example) and once with the
// Example left out, and requires the pictures to differ for every page: the
// no-Example render shows only the title, so the difference proves the
// Example reaches the picture. It skips under -short because it draws.
func TestChartBasePicturesShowAPlot(t *testing.T) {
	if testing.Short() {
		t.Skip("renders screenshots through the CPU rasteriser")
	}
	restore := shots.PinEnvironment()
	defer restore()

	dir := t.TempDir()
	for _, p := range shots.BuildPages("") {
		if p.Widget.Name != "Chart" {
			continue
		}
		var base *shots.Combo
		for i := range p.Combos {
			if p.Combos[i].Name == "base" {
				base = &p.Combos[i]
				break
			}
		}
		if base == nil {
			t.Errorf("%s: no base combo", p.Variant)
			continue
		}
		with := filepath.Join(dir, shots.VariantSlug(p.Variant)+"-with.png")
		without := filepath.Join(dir, shots.VariantSlug(p.Variant)+"-without.png")
		if err := renderComboWithExample(&p, *base, with, true); err != nil {
			t.Errorf("%s: render with Example: %v", p.Variant, err)
			continue
		}
		if err := renderComboWithExample(&p, *base, without, false); err != nil {
			t.Errorf("%s: render without Example: %v", p.Variant, err)
			continue
		}
		a, err := os.ReadFile(with)
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(without)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(a, b) {
			t.Errorf("%s: picture is identical with and without the Example; the plot is not drawn", p.Variant)
		}
	}
}
