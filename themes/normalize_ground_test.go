package themes

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// A token set without the ground (an old project's theme.json saved under the
// retired name) still builds an opaque ground, one ladder step below Surface,
// equal to the authored ground.
func TestZeroGroundDerives(t *testing.T) {
	for _, c := range []struct {
		name string
		tk   theme.Tokens
		want color.RGBA
	}{
		{"light", LightTokens(), color.RGBA{R: 0xde, G: 0xd8, B: 0xe0, A: 0xff}},
		{"dark", DarkTokens(), color.RGBA{R: 0x14, G: 0x12, B: 0x18, A: 0xff}},
	} {
		tk := c.tk
		tk.SurfaceDim = color.RGBA{}
		if got := Build(tk).Tokens.SurfaceDim; got != c.want {
			t.Errorf("%s: zero SurfaceDim built %v, want %v", c.name, got, c.want)
		}
	}
}
