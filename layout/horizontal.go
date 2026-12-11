package layout

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// HorizontalLayout lays children out left-to-right with Spacing between them.
// Stretch distribution, the shrink rule and cross-axis alignment mirror
// VerticalLayout on widths: children with StretchH > 0 share leftover width by
// weight; when the width is short only they give it up, by natural width and
// each down to its Hints.Min.W, while every other child keeps its natural
// width and the remainder overflows the area's right edge for the host to clip
// or scroll.
//
// **invariant:** Spacing >= 0; CrossAlign is one of the core.Align constants.
//
// **invariant:** for a bounded width (MaxW > 0), Measure reports the height
// Arrange needs at that width: both resolve each child's width through
// resolveWidths, so no child is laid out shorter than its own Measure at the
// width it is granted.
type HorizontalLayout struct {
	core.BaseLayout
	Spacing    int
	CrossAlign core.Align
}

func NewHorizontalLayout(spacing int) *HorizontalLayout {
	return &HorizontalLayout{Spacing: spacing, CrossAlign: core.AlignStretch}
}

func (hl *HorizontalLayout) SetCrossAlign(align core.Align) { hl.CrossAlign = align }

func (hl *HorizontalLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	pad := hl.Padding()
	inner := c
	if c.MaxW > 0 {
		inner.MaxW = max(0, c.MaxW-pad.Left-pad.Right)
	}
	if c.MaxH > 0 {
		inner.MaxH = max(0, c.MaxH-pad.Top-pad.Bottom)
	}

	if c.MaxW <= 0 {
		// Unbounded: nothing to shrink or stretch into, so every child keeps
		// its natural size.
		w, h := 0, 0
		for i, ch := range children {
			sz := ch.Measure(inner)
			w += sz.W
			if sz.H > h {
				h = sz.H
			}
			if i != len(children)-1 {
				w += hl.Spacing
			}
		}
		return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
	}

	// The width stays the children's natural widths summed (a Container
	// relies on that to report content wider than its constraint); the
	// height is the tallest child at the width Arrange will grant it, so a
	// height-for-width child shrunk to fit is not laid out shorter than its
	// content.
	natural, _, sizes := hl.resolveWidths(children, inner, inner.MaxW, inner.MaxH)
	w, h := 0, 0
	for i := range children {
		w += natural[i].W
		if sizes[i].H > h {
			h = sizes[i].H
		}
		if i != len(children)-1 {
			w += hl.Spacing
		}
	}
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

// MinSize mirrors VerticalLayout.MinSize on the horizontal axis: the main-axis
// floor is the sum of the children's Min.W plus inter-child spacing, and the
// cross-axis floor is the tallest child minimum.
func (hl *HorizontalLayout) MinSize(children []core.Widget) render.Size {
	pad := hl.Padding()
	w, h := 0, 0
	for i, ch := range children {
		mn := ch.Base().Hints.Min
		if mn.H > h {
			h = mn.H
		}
		w += mn.W
		if i != len(children)-1 {
			w += hl.Spacing
		}
	}
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

func (hl *HorizontalLayout) Arrange(children []core.Widget, area render.Rect) {
	if len(children) == 0 {
		return
	}
	pad := hl.Padding()
	innerX := area.X + pad.Left
	innerY := area.Y + pad.Top
	innerW := max(0, area.W-pad.Left-pad.Right)
	innerH := max(0, area.H-pad.Top-pad.Bottom)

	_, widths, sizes := hl.resolveWidths(children, render.Constraints{MaxW: innerW, MaxH: innerH}, innerW, innerH)

	x := innerX
	for i, ch := range children {
		offY, spanH := core.ApplyAlignCross(sizes[i].H, innerH, ch.Base().Hints.Max.H, hl.CrossAlign)
		ch.Layout(render.Rect{X: x, Y: innerY + offY, W: widths[i], H: spanH})
		x += widths[i] + hl.Spacing
	}
}

// resolveWidths is the width pass Measure and Arrange share, so a row is
// measured at the widths its children are laid out at. It measures every
// child under measureC, stretches the natural widths into innerW (or shrinks
// the stretch children's widths when innerW is short; the rest keep theirs),
// and re-measures each child at its granted width (and MaxH innerH) unless
// that is the width it was first offered. It returns each child's
// first-pass natural size, its granted width, and its size at that width.
// It changes no layout state.
func (hl *HorizontalLayout) resolveWidths(children []core.Widget, measureC render.Constraints, innerW, innerH int) (natural []render.Size, widths []int, sizes []render.Size) {
	natural = make([]render.Size, len(children))
	slots := make([]slot, len(children))
	naturalSum := 0
	stretchSum := 0
	for i, ch := range children {
		sz := ch.Measure(measureC)
		natural[i] = sz
		naturalSum += sz.W
		hints := ch.Base().Hints
		slots[i] = slot{natural: sz.W, min: hints.Min.W, max: hints.Max.W, stretch: hints.StretchH}
		stretchSum += hints.StretchH
	}
	spacingTotal := hl.Spacing * (len(children) - 1)
	leftover := innerW - naturalSum - spacingTotal

	widths = make([]int, len(children))
	for i := range natural {
		widths[i] = natural[i].W
	}

	switch {
	case leftover > 0 && stretchSum > 0:
		distributeStretch(widths, slots, leftover, stretchSum)
	case leftover < 0:
		shrinkProportional(widths, slots, -leftover)
	}

	sizes = make([]render.Size, len(children))
	for i, ch := range children {
		sizes[i] = natural[i]
		// A child granted a width other than the one it was offered above
		// (stretched, shrunk, or left at a natural width narrower than the
		// offer) may size its cross axis differently at that width
		// (height-for-width content reflowing), so it gets a fresh Measure
		// at the width it actually got. Re-measuring at a natural width
		// narrower than the offer is not redundant: a wrapping child can
		// report its widest line as its width and still need another line
		// when offered exactly that width. Only a child granted the very
		// width it was offered reuses the measurement already taken.
		if widths[i] != natural[i].W || widths[i] != measureC.MaxW {
			sizes[i] = ch.Measure(render.Constraints{MaxW: widths[i], MaxH: innerH})
		}
	}
	return natural, widths, sizes
}
