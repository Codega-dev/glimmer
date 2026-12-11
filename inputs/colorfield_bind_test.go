package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

func TestColorField_BindToTokenTracksTheme(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	c1 := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: c1}})

	f := NewColorField("cf")
	ref := theme.EncodeColorRef(theme.ThemePaletteName, "Primary")
	f.SetColorRef(ref)

	if f.ColorRef() != ref {
		t.Fatalf("ColorRef() = %q, want %q", f.ColorRef(), ref)
	}
	if f.Value() != ref {
		t.Fatalf("Value() = %q, want the ref %q", f.Value(), ref)
	}
	if f.Color() != c1 {
		t.Fatalf("bound Color() = %v, want %v", f.Color(), c1)
	}

	// A live theme change re-resolves the bound color.
	c2 := color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: c2}})
	if f.Color() != c2 {
		t.Fatalf("after SetTheme bound Color() = %v, want %v", f.Color(), c2)
	}

	// Setting a literal unbinds; Value() becomes the hex form.
	lit := color.RGBA{R: 0x01, G: 0x02, B: 0x03, A: 0xff}
	f.SetColor(lit)
	if f.ColorRef() != "" {
		t.Fatalf("ColorRef() = %q after SetColor, want empty", f.ColorRef())
	}
	if f.Value() != "#010203ff" {
		t.Fatalf("Value() = %q after SetColor, want #010203ff", f.Value())
	}

	// Unbound, a theme change no longer moves the color.
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: color.RGBA{A: 0xff}}})
	if f.Color() != lit {
		t.Fatalf("after unbind+SetTheme Color() = %v, want it to stay %v", f.Color(), lit)
	}
}
