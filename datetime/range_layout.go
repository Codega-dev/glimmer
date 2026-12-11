package datetime

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// rangeRowLayout is the one responsive row every range picker shares: the
// Desktop row of DateRangePicker and the rows of TimeRangePicker and
// DateTimeRangePicker.
//
// At or above both fields' natural widths plus the gap it lays them out
// side by side at their natural widths, as the horizontal row did. Below
// that the two fields share the width equally (the gap kept) down to the
// width each field needs to show its longest value. Below two such minimums
// plus the gap it stacks End under Start with the same gap, each as wide
// as the picker.
//
// A field's minimum is the width of its longest value (its content width,
// the widest text its segments can paint, including the placeholder
// capitals) plus its own chrome: the frame's horizontal padding, content
// inset and adornments. It is derived from the field, not from a constant.
type rangeRowLayout struct {
	core.BaseLayout
	Spacing int
}

func newRangeRowLayout() *rangeRowLayout {
	return &rangeRowLayout{Spacing: theme.Active().Tokens.Space(2)}
}

func (l *rangeRowLayout) gap() int {
	if l.Spacing != 0 {
		return l.Spacing
	}
	return theme.Active().Tokens.Space(2)
}

// rangeFieldOf returns the shared segmented field behind a range-picker
// child, or nil when the child is not one of the segmented fields.
func rangeFieldOf(w core.Widget) *segmentedField {
	switch v := w.(type) {
	case *DateField:
		return v.segmentedField
	case *TimeField:
		return v.segmentedField
	case *DateTimeField:
		return v.segmentedField
	case *segmentedField:
		return v
	default:
		return nil
	}
}

// rangeFieldChromeWidth is the horizontal space the field spends on
// everything but its value text: the frame's horizontal padding, the
// content inset and each adornment with the gap the draw path keeps around
// it. It mirrors the frame's own chrome width without reaching into the
// inputs package.
func rangeFieldChromeWidth(f *segmentedField) int {
	tok := theme.Active().Tokens
	var pad render.Box
	if f.Variant() == theme.TextInputBare {
		pad = theme.BareFieldPadding(tok)
	} else {
		pad = theme.FieldPadding(tok)
	}
	w := pad.Left + pad.Right + f.frame.ContentInsetX
	if f.frame.StartAdornment != nil {
		sz := f.frame.StartAdornment.Measure(render.Constraints{})
		w += sz.W + tok.Space(theme.GapUnitDefault)
	}
	if f.frame.EndAdornment != nil {
		sz := f.frame.EndAdornment.Measure(render.Constraints{})
		w += sz.W + tok.Space(theme.GapUnitDefault)
	}
	return w
}

// rangeFieldMinWidth is the width a field needs to show its longest value:
// the widest text its segments can paint plus its own padding and icons,
// derived from the field itself.
func rangeFieldMinWidth(w core.Widget) int {
	if f := rangeFieldOf(w); f != nil {
		return f.contentWidth() + rangeFieldChromeWidth(f)
	}
	if mn := w.Base().Hints.Min.W; mn > 0 {
		return mn
	}
	return w.Measure(render.Constraints{}).W
}

func rangeRowNaturals(children []core.Widget, maxH int) []render.Size {
	out := make([]render.Size, len(children))
	for i, ch := range children {
		out[i] = ch.Measure(render.Constraints{MaxH: maxH})
	}
	return out
}

func rangeRowMinWidths(children []core.Widget) []int {
	out := make([]int, len(children))
	for i, ch := range children {
		out[i] = rangeFieldMinWidth(ch)
	}
	return out
}

func rangeRowInnerMaxH(c render.Constraints, pad render.Box) int {
	if c.MaxH <= 0 {
		return 0
	}
	return max(0, c.MaxH-pad.Top-pad.Bottom)
}

// rangeRowChoice reports which arrangement the row takes at innerW:
// 0 side by side, 1 shared, 2 stacked.
func (l *rangeRowLayout) rangeRowChoice(children []core.Widget, naturals []render.Size, mins []int, innerW int) int {
	if len(children) != 2 {
		return 0
	}
	side := naturals[0].W + naturals[1].W + l.gap()
	if innerW <= 0 {
		return 0
	}
	if innerW >= side {
		return 0
	}
	if innerW >= mins[0]+mins[1]+l.gap() {
		return 1
	}
	return 2
}

