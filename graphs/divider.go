package graphs

import (
	"math"
	"sort"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// dividerSegment is the dashed line that separates node id from the previous
// [GraphNode.Divided] sibling, in screen space, and false when it has none (id
// is not Divided, is the first of its siblings, or the siblings share neither
// a row nor a column).
//
// The siblings are in one row (their x ranges are disjoint) or one column; the
// line runs across the gap between id and the sibling before it, along the
// middle of that gap, and spans every divided sibling. When the parent has a
// frame the line runs on to it: to the frame's sides across a column, and to
// its bottom edge along a row (the top of a row is under the parent's header).
//
// **Requires:** the graph has been laid out.
// **Ensures:** a horizontal row of siblings gets vertical lines and a column
// gets horizontal ones; n siblings get n-1 lines, each drawn by the later
// sibling, and no line when a sibling has no frame yet.
func (g *Graph) dividerSegment(id string) (a, b render.Point, ok bool) {
	n := g.nodeIdx[id]
	if n == nil || !n.Divided {
		return a, b, false
	}
	var rects []render.Rect
	var ids []string
	for _, sid := range g.childrenOf[n.ParentID] {
		sib := g.nodeIdx[sid]
		f := g.frames[sid]
		if sib == nil || !sib.Divided || f == nil {
			continue
		}
		rects = append(rects, f.Bounds())
		ids = append(ids, sid)
	}
	if len(rects) < 2 {
		return a, b, false
	}
	span := rects[0]
	sumW, sumH := 0, 0
	for _, r := range rects {
		span = span.Union(r)
		sumW += r.W
		sumH += r.H
	}
	inRow := sumW <= span.W
	if !inRow && sumH > span.H {
		return a, b, false
	}
	order := make([]int, len(rects))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(x, y int) bool {
		p, q := rects[order[x]], rects[order[y]]
		if inRow {
			return p.X < q.X
		}
		return p.Y < q.Y
	})
	for k := 1; k < len(order); k++ {
		if ids[order[k]] != id {
			continue
		}
		prev, cur := rects[order[k-1]], rects[order[k]]
		reach := 0
		if p := g.nodeIdx[n.ParentID]; p != nil && !p.Frameless {
			reach = int(math.Round(float64(theme.Active().Tokens.Space(g.containerPaddingMult)) * g.Zoom))
		}
		left, right, foot := span.X-reach, span.Right()+reach, span.Bottom()+reach
		if p, f := g.nodeIdx[n.ParentID], g.frames[n.ParentID]; f != nil && !p.Frameless && p.ChromeW > 0 {
			// A host that made the frame larger than the members has the line go on to it.
			b := f.Bounds()
			left, right, foot = b.X, b.Right(), b.Bottom()
		}
		if inRow {
			x := (prev.Right() + cur.X) / 2
			return render.Point{X: x, Y: span.Y}, render.Point{X: x, Y: foot}, true
		}
		y := (prev.Bottom() + cur.Y) / 2
		return render.Point{X: left, Y: y}, render.Point{X: right, Y: y}, true
	}
	return a, b, false
}

// drawDivider paints the dashed divider of node id, if it has one, in the
// outline colour a group's own frame uses.
func (g *Graph) drawDivider(s canvas.Surface, id string) {
	a, b, ok := g.dividerSegment(id)
	if !ok {
		return
	}
	tk := theme.Active().Tokens
	on := max(2, float64(tk.Space(2))*g.Zoom)
	off := max(2, float64(tk.Space(1))*g.Zoom)
	var p canvas.Path
	// Through the middle of a pixel row or column, so a one pixel line is one
	// crisp pixel wide, not two faint ones.
	p.MoveTo(float32(a.X)+0.5, float32(a.Y)+0.5)
	p.LineTo(float32(b.X)+0.5, float32(b.Y)+0.5)
	s.Stroke(canvas.DashPath(&p, []float64{on, off}, 0), 1, tk.Outline)
}
