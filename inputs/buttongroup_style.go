package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// isConnected reports whether connected-corner styling should be applied.
// ButtonTab strips, gapped groups and navigation lists are not connected:
// the list rounds every item as its own pill.
func (bg *ButtonGroup) isConnected() bool {
	if bg.isSplit() {
		return true
	}
	if bg.isNavigation() {
		return false
	}
	return bg.Variant != theme.ButtonTab && bg.Gap == 0
}

// isPill reports whether the group paints the switch pill: one track with
// a thumb over the active segment and equal-width segments, instead of
// connected per-button chrome. Gated on the Look — the drawing half of the
// Switch variant — so the look follows an explicit choice, not an inferred
// field combination. Vertical and gapped rails never pill: a switch is a
// horizontal flush control.
func (bg *ButtonGroup) isPill() bool {
	return bg.Look == ButtonGroupSwitch && !bg.Vertical && bg.Gap == 0
}

// isSegmented reports whether the group paints the segmented strip: one
// outlined strip with per-segment fills and single 1px dividers, the chosen
// option filled with the group's selected pair. Gap is ignored by this look:
// a segmented strip is always flush.
func (bg *ButtonGroup) isSegmented() bool {
	return bg.Look == ButtonGroupSegmented
}

// switchTrackColor resolves the pill track fill: the group's Fill override
// when set, else the recessed SurfaceVariant step.
func (bg *ButtonGroup) switchTrackColor() color.RGBA {
	return bg.Fill.Or(theme.Active().Tokens.SurfaceVariant)
}

// switchSelectedText resolves the active segment's label tone: the group's
// TextColor override when set, else OnSurface.
func (bg *ButtonGroup) switchSelectedText() color.RGBA {
	return bg.TextColor.Or(theme.Active().Tokens.OnSurface)
}

// applySwitchSegment restyles btn as a switch segment: fully transparent
// chrome (the group paints track + thumb behind it) with a dim label at rest
// and a full-strength label when checked. BorderColor is transparent rather
// than BorderWidth 0 because ResolveStyle falls a zero width through to the
// variant table, while an explicit transparent color always wins.
func (bg *ButtonGroup) applySwitchSegment(btn *Button) {
	tk := theme.Active().Tokens
	clear := color.RGBA{A: 0}
	dimmed := render.WithOpacity(tk.OnSurface, render.DisabledContentOpacity)
	transparent := func(fg color.RGBA) *render.Style {
		bgC, fgC, boC := clear, fg, clear
		return &render.Style{BackgroundColor: &bgC, TextColor: &fgC, BorderColor: &boC}
	}
	unselected := transparent(tk.OnSurfaceVariant)
	selected := transparent(bg.switchSelectedText())
	btn.NormalStyle = unselected
	btn.HoverStyle = transparent(tk.OnSurfaceVariant)
	btn.PressStyle = transparent(tk.OnSurfaceVariant)
	btn.CheckedStyle = selected
	btn.CheckedHoverStyle = transparent(bg.switchSelectedText())
	btn.CheckedPressStyle = transparent(bg.switchSelectedText())
	btn.DisabledStyle = transparent(dimmed)
	btn.rebuildResolvedStyles()
	// Disabled bypasses the variant merge (resolveVisualStyle returns
	// DisabledStyle raw), so the transparent snapshot would measure with
	// zero padding while every other state inherits the variant's pad.
	// Pin the resolved normal padding onto it so disabled and enabled
	// segments measure the same.
	if btn.DisabledStyle != nil && btn.rNormal != nil {
		btn.DisabledStyle.Padding = btn.rNormal.Padding
	}
	btn.applyVisualState()
}

