package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// kanbanProgressBar is a ProgressBar that leaves itself out while it is
// narrower than Space(8): at that width the bar reads as a stray dot, so the
// body row drops it and keeps its text.
type kanbanProgressBar struct {
	*ProgressBar
}

func (b kanbanProgressBar) Draw(s canvas.Surface) {
	if b.ProgressBar.Bounds().W < theme.Active().Tokens.Space(8) {
		return
	}
	b.ProgressBar.Draw(s)
}

// kanbanRowPiece is what one body-row child gives way as, in the order the
// row takes width back: the spacer (empty space) first, then the caption,
// then at Compact the progress bars, then the label chips (longest first),
// then the badge. The avatars, the progress texts and ignored children
// (a tooltip) never give way.
type kanbanRowPiece int

const (
	kanbanRowFixed kanbanRowPiece = iota
	kanbanRowBadge
	kanbanRowChip
	kanbanRowCaption
	kanbanRowProgress
	kanbanRowSpacer
	kanbanRowIgnored
)

// kanbanRowLayout lays out a tile's body row: children left to right, centred
// on the cross axis, with the give-way order of kanbanRowPiece when the row is
// narrower than its children. Ignored children take no width and no gap.
type kanbanRowLayout struct {
	core.BaseLayout
	Spacing int
	// Compact is the tile's density: progress children are on the row only at
	// Compact, where their bars give way before the chips.
	Compact bool
	pieces  []kanbanRowPiece
}

func newKanbanRowLayout(spacing int) *kanbanRowLayout {
	return &kanbanRowLayout{Spacing: spacing}
}

// add records the next child's piece.
func (l *kanbanRowLayout) add(p kanbanRowPiece) { l.pieces = append(l.pieces, p) }

// role is child i's piece; an unrecorded child is fixed.
func (l *kanbanRowLayout) role(i int) kanbanRowPiece {
	if i < 0 || i >= len(l.pieces) {
		return kanbanRowFixed
	}
	return l.pieces[i]
}

// plan resolves every child's width for innerW. Natural widths come first;
// an overflow then gives way in order (spacer, caption, compact progress
// bars, longest chip, badge, then the last progress values), and spare width
// grows the first stretchable piece. It returns the widths and each child's
// size at its width.
func (l *kanbanRowLayout) plan(children []core.Widget, innerW, innerH int) (widths []int, sizes []render.Size) {
	n := len(children)
	widths = make([]int, n)
	sizes = make([]render.Size, n)
	nat := make([]int, n)
	minW := make([]int, n)
	count := 0
	for i, ch := range children {
		if l.role(i) == kanbanRowIgnored {
			continue
		}
		count++
		sz := ch.Measure(render.Constraints{MaxH: innerH})
		nat[i], widths[i] = sz.W, sz.W
		minW[i] = ch.Base().Hints.Min.W
		switch l.role(i) {
		case kanbanRowCaption, kanbanRowSpacer:
			minW[i] = 0
		case kanbanRowFixed:
			minW[i] = sz.W
		}
	}
	if count == 0 {
		return widths, sizes
	}
	spacing := 0
	if count > 1 {
		spacing = l.Spacing * (count - 1)
	}
	total := spacing
	for i := range children {
		if l.role(i) != kanbanRowIgnored {
			total += widths[i]
		}
	}
	overflow := total - innerW
	if innerW > 0 && overflow > 0 {
		overflow = l.shrinkRole(widths, minW, kanbanRowSpacer, overflow, false)
		overflow = l.shrinkRole(widths, minW, kanbanRowCaption, overflow, false)
		if l.Compact {
			overflow = l.shrinkRole(widths, minW, kanbanRowProgress, overflow, true)
		}
		overflow = l.shrinkLongest(widths, minW, kanbanRowChip, overflow)
		overflow = l.shrinkRole(widths, minW, kanbanRowBadge, overflow, false)
		if l.Compact {
			overflow = l.dropProgress(widths, overflow)
		}
	} else if innerW > 0 && overflow < 0 {
		l.grow(widths, -overflow)
	}
	for i, ch := range children {
		if l.role(i) == kanbanRowIgnored {
			continue
		}
		sizes[i] = ch.Measure(render.Constraints{MaxW: widths[i], MaxH: innerH})
	}
	return widths, sizes
}

