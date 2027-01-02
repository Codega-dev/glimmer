package inputs

import (
	"github.com/ricochet2200/glimmer/render"
)

// fixedSlots sums the rail's non-foldable fixed chrome on the main axis:
// divider slots at their fixed width. flexCount is the leftover-sharing
// spacer count. Buttons are excluded (callers measure those); hidden
// state cannot apply to nil slots.
func (bg *ButtonGroup) fixedSlots() (fixedMain, fixedCount, flexCount int) {
	for idx := range bg.buttons {
		switch bg.kindAt(idx) {
		case kindDivider:
			fixedMain += bg.dividerWidth()
			fixedCount++
		case kindSpacer:
			flexCount++
		}
	}
	return fixedMain, fixedCount, flexCount
}

// fitEntries resolves which shown entries fit avail along the main axis,
// folding the tail into the overflow menu when gated (CollapseToMenu, not a
// vertical rail, not the pill, and avail positive) and the natural total
// overruns it — the computation Measure and layoutWithin both need before
// laying out slots. Always calls bg.fixedSlots() so its counts are fresh
// for the caller even when nothing folds.
func (bg *ButtonGroup) fitEntries(shown []int, widths map[int]int, avail int, gated bool) (fit []int, ovW, fixedMain, fixedCount, flexCount int) {
	fixedMain, fixedCount, flexCount = bg.fixedSlots()
	fit = shown
	if !gated {
		bg.clearOverflow()
		return fit, 0, fixedMain, fixedCount, flexCount
	}
	total := fixedMain
	for _, i := range shown {
		total += widths[i]
	}
	if total+bg.Gap*max(0, len(shown)+fixedCount+flexCount-1) > avail {
		fit, _ = bg.collapseFit(shown, widths, avail, fixedMain, fixedCount, flexCount)
		ovW = bg.overflowSize().W
	} else {
		bg.clearOverflow()
	}
	return fit, ovW, fixedMain, fixedCount, flexCount
}

// collapseFit greedily fits the leading user-visible entries plus the ⋮
// slot into avail, marking the tail folded. Fixed chrome (dividers, pinned
// spacers) is already spoken for in fixedMain/fixedCount and always kept;
// entries below PinnedCount are never folded. It returns the fitted entry
// indices (in order) and their natural widths.
func (bg *ButtonGroup) collapseFit(shown []int, widths map[int]int, avail, fixedMain, fixedCount, flexCount int) ([]int, int) {
	ovW := bg.overflowSize().W
	fitted := make([]int, 0, len(shown))
	used := fixedMain
	for _, i := range shown {
		w := widths[i]
		// Entries consumed so far plus this one plus the ⋮ slot, with one
		// gap per joint between laid-out slots (flex spacers take no
		// width but each still joins a gap).
		n := len(fitted) + fixedCount + flexCount + 2 // fitted + this + fixed + flex + overflow
		need := used + w + ovW + bg.Gap*max(0, n-1)
		if bg.PinnedCount <= i && need > avail {
			break
		}
		fitted = append(fitted, i)
		used += w
	}
	// Degenerate grant where even pinned chrome plus ⋮ does not fit: keep
	// the historical keep-first-entry behavior so the rail never collapses
	// to a ⋮ that itself does not fit. The kept entry still gets its full
	// unconstrained width, never a narrowed slot.
	if len(fitted) == 0 && len(shown) > 0 {
		alone := fixedMain + ovW + bg.Gap*max(0, fixedCount+flexCount)
		if alone > avail {
			fitted = append(fitted, shown[0])
			used += widths[shown[0]]
		}
	}
	// Whatever didn't fit folds. When nothing fits, the ⋮ stands alone so
	// the actions stay reachable rather than vanishing entirely.
	bg.overflowHidden = nil
	if len(fitted) < len(shown) {
		bg.overflowHidden = map[int]bool{}
		for _, i := range shown[len(fitted):] {
			bg.overflowHidden[i] = true
		}
		bg.overflowActive = true
	} else {
		bg.overflowActive = false
	}
	return fitted, used
}

// addExtent returns the strip-end reservation for the host "+"
// affordance: addButtonExtent() with an add subscriber, else 0.
func (bg *ButtonGroup) addExtent() int {
	if bg.designerAddPub.HasSubscribers() {
		return addButtonExtent()
	}
	return 0
}

