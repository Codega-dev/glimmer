package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// This file holds the Split look: one pill made of a label segment (entry 0)
// and a square chevron segment, with a hairline divider between them. The
// chevron is the group's own overflow button restyled for this look, so the
// menu machinery (rows re-firing each member's click, ActionPressed) is the
// one CollapseToMenu uses; entries 1..n are parked in the overflow set and
// never laid out or painted as segments. Filled and Outlined share every
// geometry path: both segments wear the group's Variant through the
// connected-corner path, and the look adds one divider. Outlined strips the
// members' own borders and paints one outline round the pill (the segmented
// frame); Filled paints the divider in the on-colour at the disabled-content
// opacity over the fill.

// isSplit reports whether the group paints the split button.
func (bg *ButtonGroup) isSplit() bool { return bg.Look == ButtonGroupSplit }

// splitSegments returns the label entry (-1 when none) and the menu entries.
func (bg *ButtonGroup) splitSegments(shown []int) (label int, rows []int) {
	segs := bg.segmentEntries(shown)
	if len(segs) == 0 {
		return -1, nil
	}
	return segs[0], segs[1:]
}

// syncSplitMenu parks the menu entries in the overflow set, so the existing
// overflow plumbing (Children, Draw, menu rows) serves the chevron. A single
// entry has nothing to open: no chevron.
func (bg *ButtonGroup) syncSplitMenu(rows []int) {
	bg.overflowHidden = nil
	bg.overflowActive = len(rows) > 0
	if len(rows) == 0 {
		return
	}
	bg.overflowHidden = make(map[int]bool, len(rows))
	for _, i := range rows {
		bg.overflowHidden[i] = true
	}
	bg.ensureOverflowBtn()
}

// splitPillHeight is the label segment's natural height: the pill's height
// and the chevron segment's width.
func (bg *ButtonGroup) splitPillHeight(label int) int {
	return bg.buttons[label].Measure(render.Constraints{}).H
}

func (bg *ButtonGroup) measureSplit(shown []int, c render.Constraints) render.Size {
	label, rows := bg.splitSegments(shown)
	if label < 0 {
		bg.clearOverflow()
		return bg.ClampToHints(render.Size{W: 80, H: 32}, c)
	}
	bg.syncSplitMenu(rows)
	sz := bg.buttons[label].Measure(render.Constraints{})
	w := sz.W + bg.addExtent()
	if len(rows) > 0 {
		w += sz.H
	}
	return bg.ClampToHints(render.Size{W: w, H: sz.H}, c)
}

// layoutSplit lays the label segment and the square chevron segment flush.
// The chevron is as wide as the pill is tall; the label takes the rest of the
// grant (its natural width when the grant is unset). Spacers, dividers, Gap,
// Vertical, CollapseToMenu and PinnedCount are ignored.
func (bg *ButtonGroup) layoutSplit(inner render.Rect, shown []int) {
	bg.slotBounds = make([]render.Rect, len(bg.buttons))
	label, rows := bg.splitSegments(shown)
	if label < 0 {
		bg.clearOverflow()
		return
	}
	bg.syncSplitMenu(rows)
	lb := bg.buttons[label]
	nat := lb.Measure(render.Constraints{})
	h := nat.H
	chev := 0
	if len(rows) > 0 {
		chev = h
	}
	lw := nat.W
	if inner.W > 0 {
		lw = max(0, inner.W-chev)
	}
	rect := render.Rect{X: inner.X, Y: inner.Y, W: lw, H: h}
	lb.Layout(rect)
	bg.slotBounds[label] = rect
	if chev > 0 {
		bg.overflowBtn.Layout(render.Rect{X: rect.Right(), Y: inner.Y, W: chev, H: h})
	}
}

