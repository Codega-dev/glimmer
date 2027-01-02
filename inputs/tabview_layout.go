package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func (tv *TabView) relayout() {
	if b := tv.Bounds(); !b.IsEmpty() {
		tv.Layout(b)
	}
}

// Children exposes the live rail — the tab buttons (via the group), or the
// step rail while Stepper mode shows it — the StackedWidget, any close
// buttons, and the strip-end add button while showAddButton() is true, so
// the dispatcher routes events to them for hover state and click
// handling. The rail that is not showing is held but never routed to.
func (tv *TabView) Children() []core.Widget {
	var children []core.Widget
	if tv.stepperRail() {
		children = []core.Widget{tv.steps, tv.stack}
	} else {
		children = append(tv.group.Children(), tv.stack)
	}
	for _, cb := range tv.closeButtons {
		if cb != nil {
			children = append(children, cb)
		}
	}
	if tv.showAddButton() && tv.addButton != nil {
		children = append(children, tv.addButton)
	}
	if tv.showStripMenu() && tv.menuButton != nil {
		children = append(children, tv.menuButton)
	}
	return tv.dataErrorChildren(children)
}

// AllChildren returns every child the TabView owns, both rails included,
// so subtree walks (unmount, lookup by id) reach the rail that is not
// currently showing.
//
// The tab rail is listed as the group itself, not as the group's buttons the
// way Children does for event routing: the group is a widget the TabView
// owns, with a theme hook of its own, and a walk handed only its buttons
// never unmounts it. The buttons are still reached, through the group.
func (tv *TabView) AllChildren() []core.Widget {
	children := []core.Widget{tv.group, tv.steps, tv.stack}
	for _, cb := range tv.closeButtons {
		if cb != nil {
			children = append(children, cb)
		}
	}
	if tv.addButton != nil {
		children = append(children, tv.addButton)
	}
	if tv.menuButton != nil {
		children = append(children, tv.menuButton)
	}
	if tv.dataErr != nil {
		children = append(children, core.Widget(tv.dataErr))
	}
	return children
}
func (tv *TabView) Measure(c render.Constraints) render.Size {
	if tv.inline() {
		return tv.measureInline(c)
	}
	stackSz := tv.stack.Measure(render.Constraints{MaxW: c.MaxW, MaxH: c.MaxH})
	if tv.Vertical {
		// Forward the orientation so the group's Measure stacks button
		// heights instead of summing widths.
		tv.group.Vertical = true
		railW := tv.effectiveRailWidth()
		railMeasW := max(0, railW-8)
		var railNat render.Size
		if tv.stepperRail() {
			railNat = tv.measureStepRail(railMeasW, c.MaxH)
		} else {
			railNat = tv.group.Measure(render.Constraints{MaxW: railMeasW, MaxH: c.MaxH})
		}
		natural := render.Size{W: railW + 200, H: railNat.H + 8}
		if w := railW + stackSz.W; w > natural.W {
			natural.W = w
		}
		if stackSz.H > natural.H {
			natural.H = stackSz.H
		}
		return tv.ClampToHints(natural, c)
	}
	// Strip natural width = sum of per-tab slots (label + close + badge
	// gutter) so the widget reports an honest size to its host. Without
	// this the shots/measurement path falls back to the stack's natural
	// width, which is unrelated to how wide the strip actually needs to
	// be, and labels at the strip tail get clipped.
	stripNat := tv.stripNaturalWidth(c.MaxH)
	natural := render.Size{W: stripNat, H: tv.StripHeight + 100}
	if stackSz.W > natural.W {
		natural.W = stackSz.W
	}
	if natural.W < 200 {
		natural.W = 200
	}
	if h := tv.StripHeight + stackSz.H; h > natural.H {
		natural.H = h
	}
	return tv.ClampToHints(natural, c)
}

// inline reports the Inline shape, which only a horizontal strip has.
func (tv *TabView) inline() bool { return tv.Inline && !tv.Vertical }