// Measure reports the group's natural size. A switch is n equal segments,
// each as wide as its widest label, so its natural width is n × the widest
// member: no label truncates at natural size.
func (bg *ButtonGroup) Measure(c render.Constraints) render.Size {
	bg.flushStyles()
	bg.applyVerticalAlign()
	if bg.waitingData() || bg.failedData() {
		h := 80
		if c.MaxH > 0 && h > c.MaxH {
			h = c.MaxH
		}
		return bg.ClampToHints(render.Size{W: c.MaxW, H: h}, c)
	}
	shown := bg.userShown()
	if len(shown) == 0 {
		// Even an empty group reserves room for the "+" so the host can
		// add the first button.
		if e := bg.addExtent(); e > 0 {
			if bg.Vertical {
				return bg.ClampToHints(render.Size{W: 80, H: e}, c)
			}
			return bg.ClampToHints(render.Size{W: e, H: 32}, c)
		}
		if bg.Vertical {
			return bg.ClampToHints(render.Size{W: 32, H: 80}, c)
		}
		return bg.ClampToHints(render.Size{W: 80, H: 32}, c)
	}
	if bg.isSplit() {
		return bg.measureSplit(shown, c)
	}
	if bg.isSegmented() {
		return bg.measureSegmented(shown, c)
	}
	if bg.Vertical {
		// Vertical rails never collapse into a menu; hidden entries simply
		// take no space. Fixed slots (dividers, pinned spacers) add their
		// height like any member; flex spacers take no natural space.
		maxW, totalH := 0, 0
		for _, i := range shown {
			sz := bg.buttons[i].Measure(render.Constraints{MaxW: c.MaxW, MaxH: c.MaxH})
			if sz.W > maxW {
				maxW = sz.W
			}
			totalH += sz.H
		}
		fixedH, fixedCount, flexCount := bg.fixedSlots()
		nMembers := len(shown) + fixedCount + flexCount
		totalH += fixedH + bg.Gap*max(0, nMembers-1) + bg.addExtent()
		return bg.ClampToHints(render.Size{W: maxW, H: totalH}, c)
	}
	// The switch measures every segment at the widest label's width: Layout
	// divides the grant equally, so the natural width must be n × the widest
	// member or the wider labels would ellipsise at natural size.
	if bg.isPill() {
		n, widest, maxH := 0, 0, 0
		for _, i := range shown {
			sz := bg.buttons[i].Measure(render.Constraints{MaxH: c.MaxH})
			n++
			if sz.W > widest {
				widest = sz.W
			}
			if sz.H > maxH {
				maxH = sz.H
			}
		}
		return bg.ClampToHints(render.Size{W: n*widest + bg.addExtent(), H: maxH}, c)
	}
	widths := make(map[int]int, len(shown))
	maxH := 0
	for _, i := range shown {
		sz := bg.buttons[i].Measure(render.Constraints{MaxH: c.MaxH})
		widths[i] = sz.W
		if sz.H > maxH {
			maxH = sz.H
		}
	}
	gated := bg.CollapseToMenu && !bg.isPill() && !bg.isSegmented() && c.MaxW > 0
	fit, ovW, fixedMain, fixedCount, flexCount := bg.fitEntries(shown, widths, c.MaxW, gated)
	nSlots := len(fit) + fixedCount + flexCount
	if bg.overflowActive {
		nSlots++
	}
	totalW := ovW + bg.addExtent() + fixedMain
	for _, i := range fit {
		totalW += widths[i]
	}
	totalW += bg.Gap * max(0, nSlots-1)
	return bg.ClampToHints(render.Size{W: totalW, H: maxH}, c)
}
func (bg *ButtonGroup) Layout(r render.Rect) {
	bg.layoutWithin(r, r)
	bg.layoutDataError()
}