// rebuildConnectedStyles applies per-corner radius overrides + group
// colour to each button so that the group looks like one connected
// control with the configured colour role. Spacers are skipped; corner
// rounding uses the position of each button within the real-button
// sequence, so a spacer between two buttons does not break the rounded
// outer corners. Buttons with a SetButtonVariant override derive their
// chrome from the override, not the group's Variant.
func (bg *ButtonGroup) rebuildConnectedStyles() {
	bg.stylesStale = false
	bg.styledGapped = bg.Gap != 0
	// Corner positions follow the user-visible sequence, not the raw
	// buttons slice: a lone visible button keeps full rounding even when
	// siblings exist but are hidden (a trailing action bar showing only
	// "Add row" must read as one pill, not a segment end).
	shown := bg.userShown()
	realCount := len(shown)
	// A named member variant replaces the imperative per-member styling
	// below (typed variant + corner snapshots + tone layering) with the
	// catalog machinery: the group picks the child look, the variant owns
	// it. Unknown names fall back to the legacy path for every member.
	// Resolved once here, not per member.
	memberVariant := ""
	if bg.MemberVariant != "" {
		if _, ok := catalog.LookupVariant("Button", bg.MemberVariant); ok {
			memberVariant = bg.MemberVariant
		}
	}
	if bg.isSplit() {
		// The split pill owns the chrome of its two segments; the menu
		// entries are never painted as segments.
		bg.styleSplit(shown)
		return
	}
	for bIdx, i := range shown {
		btn := bg.buttons[i]
		if bg.isPill() {
			// The pill owns the whole look: transparent segments over the
			// group-painted track + thumb. Per-button variant pins and the
			// member-variant path don't apply — a heterogeneous switch is
			// a contradiction — and selection needs no rebuild (both state
			// slots are pre-styled, so flipping checked just picks the
			// other snapshot).
			btn.clearStyleSnapshots()
			btn.pinnedCorners = false
			bg.applySwitchSegment(btn)
			continue
		}
		if bg.isSegmented() {
			// The strip owns the chrome: transparent rest segments over no
			// group fill, the selected pair for checked, one group-painted
			// outline + dividers (see drawSegmentFrame). Like the pill, the
			// member-variant path and per-button pins don't apply — a
			// heterogeneous strip is a contradiction — and selection needs
			// no rebuild (both state slots are pre-styled). Spacers never
			// reach here (shown holds only buttons); dividers are nil slots
			// too. Action entries are segments that never check.
			btn.clearStyleSnapshots()
			btn.pinnedCorners = true
			bg.applySegment(btn, bIdx, realCount)
			continue
		}
		if bg.isNavigation() {
			// The list owns the chrome: transparent rest items over no
			// group fill, the selected role at SoftContainerOpacity for
			// checked, no outline, no dividers, no positional corners.
			// Like the strip, the member-variant path and per-button pins
			// don't apply — a heterogeneous list is a contradiction — and
			// selection needs no rebuild (both state slots are
			// pre-styled). Spacers never reach here (shown holds only
			// buttons); dividers are nil slots too. Spacer, divider and
			// action entries keep their Actions behaviour.
			if bg.kindAt(i) != kindButton {
				// Action entries fall through to the Actions path below.
			} else {
				btn.clearStyleSnapshots()
				btn.pinnedCorners = false
				bg.applyNavItem(btn)
				continue
			}
		}
		if memberVariant != "" {
			if _, pinned := bg.variantOverride[btn]; !pinned {
				// Clear snapshots first (same reason as below): pinned
				// explicit styles would otherwise beat the variant
				// forever. Positional corner rounding does not apply on
				// this path - the member variant owns the whole look.
				btn.clearStyleSnapshots()
				btn.pinnedCorners = false
				_ = catalog.ApplyVariant(btn, "Button", memberVariant)
				continue
			}
		}
		bv := bg.Variant
		if ov, ok := bg.variantOverride[btn]; ok {
			bv = ov
		}
		// Clear corner snapshots BEFORE rebuilding: snapshots are
		// explicit styles, and explicit beats the per-button tone
		// overlay on every future rebuild — a snapshot taken before a
		// tone was set pins the untone forever (workflow outcome
		// badges, the presets delete button). Rebuild first (picks up
		// tones), then re-snapshot corners from the resolved styles.
		btn.clearStyleSnapshots()
		btn.pinnedCorners = bg.isConnected() && realCount > 1
		btn.SetVariant(bv) // triggers rebuildResolvedStyles + applyVisualState
		if !bg.isConnected() || realCount == 0 {
			// Snapshots already cleared above; nothing to do.
			btn.pinnedCorners = false
		} else {
			r := baseButtonRadius(btn)
			tl, tr, bl, br := groupCornerRadii(bIdx, realCount, bg.Vertical, r)
			btn.NormalStyle = applyCorners(btn.rNormal, tl, tr, bl, br)
			btn.HoverStyle = applyCorners(btn.rHover, tl, tr, bl, br)
			btn.PressStyle = applyCorners(btn.rPressed, tl, tr, bl, br)
			btn.CheckedStyle = applyCorners(btn.rChecked, tl, tr, bl, br)
			btn.CheckedHoverStyle = applyCorners(btn.rCheckedHover, tl, tr, bl, br)
			btn.CheckedPressStyle = applyCorners(btn.rCheckedPressed, tl, tr, bl, br)
			// Snapshots pin corners only: clear their TextColor so a
			// per-button tone set after this rebuild (or changed later)
			// still flows through the overlay instead of losing to the
			// snapshotted tone forever. Group-level tones re-apply
			// below, so the rail role is unaffected.
			for _, s := range []*render.Style{
				btn.NormalStyle, btn.HoverStyle, btn.PressStyle,
				btn.CheckedStyle, btn.CheckedHoverStyle, btn.CheckedPressStyle,
			} {
				if s != nil {
					s.TextColor = nil
				}
			}
		}
		// A stale switch snapshot (fully transparent background) would leave
		// a legacy rail member borderless while disabled, so reclaim it. A
		// user-authored disabled style keeps a visible fill or border and is
		// never fully transparent, so only the switch's own snapshot matches.
		if ds := btn.DisabledStyle; ds != nil && ds.BackgroundColor != nil && ds.BackgroundColor.A == 0 {
			btn.DisabledStyle = nil
		}
		// Layer the color tone on top of the connected styles when a
		// color was explicitly set. Filled / Elevated swap the
		// background; Outlined / Text swap the foreground + outline.
		if bg.tonesButtons() {
			fg, bgCol := bg.toneColors()
			bg.applyColorTone(btn, bv, fg, bgCol)
		}
		// Snapshots were taken after SetVariant already rebuilt the
		// resolved styles, so re-resolve to pick them up. Without this
		// the per-state caches keep the old uniform radius.
		btn.rebuildResolvedStyles()
		btn.applyVisualState()
	}
	// The ⋮ affordance keeps its Icon-variant measure; re-layer the group
	// tone so a recolor lands on it too.
	bg.refreshOverflowTone()
}

