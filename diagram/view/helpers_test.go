package view

import (
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The editors package imports this one, and themes imports editors, so a test
// in package view cannot import themes. themes_ext_test.go, an external test
// file of the same binary, hands the two constructors over through SetThemes
// before any test runs.
var lightTheme, darkTheme func() *theme.Theme

// SetThemes is the seam themes_ext_test.go uses; see lightTheme.
func SetThemes(light, dark func() *theme.Theme) { lightTheme, darkTheme = light, dark }

func TestMain(m *testing.M) {
	theme.SetTheme(lightTheme())
	os.Exit(m.Run())
}

// laid builds a node of shape with label and style, measures it and lays it
// out at (3, 5) so a coordinate-space mistake shows.
func laid(shape diagram.Shape, label, style string) *shapeNode {
	n := specNode("n", label, shape, style)
	sz := n.Measure(render.Constraints{MaxW: 1024})
	n.Layout(render.Rect{X: 3, Y: 5, W: sz.W, H: sz.H})
	return n
}

// unmountAtEnd unmounts w when the test ends. A figure's widgets bind their
// colours to the theme, and those hooks (theme.SubscribeThemeChange) keep the
// widget, and every surface it caches, alive until FireUnmount releases them.
// A test that builds figures in a loop and never unmounts them keeps all of
// them for the rest of the run: the package's tests then held 8 GB, past the
// 6 GB the mci gate allows a test job. The test still owns w until it ends.
func unmountAtEnd(t testing.TB, w core.Widget) {
	t.Cleanup(func() { core.FireUnmount(w) })
}

// paint draws w onto a fresh CPU surface of the given size.
func paint(draw func(canvas.Surface), w, h int) *image.RGBA {
	s := canvas.NewCPUSurface(w, h)
	draw(s)
	return s.Image()
}

func pixel(img *image.RGBA, x, y int) color.RGBA { return img.RGBAAt(x, y) }

func useTheme(t *testing.T, th *theme.Theme) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
}
