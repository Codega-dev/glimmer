package print

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// BlocksOf returns the paginatable blocks of root: its top-level children,
// or root itself when it has none (a leaf page). Nil entries are dropped.
func BlocksOf(root core.Widget) []core.Widget {
	if root == nil {
		return nil
	}
	out := make([]core.Widget, 0, len(root.Children())+1)
	for _, c := range root.Children() {
		if c != nil {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return []core.Widget{root}
	}
	return out
}

// LayoutPage positions every placed block at the content origin
// (originX, originY are typically the spec's left/top margins). Each block
// keeps its paginated size; Layout never re-measures for a new size, it
// only records bounds and arranges descendants.
func LayoutPage(p Page, originX, originY int) {
	for _, it := range p.Items {
		if it.Widget == nil {
			continue
		}
		it.Widget.Layout(render.Rect{
			X: originX + it.Bounds.X,
			Y: originY + it.Bounds.Y,
			W: it.Bounds.W,
			H: it.Bounds.H,
		})
	}
}

// DrawPage paints every placed block onto s. Blocks must have been
// positioned with LayoutPage first — Draw reads Bounds. A block whose
// bounds don't overlap s.Bounds() is skipped, matching the culling in
// core.DrawChildrenClipped.
func DrawPage(s canvas.Surface, p Page) {
	if s == nil {
		return
	}
	sb := s.Bounds()
	for _, it := range p.Items {
		if it.Widget == nil {
			continue
		}
		b := it.Widget.Bounds()
		if b.IsEmpty() {
			continue
		}
		if b.X >= sb.Max.X || b.Y >= sb.Max.Y || b.X+b.W <= sb.Min.X || b.Y+b.H <= sb.Min.Y {
			continue
		}
		it.Widget.Draw(s)
	}
}