// flushStyles restyles the members when a theme change left them stale, or
// when Gap was assigned after they were styled.
func (bg *ButtonGroup) flushStyles() {
	if bg.stylesStale || bg.styledGapped != (bg.Gap != 0) {
		bg.rebuildConnectedStyles()
	}
}

// RefreshConnectedStyles re-runs the connected-style rebuild on demand:
// re-seat corner rounding (e.g. after flipping Vertical with members
// present) and pick up per-button tones for the next paint. Add/remove,
// and SetButtonVariant already trigger this internally; call it when only a
// field changed. A theme change marks the group stale instead and the rebuild
// happens at the next Measure, Layout or Draw.
func (bg *ButtonGroup) RefreshConnectedStyles() {
	bg.rebuildConnectedStyles()
	bg.Repaint()
}

// applyColorTone overrides the relevant per-state field on btn's style
// chain based on the button's effective variant — solid variants take the
// background; line variants take the foreground + outline.
func (bg *ButtonGroup) applyColorTone(btn *Button, v theme.ButtonVariant, fg, bgCol color.RGBA) {
	tone := func(s *render.Style, mutate func(*render.Style)) *render.Style {
		if s == nil {
			s = &render.Style{}
		} else {
			s = s.CloneForWrite()
		}
		mutate(s)
		return s
	}
	mutBg := func(s *render.Style) {
		bgC := bgCol
		s.BackgroundColor = &bgC
		fgC := fg
		s.TextColor = &fgC
	}
	mutLine := func(s *render.Style) {
		fgC := fg
		s.TextColor = &fgC
		bgC := bgCol
		s.BorderColor = &bgC
	}
	apply := func(mut func(*render.Style)) {
		btn.NormalStyle = tone(btn.NormalStyle, mut)
		btn.HoverStyle = tone(btn.HoverStyle, mut)
		btn.PressStyle = tone(btn.PressStyle, mut)
		btn.CheckedStyle = tone(btn.CheckedStyle, mut)
		btn.CheckedHoverStyle = tone(btn.CheckedHoverStyle, mut)
		btn.CheckedPressStyle = tone(btn.CheckedPressStyle, mut)
	}
	switch v {
	case theme.ButtonOutlined, theme.ButtonText:
		apply(mutLine)
	default: // Filled / Elevated / Tab
		apply(mutBg)
	}
}
func applyCorners(base *render.Style, tl, tr, bl, br int) *render.Style {
	if base == nil {
		return nil
	}
	s := base.CloneForWrite()
	s.BorderRadius = 0
	s.BorderRadiusTL = tl
	s.BorderRadiusTR = tr
	s.BorderRadiusBL = bl
	s.BorderRadiusBR = br
	return s
}

// baseButtonRadius derives the group's connected-corner radius from the
// segmented button's height via the Soft shape role, so the outer corners
// stay rounded without reading the (deleted) Radius* tokens or the variant
// style-table BorderRadius. Uses the laid-out height when available, else
// falls back to the button's measured natural height.
func baseButtonRadius(btn *Button) int {
	h := btn.Bounds().H
	if h <= 0 {
		h = btn.Measure(render.Constraints{}).H
	}
	return theme.ShapeRadius(btn.Shape(), h, h)
}