// layoutWithin takes bounds as the group's own rect and lays the buttons out
// within r. A scrolling host (an overflowing vertical TabView rail) lays the
// buttons out over the full, scrolled content while the group's bounds stay
// the visible viewport, so hit-testing clips to what is on screen. Doing both
// in one call matters: laying out at the content rect and then resetting the
// bounds moved them twice per pass, which invalidated every frame.
func (bg *ButtonGroup) layoutWithin(bounds, r render.Rect) {
	bg.flushStyles()
	// SetBounds dirties on a geometry change; no blanket repaint.
	bg.SetBounds(bounds)
	bg.applyVerticalAlign()
	// Lay buttons within the area minus the strip-end "+" reservation.
	inner := r
	if e := bg.addExtent(); e > 0 {
		if bg.Vertical {
			inner.H -= e
		} else {
			inner.W -= e
		}
	}
	// Natural sizes of the user-visible entries.
	shown := bg.userShown()
	if bg.isSplit() {
		bg.layoutSplit(inner, shown)
		return
	}
	widths := make(map[int]int, len(shown))
	heights := make(map[int]int, len(shown))
	for _, i := range shown {
		// Collapse accounting needs the full unconstrained width at row
		// height (the overflow ⋮ comes from overflowSize); a tight row
		// MaxW would install the hug cap and disagree with the slot grant.
		// Vertical rails keep their width-constrained measure unchanged.
		var sz render.Size
		if bg.Vertical {
			sz = bg.buttons[i].Measure(render.Constraints{MaxW: inner.W, MaxH: inner.H})
		} else {
			sz = bg.buttons[i].Measure(render.Constraints{MaxH: inner.H})
		}
		widths[i], heights[i] = sz.W, sz.H
	}
	// Fold the tail when collapsing. The switch and the segmented strip never
	// collapse — the switch divides the granted width equally, the strip tiles
	// its natural widths — and spacers (nil entries) never fold.
	gated := !bg.Vertical && !bg.isPill() && !bg.isSegmented() && bg.CollapseToMenu && inner.W > 0
	fit, ovW, fixedMain, fixedCount, flexCount := bg.fitEntries(shown, widths, inner.W, gated)
	// The segmented strip tiles its natural widths (or divides a wider
	// grant equally); spacers, dividers, Gap and CollapseToMenu are ignored.
	if bg.isSegmented() {
		bg.layoutSegmented(inner, shown)
		return
	}
	// The switch divides the granted width into equal segments (the last
	// takes the integer-division remainder so the row fills exactly).
	// Spacers hold no width in a switch — a switch is destinations only.
	if bg.isPill() {
		bg.clearOverflow()
		bg.slotBounds = make([]render.Rect, len(bg.buttons))
		var segs []int
		for _, i := range shown {
			if bg.buttons[i] != nil {
				segs = append(segs, i)
			}
		}
		if len(segs) == 0 {
			return
		}
		n := len(segs)
		x := inner.X
		for k, i := range segs {
			w := inner.W / n
			if k == n-1 {
				w = inner.X + inner.W - x
			}
			if w < 0 {
				w = 0
			}
			rect := render.Rect{X: x, Y: inner.Y, W: w, H: inner.H}
			bg.buttons[i].Layout(rect)
			bg.slotBounds[i] = rect
			x += w
		}
		return
	}
	fitSet := make(map[int]bool, len(fit))
	for _, i := range fit {
		fitSet[i] = true
	}
	used := ovW + fixedMain
	for _, i := range fit {
		// Main-axis extent: heights on a vertical rail, widths otherwise.
		if bg.Vertical {
			used += heights[i]
		} else {
			used += widths[i]
		}
	}
	// Hidden entries take no slot of their own, but their space is kept in
	// the flex accounting so a spacer does not expand to absorb it and the
	// entries after the hidden one shift up into its old slot.
	for i, btn := range bg.buttons {
		if btn == nil || btn.Base().IsVisible() {
			continue
		}
		if bg.Vertical {
			if heights[i] == 0 {
				sz := btn.Measure(render.Constraints{MaxW: inner.W, MaxH: inner.H})
				heights[i] = sz.H
			}
			used += heights[i]
		} else {
			if widths[i] == 0 {
				sz := btn.Measure(render.Constraints{MaxH: inner.H})
				widths[i] = sz.W
			}
			used += widths[i]
		}
	}
	// Ordered slots: fitted entries, fixed slots, and flex spacers in
	// index order, overflow last. Gaps join consecutive slots.
	nSlots := len(fit) + fixedCount + flexCount
	if bg.overflowActive {
		nSlots++
	}
	avail := inner.W
	if bg.Vertical {
		avail = inner.H
	}
	leftover := avail - used - bg.Gap*max(0, nSlots-1)
	if leftover < 0 {
		leftover = 0
	}
	spacerEach := 0
	if flexCount > 0 {
		spacerEach = leftover / flexCount
	}
	bg.slotBounds = make([]render.Rect, len(bg.buttons))
	if !bg.Vertical {
		x := inner.X
		for i, btn := range bg.buttons {
			if bg.overflowHidden[i] {
				continue
			}
			if btn == nil {
				w := spacerEach
				if bg.kindAt(i) == kindDivider {
					w = bg.dividerWidth()
				}
				bg.slotBounds[i] = render.Rect{X: x, Y: inner.Y, W: w, H: inner.H}
				x += w + bg.Gap
				continue
			}
			if !btn.Base().IsVisible() {
				continue
			}
			rect := render.Rect{X: x, Y: inner.Y, W: widths[i], H: inner.H}
			btn.Layout(rect)
			bg.slotBounds[i] = rect
			x += widths[i] + bg.Gap
		}
		if bg.overflowActive && bg.overflowBtn != nil {
			bg.overflowBtn.Layout(render.Rect{X: x, Y: inner.Y, W: ovW, H: inner.H})
		}
		return
	}
	y := inner.Y
	for i, btn := range bg.buttons {
		if btn == nil {
			h := spacerEach
			if bg.kindAt(i) == kindDivider {
				h = bg.dividerWidth()
			}
			bg.slotBounds[i] = render.Rect{X: inner.X, Y: y, W: inner.W, H: h}
			y += h + bg.Gap
			continue
		}
		if !btn.Base().IsVisible() {
			continue
		}
		rect := render.Rect{X: inner.X, Y: y, W: inner.W, H: heights[i]}
		btn.Layout(rect)
		bg.slotBounds[i] = rect
		y += heights[i] + bg.Gap
	}
}

// EntryBounds returns the layout slot for the entry at idx, regardless of
// kind. Real buttons get their own Bounds(); spacers get the leftover
// rectangle they were given on the main axis. Returns the empty rect when
// idx is out of range or Layout hasn't been called yet.
func (bg *ButtonGroup) EntryBounds(idx int) render.Rect {
	if idx < 0 || idx >= len(bg.slotBounds) {
		return render.Rect{}
	}
	return bg.slotBounds[idx]
}
