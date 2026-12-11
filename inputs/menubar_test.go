package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// A point over the first title resolves to entry 0.
func TestMenuBar_TitleHitTest(t *testing.T) {
	mb := NewMenuBar("mb")
	mb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 28})
	mb.Add("File", NewMenu("f", nil))
	mb.Add("Edit", NewMenu("e", nil))
	if got := mb.titleAt(render.Point{X: 10, Y: 14}); got != 0 {
		t.Fatalf("expected first title at x=10, got %d", got)
	}
}
