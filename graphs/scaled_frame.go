package graphs

import (
	"image"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// scaledFrame is the shared mechanism behind node frames and edge frames:
// a hosted subtree is laid out at its native (zoom=1) size in a private
// frame-local space rooted at (0,0) and composited to screen scaled by
// Zoom, bridging hit-testing through the dispatcher's cursor transform.
//
// **invariant:** effectiveScale equals parent.Zoom / max(renderScale, 1);
// transformCursor inverts localToScreen up to rounding; cache holds the
// raster of inner at nativeW*renderScale x nativeH*renderScale, or nil
// when no raster has been baked yet.
type scaledFrame struct {
	parent *Graph
	inner  core.Widget
	// nativeW/nativeH is the inner widget's layout size at zoom=1,
	// populated by the first layout pass and reused until invalidated.
	nativeW, nativeH int
	// renderScale supersamples the raster cache: inner lays out at
	// native*renderScale and composites at Zoom/renderScale. 1 (or 0,
	// normalised to 1) means no supersampling.
	renderScale int
	// cache is the backend-native offscreen layer holding the inner
	// subtree, allocated at native*renderScale from the draw surface's
	// NewLayer. Draw composites it to screen with DrawSurfaceScaled, so
	// on the live GPU backend it stays a texture blit.
	cache canvas.Surface
	// cacheDirty marks cache's content as stale, so the next composite
	// re-renders the inner subtree into it. Set when the inner widget is
	// replaced or its native size changes — not on a pan or a zoom that
	// keeps the same scale (those only rescale the composite).
	cacheDirty bool
}

// effectiveScale is the composite factor from frame-local space to screen
// pixels: parent.Zoom divided by renderScale (the same factor Draw uses,
// so hit-testing and painting agree).
func (h *scaledFrame) effectiveScale() float64 {
	zoom := h.parent.Zoom
	if zoom == 0 {
		zoom = 1
	}
	rs := h.renderScale
	if rs < 1 {
		rs = 1
	}
	return zoom / float64(rs)
}

// transformCursor maps a screen-space cursor point into the frame-local
// space the inner widget tree was laid out in. Used by the frame's
// TransformCursor so clicks on a scaled composite land on the matching
// inner bounds.
func (h *scaledFrame) transformCursor(bounds render.Rect, p render.ScreenPoint) render.Point {
	s := h.effectiveScale()
	return render.Point{
		X: int(float64(p.X-bounds.X) / s),
		Y: int(float64(p.Y-bounds.Y) / s),
	}
}

// localToScreen is the inverse of transformCursor — it maps a point in
// the inner subtree's frame-local space back to screen coordinates. Used
// by the frame's LocalToScreen so overlay widgets nested inside (a
// ComboBox dropdown, a Tooltip) paint at the on-screen position.
func (h *scaledFrame) localToScreen(bounds render.Rect, p render.Point) render.ScreenPoint {
	s := h.effectiveScale()
	return render.ScreenPoint{
		X: int(float64(p.X)*s) + bounds.X,
		Y: int(float64(p.Y)*s) + bounds.Y,
	}
}

// noteSize stores the freshly measured native size (and render scale),
// reporting whether the inner layout changed. A change marks the raster
// cache stale even though pan/zoom alone never do.
func (h *scaledFrame) noteSize(nw, nh, rs int) bool {
	if rs < 1 {
		rs = 1
	}
	changed := nw != h.nativeW || nh != h.nativeH || rs != h.renderScale
	h.nativeW, h.nativeH = nw, nh
	h.renderScale = rs
	if changed {
		h.cacheDirty = true
	}
	return changed
}

// layoutInner lays out the inner widget at native dimensions in private
// frame-local space rooted at (0,0). RenderScale multiplies the layout
// dimensions so the cache holds more pixels behind each screen pixel.
func (h *scaledFrame) layoutInner() {
	if h.inner == nil {
		return
	}
	rs := h.renderScale
	if rs < 1 {
		rs = 1
	}
	h.inner.Layout(render.Rect{X: 0, Y: 0, W: h.nativeW * rs, H: h.nativeH * rs})
}

// invalidateNativeSize clears the cached native size so the next layout
// pass re-measures the inner widget. The raster cache is left for the
// next composite to rebuild once the fresh size lands via noteSize.
func (h *scaledFrame) invalidateNativeSize() {
	h.nativeW = 0
	h.nativeH = 0
}

// resetCache drops the raster cache and marks it stale. Used when the
// inner widget itself is swapped, so no pixel of the old subtree
// survives into the next composite.
func (h *scaledFrame) resetCache() {
	h.cache = nil
	h.cacheDirty = true
}

// composite paints the hosted subtree through the zoom transform: the
// inner widget rasterises once into the native-size cache and the cache
// composites to the frame's screen bounds scaled by effectiveScale.
// Re-rasterises only when the cache is missing, stale, or the subtree
// flagged a repaint — a pan or a same-scale zoom reuses the cached image,
// turning a per-frame full-subtree repaint into a single texture blit.
func (h *scaledFrame) composite(s canvas.Surface, bounds render.Rect) {
	if h.inner == nil || h.nativeW <= 0 || h.nativeH <= 0 {
		return
	}
	rs := h.renderScale
	if rs < 1 {
		rs = 1
	}
	cacheW := h.nativeW * rs
	cacheH := h.nativeH * rs
	realloc := h.cache == nil ||
		h.cache.Bounds().Dx() != cacheW ||
		h.cache.Bounds().Dy() != cacheH
	if realloc || h.cacheDirty || frameSubtreeNeedsRepaint(h.inner) {
		// A fresh transparent layer from the draw surface both resizes and
		// clears in one step. NewLayer picks the draw surface's own backend,
		// so on the live GPU app the cache is a texture (blit, no CPU
		// round-trip) while headless it is a CPU surface.
		h.cache = s.NewLayer(cacheW, cacheH)
		h.inner.Draw(h.cache)
		h.cacheDirty = false
		// The frame owns this subtree's surface, so it is the authority
		// that clears the repaint flags after baking them into the cache.
		// Direct-draw widgets (Tree) never clear their own flag; without
		// this they would look perpetually dirty and defeat the cache.
		core.ClearSubtreeRepaint(h.inner)
	}
	// Composite the native-size cache scaled by Zoom/renderScale.
	// DrawSurfaceScaled scales src → dst with linear filtering, reproducing
	// the old GeoM.Scale(sc, sc) transform while keeping the cache on the
	// draw surface's backend.
	sc := h.effectiveScale()
	dstW := int(math.Round(float64(cacheW) * sc))
	dstH := int(math.Round(float64(cacheH) * sc))
	s.DrawSurfaceScaled(h.cache, image.Rect(bounds.X, bounds.Y, bounds.X+dstW, bounds.Y+dstH))
}

// frameSubtreeNeedsRepaint reports whether w or any descendant is flagged for
// repaint. A scaled frame caches its whole inner subtree into one image, so
// a repaint anywhere inside it must invalidate that cache. This reads the
// same needsRepaint bit every widget already sets on a visual change (via
// Repaint / RepaintSelf); it does not add a new signalling contract.
func frameSubtreeNeedsRepaint(w core.Widget) bool {
	if w == nil {
		return false
	}
	if w.Base().NeedsRepaint() {
		return true
	}
	for _, ch := range w.Children() {
		if frameSubtreeNeedsRepaint(ch) {
			return true
		}
	}
	return false
}
