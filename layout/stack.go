package layout

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// StackLayout places every visible, non-nil child in the same inner area
// (the area minus Padding()). On each axis the child's alignment
// (StackAlignH/StackAlignV) controls its extent and position within that area.
//
// Measure measures each visible child with the inner constraints
// (core.DeductPadding) and returns the per-axis maximum of their sizes plus
// padding; MinSize is the per-axis maximum of the children's Hints.Min plus
// padding. With zero children, or only nil or hidden ones, both return the
// padding alone and Arrange places nothing. A hidden child contributes nothing
// to Measure or MinSize and gets a zero-size slot at the inner area's origin.
//
// On each axis, StackAlignStretch gives the child the inner area's extent,
// capped at Hints.Max on that axis when it is above zero, placed at the start.
// StackAlignStart, StackAlignCenter and StackAlignEnd give it its measured
// extent, placed at the start, centred (slack rounded down) or at the end. A
// child bigger than the area (by measure, Hints.Min or Hints.Max) is clamped
// to the area's extent on that axis: containment wins over Hints.Min.
//
// Draw order and hit order are child order: the last child is on top and takes
// a hit at any point it covers, unless it is Inert, in which case the hit goes
// to what lies below. Hit-testing code is not changed.
//
// **invariant:** every child's bounds lie inside the area passed to Arrange.
type StackLayout struct {
	core.BaseLayout
}

// NewStackLayout returns a new StackLayout.
func NewStackLayout() *StackLayout {
	return &StackLayout{}
}

func (sl *StackLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	pad := sl.Padding()
	inner := core.DeductPadding(c, pad)

	if len(children) == 0 {
		return render.Size{W: pad.Left + pad.Right, H: pad.Top + pad.Bottom}
	}

	maxW, maxH := 0, 0
	for _, ch := range children {
		if ch == nil || !ch.Base().IsVisible() {
			continue
		}
		sz := ch.Measure(inner)
		if sz.W > maxW {
			maxW = sz.W
		}
		if sz.H > maxH {
			maxH = sz.H
		}
	}
	return render.Size{
		W: maxW + pad.Left + pad.Right,
		H: maxH + pad.Top + pad.Bottom,
	}
}

func (sl *StackLayout) MinSize(children []core.Widget) render.Size {
	pad := sl.Padding()

	var maxW, maxH int
	for _, ch := range children {
		if ch == nil || !ch.Base().IsVisible() {
			continue
		}
		mn := ch.Base().Hints.Min
		if mn.W > maxW {
			maxW = mn.W
		}
		if mn.H > maxH {
			maxH = mn.H
		}
	}
	return render.Size{
		W: maxW + pad.Left + pad.Right,
		H: maxH + pad.Top + pad.Bottom,
	}
}

func (sl *StackLayout) Arrange(children []core.Widget, area render.Rect) {
	pad := sl.Padding()
	innerX := area.X + pad.Left
	innerY := area.Y + pad.Top
	innerW := max(0, area.W-pad.Left-pad.Right)
	innerH := max(0, area.H-pad.Top-pad.Bottom)

	// Collect visible children.
	var visible []core.Widget
	for _, ch := range children {
		if ch != nil && ch.Base().IsVisible() {
			visible = append(visible, ch)
		}
	}

	if len(visible) == 0 {
		// Collapse hidden children to zero rect at origin.
		for _, ch := range children {
			if ch != nil && !ch.Base().IsVisible() {
				ch.Layout(render.Rect{X: innerX, Y: innerY, W: 0, H: 0})
			}
		}
		return
	}

	for _, ch := range visible {
		if ch == nil {
			continue
		}
		hints := ch.Base().Hints
		alignH := hints.StackAlignH
		alignV := hints.StackAlignV

		// Measure the child with the inner constraints.
		measureC := render.Constraints{MaxW: innerW, MaxH: innerH}
		childSz := ch.Measure(measureC)

		// Apply Hints.Max clamping: containment wins over Hints.Min.
		if childSz.W > innerW {
			childSz.W = innerW
		}
		if childSz.H > innerH {
			childSz.H = innerH
		}

		// Compute horizontal extent and offset based on StackAlignH.
		var offX, spanW int
		switch alignH {
		case core.StackAlignStretch:
			spanW = innerW
			if hints.Max.W > 0 && spanW > hints.Max.W {
				spanW = hints.Max.W
			}
			offX = 0
		case core.StackAlignStart:
			spanW = childSz.W
			offX = 0
		case core.StackAlignCenter:
			spanW = childSz.W
			offX = (innerW - childSz.W) / 2
		case core.StackAlignEnd:
			spanW = childSz.W
			offX = innerW - childSz.W
		}

		// Compute vertical extent and offset based on StackAlignV.
		var offY, spanH int
		switch alignV {
		case core.StackAlignStretch:
			spanH = innerH
			if hints.Max.H > 0 && spanH > hints.Max.H {
				spanH = hints.Max.H
			}
			offY = 0
		case core.StackAlignStart:
			spanH = childSz.H
			offY = 0
		case core.StackAlignCenter:
			spanH = childSz.H
			offY = (innerH - childSz.H) / 2
		case core.StackAlignEnd:
			spanH = childSz.H
			offY = innerH - childSz.H
		}

		ch.Layout(render.Rect{
			X: innerX + offX,
			Y: innerY + offY,
			W: spanW,
			H: spanH,
		})
	}

	// Collapse hidden children to zero rect at origin so their stale bounds
	// neither linger on screen nor violate the layout's bounds-containment invariant.
	for _, ch := range children {
		if ch != nil && !ch.Base().IsVisible() {
			ch.Layout(render.Rect{X: innerX, Y: innerY, W: 0, H: 0})
		}
	}
}
