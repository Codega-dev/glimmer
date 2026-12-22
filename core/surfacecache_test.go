package core

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// TestSurfaceCacheReleasesOnResizeAndRelease: SurfaceCache releases its layer
// when a new size replaces it and when Release clears it; a same-size redraw
// keeps the layer.
func TestSurfaceCacheReleasesOnResizeAndRelease(t *testing.T) {
	dst := newCountingReleaseSurface(200, 200)
	var c SurfaceCache[int]
	paint := func(canvas.Surface, render.Rect) {}

	c.Draw(dst, "cache", render.Rect{W: 20, H: 10}, 1, paint)
	if len(dst.layers) != 1 || dst.releases != 0 {
		t.Fatalf("first draw: layers=%d releases=%d, want 1 and 0", len(dst.layers), dst.releases)
	}
	c.Draw(dst, "cache", render.Rect{W: 20, H: 10}, 1, paint)
	if len(dst.layers) != 1 || dst.releases != 0 {
		t.Fatalf("same-size draw: layers=%d releases=%d, want 1 and 0", len(dst.layers), dst.releases)
	}

	c.Draw(dst, "cache", render.Rect{W: 30, H: 10}, 1, paint)
	if len(dst.layers) != 2 || dst.releases != 1 || !dst.layers[0].released {
		t.Fatalf("resize: layers=%d releases=%d old released=%v, want 2/1/true",
			len(dst.layers), dst.releases, dst.layers[0].released)
	}

	c.Release()
	if dst.releases != 2 || !dst.layers[1].released {
		t.Fatalf("Release: releases=%d current released=%v, want 2/true",
			dst.releases, dst.layers[1].released)
	}
	c.Release()
	if dst.releases != 2 {
		t.Fatalf("second Release released again: releases=%d, want 2", dst.releases)
	}
}