// Measure reports the size of the arrangement chosen for the given MaxW.
// With no MaxW it reports the side-by-side size, as before.
func (l *rangeRowLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	pad := l.Padding()
	innerMaxH := rangeRowInnerMaxH(c, pad)
	naturals := rangeRowNaturals(children, innerMaxH)
	if len(children) != 2 {
		w, h := 0, 0
		for i, n := range naturals {
			w += n.W
			if n.H > h {
				h = n.H
			}
			if i != len(naturals)-1 {
				w += l.gap()
			}
		}
		return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
	}
	mins := rangeRowMinWidths(children)
	if c.MaxW <= 0 {
		w := naturals[0].W + naturals[1].W + l.gap()
		h := max(naturals[0].H, naturals[1].H)
		return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
	}
	innerW := max(0, c.MaxW-pad.Left-pad.Right)
	switch l.rangeRowChoice(children, naturals, mins, innerW) {
	case 0:
		w := naturals[0].W + naturals[1].W + l.gap()
		h := max(naturals[0].H, naturals[1].H)
		// Re-measure at the granted natural widths so a height-for-width
		// child reports the height Arrange needs, as the horizontal row did.
		for i, ch := range children {
			sz := ch.Measure(render.Constraints{MaxW: naturals[i].W, MaxH: innerMaxH})
			if sz.H > h {
				h = sz.H
			}
		}
		return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
	case 1:
		w0 := (innerW - l.gap()) / 2
		w1 := innerW - l.gap() - w0
		h0 := children[0].Measure(render.Constraints{MaxW: w0, MaxH: innerMaxH}).H
		h1 := children[1].Measure(render.Constraints{MaxW: w1, MaxH: innerMaxH}).H
		return render.Size{W: innerW + pad.Left + pad.Right, H: max(h0, h1) + pad.Top + pad.Bottom}
	default:
		h0 := children[0].Measure(render.Constraints{MaxW: innerW, MaxH: innerMaxH}).H
		h1 := children[1].Measure(render.Constraints{MaxW: innerW, MaxH: innerMaxH}).H
		return render.Size{W: innerW + pad.Left + pad.Right, H: h0 + h1 + l.gap() + pad.Top + pad.Bottom}
	}
}

// MinSize is the floor the row needs without crushing a field: one field's
// minimum wide (the stacked width) and the tallest child minimum high, so
// the floor never exceeds the unbounded Measure.
func (l *rangeRowLayout) MinSize(children []core.Widget) render.Size {
	pad := l.Padding()
	if len(children) != 2 {
		w, h := 0, 0
		for i, ch := range children {
			mn := ch.Base().Hints.Min
			w += mn.W
			if mn.H > h {
				h = mn.H
			}
			if i != len(children)-1 {
				w += l.gap()
			}
		}
		return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
	}
	mins := rangeRowMinWidths(children)
	w := max(mins[0], mins[1])
	h := 0
	for _, ch := range children {
		if mn := ch.Base().Hints.Min.H; mn > h {
			h = mn
		}
	}
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

// Arrange keeps both fields inside the area: side by side at their natural
// widths when they fit, shared equally down to their minimums, otherwise
// stacked with the same gap, each as wide as the row.
func (l *rangeRowLayout) Arrange(children []core.Widget, area render.Rect) {
	if len(children) == 0 {
		return
	}
	pad := l.Padding()
	innerX := area.X + pad.Left
	innerY := area.Y + pad.Top
	innerW := max(0, area.W-pad.Left-pad.Right)
	innerH := max(0, area.H-pad.Top-pad.Bottom)
	if len(children) != 2 {
		x := innerX
		for i, ch := range children {
			nat := ch.Measure(render.Constraints{})
			offY, spanH := core.ApplyAlignCross(nat.H, innerH, ch.Base().Hints.Max.H, core.AlignStretch)
			ch.Layout(render.Rect{X: x, Y: innerY + offY, W: nat.W, H: spanH})
			x += nat.W + l.gap()
			_ = i
		}
		return
	}
	naturals := rangeRowNaturals(children, innerH)
	mins := rangeRowMinWidths(children)
	switch l.rangeRowChoice(children, naturals, mins, innerW) {
	case 0:
		x := innerX
		for i, ch := range children {
			offY, spanH := core.ApplyAlignCross(naturals[i].H, innerH, ch.Base().Hints.Max.H, core.AlignStretch)
			ch.Layout(render.Rect{X: x, Y: innerY + offY, W: naturals[i].W, H: spanH})
			x += naturals[i].W + l.gap()
		}
	case 1:
		w0 := (innerW - l.gap()) / 2
		w1 := innerW - l.gap() - w0
		widths := []int{w0, w1}
		x := innerX
		for i, ch := range children {
			offY, spanH := core.ApplyAlignCross(naturals[i].H, innerH, ch.Base().Hints.Max.H, core.AlignStretch)
			_ = offY
			// Fill the row height, as the horizontal row did, so the wide
			// bounds are unchanged and the shared fields stay inside.
			ch.Layout(render.Rect{X: x, Y: innerY, W: widths[i], H: spanH})
			x += widths[i] + l.gap()
		}
	default:
		h0 := children[0].Measure(render.Constraints{MaxW: innerW, MaxH: innerH}).H
		h1 := children[1].Measure(render.Constraints{MaxW: innerW, MaxH: innerH}).H
		need := h0 + h1 + l.gap()
		if need <= innerH {
			children[0].Layout(render.Rect{X: innerX, Y: innerY, W: innerW, H: h0})
			children[1].Layout(render.Rect{X: innerX, Y: innerY + h0 + l.gap(), W: innerW, H: h1})
			return
		}
		// Tight height: keep both inside by fitting what fits.
		topH := min(h0, innerH)
		botH := max(0, innerH-topH-l.gap())
		children[0].Layout(render.Rect{X: innerX, Y: innerY, W: innerW, H: topH})
		children[1].Layout(render.Rect{X: innerX, Y: innerY + topH + l.gap(), W: innerW, H: botH})
	}
}

var _ core.Layout = (*rangeRowLayout)(nil)
