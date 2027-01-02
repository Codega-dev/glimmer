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

var (
	_ core.AlignInsetter = (*HorizontalLayout)(nil)
	_ core.AlignMeasurer = (*HorizontalLayout)(nil)
)

func (hl *HorizontalLayout) SetCrossAlign(align core.Align) { hl.CrossAlign = align }

// Measure reports the row's natural size. Its height is the shared alignment
// band plus the room the children keep above and below it (see AlignInsets and
// MeasureAligned), so a labelled field and a helper row beside it can make the
// row taller than any single child without cutting either.
func (hl *HorizontalLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	sz, _, _ := hl.MeasureAligned(children, c)
	return sz
}

// MeasureAligned is Measure plus the room the row keeps above and below its
// shared alignment band (including the layout's own Padding), computed in the
// same pass. Measure and Arrange share the band calculation, so they always
// agree.
func (hl *HorizontalLayout) MeasureAligned(children []core.Widget, c render.Constraints) (size render.Size, top, bottom int) {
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
		w := 0
		widths := make([]int, len(children))
		sizes := make([]render.Size, len(children))
		for i, ch := range children {
			sz := ch.Measure(inner)
			sizes[i] = sz
			widths[i] = sz.W
			w += sz.W
			if i != len(children)-1 {
				w += hl.Spacing
			}
		}
		info := hl.measureAlignBand(children, widths, sizes)
		top, bottom = layoutInsets(info.above, info.below, pad)
		return render.Size{W: w + pad.Left + pad.Right, H: info.above + info.band + info.below + pad.Top + pad.Bottom}, top, bottom
	}

	// The width stays the children's natural widths summed (a Container
	// relies on that to report content wider than its constraint); the
	// height is the shared band plus the insets at the widths Arrange will
	// grant them, so a height-for-width child shrunk to fit is not laid out
	// shorter than its content.
	natural, widths, sizes := hl.resolveWidths(children, inner, inner.MaxW, inner.MaxH)
	w := 0
	for i := range children {
		w += natural[i].W
		if i != len(children)-1 {
			w += hl.Spacing
		}
	}
	info := hl.measureAlignBand(children, widths, sizes)
	top, bottom = layoutInsets(info.above, info.below, pad)
	return render.Size{W: w + pad.Left + pad.Right, H: info.above + info.band + info.below + pad.Top + pad.Bottom}, top, bottom
}

// AlignInsets reports the room the row keeps above and below its shared
// alignment band at the width the row is granted (including the layout's own
// Padding). It resolves the children's granted widths the same way Measure and
// Arrange do, so the insets follow the width each child actually gets — a
// wrapping error row is counted at the width it wraps to, not a natural width.
func (hl *HorizontalLayout) AlignInsets(children []core.Widget, width int) (top, bottom int) {
	if len(children) == 0 {
		return 0, 0
	}
	pad := hl.Padding()
	widths := make([]int, len(children))
	var sizes []render.Size
	if width > 0 {
		innerW := max(0, width-pad.Left-pad.Right)
		if innerW > 0 {
			_, widths, sizes = hl.resolveWidths(children, render.Constraints{MaxW: innerW}, innerW, 0)
		}
	} else {
		for i, ch := range children {
			widths[i] = ch.Measure(render.Constraints{}).W
		}
	}
	info := hl.measureAlignBand(children, widths, sizes)
	if info.above == 0 && info.below == 0 {
		return 0, 0
	}
	return info.above + pad.Top, info.below + pad.Bottom
}

// alignBand is the shared alignment band Measure and Arrange both use: the
// room from each child's alignment box, and the boxes' tallest height.
type alignBand struct {
	tops, bottoms      []int
	above, band, below int
}

