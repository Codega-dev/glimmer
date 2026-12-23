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

// sweepSeeds is the seed list a random sweep runs over. Without -short, or with
// ROUTE_SEEDS set, it is every seed in [first, last). Under -short with
// ROUTE_SEEDS unset it is every sixteenth seed, so the sweep keeps its
// behaviour while costing a sixteenth of the time; a range of fewer than
// sixteen seeds keeps all of them.
func sweepSeeds(first, last int64) []int64 {
	if !testing.Short() || os.Getenv("ROUTE_SEEDS") != "" {
		out := make([]int64, 0, last-first)
		for s := first; s < last; s++ {
			out = append(out, s)
		}
		return out
	}
	if last-first < 16 {
		out := make([]int64, 0, last-first)
		for s := first; s < last; s++ {
			out = append(out, s)
		}
		return out
	}
	out := make([]int64, 0, (last-first+15)/16)
	for s := first; s < last; s += 16 {
		out = append(out, s)
	}
	return out
}

// shortEveryOther returns xs unchanged without -short, and every other element
// under -short: a corpus test still builds each kind of diagram for half the
// cost.
func shortEveryOther[T any](xs []T) []T {
	if !testing.Short() || len(xs) < 2 {
		return xs
	}
	out := make([]T, 0, (len(xs)+1)/2)
	for i := 0; i < len(xs); i += 2 {
		out = append(out, xs[i])
	}
	return out
}

// shortWidths returns all widths, or only the first one under -short, for a
// layout-only corpus pass that repeats itself at a second width.
func shortWidths(all []int) []int {
	if testing.Short() && len(all) > 1 {
		return all[:1]
	}
	return all
}
