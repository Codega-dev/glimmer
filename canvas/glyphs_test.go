package canvas

import (
	"reflect"
	"testing"
)

func TestMissingUIGlyphs(t *testing.T) {
	if missingUIFaceErr != nil {
		t.Fatalf("bundled UI face failed to parse: %v", missingUIFaceErr)
	}
	if _, err := uiGlyphFace(); err != nil {
		t.Fatalf("uiGlyphFace: %v", err)
	}
	cases := []struct {
		name string
		in   string
		want []rune
	}{
		{name: "missing letter", in: "✉ hi", want: []rune{0x2709}},
		{name: "all present", in: "→ ok … — ×", want: nil},
		{name: "order and dedupe", in: "⌁ a ⌁ ▾", want: []rune{0x2301, 0x25BE}},
		{name: "skips breaks and tabs", in: "a\nb\t", want: nil},
		{name: "greek delta", in: "Δ", want: []rune{0x0394}},
	}
	for _, c := range cases {
		got := MissingUIGlyphs(c.in)
		if !reflect.DeepEqual(got, c.want) && !(len(got) == 0 && len(c.want) == 0) {
			t.Errorf("%s: MissingUIGlyphs(%q) = %U, want %U", c.name, c.in, got, c.want)
		}
	}
}