// inlineGap is the space between an Inline strip and its page: with no
// surface change under the strip, the gap is what sets the page apart.
func (tv *TabView) inlineGap() int {
	if !tv.inline() {
		return 0
	}
	return theme.Active().Tokens.Space(theme.GapUnitDefault)
}

// measureInline is the strip and the open page, whatever the hidden pages
// would need.
func (tv *TabView) measureInline(c render.Constraints) render.Size {
	natural := render.Size{W: tv.stripNaturalWidth(c.MaxH), H: tv.StripHeight + tv.inlineGap()}
	if p := tv.stack.ActivePage(); p != nil {
		sz := p.Measure(render.Constraints{MaxW: c.MaxW, MaxH: max(0, c.MaxH-natural.H)})
		natural.W, natural.H = max(natural.W, sz.W), natural.H+sz.H
	}
	return tv.ClampToHints(natural, c)
}

// stripNaturalWidth sums the per-tab slot widths (label natural + close
// gutter + badge gutter) plus the host "+" slot when present. Used
// by Measure so the TabView reports a width that actually fits its
// labels — otherwise the shots renderer (and any other host that asks
// for a natural-size layout) shrinks the strip and tail tabs clip.
func (tv *TabView) stripNaturalWidth(maxH int) int {
	total := 0
	if maxH <= 0 {
		maxH = tv.StripHeight
	}
	for i := 0; i < tv.group.Len(); i++ {
		if tv.tabHiddenAt(i) {
			continue
		}
		btn := tv.group.Button(i)
		if btn == nil {
			continue
		}
		sz := btn.Measure(render.Constraints{MaxW: 1 << 14, MaxH: maxH})
		total += sz.W + tv.closeWidthAt(i) + tv.badgeWidthAt(i)
	}
	total += tv.stripEndReserve()
	return total
}

// effectiveRailWidth resolves the vertical-mode rail width. RailWidth
// is honoured when set explicitly. When IconOnly is true and RailWidth
// is at its default (160), narrow to 48 — just wide enough to seat the
// 18dp icon glyph with breathing room for the state-layer hover ring,
// without the empty horizontal expanse of the labeled drawer width.
func (tv *TabView) effectiveRailWidth() int {
	if tv.Vertical && tv.IconOnly && tv.RailWidth == 160 {
		return 48
	}
	return tv.RailWidth
}

// layoutAddButton centres the strip-end add button inside its reservation
// (see addButtonRect). The button is a square of Space(8), shrinking to
// StripHeight-4 when the strip runs shorter, centred on both axes of the
// slot; on a vertical rail that centres it horizontally in the rail column.
// No-op unless the button is live (see showAddButton).
func (tv *TabView) layoutAddButton() {
	if !tv.showAddButton() || tv.addButton == nil {
		return
	}
	tv.layoutStripEndButton(tv.addButton, tv.addButtonRect())
}

// layoutStripMenu centres the strip-end menu button inside its reservation
// (see stripMenuRect), with the same square size rule the "+" uses.
// No-op unless the menu button is live (see showStripMenu).
func (tv *TabView) layoutStripMenu() {
	if !tv.showStripMenu() || tv.menuButton == nil {
		return
	}
	tv.layoutStripEndButton(tv.menuButton, tv.stripMenuRect())
}

// layoutStripEndButton centres a strip-end button in rect: a square of
// Space(8), shrinking to StripHeight-4 when the strip runs shorter,
// centred on both axes of the slot.
func (tv *TabView) layoutStripEndButton(btn *Button, rect render.Rect) {
	if rect.IsEmpty() {
		return
	}
	size := theme.Active().Tokens.Space(8)
	if short := tv.StripHeight - 4; short > 0 && short < size {
		size = short
	}
	if size > rect.W {
		size = rect.W
	}
	if size > rect.H {
		size = rect.H
	}
	if size <= 0 {
		return
	}
	btn.Layout(render.Rect{
		X: rect.X + (rect.W-size)/2,
		Y: rect.Y + (rect.H-size)/2,
		W: size,
		H: size,
	})
}

