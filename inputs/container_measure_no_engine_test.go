package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestContainerWithoutLayoutEngineMeasuresChild pins that a Container with
// no layout engine measures its children (the stacked fallback), not zero:
// the bare catalog instance the picture tool builds must size around its
// content. An empty one still measures zero.
func TestContainerWithoutLayoutEngineMeasuresChild(t *testing.T) {
	c := NewContainer("c")
	if got := c.Measure(render.Constraints{MaxW: 400, MaxH: 400}); got != (render.Size{}) {
		t.Fatalf("empty container Measure = %+v, want zero", got)
	}
	c.AddChild(NewLabel("c-label", "Hello"))
	got := c.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	if got.W == 0 || got.H == 0 {
		t.Fatalf("container with a child Measure = %+v, want non-zero", got)
	}
}