// shrinkRole takes up to overflow from the children of one piece, each down
// to its minimum, in row order or (lastFirst) from the row's end.
func (l *kanbanRowLayout) shrinkRole(widths, minW []int, role kanbanRowPiece, overflow int, lastFirst bool) int {
	for k := 0; k < len(widths) && overflow > 0; k++ {
		i := k
		if lastFirst {
			i = len(widths) - 1 - k
		}
		if l.role(i) != role {
			continue
		}
		room := widths[i] - minW[i]
		if room <= 0 {
			continue
		}
		take := min(room, overflow)
		widths[i] -= take
		overflow -= take
	}
	return overflow
}

// shrinkLongest takes up to overflow from the widest chip first, so a short
// label keeps its text while a longer one still has more to give.
func (l *kanbanRowLayout) shrinkLongest(widths, minW []int, role kanbanRowPiece, overflow int) int {
	for overflow > 0 {
		longest := -1
		for i := range widths {
			if l.role(i) != role || widths[i] <= minW[i] {
				continue
			}
			if longest < 0 || widths[i] > widths[longest] {
				longest = i
			}
		}
		if longest < 0 {
			break
		}
		take := min(widths[longest]-minW[longest], overflow)
		widths[longest] -= take
		overflow -= take
	}
	return overflow
}

// dropProgress leaves the last progress values out, field back to field,
// while they still do not fit.
func (l *kanbanRowLayout) dropProgress(widths []int, overflow int) int {
	for i := len(widths) - 1; i >= 0 && overflow > 0; i-- {
		if l.role(i) != kanbanRowProgress {
			continue
		}
		overflow -= widths[i]
		widths[i] = 0
	}
	return overflow
}

// grow gives spare width to the first stretchable piece: the spacer, else the
// caption, else the progress bars (shared by their natural width).
func (l *kanbanRowLayout) grow(widths []int, spare int) {
	for _, role := range []kanbanRowPiece{kanbanRowSpacer, kanbanRowCaption} {
		for i := range widths {
			if l.role(i) == role {
				widths[i] += spare
				return
			}
		}
	}
	var bars []int
	total := 0
	for i := range widths {
		if l.role(i) == kanbanRowProgress {
			bars = append(bars, i)
			total += widths[i]
		}
	}
	if len(bars) == 0 || total <= 0 {
		return
	}
	left := spare
	for k, i := range bars {
		share := spare * widths[i] / total
		if k == len(bars)-1 {
			share = left
		}
		widths[i] += share
		left -= share
	}
}

func (l *kanbanRowLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	pad := l.Padding()
	innerW, innerH := 0, 0
	if c.MaxW > 0 {
		innerW = max(0, c.MaxW-pad.Left-pad.Right)
	}
	if c.MaxH > 0 {
		innerH = max(0, c.MaxH-pad.Top-pad.Bottom)
	}
	widths, sizes := l.plan(children, innerW, innerH)
	w, h, count := 0, 0, 0
	for i := range children {
		if l.role(i) == kanbanRowIgnored {
			continue
		}
		count++
		w += widths[i]
		if sizes[i].H > h {
			h = sizes[i].H
		}
	}
	if count > 1 {
		w += l.Spacing * (count - 1)
	}
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

func (l *kanbanRowLayout) MinSize(children []core.Widget) render.Size {
	pad := l.Padding()
	w, h, count := 0, 0, 0
	for i, ch := range children {
		if l.role(i) == kanbanRowIgnored {
			continue
		}
		count++
		mn := ch.Base().Hints.Min
		switch l.role(i) {
		case kanbanRowCaption, kanbanRowSpacer:
			mn.W = 0
		}
		w += mn.W
		if mn.H > h {
			h = mn.H
		}
	}
	if count > 1 {
		w += l.Spacing * (count - 1)
	}
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

func (l *kanbanRowLayout) Arrange(children []core.Widget, area render.Rect) {
	pad := l.Padding()
	inner := render.Rect{
		X: area.X + pad.Left,
		Y: area.Y + pad.Top,
		W: max(0, area.W-pad.Left-pad.Right),
		H: max(0, area.H-pad.Top-pad.Bottom),
	}
	widths, sizes := l.plan(children, inner.W, inner.H)
	x := inner.X
	for i, ch := range children {
		if l.role(i) == kanbanRowIgnored {
			ch.Layout(render.Rect{X: inner.X, Y: inner.Y})
			continue
		}
		offY, spanH := core.ApplyAlignCross(sizes[i].H, inner.H, ch.Base().Hints.Max.H, core.AlignCenter)
		ch.Layout(render.Rect{X: x, Y: inner.Y + offY, W: widths[i], H: spanH})
		x += widths[i] + l.Spacing
	}
}