// measureAlignBand reads every child's alignment box at the width it is
// granted and combines them into one shared band. A child with no insets is
// measured by its full height.
func (hl *HorizontalLayout) measureAlignBand(children []core.Widget, widths []int, sizes []render.Size) alignBand {
	b := alignBand{tops: make([]int, len(children)), bottoms: make([]int, len(children))}
	for i, ch := range children {
		top, bottom := alignInsetsOf(ch, widths[i])
		b.tops[i], b.bottoms[i] = top, bottom
		box := 0
		if i < len(sizes) && sizes[i].H > 0 {
			box = sizes[i].H - top - bottom
			if box < 0 {
				box = 0
			}
		}
		if top > b.above {
			b.above = top
		}
		if bottom > b.below {
			b.below = bottom
		}
		if box > b.band {
			b.band = box
		}
	}
	return b
}

func alignInsetsOf(w core.Widget, width int) (top, bottom int) {
	if ab, ok := w.(core.AlignBoxer); ok {
		top, bottom = ab.AlignInsets(width)
		if top < 0 {
			top = 0
		}
		if bottom < 0 {
			bottom = 0
		}
	}
	return top, bottom
}

func fillsAlignBand(w core.Widget) bool {
	_, ok := w.(core.AlignBandFiller)
	return ok
}

func layoutInsets(above, below int, pad render.Box) (top, bottom int) {
	if above == 0 && below == 0 {
		return 0, 0
	}
	return above + pad.Top, below + pad.Bottom
}

// MinSize mirrors VerticalLayout.MinSize on the horizontal axis: the main-axis
// floor is the sum of the children's Min.W plus inter-child spacing, and the
// cross-axis floor is the shared band the children's minimum alignment boxes
// need plus the insets above and below it.
func (hl *HorizontalLayout) MinSize(children []core.Widget) render.Size {
	pad := hl.Padding()
	w, above, band, below := 0, 0, 0, 0
	for i, ch := range children {
		mn := ch.Base().Hints.Min
		top, bottom := alignInsetsOf(ch, 0)
		box := mn.H - top - bottom
		if box < 0 {
			box = 0
		}
		if top > above {
			above = top
		}
		if bottom > below {
			below = bottom
		}
		if box > band {
			band = box
		}
		w += mn.W
		if i != len(children)-1 {
			w += hl.Spacing
		}
	}
	return render.Size{W: w + pad.Left + pad.Right, H: above + band + below + pad.Top + pad.Bottom}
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
	band := hl.measureAlignBand(children, widths, sizes)
	needed := band.above + band.band + band.below
	bandAvail := innerH - band.above - band.below

	x := innerX
	for i, ch := range children {
		maxH := ch.Base().Hints.Max.H
		if innerH < needed {
			// The row was given less height than its children need: fall back
			// to the old cross-axis placement so nothing moves that did not
			// have to.
			offY, spanH := core.ApplyAlignCross(sizes[i].H, innerH, maxH, hl.CrossAlign)
			ch.Layout(render.Rect{X: x, Y: innerY + offY, W: widths[i], H: spanH})
			x += widths[i] + hl.Spacing
			continue
		}
		top, bottom := band.tops[i], band.bottoms[i]
		boxNat := sizes[i].H - top - bottom
		if boxNat < 0 {
			boxNat = 0
		}
		if hl.CrossAlign == core.AlignStretch {
			if top > 0 || bottom > 0 || fillsAlignBand(ch) {
				_, boxSpan := core.ApplyAlignCross(boxNat, bandAvail, maxH, core.AlignStretch)
				ch.Layout(render.Rect{X: x, Y: innerY + band.above - top, W: widths[i], H: top + boxSpan + bottom})
			} else {
				// Containers and separators keep filling the whole row.
				offY, spanH := core.ApplyAlignCross(sizes[i].H, innerH, maxH, core.AlignStretch)
				ch.Layout(render.Rect{X: x, Y: innerY + offY, W: widths[i], H: spanH})
			}
		} else {
			boxOff, boxSpan := core.ApplyAlignCross(boxNat, bandAvail, maxH, hl.CrossAlign)
			ch.Layout(render.Rect{X: x, Y: innerY + band.above + boxOff - top, W: widths[i], H: top + boxSpan + bottom})
		}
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