func (tv *TabView) Layout(r render.Rect) {
	tv.SetBounds(r)
	tv.layoutDataError()
	// Propagate host-mode chrome flags to the internal ButtonGroup
	// before it lays out: without this, rail spacers don't paint their
	// arrow placeholders in the host (the canvas sets InDesigner on
	// the TabView itself, but the inner group is private and never
	// receives the flag). Repaint only on a real flip: an unconditional
	// repaint here re-rasterised every tab strip at the frame rate.
	if tv.group.Designer.InDesigner != tv.Designer.InDesigner {
		tv.group.Designer.InDesigner = tv.Designer.InDesigner
		tv.Repaint()
	}
	if tv.Vertical {
		tv.layoutVertical(r)
		return
	}
	stripW := r.W
	if tv.stripEndReserve() > 0 {
		stripW -= tv.stripEndReserve()
		if stripW < 0 {
			stripW = 0
		}
	}
	tv.layoutStrip(r.X, r.Y, stripW)
	top := tv.StripHeight + tv.inlineGap()
	stackH := r.H - top
	if stackH < 0 {
		stackH = 0
	}
	tv.stack.Layout(render.Rect{
		X: r.X,
		Y: r.Y + top,
		W: r.W,
		H: stackH,
	})
	tv.layoutAddButton()
	tv.layoutStripMenu()
}

// railHasSpacer reports whether any entry on the rail is a spacer.
// Vertical layout uses this to decide whether the rail should fill its
// available height (so spacers have leftover space to consume) or just
// hug the natural button-height total.
func (tv *TabView) railHasSpacer() bool {
	for i := 0; i < tv.group.Len(); i++ {
		if tv.group.IsSpacer(i) {
			return true
		}
	}
	return false
}

