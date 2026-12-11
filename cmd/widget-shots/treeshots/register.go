package treeshots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/scenes"
)

// savedOverlayTree wraps a tree scene so the dispatcher-less shot harness
// also paints the saved-filter picker's floating UI (menu, save popover).
// Tree.DrawOverlay covers the column menus and funnel popups; the picker's
// floats ride with it here. Without a store installed the extra pass is a
// no-op, so every other tree shot renders exactly as before.
type savedOverlayTree struct {
	*inputs.Tree
}

// DrawOverlay paints the Tree's own floats plus the saved-filter picker's.
func (o savedOverlayTree) DrawOverlay(s canvas.Surface) {
	o.Tree.DrawOverlay(s)
	o.Tree.DrawSavedFilterOverlay(s)
}

// init registers every shot with the scenes registry, so a binary that links
// this package (the widget-shots main, the designer's bug review) gets its
// scenes without scenes importing anything under cmd/.
func init() {
	for _, s := range All() {
		s := s
		build := func() core.Widget { return savedOverlayTree{s.Make()} }
		if s.Top {
			scenes.RegisterTop(s.Name, s.W, s.H, build)
		} else {
			scenes.Register(s.Name, s.W, s.H, build)
		}
	}
}
