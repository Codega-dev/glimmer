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
	// dropped marks the progress values the row left out: they take no
	// width, no gap and no place, so the trailing avatars stay at the edge.
	dropped []bool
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

// skips reports whether child i takes no room in the row: an ignored child
// (a tooltip) or a progress value the row left out.
func (l *kanbanRowLayout) skips(i int) bool {
	if l.role(i) == kanbanRowIgnored {
		return true
	}
	return i < len(l.dropped) && l.dropped[i]
}

// contentWidth is the row's width for the given child widths: every child
// that is not skipped, plus one spacing between neighbours.
func (l *kanbanRowLayout) contentWidth(widths []int) int {
	w, count := 0, 0
	for i := range widths {
		if l.skips(i) {
			continue
		}
		count++
		w += widths[i]
	}
	if count > 1 {
		w += l.Spacing * (count - 1)
	}
	return w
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
	minW := make([]int, n)
	l.dropped = make([]bool, n)
	count := 0
	for i, ch := range children {
		if l.role(i) == kanbanRowIgnored {
			continue
		}
		count++
		sz := ch.Measure(render.Constraints{MaxH: innerH})
		widths[i] = sz.W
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
	overflow := l.contentWidth(widths) - innerW
	if innerW > 0 && overflow > 0 {
		overflow = l.shrinkRole(widths, minW, kanbanRowSpacer, overflow, false)
		overflow = l.dropEmptySpacer(widths, innerW, overflow)
		overflow = l.shrinkRole(widths, minW, kanbanRowCaption, overflow, false)
		if l.Compact {
			overflow = l.shrinkRole(widths, minW, kanbanRowProgress, overflow, true)
		}
		overflow = l.shrinkLongest(widths, minW, kanbanRowChip, overflow)
		overflow = l.shrinkRole(widths, minW, kanbanRowBadge, overflow, false)
		if l.Compact {
			l.dropProgress(widths, innerW)
			// Dropping a progress value frees its width and the gap beside
			// it; any space that leaves goes to the row's growable piece so
			// the avatars keep to the trailing edge.
			if left := l.contentWidth(widths) - innerW; left < 0 {
				l.grow(widths, -left)
			}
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

// dropEmptySpacer takes back the gap beside a spacer that has no width left.
// A spacer already at zero has nothing more to give as width, yet it still
// holds a gap on each side of it; while the row overflows, that gap is the
// next thing to go, before a caption, a chip or the badge loses any of its own
// width. Without it a row one pixel too narrow for its pieces (a lane at its
// minimum width, a badge a pixel wider under another text engine) took that
// pixel from the badge, which must keep its natural width.
func (l *kanbanRowLayout) dropEmptySpacer(widths []int, innerW, overflow int) int {
	for i := range widths {
		if overflow <= 0 {
			break
		}
		if l.role(i) != kanbanRowSpacer || l.dropped[i] || widths[i] != 0 {
			continue
		}
		l.dropped[i] = true
		overflow = l.contentWidth(widths) - innerW
	}
	return overflow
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
// while the row still does not fit: a dropped value takes no width and no
// gap, so the remaining children close up.
func (l *kanbanRowLayout) dropProgress(widths []int, innerW int) {
	for l.contentWidth(widths) > innerW {
		i := -1
		for k := len(widths) - 1; k >= 0; k-- {
			if l.role(k) == kanbanRowProgress && !l.dropped[k] {
				i = k
				break
			}
		}
		if i < 0 {
			return
		}
		l.dropped[i] = true
		widths[i] = 0
	}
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
		if l.role(i) == kanbanRowProgress && !l.dropped[i] {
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
		if l.skips(i) {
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
		if l.dropped[i] {
			// Left out: a zero-width place at the current x, so it paints
			// nothing and takes no gap.
			ch.Layout(render.Rect{X: x, Y: inner.Y})
			continue
		}
		offY, spanH := core.ApplyAlignCross(sizes[i].H, inner.H, ch.Base().Hints.Max.H, core.AlignCenter)
		ch.Layout(render.Rect{X: x, Y: inner.Y + offY, W: widths[i], H: spanH})
		x += widths[i] + l.Spacing
	}
}