// layoutVertical positions the rail on the left and the stack on the
// right. The rail's vertical extent depends on rail composition:
//
//   - Pure-destination rails take the group's natural height so the strip
//     hugs its content — empty rail background below stays unclickable.
//   - Rails carrying any spacer take the full available height (minus the
//     "+" reservation when the add button is shown) so each spacer has
//     leftover space to expand into. Without this the spacer collapses
//     to zero and the rail looks unchanged.
func (tv *TabView) layoutVertical(r render.Rect) {
	// Forward orientation to the underlying ButtonGroup. Without this the
	// group stacks horizontally inside the rail, ignoring TabView.Vertical.
	tv.group.Vertical = true
	if tv.stepperRail() {
		tv.layoutStepRail(r)
		return
	}
	// Suppress each button's self-painted bottom-edge underline — the
	// rail draws a side-bar indicator (Material 3 nav-rail spec) and the
	// underline would mark a redundant second indicator on the cell's
	// bottom edge. In NavRail mode, restyle destinations as nav cells
	// (icon-above + SecondaryContainer pill) — idempotent via the variant
	// guard so it survives relayouts.
	for i := 0; i < tv.group.Len(); i++ {
		btn := tv.group.Button(i)
		if btn == nil {
			continue
		}
		btn.SuppressTabIndicator = true
		if tv.NavRail && !tv.Stepper && (tv.group.IsDestination(i) || tv.group.IsAction(i)) && btn.Variant != theme.ButtonNav {
			btn.SetVariant(theme.ButtonNav)
		}
	}
	railW := tv.effectiveRailWidth()
	// The visible rail span; the "+" reservation (when shown) stays out of
	// it so spacer expansion can't push the button off the visible rail.
	viewportTop, viewportBottom := tv.railViewport()
	availH := viewportBottom - viewportTop
	if availH < 0 {
		availH = 0
	}
	measureW := railW - 8
	if measureW < 0 {
		measureW = 0
	}
	// Rails measure their natural content height unbounded: a 12-tab rail
	// reports its honest height even when Regions grant less. Overflow pans
	// on scrollY with top/bottom chevrons and viewport clipping — the
	// horizontal overflow regime, rotated (layoutStepRail does the same for
	// the step rail). When the rail fits, fall through to the hugging path
	// below so main_rail behavior is unchanged.
	groupNatFull := tv.group.Measure(render.Constraints{MaxW: measureW, MaxH: 1 << 20})
	naturalH := groupNatFull.H
	maxScroll := naturalH - availH
	if maxScroll < 0 {
		maxScroll = 0
	}
	tv.stripNaturalH = naturalH
	tv.stripMaxScrollY = maxScroll
	if maxScroll > 0 {
		if tv.scrollY > maxScroll {
			tv.scrollY = maxScroll
		}
		if tv.scrollY < 0 {
			tv.scrollY = 0
		}
		// Lay the full natural height shifted up by scrollY so tail
		// steps start below the viewport and slide in on wheel/chevron.
		// Spacers collapse to zero here (leftover is zero once
		// overflowing) — overflow is the design intent, same as the
		// horizontal strip skipping spacer distribution.
		railInner := render.Rect{X: r.X + 4, Y: r.Y + 4 - tv.scrollY, W: measureW, H: naturalH}
		// The group's bounds are the viewport (not the tall shifted
		// content rect) so HitTest on the group clips to the visible
		// rail — mirroring layoutStrip setting group bounds to the
		// visible strip while buttons overflow past it. Button bounds
		// stay shifted; Draw clips them to the inner span between the
		// chevrons.
		tv.group.layoutWithin(render.Rect{X: r.X + 4, Y: r.Y + 4, W: measureW, H: availH}, railInner)
		stackW := r.W - railW
		if stackW < 0 {
			stackW = 0
		}
		tv.stack.Layout(render.Rect{
			X: r.X + railW,
			Y: r.Y,
			W: stackW,
			H: r.H,
		})
		tv.layoutAddButton()
		tv.layoutStripMenu()
		return
	}
	tv.scrollY = 0
	// Fitting rails hug their content
	// so empty rail background below stays unclickable, unless a spacer
	// stretches them to the available height.
	tv.stripMaxScrollY = 0
	groupNat := tv.group.Measure(render.Constraints{MaxW: measureW, MaxH: availH})
	railH := groupNat.H
	if tv.railHasSpacer() && availH > railH {
		// Stretch the rail so spacers have leftover space to consume —
		// without this they collapse to 0 (their natural main-axis size)
		// and the user sees no visual effect from "kind=spacer".
		railH = availH
	}
	if railH > availH {
		railH = availH
	}
	railInner := render.Rect{X: r.X + 4, Y: r.Y + 4, W: measureW, H: railH}
	tv.group.Layout(railInner)
	stackW := r.W - railW
	if stackW < 0 {
		stackW = 0
	}
	tv.stack.Layout(render.Rect{
		X: r.X + railW,
		Y: r.Y,
		W: stackW,
		H: r.H,
	})
	tv.layoutAddButton()
	tv.layoutStripMenu()
}

// measureStepRail reports the step rail's natural size at rail width w: the
// composed Stepper measured as a header-only vertical rail of that width.
// A rail with no steps keeps the button rail's empty reservation, so a
// freshly dropped stepper TabView is not a sliver.
func (tv *TabView) measureStepRail(w, maxH int) render.Size {
	if tv.steps.Count() == 0 {
		return tv.group.Measure(render.Constraints{MaxW: w, MaxH: maxH})
	}
	tv.steps.RailWidth = w
	return tv.steps.Measure(render.Constraints{MaxW: w, MaxH: maxH})
}

