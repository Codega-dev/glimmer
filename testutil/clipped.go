package testutil

import (
	"fmt"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
)

// overlayDrawn matches overlay.Overlay without importing it (dispatch's tests
// import testutil).
type overlayDrawn interface{ DrawOverlay(s canvas.Surface) }

type scroller interface {
	ScrollsX() bool
	ScrollsY() bool
}

// ClippedContent walks a laid-out tree and returns one line per visible child
// whose bounds extend past a visible parent's bounds on an axis the parent
// does not scroll. Overlay-drawn children are skipped. Lines read
// "scene: parentID > childID axis by N px".
//
// **invariant:** ClippedContent is pure: it reads bounds, visibility and the
// scroll axes only, and changes nothing. Any overshoot, even 1 px, is reported.
func ClippedContent(root core.Widget) []string {
	var out []string
	if root == nil {
		return out
	}
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		wb := w.Bounds()
		sx, sy := false, false
		if sc, ok := w.(scroller); ok {
			sx, sy = sc.ScrollsX(), sc.ScrollsY()
		}
		for _, c := range w.Children() {
			if c == nil || !c.Base().IsVisible() {
				continue
			}
			if _, ok := c.(overlayDrawn); ok {
				continue
			}
			cb := c.Bounds()
			if !cb.IsEmpty() && !wb.IsEmpty() {
				if !sx {
					if n := wb.X - cb.X; n > 0 {
						out = append(out, fmt.Sprintf("scene: %s > %s x by %d px", w.ID(), c.ID(), n))
					} else if n := cb.Right() - wb.Right(); n > 0 {
						out = append(out, fmt.Sprintf("scene: %s > %s x by %d px", w.ID(), c.ID(), n))
					}
				}
				if !sy {
					if n := wb.Y - cb.Y; n > 0 {
						out = append(out, fmt.Sprintf("scene: %s > %s y by %d px", w.ID(), c.ID(), n))
					} else if n := cb.Bottom() - wb.Bottom(); n > 0 {
						out = append(out, fmt.Sprintf("scene: %s > %s y by %d px", w.ID(), c.ID(), n))
					}
				}
			}
			walk(c)
		}
	}
	walk(root)
	return out
}