// groupCornerRadii returns (tl, tr, bl, br) for the button at position i of n.
func groupCornerRadii(i, n int, vertical bool, r int) (tl, tr, bl, br int) {
	if n == 1 {
		return r, r, r, r
	}
	if !vertical {
		switch i {
		case 0:
			return r, 0, r, 0 // leftmost: round left corners
		case n - 1:
			return 0, r, 0, r // rightmost: round right corners
		default:
			return 0, 0, 0, 0
		}
	}
	switch i {
	case 0:
		return r, r, 0, 0 // topmost: round top corners
	case n - 1:
		return 0, 0, r, r // bottommost: round bottom corners
	default:
		return 0, 0, 0, 0
	}
}

// ensureOverflowBtn lazily builds the internal ⋮ button. It stays out of
// buttons / entryKind so destination indices never renumber when overflow
// engages; Children exposes it only while overflowActive.
//
// The ⋮ is an icon-only affordance: it wears the Icon variant (a square
// icon slot) rather than the rail's variant, whose text-button chrome
// would pad a lone glyph out to triple width. The group's tone is layered
// over it (and refreshed on rebuilds) so it still reads as the rail's
// last segment rather than a foreign control; Size and Disabled follow
// the group like any other member.
func (bg *ButtonGroup) ensureOverflowBtn() *Button {
	if bg.overflowBtn != nil {
		bg.overflowBtn.SetTooltip("More actions")
		return bg.overflowBtn
	}
	b := NewButton(bg.ID()+"_overflow", "")
	b.SetStartIcon(theme.IconMore)
	b.SetTooltip("More actions")
	b.Checkable = false
	b.SetParent(bg)
	bg.gateMemberRead(b)
	b.SubscribeClicked(func() { bg.openOverflowMenu() })
	bg.overflowBtn = b
	bg.inheritGroupProps(b)
	b.Checkable = false // inheritGroupProps doesn't touch Checkable; reassert.
	b.SetVariant(theme.ButtonIcon)
	bg.refreshOverflowTone()
	return b
}

// refreshOverflowTone re-layers the group's tone over the ⋮ button after
// anything that restyles the members (tone changes, rebuilds), so the
// affordance never falls behind the rail it terminates.
func (bg *ButtonGroup) refreshOverflowTone() {
	if bg.overflowBtn == nil || !bg.tonesButtons() {
		return
	}
	fg, bgCol := bg.toneColors()
	bg.applyColorTone(bg.overflowBtn, theme.ButtonIcon, fg, bgCol)
}

// overflowSize measures the ⋮ slot.
func (bg *ButtonGroup) overflowSize() render.Size {
	return bg.ensureOverflowBtn().Measure(render.Constraints{})
}

// clearOverflow drops the folded set and parks the ⋮ button.
func (bg *ButtonGroup) clearOverflow() {
	bg.overflowHidden = nil
	bg.overflowActive = false
}

// IsOverflowing reports whether CollapseToMenu currently folds any entry
// into the ⋮ menu.
func (bg *ButtonGroup) IsOverflowing() bool { return bg.overflowActive && len(bg.overflowHidden) > 0 }

// OverflowCount returns how many entries are currently folded into the ⋮
// menu (0 when not overflowing).
func (bg *ButtonGroup) OverflowCount() int { return len(bg.overflowHidden) }

// overflowMenuItems builds one menu row per folded entry, in rail order.
// Each pick re-fires the hidden entry's own click, so the per-entry onClick
// closure and the ActionPressed publish both run exactly as if the button
// were visible.
func (bg *ButtonGroup) overflowMenuItems() []menus.MenuItem {
	var items []menus.MenuItem
	for i := range bg.buttons {
		if !bg.overflowHidden[i] {
			continue
		}
		btn := bg.buttons[i]
		if btn == nil {
			continue
		}
		b := btn
		label := b.Text
		if label == "" {
			label = b.ID()
		}
		items = append(items, menus.MenuItem{
			Label:    label,
			IconName: b.Label.IconName,
			Disabled: !b.Enabled,
			OnClick:  func() { b.TriggerClick() },
		})
	}
	return items
}

// openOverflowMenu reveals the folded entries as a menu anchored under the
// ⋮ button.
func (bg *ButtonGroup) openOverflowMenu() {
	if bg.overflowBtn == nil || len(bg.overflowHidden) == 0 {
		return
	}
	items := bg.overflowMenuItems()
	if len(items) == 0 {
		return
	}
	if bg.overflowMenu == nil {
		bg.overflowMenu = NewMenu(bg.ID()+"_overflow_menu", items)
	} else {
		bg.overflowMenu.Items = items
	}
	if bg.isSplit() {
		// The split menu hangs under the whole control, not the chevron.
		bg.overflowMenu.ShowAnchored(bg)
		return
	}
	bg.overflowMenu.ShowAnchored(bg.overflowBtn)
}