// layoutStepRail is layoutVertical for the stepper rail: the composed
// Stepper takes the rail column, overflowing on scrollY exactly like the
// button rail (laid at its natural height shifted by scrollY, its bounds
// then narrowed to the visible viewport so hit-testing clips to the rail),
// and the content stack fills the right pane.
//
// The hidden header buttons are laid onto their step's row, so every
// position-addressed read of the rail — HeaderButton bounds, EntryBounds,
// the host row menu, drag-hover dwell, the scroll step — resolves
// against what is on screen. Spacer and action entries have no step and
// get an empty slot.
func (tv *TabView) layoutStepRail(r render.Rect) {
	railW := tv.effectiveRailWidth()
	viewportTop, viewportBottom := tv.railViewport()
	availH := max(0, viewportBottom-viewportTop)
	w := max(0, railW-theme.Active().Tokens.Space(2))
	if tv.steps.InDesigner != tv.Designer.InDesigner {
		tv.steps.SetInDesigner(tv.Designer.InDesigner)
	}
	naturalH := tv.measureStepRail(w, 1<<20).H
	maxScroll := max(0, naturalH-availH)
	tv.stripNaturalH = naturalH
	tv.stripMaxScrollY = maxScroll
	tv.scrollY = max(0, min(tv.scrollY, maxScroll))
	tv.steps.Layout(render.Rect{X: r.X + 4, Y: viewportTop - tv.scrollY, W: w, H: naturalH})
	visible := render.Rect{X: r.X + 4, Y: viewportTop, W: w, H: min(naturalH, availH)}
	tv.steps.SetBounds(visible)
	for i := 0; i < tv.group.Len(); i++ {
		btn := tv.group.Button(i)
		if btn == nil {
			continue
		}
		slot := render.Rect{X: r.X + 4, Y: viewportTop}
		if n := tv.steps.node(tv.group.StackIndex(i)); n != nil {
			slot = n.Bounds()
		}
		btn.Layout(slot)
	}
	tv.group.SetBounds(visible)
	tv.stack.Layout(render.Rect{X: r.X + railW, Y: r.Y, W: max(0, r.W-railW), H: r.H})
	tv.layoutAddButton()
	tv.layoutStripMenu()
}

// closeSlotPad is the horizontal inset between the close button and the
// tab's right edge, reserved on both sides of the button so the slot clears
// the label: one grid unit (a 4px inset has no role name, so it stays
// Space(1)). The button is vertically centred on the strip (see cbY in
// layoutStrip), not corner-anchored.
func closeSlotPad() int { return theme.Active().Tokens.Space(1) }

// closeWidthAt returns the width reserved for the close button at tab i,
// or 0 if that tab has no close button. Includes a corner inset.
func (tv *TabView) closeWidthAt(i int) int {
	if tv.tabHiddenAt(i) {
		return 0
	}
	if i < len(tv.closeButtons) && tv.closeButtons[i] != nil {
		return closeButtonSize() + closeSlotPad()*2
	}
	return 0
}

// closeSlotShownAt reports whether tab i's close slot is claimed this frame:
// the tab has a close button and either the × paints (the tab is active or
// hovered) or a badge shows in the slot. layoutStrip reads it to decide
// whether the label button ends before the slot or spans the whole tab.
// Claiming the slot moves only the label's right edge — the tab's extent,
// the close button's bounds and its hit region never depend on hover or
// selection, so no tab shifts under the pointer.
func (tv *TabView) closeSlotShownAt(i int) bool {
	if tv.closeWidthAt(i) <= 0 {
		return false
	}
	return tv.shouldPaintCloseAt(i) || tv.badgeVisibleAt(i)
}

// tabLabelPadRight reports the label button's right content padding —
// the gap the Button already paints between its text end and its bounds
// edge (the same read Button.drawTabIndicator does). 0 when btn is nil
// or carries no style. Badge geometry keys off this so the badge sits a
// fixed gap after the label text instead of after the button padding.
func tabLabelPadRight(btn *Button) int {
	if btn == nil {
		return 0
	}
	if st := btn.EffectiveStyle(); st != nil {
		return st.Padding.Right
	}
	return 0
}

