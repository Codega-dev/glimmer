package layout

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// WrapLayout arranges children left-to-right within rows, wrapping to the next
// row when a child would exceed the available width. It mirrors CSS flex-wrap
// and is the runtime backing of the host's "Wrap" layout option.
//
// **invariant:** SpacingX and SpacingY are non-negative; negative values are
// treated as zero by Arrange.
// **invariant:** after Arrange, every child's Bounds is contained within the
// area passed to Arrange (after the layout's own InnerPadding is deducted).
type WrapLayout struct {
	core.BaseLayout
	SpacingX int
	SpacingY int
}

func NewWrapLayout(spacingX, spacingY int) *WrapLayout {
	return &WrapLayout{SpacingX: spacingX, SpacingY: spacingY}
}

type wrapRow struct {
	indices []int
	sizes   []render.Size
	height  int
	width   int
}

// pack groups children into rows based on availableW. When availableW is
// zero or negative every child lands in one row (unbounded width).
func (w *WrapLayout) pack(children []core.Widget, availableW int, c render.Constraints) []wrapRow {
	if len(children) == 0 {
		return nil
	}
	spacingX := w.SpacingX
	if spacingX < 0 {
		spacingX = 0
	}
	var rows []wrapRow
	var cur wrapRow
	for i, child := range children {
		sz := child.Measure(c)
		extra := 0
		if len(cur.indices) > 0 {
			extra = spacingX
		}
		if len(cur.indices) > 0 && availableW > 0 && cur.width+extra+sz.W > availableW {
			rows = append(rows, cur)
			cur = wrapRow{}
			extra = 0
		}
		cur.indices = append(cur.indices, i)
		cur.sizes = append(cur.sizes, sz)
		cur.width += extra + sz.W
		if sz.H > cur.height {
			cur.height = sz.H
		}
	}
	if len(cur.indices) > 0 {
		rows = append(rows, cur)
	}
	return rows
}

func (w *WrapLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	pad := w.Padding()
	inner := render.Constraints{MaxH: c.MaxH}
	if c.MaxW > 0 {
		inner.MaxW = max(0, c.MaxW-pad.Left-pad.Right)
	}
	rows := w.pack(children, inner.MaxW, inner)
	if len(rows) == 0 {
		return render.Size{W: pad.Left + pad.Right, H: pad.Top + pad.Bottom}
	}
	spacingY := w.SpacingY
	if spacingY < 0 {
		spacingY = 0
	}
	maxW, totalH := 0, 0
	for i, row := range rows {
		if row.width > maxW {
			maxW = row.width
		}
		totalH += row.height
		if i < len(rows)-1 {
			totalH += spacingY
		}
	}
	return render.Size{
		W: maxW + pad.Left + pad.Right,
		H: totalH + pad.Top + pad.Bottom,
	}
}

// MinSize reports the widest and the tallest single child minimum rather than a
// per-row aggregate. Wrapping makes the true floor width-dependent — at any
// width the layout can fall back to one child per row — so the smallest size
// that never crushes a child is the one that fits the largest child alone.
// A taller floor would be wrong for a wrap: rows are free to reflow instead.
func (w *WrapLayout) MinSize(children []core.Widget) render.Size {
	pad := w.Padding()
	out := render.Size{}
	for _, child := range children {
		mn := child.Base().Hints.Min
		if mn.W > out.W {
			out.W = mn.W
		}
		if mn.H > out.H {
			out.H = mn.H
		}
	}
	return render.Size{W: out.W + pad.Left + pad.Right, H: out.H + pad.Top + pad.Bottom}
}

func (w *WrapLayout) Arrange(children []core.Widget, area render.Rect) {
	pad := w.Padding()
	innerW := max(0, area.W-pad.Left-pad.Right)
	innerH := max(0, area.H-pad.Top-pad.Bottom)
	inner := render.Constraints{MaxW: innerW, MaxH: innerH}
	rows := w.pack(children, innerW, inner)
	spacingX := w.SpacingX
	if spacingX < 0 {
		spacingX = 0
	}
	spacingY := w.SpacingY
	if spacingY < 0 {
		spacingY = 0
	}
	y := area.Y + pad.Top
	for _, row := range rows {
		x := area.X + pad.Left
		for j, idx := range row.indices {
			sz := row.sizes[j]
			children[idx].Layout(render.Rect{X: x, Y: y, W: sz.W, H: row.height})
			x += sz.W + spacingX
		}
		y += row.height + spacingY
	}
}
