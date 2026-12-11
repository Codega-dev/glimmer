package layoutshots

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func findShot(name string) (Shot, bool) {
	for _, s := range All() {
		if s.Name == name {
			return s, true
		}
	}
	return Shot{}, false
}

func TestBreakpointShotsKeepNaturalControlHeight(t *testing.T) {
	s, ok := findShot("layout-breakpoint-md")
	if !ok {
		t.Fatal("layout-breakpoint-md shot not found")
	}
	w := s.Make()
	sz := w.Measure(render.Constraints{MaxW: s.W - 16, MaxH: s.H - 16})
	rw, rh := sz.W, sz.H
	if rw > s.W-16 {
		rw = s.W - 16
	}
	if rh > s.H-16 {
		rh = s.H - 16
	}
	w.Layout(render.Rect{X: (s.W - rw) / 2, Y: (s.H - rh) / 2, W: rw, H: rh})
	b := core.FindByID(w, "b")
	if b == nil {
		t.Fatal("button id b not found")
	}
	if h := b.Bounds().H; h <= 28 {
		t.Errorf("button height = %d, want taller than 28px", h)
	}
}