// badgeWidthAt returns the trailing width reserved for a visible badge at
// tab i, or 0 when the tab has no badge / a close-button (which absorbs
// the slot). Mirrors closeWidthAt so layoutStrip can sum the per-tab
// chrome budget in one expression. Only what the label's own padding
// does not already provide is reserved: the badge sits
// Space(theme.GapUnitTight) after the label text (dot and count alike)
// with at least Space(GapUnitTight) past it to the next tab's button
// edge / the container edge.
func (tv *TabView) badgeWidthAt(i int) int {
	if i < 0 || i >= len(tv.badges) || tv.badges[i] == nil {
		return 0
	}
	if tv.tabHiddenAt(i) {
		return 0
	}
	if i < len(tv.closeButtons) && tv.closeButtons[i] != nil {
		return 0
	}
	sz := tv.badges[i].NaturalSize()
	if sz.W <= 0 {
		return 0
	}
	tok := theme.Active().Tokens
	w := tok.Space(theme.GapUnitTight) + sz.W + tok.Space(theme.GapUnitTight) - tabLabelPadRight(tv.group.Button(i))
	return max(0, w)
}

// badgeVisibleAt reports whether tab i has a non-nil badge that's
// currently visible (i.e. will paint). Used by the Draw pass to decide
// whether the close icon should be skipped so a dirty-dot can take over
// the close-button slot.
func (tv *TabView) badgeVisibleAt(i int) bool {
	if i < 0 || i >= len(tv.badges) {
		return false
	}
	if tv.tabHiddenAt(i) {
		return false
	}
	b := tv.badges[i]
	return b != nil && b.IsVisible()
}

