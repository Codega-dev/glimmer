package themes

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestBuildDefaultsTextRoleColorToOnSurface is the regression for the editor
// paragraph color: the builder must default an unauthored per-role text color
// to OnSurface (so it renders on any theme), not opaque black.
func TestBuildDefaultsTextRoleColorToOnSurface(t *testing.T) {
	tok := theme.Tokens{
		Primary:    color.RGBA{R: 0x65, G: 0x50, B: 0xf0, A: 0xff},
		OnPrimary:  color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SurfaceDim: color.RGBA{R: 0x12, G: 0x12, B: 0x12, A: 0xff}, // dark surface
		OnSurface:  color.RGBA{R: 0xe6, G: 0xe6, B: 0xe6, A: 0xff}, // light body text
	}
	th := Build(tok)
	on := th.Tokens.OnSurface
	black := color.RGBA{A: 0xff}

	para := th.Tokens.EditorTextStyles[theme.EditorTextStyleParagraph].Color
	if para == black {
		t.Errorf("Paragraph role color still defaults to opaque black")
	}
	if para != on {
		t.Errorf("Paragraph role color = %v, want OnSurface %v", para, on)
	}
	body := th.Tokens.UITextStyles[theme.UITextStyleBody].Color
	if body == black || body != on {
		t.Errorf("UI Body role color = %v, want OnSurface %v (not black)", body, on)
	}
}
