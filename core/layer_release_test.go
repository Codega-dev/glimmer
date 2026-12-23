package core

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// countingReleaseLayer counts Release calls on the layers made by
// countingReleaseSurface. It embeds a CPU surface for drawing and only adds
// the explicit-release capability.
type countingReleaseLayer struct {
	canvas.Surface
	owner    *countingReleaseSurface
	released bool
}

func (l *countingReleaseLayer) Release() {
	if l.released {
		return
	}
	l.released = true
	l.owner.releases++
}

// countingReleaseSurface makes layers that count their releases, so a test can
// see when a widget or SurfaceCache returns a layer's memory instead of
// dropping it to the garbage collector.
type countingReleaseSurface struct {
	canvas.Surface
	releases int
	layers   []*countingReleaseLayer
}

func newCountingReleaseSurface(w, h int) *countingReleaseSurface {
	return &countingReleaseSurface{Surface: canvas.NewCPUSurface(w, h)}
}

func (s *countingReleaseSurface) NewLayer(w, h int) canvas.Surface {
	l := &countingReleaseLayer{Surface: s.Surface.NewLayer(w, h), owner: s}
	s.layers = append(s.layers, l)
	return l
}

// TestLayerReleasedOnResizeAndUnmount: the per-widget cached layer is released
// explicitly when a resize replaces it and when FireUnmount drops it; a redraw
// at the same size reuses the layer without releasing it.
func TestLayerReleasedOnResizeAndUnmount(t *testing.T) {
	dst := newCountingReleaseSurface(200, 200)
	w := NewBaseWidget("release-on-resize")
	w.SetBounds(render.Rect{X: 0, Y: 0, W: 20, H: 10})

	w.DrawCachedSelf(dst, nil)
	if len(dst.layers) != 1 {
		t.Fatalf("layers allocated = %d, want 1", len(dst.layers))
	}
	if dst.releases != 0 {
		t.Fatalf("releases after first draw = %d, want 0", dst.releases)
	}

	// Same size: the cached layer is reused, not released.
	w.DrawCachedSelf(dst, nil)
	if dst.releases != 0 || len(dst.layers) != 1 {
		t.Fatalf("same-size redraw allocated %d layers and released %d, want 1 and 0", len(dst.layers), dst.releases)
	}

	// Another size replaces the layer, releasing the old one.
	w.SetBounds(render.Rect{X: 0, Y: 0, W: 40, H: 10})
	w.DrawCachedSelf(dst, nil)
	if len(dst.layers) != 2 {
		t.Fatalf("layers allocated after resize = %d, want 2", len(dst.layers))
	}
	if dst.releases != 1 || !dst.layers[0].released {
		t.Fatalf("resize released %d layers (old released=%v), want 1", dst.releases, dst.layers[0].released)
	}

	// Unmounting releases the current layer and clears the cache field.
	FireUnmount(w)
	if dst.releases != 2 || !dst.layers[1].released {
		t.Fatalf("unmount released %d layers (current released=%v), want 2", dst.releases, dst.layers[1].released)
	}
	if w.CacheImage() != nil {
		t.Fatal("CacheImage() non-nil after FireUnmount")
	}
}

// TestLayerNotReleasedWhileBorrowed: a layer handed out through CacheImage is
// being used as the drag ghost, so unmounting the widget must not release it.
// A replacement layer after a resize was never borrowed and is released.
func TestLayerNotReleasedWhileBorrowed(t *testing.T) {
	dst := newCountingReleaseSurface(200, 200)
	w := NewBaseWidget("release-borrowed")
	w.SetBounds(render.Rect{X: 0, Y: 0, W: 20, H: 10})
	w.DrawCachedSelf(dst, nil)

	if got := w.CacheImage(); got == nil {
		t.Fatal("CacheImage() nil after DrawCachedSelf")
	}
	FireUnmount(w)
	if dst.releases != 0 || dst.layers[0].released {
		t.Fatalf("borrowed layer released on unmount: %d releases", dst.releases)
	}
	if w.CacheImage() != nil {
		t.Fatal("CacheImage() non-nil after FireUnmount")
	}

	// The same holds across a resize: the borrowed old layer is left alone,
	// while the new layer is released when the widget unmounts.
	w2 := NewBaseWidget("release-borrowed-resize")
	w2.SetBounds(render.Rect{X: 0, Y: 0, W: 20, H: 10})
	w2.DrawCachedSelf(dst, nil)
	_ = w2.CacheImage()
	w2.SetBounds(render.Rect{X: 0, Y: 0, W: 40, H: 10})
	w2.DrawCachedSelf(dst, nil)
	if dst.releases != 0 {
		t.Fatalf("borrowed layer released on resize: %d releases", dst.releases)
	}
	FireUnmount(w2)
	if dst.releases != 1 || dst.layers[1].released || !dst.layers[2].released {
		t.Fatalf("after unmount of resized borrowed widget: releases=%d layer1=%v layer2=%v, want 1/false/true",
			dst.releases, dst.layers[1].released, dst.layers[2].released)
	}
}
