package core

import (
	"image"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// SurfaceCache rasterises one piece of a widget's painting into an offscreen
// layer and re-blits that layer on later frames until the piece's key changes.
// It is for static chrome that DrawCachedSelf's single self-layer cannot hold:
// chrome painted at a different depth than the widget's own background (a
// frame painted over the widget's children), or chrome that should not be
// re-rasterised whenever a descendant repaints (DrawCachedSelf's layer is
// dirtied by every Repaint that bubbles through the widget).
//
// Anti-aliased fills and strokes are the expensive draws on the GPU backend;
// a widget-sized rounded frame repainted every frame costs more than every
// other draw in a typical window together. Caching them turns that into one
// texture blit.
//
// **invariant:** key captures everything the painter reads besides the rect's
// size — colours, widths, radii, flags. A painter that reads state outside its
// key paints stale chrome. The zero SurfaceCache is ready to use.
type SurfaceCache[K comparable] struct {
	surf  canvas.Surface
	w, h  int
	key   K
	valid bool
}

// Draw paints into dst within r through the cache. paint draws the chrome
// into its surface within the rect it is handed: a layer-local rect at the
// origin when caching, or r itself on dst when Draw paints directly.
//
// Draw paints directly, leaving the cache untouched, when r is not wholly
// inside dst's bounds (the widget is scrolled partly out of view, so a layer
// would cost texture memory for pixels nobody sees) or exceeds the cache-size
// clamp. traceID names the layer in the perf tracer's raster counts.
func (c *SurfaceCache[K]) Draw(dst canvas.Surface, traceID string, r render.Rect, key K, paint func(s canvas.Surface, r render.Rect)) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if r.W > maxCacheDim || r.H > maxCacheDim || !image.Rect(r.X, r.Y, r.Right(), r.Bottom()).In(dst.Bounds()) {
		paint(dst, r)
		return
	}
	if c.surf == nil || c.w != r.W || c.h != r.H {
		if c.surf != nil {
			canvas.ReleaseLayer(c.surf)
		}
		c.surf = dst.NewLayer(r.W, r.H)
		c.w, c.h = r.W, r.H
		c.valid = false
	}
	if !c.valid || c.key != key {
		noteRaster(traceID)
		c.surf.Clear()
		paint(c.surf, render.Rect{W: r.W, H: r.H})
		c.key, c.valid = key, true
	}
	dst.DrawSurface(c.surf, image.Pt(r.X, r.Y))
}

// Invalidate forces the next Draw to re-rasterise, for a change the key cannot
// see, such as an image whose pixels changed in place.
func (c *SurfaceCache[K]) Invalidate() { c.valid = false }

// Release releases the cached layer and forgets it, so the next Draw
// allocates afresh. Call it when the widget owning the cache unmounts or stops
// painting chrome through it; a released layer must not be used again.
func (c *SurfaceCache[K]) Release() {
	if c.surf != nil {
		canvas.ReleaseLayer(c.surf)
	}
	c.surf = nil
	c.w, c.h = 0, 0
	var zero K
	c.key = zero
	c.valid = false
}
