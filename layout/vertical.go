package layout

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// VerticalLayout stacks children top-to-bottom with Spacing between them.
// Children with core.SizeHints.StretchV > 0 share any leftover vertical space
// proportionally to their stretch weights (clamped by Hints.Max.H). When the
// available height is less than the children's natural total, only the stretch
// children give space up, proportionally to their natural heights and each
// down to its Hints.Min.H; every other child keeps its natural height. What
// the stretch children cannot absorb stays overflow: the column runs past the
// area's bottom edge, and the host clips it (a non-scrolling Container) or
// scrolls it (a Container with OverflowY Auto).
//
// CrossAlign controls how each child is positioned horizontally within the
// row. core.AlignStretch (the default) gives every child the layout's full inner
// width.
//
// **invariant:** Spacing >= 0; CrossAlign is one of the core.Align constants.
type VerticalLayout struct {
	core.BaseLayout
	Spacing    int
	CrossAlign core.Align
}

func NewVerticalLayout(spacing int) *VerticalLayout {
	return &VerticalLayout{Spacing: spacing, CrossAlign: core.AlignStretch}
}

func (vl *VerticalLayout) SetCrossAlign(align core.Align) { vl.CrossAlign = align }

func (vl *VerticalLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	pad := vl.Padding()
	inner := c
	if c.MaxW > 0 {
		inner.MaxW = max(0, c.MaxW-pad.Left-pad.Right)
	}
	if c.MaxH > 0 {
		inner.MaxH = max(0, c.MaxH-pad.Top-pad.Bottom)
	}

	w, h := 0, 0
	for i, ch := range children {
		sz := ch.Measure(inner)
		if sz.W > w {
			w = sz.W
		}
		h += sz.H
		if i != len(children)-1 {
			h += vl.Spacing
		}
	}
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

// MinSize sums the children's own vertical minimums (plus the spacing Arrange
// always inserts between them) and takes the widest horizontal minimum, so the
// floor a parent clamps against is the floor this layout actually needs.
func (vl *VerticalLayout) MinSize(children []core.Widget) render.Size {
	pad := vl.Padding()
	w, h := 0, 0
	for i, ch := range children {
		mn := ch.Base().Hints.Min
		if mn.W > w {
			w = mn.W
		}
		h += mn.H
		if i != len(children)-1 {
			h += vl.Spacing
		}
	}
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

func (vl *VerticalLayout) Arrange(children []core.Widget, area render.Rect) {
	if len(children) == 0 {
		return
	}
	pad := vl.Padding()
	innerX := area.X + pad.Left
	innerY := area.Y + pad.Top
	innerW := max(0, area.W-pad.Left-pad.Right)
	innerH := max(0, area.H-pad.Top-pad.Bottom)

	measureC := render.Constraints{MaxW: innerW, MaxH: innerH}
	natural := make([]render.Size, len(children))
	slots := make([]slot, len(children))
	naturalSum := 0
	stretchSum := 0
	for i, ch := range children {
		sz := ch.Measure(measureC)
		natural[i] = sz
		naturalSum += sz.H
		hints := ch.Base().Hints
		slots[i] = slot{natural: sz.H, min: hints.Min.H, max: hints.Max.H, stretch: hints.StretchV}
		stretchSum += hints.StretchV
	}
	spacingTotal := vl.Spacing * (len(children) - 1)
	leftover := innerH - naturalSum - spacingTotal

	heights := make([]int, len(children))
	for i := range natural {
		heights[i] = natural[i].H
	}

	switch {
	case leftover > 0 && stretchSum > 0:
		distributeStretch(heights, slots, leftover, stretchSum)
	case leftover < 0:
		shrinkProportional(heights, slots, -leftover)
	}

	y := innerY
	for i, ch := range children {
		childSz := natural[i]
		// A child whose granted height differs from the one it was measured
		// at above (stretched or shrunk) may size its cross axis
		// differently at that height (height-for-width content reflowing),
		// so it needs a fresh Measure at the height it actually got. A
		// child left at its natural height reuses the measurement already
		// taken: MaxW is unchanged, and Measure at a tighter but still
		// sufficient MaxH must report the same result it already did.
		if heights[i] != childSz.H {
			childSz = ch.Measure(render.Constraints{MaxW: innerW, MaxH: heights[i]})
		}
		offX, spanW := core.ApplyAlignCross(childSz.W, innerW, ch.Base().Hints.Max.W, vl.CrossAlign)
		ch.Layout(render.Rect{X: innerX + offX, Y: y, W: spanW, H: heights[i]})
		y += heights[i] + vl.Spacing
	}
}
