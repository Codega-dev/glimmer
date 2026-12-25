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

// shortWidths returns all widths, or only the first one under -short, for a
// layout-only corpus pass that repeats itself at a second width.
func shortWidths(all []int) []int {
	if testing.Short() && len(all) > 1 {
		return all[:1]
	}
	return all
}

// corpusStride is how many files of a large corpus directory sweepCorpus steps
// over: under -short it keeps one file in corpusStride. corpusSmall is the size
// below which a directory is read whole.
const (
	corpusStride = 8
	corpusSmall  = 40
)

// sweepCorpus is the file list a corpus pass runs over. Without -short, or with
// ROUTE_SEEDS set, it is files as given. Under -short with ROUTE_SEEDS unset a
// directory of corpusSmall files or more gives every corpusStride-th file,
// starting with the first, and a smaller one all of its files. files is a sorted
// glob of one corpus directory; stepped says whether that glob lost files. The
// large directories (the Mermaid 12.4.1
// examples and the generated -odd, -schedule and -quirks sets) are numbered in the
// order of the documents they were taken from or generated in, and neighbours come
// from one page or one generator and differ in a word or an option, not in the
// constructs they use; the files a pass keeps therefore cover what the ones it
// steps over do. The small ones (pie, sankey) are a handful of distinct examples.
func sweepCorpus(files []string) (kept []string, stepped bool) {
	if !testing.Short() || os.Getenv("ROUTE_SEEDS") != "" || len(files) < corpusSmall {
		return files, false
	}
	kept = make([]string, 0, (len(files)+corpusStride-1)/corpusStride)
	for i := 0; i < len(files); i += corpusStride {
		kept = append(kept, files[i])
	}
	return kept, true
}

// corpusFloor is the least a `drawn` count may be in a corpus pass, whose
// number of drawings depends on the theme and width loops as well as on the
// files sweepCorpus keeps. Without -short it is full. Under -short it is
// short when ROUTE_SEEDS is set — the pass then runs over every file, so the
// -short floor stands — and reduced only under -short with ROUTE_SEEDS unset,
// where the pass runs over the subset sweepCorpus kept. Never lower a floor
// with a raw testing.Short() branch; use this.
func corpusFloor(full, short, reduced int) int {
	if !testing.Short() {
		return full
	}
	if os.Getenv("ROUTE_SEEDS") != "" {
		return short
	}
	return reduced
}

// corpusLeastOf is the smallest corpus a pass may find: least as it stands, and
// two thirds of what sweepCorpus keeps of it where that steps over files, so the
// check that the corpus was found at all still holds with room for the files that
// are not diagrams of the kind. A directory of fewer than corpusSmall files is read
// whole, so the floor shrinks only where the glob of that directory actually lost
// files to sweepCorpus: corpusLeastOf(least, stepped), where stepped is what that
// call answered. The floor is never less than one, whatever least is.
func corpusLeastOf(least int, stepped bool) int {
	if !testing.Short() || os.Getenv("ROUTE_SEEDS") != "" || !stepped {
		return least
	}
	if n := least * 2 / (3 * corpusStride); n > 0 {
		return n
	}
	return 1
}
