package themes

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestBuildTheme_ScalesGeometryWithUIScale verifies that building a theme at a
// non-default UI scale multiplies token geometry, and that the scale cascades
// into the geometry widgets derive from those tokens at draw time (the shared
// field padding). Colors are unaffected. Resets the scale so sibling tests are
// clean.
func TestBuildTheme_ScalesGeometryWithUIScale(t *testing.T) {
	t.Cleanup(func() { render.SetUIScale(1.0) })

	render.SetUIScale(1.0)
	base := Light()
	spacing1 := base.Tokens.Space(3)
	primary1 := base.Tokens.Primary
	padTop1 := theme.FieldPadding(base.Tokens).Top
	if spacing1 == 0 {
		t.Fatalf("baseline geometry unexpectedly zero: spacing=%d", spacing1)
	}

	render.SetUIScale(2.0)
	scaled := Light()

	if scaled.Tokens.Space(3) != spacing1*2 {
		t.Errorf("SpacingMd at 2x: got %d want %d", scaled.Tokens.Space(3), spacing1*2)
	}
	if scaled.Tokens.Primary != primary1 {
		t.Errorf("Primary color must not change with scale: got %v want %v", scaled.Tokens.Primary, primary1)
	}
	if padTop1 != 0 {
		if got := theme.FieldPadding(scaled.Tokens).Top; got != padTop1*2 {
			t.Errorf("derived field padding did not cascade scale: got %d want %d", got, padTop1*2)
		}
	}

	// Identity at scale 1.
	render.SetUIScale(1.0)
	again := Light()
	if again.Tokens.Space(3) != spacing1 {
		t.Errorf("reset to 1x: SpacingMd got %d want %d", again.Tokens.Space(3), spacing1)
	}
}
