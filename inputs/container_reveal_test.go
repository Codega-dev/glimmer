package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestContainer_RevealChild(t *testing.T) {
	c := NewContainer("c")
	c.variant = theme.ContainerPlain // chrome-free: isolate scroll geometry
	c.OverflowY = OverflowAuto
	first := newFixedBox("first", 100, 60)
	second := newFixedBox("second", 100, 60)
	c.AddChild(first)
	c.AddChild(second)
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 50})

	ox, oy := c.ScrollOffset()
	if ox != 0 || oy != 0 {
		t.Fatalf("initial offset = (%d,%d), want (0,0)", ox, oy)
	}
	// The second child starts below the viewport; revealing it scrolls the
	// viewport down to its top edge.
	if !c.RevealChild(second) {
		t.Fatal("RevealChild(content) = false, want true")
	}
	_, oy = c.ScrollOffset()
	if oy <= 0 {
		t.Errorf("offset Y after reveal = %d, want > 0", oy)
	}
	vp := c.scroll.viewport
	b := second.Bounds()
	if b.Y < vp.Y || b.Y > vp.Bottom() {
		t.Errorf("child top %d outside viewport %v after reveal", b.Y, vp)
	}
	// A repeat reveal moves nothing further.
	oyBefore := oy
	if !c.RevealChild(second) {
		t.Error("second RevealChild = false, want true")
	}
	if _, oy = c.ScrollOffset(); oy != oyBefore {
		t.Errorf("offset moved on an already-revealed child: %d -> %d", oyBefore, oy)
	}
	// Revealing the first child scrolls back up to its top edge.
	if !c.RevealChild(first) {
		t.Error("RevealChild(first) = false, want true")
	}
	if _, oy = c.ScrollOffset(); oy != 0 {
		t.Errorf("offset after revealing the first child = %d, want 0", oy)
	}
	// A non-clipping container shows every child by construction.
	plain := NewContainer("plain")
	kid := newRevealLeaf("kid")
	plain.AddChild(kid)
	if !plain.RevealChild(kid) {
		t.Error("RevealChild on OverflowVisible = false, want true")
	}
	if x, y := plain.ScrollOffset(); x != 0 || y != 0 {
		t.Errorf("plain container scrolled to (%d,%d), want (0,0)", x, y)
	}
	if c.RevealChild(newRevealLeaf("outsider")) {
		t.Error("RevealChild(outsider) = true, want false")
	}
	if c.RevealChild(nil) {
		t.Error("RevealChild(nil) = true, want false")
	}
}