// styleSplitMember restyles btn as segment pos of n: the group's Variant with
// the pill's outer corners rounded at radius r and the inner joint square.
func (bg *ButtonGroup) styleSplitMember(btn *Button, pos, n, r int) {
	bv := bg.Variant
	btn.clearStyleSnapshots()
	btn.pinnedCorners = n > 1
	btn.SetVariant(bv)
	tl, tr, bl, br := groupCornerRadii(pos, n, false, r)
	btn.NormalStyle = applyCorners(btn.rNormal, tl, tr, bl, br)
	btn.HoverStyle = applyCorners(btn.rHover, tl, tr, bl, br)
	btn.PressStyle = applyCorners(btn.rPressed, tl, tr, bl, br)
	btn.CheckedStyle = applyCorners(btn.rChecked, tl, tr, bl, br)
	btn.CheckedHoverStyle = applyCorners(btn.rCheckedHover, tl, tr, bl, br)
	btn.CheckedPressStyle = applyCorners(btn.rCheckedPressed, tl, tr, bl, br)
	snaps := []*render.Style{
		btn.NormalStyle, btn.HoverStyle, btn.PressStyle,
		btn.CheckedStyle, btn.CheckedHoverStyle, btn.CheckedPressStyle,
	}
	for _, s := range snaps {
		if s != nil {
			s.TextColor = nil
		}
	}
	if bg.tonesButtons() {
		fg, bgCol := bg.toneColors()
		bg.applyColorTone(btn, bv, fg, bgCol)
		snaps = []*render.Style{
			btn.NormalStyle, btn.HoverStyle, btn.PressStyle,
			btn.CheckedStyle, btn.CheckedHoverStyle, btn.CheckedPressStyle,
		}
	}
	if bv == theme.ButtonOutlined {
		// One outline round the pill, painted by the group.
		for _, s := range snaps {
			if s != nil {
				clear := color.RGBA{}
				s.BorderColor = &clear
			}
		}
	}
	btn.rebuildResolvedStyles()
	btn.applyVisualState()
}

// styleSplit restyles the label and (when there is a menu) the chevron.
func (bg *ButtonGroup) styleSplit(shown []int) {
	label, rows := bg.splitSegments(shown)
	for _, btn := range bg.buttons {
		if btn != nil {
			btn.Checkable = false
		}
	}
	if label < 0 {
		return
	}
	n := 1
	if len(rows) > 0 {
		n = 2
	}
	lb := bg.buttons[label]
	r := baseButtonRadius(lb)
	bg.styleSplitMember(lb, 0, n, r)
	if n == 2 {
		bg.styleSplitChevron(r)
	}
}

// styleSplitChevron turns the overflow button into the chevron segment: the
// icon-only expand_more glyph in the group's Variant, square inner corner.
func (bg *ButtonGroup) styleSplitChevron(r int) {
	b := bg.ensureOverflowBtn()
	b.SetStartIcon(theme.IconExpandMore)
	bg.styleSplitMember(b, 1, 2, r)
}

// drawSplitFrame paints the hairline divider between the segments: for
// Outlined the one pill outline plus the divider in the Outline token; for
// Filled the divider in the label's on-colour at the disabled-content opacity
// over the fill. The divider is 1px wide and inset Space(2) top and bottom.
func (bg *ButtonGroup) drawSplitFrame(s canvas.Surface) {
	label := -1
	for i, b := range bg.buttons {
		if b != nil && i < len(bg.slotBounds) && !bg.slotBounds[i].IsEmpty() {
			label = i
			break
		}
	}
	if label < 0 {
		return
	}
	tk := theme.Active().Tokens
	lr := bg.slotBounds[label]
	pill := lr
	hasMenu := bg.overflowActive && bg.overflowBtn != nil
	if hasMenu {
		cr := bg.overflowBtn.Bounds()
		pill = render.Rect{X: lr.X, Y: lr.Y, W: cr.Right() - lr.X, H: lr.H}
	}
	var col color.RGBA
	if bg.Variant == theme.ButtonOutlined {
		col = tk.Outline
		if !bg.enabled {
			col = render.WithOpacity(tk.OnSurface, render.DisabledContainerOpacity)
		}
		render.DrawRoundedFrame(s, pill, baseButtonRadius(bg.buttons[label]), 1, col)
	} else {
		on := tk.OnPrimary
		if st := bg.buttons[label].EffectiveStyle(); st != nil && st.TextColor != nil {
			on = *st.TextColor
		}
		col = render.WithOpacity(on, render.DisabledContentOpacity)
	}
	if !hasMenu {
		return
	}
	inset := max(0, tk.Space(2))
	x := lr.Right()
	if top, bot := pill.Y+inset, pill.Bottom()-inset; bot > top {
		s.FillRect(image.Rect(x, top, x+1, bot), col)
	}
}
