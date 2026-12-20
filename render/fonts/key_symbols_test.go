package fonts_test

import (
	"bytes"
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/ricochet2200/glimmer/render/fonts"
)

<<<<<<< 5ce589e16fb1a2b05b19d09eaae64607a67c1455
// keySymbols are the symbols macOS shortcut text shows. glimmer never falls
// back to another font inside a run, so every one must be in the Geist cuts or
// drawing it paints the missing-glyph box.
=======
// keySymbols are the symbols macOS shortcut text shows. Every one must be in the
// Geist cuts: the fallback font lacks most of them, and drawing a character
// neither has paints the missing-glyph box.
>>>>>>> 97d8f12b2dbd4f2e5ff61172727a818d388046de
const keySymbols = "⌘⌥⌃⇧⌫⌦⎋↩⇥←→↑↓"

func parseCut(t *testing.T, name string) *font.Face {
	t.Helper()
	data := fonts.Optional(name)
	if len(data) == 0 {
		t.Fatalf("fonts.Optional(%q) = nil", name)
	}
	face, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	// With ppem == upem HorizontalAdvance reports hmtx font units.
	face.SetPpem(face.Upem(), face.Upem())
	return face
}

func TestGeistHasKeySymbols(t *testing.T) {
	for _, name := range []string{"Geist-Variable.ttf", "Geist-Italic-Variable.ttf"} {
		t.Run(name, func(t *testing.T) {
			face := parseCut(t, name)
			for _, r := range keySymbols {
				gid, ok := face.NominalGlyph(r)
				if !ok {
					t.Errorf("no glyph for %q (U+%04X)", r, r)
					continue
				}
				if advance := face.HorizontalAdvance(gid); advance <= 0 {
					t.Errorf("advance for %q = %v, want > 0", r, advance)
				}
			}
		})
	}
}

func TestGeistKeepsLatinAdvances(t *testing.T) {
	// Font units (ppem == upem), read from the unmodified Geist cuts at the
	// base commit with go-text's Face.HorizontalAdvance; merging the key
	// symbols must not move any existing glyph.
	tests := []struct {
		name string
		want map[rune]float32
	}{
		{"Geist-Variable.ttf", map[rune]float32{'a': 551, 'M': 877, '0': 663, ' ': 250}},
		{"Geist-Italic-Variable.ttf", map[rune]float32{'a': 544, 'M': 870, '0': 666, ' ': 250}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			face := parseCut(t, tt.name)
			for r, want := range tt.want {
				gid, ok := face.NominalGlyph(r)
				if !ok {
					t.Fatalf("no glyph for %q", r)
				}
				if got := face.HorizontalAdvance(gid); got != want {
					t.Errorf("advance of %q = %v, want %v", r, got, want)
				}
			}
		})
	}
}
