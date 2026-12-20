package graphs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// A Container with no members draws its frame around its header and takes the
// room of it in the arrangement; a plain node with none is its widget alone.
func TestContainer_EmptyDrawsItsChrome(t *testing.T) {
	inkTheme(t, color.RGBA{A: 255})
	fill := color.RGBA{R: 200, G: 220, B: 255, A: 255}
	build := func(container bool) *Graph {
		g := nestedGraph(leaf("e"), leaf("n"))
		g.nodeIdx["e"].Container = container
		g.nodeIdx["e"].ChromeFill = theme.LiteralColor(fill)
		g.AutoArrangeNested(NestedArrange{})
		return g
	}
	pad := theme.Active().Tokens.Space(build(true).containerPaddingMult)
	for _, container := range []bool{true, false} {
		g := build(container)
		surf := drawGroup(g)
		n := g.nodeIdx["e"]
		w, h := nodeSize(n)
		r := frameRect(t, g, "e")
		want := 0
		if container {
			want = pad
		}
		if r.W != w+2*want || r.H != h+2*want {
			t.Errorf("container %v: box %v around a %dx%d header", container, r, w, h)
		}
		if got := g.endpointRect(n); got.W != r.W || got.H != r.H {
			t.Errorf("container %v: edges meet %v, the box is %v", container, got, r)
		}
		if !r.Intersect(frameRect(t, g, "n")).IsEmpty() {
			t.Errorf("container %v: the box overlaps its neighbour", container)
		}
		if got := surf.Image().RGBAAt(r.X+3, r.Y+r.H/2) == fill; got != container {
			t.Errorf("container %v: filled %v", container, got)
		}
	}
}
