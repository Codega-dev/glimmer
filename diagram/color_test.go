package diagram

import (
	"image/color"
	"testing"
)

func rgbaOf(t *testing.T, s string) color.RGBA {
	t.Helper()
	v, ok := ParseColor(s)
	if !ok {
		t.Fatalf("ParseColor(%q) not ok", s)
	}
	if v.Token != "" {
		t.Fatalf("ParseColor(%q) gave a token, want a literal", s)
	}
	return v.Literal
}

func TestParseColor_Forms(t *testing.T) {
	cases := []struct {
		in   string
		want color.RGBA
	}{
		{"#f00", color.RGBA{255, 0, 0, 255}},
		{"#f008", color.RGBA{255, 0, 0, 0x88}},
		{"#ff8000", color.RGBA{255, 128, 0, 255}},
		{"#ff800080", color.RGBA{255, 128, 0, 128}},
		{"#FF8000", color.RGBA{255, 128, 0, 255}},
		{"rgb(255, 128, 0)", color.RGBA{255, 128, 0, 255}},
		{"rgb(255 128 0)", color.RGBA{255, 128, 0, 255}},
		{"rgba(255, 128, 0, 0.5)", color.RGBA{255, 128, 0, 128}},
		{"rgb(255 128 0 / 50%)", color.RGBA{255, 128, 0, 128}},
		{"rgb(100%, 0%, 50%)", color.RGBA{255, 0, 128, 255}},
		{"RGB(0,0,0)", color.RGBA{0, 0, 0, 255}},
		{"hsl(0, 100%, 50%)", color.RGBA{255, 0, 0, 255}},
		{"hsl(120deg 100% 25%)", color.RGBA{0, 128, 0, 255}},
		{"hsla(240, 100%, 50%, 0.5)", color.RGBA{0, 0, 255, 128}},
		{"hsl(-120 100% 50%)", color.RGBA{0, 0, 255, 255}},
		{"transparent", color.RGBA{}},
		{" Red ", color.RGBA{255, 0, 0, 255}},
		{"rebeccapurple", color.RGBA{0x66, 0x33, 0x99, 255}},
	}
	for _, c := range cases {
		if got := rgbaOf(t, c.in); got != c.want {
			t.Errorf("ParseColor(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestParseColor_BadInputStaysNil(t *testing.T) {
	for _, s := range []string{
		"", "#", "#ff", "#fffff", "#ggg", "#12345678a", "rgb(1,2)", "rgb(a,b,c)",
		"rgb(1,2,3,4,5)", "hsl(1,2)", "nonsense", "rgb(1 2 3", "foo(1,2,3)", "var(--x)",
	} {
		if v, ok := ParseColor(s); ok {
			t.Errorf("ParseColor(%q) = %v, want not ok", s, v)
		}
	}
	st := ParseStyle("fill:notacolor,stroke:#333")
	if st.Fill != nil {
		t.Errorf("bad fill left set: %v", st.Fill)
	}
	if len(st.Decls) != 2 || st.Decls[0].Value != "notacolor" {
		t.Errorf("Decls lost the unparsed value: %v", st.Decls)
	}
}

func TestParseColor_AllCSSNames(t *testing.T) {
	if len(cssNames) != 148 {
		t.Fatalf("name table has %d entries, want 148", len(cssNames))
	}
	for name, hex := range cssNames {
		want, ok := ParseColor(hex)
		if !ok {
			t.Errorf("table entry %q has bad hex %q", name, hex)
			continue
		}
		if got := rgbaOf(t, name); got != want.Literal {
			t.Errorf("%s = %v, want %v", name, got, want.Literal)
		}
	}
	// Spot checks against the CSS spec guard a mistyped table row.
	for name, want := range map[string]color.RGBA{
		"gray": {128, 128, 128, 255}, "grey": {128, 128, 128, 255},
		"cornflowerblue": {100, 149, 237, 255}, "yellowgreen": {154, 205, 50, 255},
	} {
		if got := rgbaOf(t, name); got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}
