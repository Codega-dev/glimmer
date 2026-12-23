package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/cmd/variant-shots/shots"
)

// TestVariantShotsAreDeterministic renders a representative subset — a
// calendar, a clock, a text input and a chart — twice in one process through
// the CPU rasteriser and requires byte-identical PNGs. It skips under -short
// because it draws.
func TestVariantShotsAreDeterministic(t *testing.T) {
	if testing.Short() {
		t.Skip("renders screenshots through the CPU rasteriser")
	}
	restore := shots.PinEnvironment()
	defer restore()

	pages := shots.BuildPages("")
	find := func(widgetKebab, variantSlug string) (*shots.Page, shots.Combo) {
		t.Helper()
		for i := range pages {
			p := &pages[i]
			if shots.Kebab(p.Widget.Name) != widgetKebab || shots.VariantSlug(p.Variant) != variantSlug {
				continue
			}
			for _, c := range p.Combos {
				if c.Name == "base" {
					return p, c
				}
			}
			t.Fatalf("%s/%s has no base combo", widgetKebab, variantSlug)
		}
		t.Fatalf("no page %s/%s in catalog", widgetKebab, variantSlug)
		return nil, shots.Combo{}
	}

	targets := []struct {
		label   string
		widget  string
		variant string
	}{
		{"calendar", "calendar", "standard"},
		{"clock", "digital-clock", "hour12"},
		{"text-input", "text-input", "filled"},
		{"chart", "chart", "area"},
	}
	dir := t.TempDir()
	for _, target := range targets {
		t.Run(target.label, func(t *testing.T) {
			p, c := find(target.widget, target.variant)
			first := filepath.Join(dir, target.label+"-1.png")
			second := filepath.Join(dir, target.label+"-2.png")
			if err := renderCombo(p, c, first); err != nil {
				t.Fatalf("first render: %v", err)
			}
			if err := renderCombo(p, c, second); err != nil {
				t.Fatalf("second render: %v", err)
			}
			a, err := os.ReadFile(first)
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(second)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(a, b) {
				t.Errorf("%s/%s/%s rendered differently on two runs in one process (%d vs %d bytes)", target.widget, target.variant, c.Name, len(a), len(b))
			}
		})
	}
}
