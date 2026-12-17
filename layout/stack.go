package layout

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// StackLayout stacks every visible, non-nil child in the same inner area
// (the area minus Padding()). On each axis, the child's alignment
// (StackAlignH/StackAlignV) controls its extent and position within that area.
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
		// Clamp spanW to child's natural width if somehow larger.
		if spanW > childSz.W {
			spanW = childSz.W
		}

		// Compute vertical extent and offset based on StackAlignV.
		var offY, spanH int
		switch alignV {
		case core.StackAlignStretch:
			spanH = innerH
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
		// Clamp spanH to child's natural height if somehow larger.
		if spanH > childSz.H {
			spanH = childSz.H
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