// layoutStrip positions the tab buttons at (x, y) within stripW.
//
//   - FullWidth while the labels fit: each visible button gets stripW / N
//     (the last visible one absorbs rounding). Hidden entries take no
//     share. Once natural widths exceed the strip, FullWidth degrades to
//     the overflow regime below instead of crushing labels.
//   - Overflow regime (Standard, FullWidth-overflow):
//     natural widths shifted by scrollX with edge chevrons and viewport
//     clipping; spacers consume leftover only when the strip fits, else
//     collapse to zero. Standard centers the run when Centered is set and
//     the strip fits.
//
// Hidden entries have width 0 in every regime: they reserve no label,
// close or badge width, count as no spacer, and advance bx by nothing.
//
// Overflow needs no opt-in: any variant pans on wheel with chevrons whenever
// naturalTotal exceeds stripW.
//
// When Closable is set, each tab's total slot is split between the label
// button (left portion) and the close icon button (right closeButtonSize px).
// The label spans the whole tab at rest so its text centres on the tab; it
// ends before the slot only while the slot is claimed — the active tab, a
// hovered tab, or one showing a badge in it (closeSlotShownAt).
func (tv *TabView) layoutStrip(x, y, stripW int) {
	n := tv.group.Len()
	if n == 0 {
		tv.group.Layout(render.Rect{X: x, Y: y, W: stripW, H: tv.StripHeight})
		return
	}
	// Close buttons are vertically centred on the strip: cbY puts the
	// button's centre on the strip's centre line, while closeSlotPad
	// keeps the horizontal inset from the tab's right edge.
	cbY := y + (tv.StripHeight-closeButtonSize())/2
	// Compute natural widths once. Each tab's total slot = label natural
	// width + close button width + badge gutter so the label is never
	// wider than its measured size and the trailing chrome (close ✕ /
	// floating badge) doesn't overlap the text. Spacer entries have no
	// button to measure — they consume an equal share of the leftover
	// strip width below, or collapse when the strip overflows.
	naturalTotal := 0
	spacers := 0
	widths := make([]int, n)
	for i := 0; i < n; i++ {
		if tv.tabHiddenAt(i) {
			continue
		}
		if tv.group.IsSpacer(i) {
			spacers++
			continue
		}
		btn := tv.group.Button(i)
		if btn == nil {
			continue
		}
		cw := tv.closeWidthAt(i)
		bw := tv.badgeWidthAt(i)
		sz := btn.Measure(render.Constraints{MaxW: max(0, stripW-cw-bw), MaxH: tv.StripHeight})
		widths[i] = sz.W + cw + bw
		naturalTotal += widths[i]
	}
	if tv.variant == TabVariantFullWidth && naturalTotal <= stripW {
		visible := 0
		lastVisible := -1
		for i := 0; i < n; i++ {
			if tv.tabHiddenAt(i) {
				continue
			}
			visible++
			lastVisible = i
		}
		each := 0
		if visible > 0 {
			each = stripW / visible
		}
		bx := x
		for i := 0; i < n; i++ {
			if tv.tabHiddenAt(i) {
				continue
			}
			btn := tv.group.Button(i)
			if btn == nil {
				continue
			}
			w := each
			if i == lastVisible {
				w = stripW - (each * (visible - 1))
			}
			cw := tv.closeWidthAt(i)
			lw := w
			if tv.closeSlotShownAt(i) {
				lw = w - cw
			}
			btn.Layout(render.Rect{X: bx, Y: y, W: lw, H: tv.StripHeight})
			if cw > 0 {
				tv.closeButtons[i].Layout(render.Rect{X: bx + w - closeButtonSize() - closeSlotPad(), Y: cbY, W: closeButtonSize(), H: closeButtonSize()})
			}
			bx += w
		}
		tv.stripNaturalW = naturalTotal
		tv.stripMaxScroll = 0
		tv.scrollX = 0
		tv.group.SetBounds(render.Rect{X: x, Y: y, W: stripW, H: tv.StripHeight})
		return
	}
	if spacers > 0 {
		// Divide leftover strip width evenly across spacer slots so the
		// "logo / title | … | actions" pattern reads correctly — but only
		// when the strip fits. Once overflowing, spacers collapse to zero:
		// overflow is the design intent and leftover is zero by definition.
		leftover := stripW - naturalTotal
		if leftover > 0 {
			each := leftover / spacers
			for i := 0; i < n; i++ {
				if tv.tabHiddenAt(i) {
					continue
				}
				if tv.group.IsSpacer(i) {
					widths[i] = each
					naturalTotal += each
				}
			}
		}
	}
	tv.stripNaturalW = naturalTotal
	// Clamp scrollX to the legal range first.
	maxScroll := naturalTotal - stripW
	if maxScroll < 0 {
		maxScroll = 0
	}
	if tv.scrollX > maxScroll {
		tv.scrollX = maxScroll
	}
	if tv.scrollX < 0 {
		tv.scrollX = 0
	}
	tv.stripMaxScroll = maxScroll
	tv.scrollToActive(widths, stripW)
	startX := x - tv.scrollX
	if maxScroll == 0 && tv.variant == TabVariantStandard && tv.Centered && naturalTotal < stripW {
		startX = x + (stripW-naturalTotal)/2
	}
	bx := startX
	for i := 0; i < n; i++ {
		if tv.tabHiddenAt(i) {
			continue
		}
		btn := tv.group.Button(i)
		if btn == nil {
			// Spacer slot: claim its share of leftover width by advancing
			// bx, but draw nothing. Without this advance, the trailing
			// tabs land directly after the previous button instead of
			// past the spacer's leftover space.
			bx += widths[i]
			continue
		}
		cw := tv.closeWidthAt(i)
		bw := tv.badgeWidthAt(i)
		lw := widths[i] - bw
		if tv.closeSlotShownAt(i) {
			lw -= cw
		}
		btn.Layout(render.Rect{X: bx, Y: y, W: lw, H: tv.StripHeight})
		if cw > 0 {
			tv.closeButtons[i].Layout(render.Rect{X: bx + widths[i] - closeButtonSize() - closeSlotPad(), Y: cbY, W: closeButtonSize(), H: closeButtonSize()})
		}
		bx += widths[i]
	}
	tv.group.SetBounds(render.Rect{X: x, Y: y, W: stripW, H: tv.StripHeight})
}
