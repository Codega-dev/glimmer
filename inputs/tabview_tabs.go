package inputs

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// newCloseButton builds the Close-variant button used as the close affordance
// for a single tab. The button's OnClick does a self-scan of closeButtons to
// find its current index so removal of earlier tabs doesn't stale the
// callback.
func (tv *TabView) newCloseButton() *Button {
	id := tv.ID() + "_close_" + strconv.Itoa(len(tv.closeButtons))
	cb := NewButton(id, "")
	cb.SetVariant(theme.ButtonClose)
	cb.SetStartIcon(theme.IconClose)
	cb.SetTooltip("Close tab")
	cb.SetParent(tv)
	cb.SubscribeClicked(func() {
		for i, b := range tv.closeButtons {
			if b == cb {
				tv.closeTab(i)
				return
			}
		}
	})
	return cb
}

// closeTab routes a close-button click. Hosts that need confirm-on-close
// (e.g. dirty editors) subscribe via SubscribeTabClose; the default just
// removes the tab.
func (tv *TabView) closeTab(idx int) {
	if tv.tabClosePub.HasSubscribers() {
		tv.tabClosePub.Publish(idx)
		return
	}
	tv.RemoveTab(idx)
}

// SubscribeTabClose registers fn to fire with the tab index on every
// close-button click. A subscriber takes over closing (the default
// RemoveTab is suppressed). Returns a handle that unsubscribes fn when
// called.
func (tv *TabView) SubscribeTabClose(fn func(idx int)) func() {
	return tv.tabClosePub.Subscribe(fn)
}

// showAddButton reports whether the strip-end "+" affordance is live: the
// host subscribed for host adds AND the widget opted in via
// ShowAddButton. Every reservation, layout, hit-test, and paint site keys
// off this — never off the subscription alone — so an unwired or opted-out
// strip neither shows the button nor holds its 40px.
func (tv *TabView) showAddButton() bool {
	return tv.ShowAddButton && tv.designerAddPub.HasSubscribers()
}

// SetStripMenu installs the strip-end menu button's icon, tooltip and
// items. The button shows only while it has items; an empty items list
// hides it and frees its space.
func (tv *TabView) SetStripMenu(icon, tooltip string, items []menus.MenuItem) {
	if tv.menuButton == nil {
		return
	}
	cp := make([]menus.MenuItem, len(items))
	copy(cp, items)
	tv.menuButton.Menu = cp
	tv.menuButton.SetStartIcon(icon)
	tv.menuButton.SetTooltip(tooltip)
	tv.relayout()
	tv.Repaint()
}

// StripMenu returns a copy of the strip-end menu button's current items.
func (tv *TabView) StripMenu() []menus.MenuItem {
	if tv.menuButton == nil {
		return nil
	}
	cp := make([]menus.MenuItem, len(tv.menuButton.Menu))
	copy(cp, tv.menuButton.Menu)
	return cp
}

// StripMenuButton returns the strip-end menu button, for tests and
// anchoring.
func (tv *TabView) StripMenuButton() *Button { return tv.menuButton }

// showStripMenu reports whether the strip-end menu button is live: it
// shows only while it has menu items.
func (tv *TabView) showStripMenu() bool {
	return tv.menuButton != nil && len(tv.menuButton.Menu) > 0
}

// stripEndReserve reports the strip-end / rail-end reservation: one
// addButtonWidth slot while the "+" shows, plus one addButtonWidth slot
// while the strip menu shows.
func (tv *TabView) stripEndReserve() int {
	reserve := 0
	if tv.showAddButton() {
		reserve += addButtonWidth
	}
	if tv.showStripMenu() {
		reserve += addButtonWidth
	}
	return reserve
}

// HasDesignerAdd reports whether an add subscriber is present (the
// strip-end "+" entry point). Designer tooling uses it to confirm the hook
// is installed.
func (tv *TabView) HasDesignerAdd() bool { return tv.designerAddPub.HasSubscribers() }

// SubscribeAddTab registers fn to fire on the strip-end "+" click.
// Returns a handle that unsubscribes fn when called.
func (tv *TabView) SubscribeAddTab(fn func()) func() {
	return tv.designerAddPub.Subscribe(func(struct{}) { fn() })
}

// SubscribeDesignerRowMenu registers fn to fire on right-click of a tab.
// Returns a handle that unsubscribes fn when called.
func (tv *TabView) SubscribeDesignerRowMenu(fn func(DesignerRowMenuEvent)) func() {
	return tv.designerRowMenuPub.Subscribe(fn)
}

// AddChild forwards to AddTab with an auto-generated label so drag-drop flows
// that call the generic core.Widget.AddChild still produce a working tab.
func (tv *TabView) AddChild(w core.Widget) {
	tv.AddTab("Tab "+strconv.Itoa(tv.group.Len()+1), w)
}

// InsertChild appends w as a new tab; the index is ignored. A tab is not just a
// stack page — it owns a rail button plus the parallel label / icon / badge /
// tooltip / close-button slots, and the rail itself carries sparse spacer and
// menu-action entries. Splicing a tab into the middle means splicing all of
// those in step, so the index is deliberately not honoured (HonorsChildIndex
// reports false) and a caller mirroring the tree must append to match.
//
// The override still matters: BaseWidget's promoted InsertChild would file the
// child under the TabView itself, where it is neither shown nor findable.
func (tv *TabView) InsertChild(w core.Widget, _ int) { tv.AddChild(w) }

// HonorsChildIndex reports false — see InsertChild. Satisfies [core.ChildHost].
func (tv *TabView) HonorsChildIndex() bool { return false }

// RemoveChild removes the tab whose content is w. No-op if w is not a tab content.
func (tv *TabView) RemoveChild(w core.Widget) {
	if w == nil {
		return
	}
	for i, p := range tv.stack.Pages() {
		if p == w {
			tv.RemoveTab(i)
			return
		}
	}
}

// AddTab registers a new tab. The first tab added becomes active. In
// vertical mode the button label is rendered uppercase (Material 3 nav-rail
// convention) and its tooltip anchors to the right of the rail — unless
// Stepper is set, which keeps the authored casing like Stepper step labels.
func (tv *TabView) AddTab(label string, content core.Widget) {
	first := tv.stack.Count() == 0
	tv.labels = append(tv.labels, label)
	tv.icons = append(tv.icons, "")
	tv.tabKeys = append(tv.tabKeys, "")
	tv.hidden = append(tv.hidden, false)
	tv.actionOn = append(tv.actionOn, false)
	btnLabel := label
	if tv.Vertical && !tv.NavRail && !tv.Stepper {
		btnLabel = strings.ToUpper(label)
	}
	tv.group.AddButton(tv.ID()+"_tab_"+label, btnLabel)
	tv.stack.AddPage(content)
	tv.steps.AddStep(label, nil)
	if first {
		tv.group.Select(tv.group.Len() - 1)
	}
	tv.badges = append(tv.badges, nil)
	tv.tips = append(tv.tips, "")
	idx := tv.group.Len() - 1
	if btn := tv.group.Button(idx); btn != nil {
		// One ToolTip per tab, parked under the button. Dormant while Text
		// is "" — see the comment on the tabTips field.
		tt := AttachToolTip(btn, "")
		if tv.Vertical {
			tt.Placement = PlacementRight
		}
		btn.AddChild(tt)
		tv.tabTips = append(tv.tabTips, tt)
	} else {
		tv.tabTips = append(tv.tabTips, nil)
	}
	if tv.Closable {
		tv.closeButtons = append(tv.closeButtons, tv.newCloseButton())
	} else {
		tv.closeButtons = append(tv.closeButtons, nil)
	}
	tv.syncTabTip(idx)
	tv.Repaint()
}

// AddSpacer appends a non-clickable, non-rendered rail slot that consumes
// leftover main-axis space (vertical: pushes subsequent tabs to the bottom
// of the rail; horizontal: pushes subsequent tabs toward the right). Sparse
// indexing: a tab at index N keeps that index regardless of how many
// spacers precede it. Calling AddSpacer does not add a stack page.
func (tv *TabView) AddSpacer() int {
	idx := tv.group.AddSpacer()
	tv.pushParallelPlaceholders()
	tv.Repaint()
	return idx
}

// AddActionTab appends a tab-styled button that fires onClick when pressed
// instead of selecting / changing the active content. Action tabs don't
// add a stack page and never become the active tab — they're the
// "Settings / Accounts / Menu" buttons typically pinned to the trailing
// end of a rail (the VS Code / Slack / Figma pattern). Returns the rail
// index of the new entry; in vertical mode the button label is rendered
// uppercase to match destination tabs.
func (tv *TabView) AddActionTab(label string, onClick func()) int {
	btnLabel := label
	if tv.Vertical && !tv.NavRail && !tv.Stepper {
		btnLabel = strings.ToUpper(label)
	}
	var btn *Button
	btn = tv.group.AddActionButton(tv.ID()+"_action_"+label, btnLabel, func() {
		// A hidden entry gets no input: even a direct TriggerClick must
		// not fire the callback while the entry is hidden.
		if btn != nil && !btn.Base().IsVisible() {
			return
		}
		if onClick != nil {
			onClick()
		}
	})
	tv.labels = append(tv.labels, label)
	tv.icons = append(tv.icons, "")
	tv.tabKeys = append(tv.tabKeys, "")
	tv.hidden = append(tv.hidden, false)
	tv.actionOn = append(tv.actionOn, false)
	tv.badges = append(tv.badges, nil)
	tv.tips = append(tv.tips, "")
	// Action entries get the same tooltip plumbing as destination tabs so
	// SetTabTooltip / SetTabIcon (IconOnly fallback) work uniformly.
	idx := tv.group.Len() - 1
	if btn := tv.group.Button(idx); btn != nil {
		tt := AttachToolTip(btn, "")
		if tv.Vertical {
			tt.Placement = PlacementRight
		}
		btn.AddChild(tt)
		tv.tabTips = append(tv.tabTips, tt)
	} else {
		tv.tabTips = append(tv.tabTips, nil)
	}
	tv.closeButtons = append(tv.closeButtons, nil)
	tv.syncTabTip(idx)
	tv.Repaint()
	return idx
}

// AddMenuAction appends an action tab whose click pops up a Menu anchored
// to the action's header button. items is the menu's content (Label /
// OnClick pairs); pass an empty slice and the click is a no-op (useful as
// a placeholder during authoring). Returns the rail index of the new
// entry. This is the canonical shape the host emits for an action tab
// configured with a Menu in the host.
//
// The Menu is built once at call time and reused on every click — Show /
// Hide capture and release the mouse; clicking outside the menu dismisses
// it. The trigger uses ShowAnchored so the popup drops beneath the
// action's button regardless of rail orientation.
func (tv *TabView) AddMenuAction(label string, items []menus.MenuItem) int {
	var m *Menu
	if len(items) > 0 {
		m = NewMenu(tv.ID()+"_action_menu_"+label, items)
	}
	var idx int
	idx = tv.AddActionTab(label, func() {
		if m == nil {
			return
		}
		m.ShowAnchored(tv.HeaderButton(idx))
	})
	return idx
}

// pushParallelPlaceholders appends a zero / nil entry to every per-tab
// bookkeeping slice. Used by AddSpacer (and any future entry kind that
// owns no per-tab metadata) to keep the slices aligned with the rail.
func (tv *TabView) pushParallelPlaceholders() {
	tv.labels = append(tv.labels, "")
	tv.icons = append(tv.icons, "")
	tv.tabKeys = append(tv.tabKeys, "")
	tv.hidden = append(tv.hidden, false)
	tv.actionOn = append(tv.actionOn, false)
	tv.badges = append(tv.badges, nil)
	tv.tips = append(tv.tips, "")
	tv.tabTips = append(tv.tabTips, nil)
	tv.closeButtons = append(tv.closeButtons, nil)
}

// IsSpacer reports whether the rail entry at idx is a spacer (added via
// AddSpacer) rather than a real tab.
func (tv *TabView) IsSpacer(idx int) bool { return tv.group.IsSpacer(idx) }

// IsAction reports whether the rail entry at idx is an action button
// (added via AddActionTab) rather than a destination tab.
func (tv *TabView) IsAction(idx int) bool { return tv.group.IsAction(idx) }

// SetTabHidden hides or shows the rail entry at idx. A hidden entry takes no space, is not drawn, gets no
// input and is skipped by keyboard navigation; its index and every per-entry setting stay, so showing it
// again restores it unchanged. Hiding the active destination tab selects the nearest visible destination.
// Relays out and repaints, clamping any scroll offset past the shorter range.
//
// **invariant:** a hidden entry has zero extent in both the vertical rail and the horizontal strip, in every variant.
func (tv *TabView) SetTabHidden(idx int, hidden bool) {
	if idx < 0 || idx >= tv.group.Len() {
		return
	}
	for len(tv.hidden) <= idx {
		tv.hidden = append(tv.hidden, false)
	}
	tv.hidden[idx] = hidden
	if btn := tv.group.Button(idx); btn != nil {
		btn.Base().SetVisible(!hidden)
	}
	if cb := func() *Button {
		if idx < len(tv.closeButtons) {
			return tv.closeButtons[idx]
		}
		return nil
	}(); cb != nil {
		cb.Base().SetVisible(!hidden)
	}
	if hidden && tv.group.IsDestination(idx) && tv.Active() == idx {
		newIdx := -1
		for i := idx + 1; i < tv.group.Len(); i++ {
			if tv.group.IsDestination(i) && !tv.tabHiddenAt(i) {
				newIdx = i
				break
			}
		}
		if newIdx < 0 {
			for i := idx - 1; i >= 0; i-- {
				if tv.group.IsDestination(i) && !tv.tabHiddenAt(i) {
					newIdx = i
					break
				}
			}
		}
		if newIdx >= 0 {
			tv.Select(newIdx)
		}
	}
	tv.relayout()
	tv.Repaint()
}

// TabHidden reports whether the entry at idx is hidden. Out-of-range idx reports false.
func (tv *TabView) TabHidden(idx int) bool {
	if idx < 0 || idx >= tv.group.Len() {
		return false
	}
	return tv.tabHiddenAt(idx)
}

func (tv *TabView) tabHiddenAt(idx int) bool {
	if idx < 0 || idx >= len(tv.hidden) {
		return false
	}
	return tv.hidden[idx]
}

// SetActionOn draws the action entry at idx in the selected treatment a destination tab gets when active
// (indicator and selected state layer), without changing Active() or the stack page. It does nothing for an
// index that is not an action entry.
func (tv *TabView) SetActionOn(idx int, on bool) {
	if idx < 0 || idx >= tv.group.Len() {
		return
	}
	if !tv.IsAction(idx) {
		return
	}
	for len(tv.actionOn) <= idx {
		tv.actionOn = append(tv.actionOn, false)
	}
	tv.actionOn[idx] = on
	if btn := tv.group.Button(idx); btn != nil {
		btn.SetChecked(on)
	}
	tv.Repaint()
}

// ActionOn reports SetActionOn's value for idx; false for any index that is not an action entry.
func (tv *TabView) ActionOn(idx int) bool {
	if idx < 0 || idx >= tv.group.Len() {
		return false
	}
	if !tv.IsAction(idx) {
		return false
	}
	if idx >= len(tv.actionOn) {
		return false
	}
	return tv.actionOn[idx]
}

// RemoveTab drops the rail entry at idx (button or spacer). For a real tab
// it also removes the corresponding stack page and parallel bookkeeping.
// No-op if idx is out of range. The active tab is clamped to the new range.
func (tv *TabView) RemoveTab(idx int) {
	if idx < 0 || idx >= tv.group.Len() {
		return
	}
	// Real tabs have a corresponding stack page; spacers don't.
	if stackIdx := tv.group.StackIndex(idx); stackIdx >= 0 {
		tv.stack.RemovePage(stackIdx)
		tv.steps.RemoveStep(stackIdx)
	}
	tv.group.RemoveButton(idx)
	if idx < len(tv.badges) {
		tv.badges = append(tv.badges[:idx], tv.badges[idx+1:]...)
	}
	if idx < len(tv.tips) {
		tv.tips = append(tv.tips[:idx], tv.tips[idx+1:]...)
	}
	if idx < len(tv.tabTips) {
		tv.tabTips = append(tv.tabTips[:idx], tv.tabTips[idx+1:]...)
	}
	if idx < len(tv.labels) {
		tv.labels = append(tv.labels[:idx], tv.labels[idx+1:]...)
	}
	if idx < len(tv.tabKeys) {
		tv.tabKeys = append(tv.tabKeys[:idx], tv.tabKeys[idx+1:]...)
	}
	if idx < len(tv.icons) {
		tv.icons = append(tv.icons[:idx], tv.icons[idx+1:]...)
	}
	if idx < len(tv.closeButtons) {
		tv.closeButtons = append(tv.closeButtons[:idx], tv.closeButtons[idx+1:]...)
	}
	if idx < len(tv.hidden) {
		tv.hidden = append(tv.hidden[:idx], tv.hidden[idx+1:]...)
	}
	if idx < len(tv.actionOn) {
		tv.actionOn = append(tv.actionOn[:idx], tv.actionOn[idx+1:]...)
	}
	tv.syncStepActive()
	tv.Repaint()
}

// syncTabTip pushes the effective hover text into the tab at idx's
// ToolTip. Called whenever the label, icon, IconOnly flag, or explicit
// tooltip text changes.
func (tv *TabView) syncTabTip(idx int) {
	if idx < 0 || idx >= len(tv.tabTips) {
		return
	}
	if tt := tv.tabTips[idx]; tt != nil {
		tt.Text = tv.effectiveTip(idx)
	}
}

// effectiveTip resolves the hover text for tab idx: the explicit
// SetTabTooltip text when set, otherwise the label when the label is
// hidden (Vertical + IconOnly with an icon present), otherwise "" (no
// tooltip — the visible label is the label).
func (tv *TabView) effectiveTip(idx int) string {
	if idx >= 0 && idx < len(tv.tips) && tv.tips[idx] != "" {
		return tv.tips[idx]
	}
	if !tv.Vertical || !tv.IconOnly || idx >= len(tv.labels) {
		return ""
	}
	hasIcon := idx < len(tv.icons) && tv.icons[idx] != ""
	if !hasIcon {
		if btn := tv.group.Button(idx); btn == nil || btn.Icon == nil {
			return ""
		}
	}
	return tv.labels[idx]
}

// SetTabTooltip sets the hover text shown over the tab at idx — the value
// that appears when the pointer rests on the tab. Pass "" to clear; in
// IconOnly + vertical mode the tab then falls back to surfacing the
// label (which is otherwise hidden) as the hover text. No-op if idx is
// out of range.
func (tv *TabView) SetTabTooltip(idx int, text string) {
	if idx < 0 || idx >= len(tv.tabTips) {
		return
	}
	for len(tv.tips) <= idx {
		tv.tips = append(tv.tips, "")
	}
	tv.tips[idx] = text
	tv.syncTabTip(idx)
	tv.Repaint()
}

// TabTooltip returns the explicit hover text set for tab idx via
// SetTabTooltip, or "" if none was set / idx is out of range.
func (tv *TabView) TabTooltip(idx int) string {
	if idx < 0 || idx >= len(tv.tips) {
		return ""
	}
	return tv.tips[idx]
}

// SetTabBadge attaches b as the badge drawn over the top-right corner of
// the tab button at idx, half over the button's edge. Pass nil to clear.
// No-op if idx is out of range.
func (tv *TabView) SetTabBadge(idx int, b *Badge) {
	if idx < 0 || idx >= len(tv.badges) {
		return
	}
	tv.badges[idx] = b
	tv.Repaint()
}

// TabBadge returns the badge attached to tab idx, or nil if none / out
// of range. Useful for "create-once, toggle visibility" callers.
func (tv *TabView) TabBadge(idx int) *Badge {
	if idx < 0 || idx >= len(tv.badges) {
		return nil
	}
	return tv.badges[idx]
}

// SetTabBadgeCount shows a count badge on tab idx: a *Badge in the BadgeCount
// variant with Count n, using the Badge's own default colours. An existing
// count badge on the tab is updated in place; a non-count badge is replaced.
// n <= 0 detaches the tab's badge (TabBadge(idx) is nil afterwards). An
// out-of-range idx is a no-op. A count set before the tab exists is not kept:
// write it after AddTab.
func (tv *TabView) SetTabBadgeCount(idx, n int) {
	if idx < 0 || idx >= len(tv.badges) {
		return
	}
	if n <= 0 {
		tv.badges[idx] = nil
		tv.Repaint()
		return
	}
	if b := tv.badges[idx]; b != nil && b.Variant == BadgeCount {
		b.Count = n
	} else {
		b := NewBadge("")
		b.SetCount(n)
		tv.badges[idx] = b
	}
	tv.Repaint()
}

// TabBadgeCount returns the Count of tab idx's badge when it is a BadgeCount
// badge, else 0 (no badge, a non-count badge, or an out-of-range idx).
func (tv *TabView) TabBadgeCount(idx int) int {
	b := tv.TabBadge(idx)
	if b == nil || b.Variant != BadgeCount {
		return 0
	}
	return b.Count
}

// SetTabLabel renames the tab at idx. In vertical mode the rendered
// button text is uppercased to match the Material 3 nav-rail convention; the
// original casing is preserved internally for tooltip fallback.
// IconOnly + vertical with an icon present keeps the button text
// cleared so the glyph stands alone. No-op if idx is out of range.
func (tv *TabView) SetTabLabel(idx int, label string) {
	if idx < 0 || idx >= len(tv.labels) {
		return
	}
	tv.labels[idx] = label
	tv.refreshTabButton(idx)
	if s := tv.group.StackIndex(idx); s >= 0 {
		tv.steps.SetStepLabel(s, label)
	}
	tv.Repaint()
}

// SetTabIcon attaches a Material Symbols icon to the tab at idx. In
// horizontal mode the icon renders left of the label via the underlying
// Button's StartIcon path. In vertical mode it goes through the same
// path, but if IconOnly is also set the label is suppressed so the
// glyph stands alone (the label re-surfaces as the tooltip). Pass an
// empty name to remove the icon. No-op if idx is out of range.
func (tv *TabView) SetTabIcon(idx int, name string) {
	if idx < 0 || idx >= len(tv.icons) {
		return
	}
	tv.icons[idx] = name
	tv.refreshTabButton(idx)
	tv.Repaint()
}

// SetTabIconByName is an alias for SetTabIcon, retained for callers
// (notably the host's host) that match it against the semantic-name
// resolver convention used elsewhere in the catalog.
func (tv *TabView) SetTabIconByName(idx int, semanticName string) {
	tv.SetTabIcon(idx, semanticName)
}

// refreshTabButton re-applies the button text + icon for tab idx from
// the stored label / icon name, honouring Vertical (uppercase) and
// IconOnly (clear text when an icon is present), then re-syncs the
// tooltip. Raw image icons set externally on the Button (no name) are
// left alone — icons[idx] is "" in that case.
func (tv *TabView) refreshTabButton(idx int) {
	btn := tv.group.Button(idx)
	if btn == nil || idx >= len(tv.labels) {
		return
	}
	iconName := ""
	if idx < len(tv.icons) {
		iconName = tv.icons[idx]
	}
	if iconName != "" {
		// Route through SetStartIcon so the icon is pre-resolved at
		// Button's standard 18dp size — Label's lazy resolution
		// fallback uses 24dp which crowds the strip vertically and
		// pushes the glyph into the active-tab underline.
		btn.SetStartIcon(iconName)
	} else if btn.IconName != "" {
		btn.SetStartIcon("")
	}
	label := tv.labels[idx]
	if tv.Vertical && !tv.Stepper {
		label = strings.ToUpper(label)
	}
	if iconName != "" && tv.Vertical && tv.IconOnly {
		btn.Text = ""
	} else {
		btn.Text = label
	}
	tv.syncTabTip(idx)
	btn.Repaint()
}

// Active returns the index of the currently active tab.
func (tv *TabView) Active() int { return tv.group.Active() }

// HeaderButton returns the strip Button for tab idx, or nil if out of range.
func (tv *TabView) HeaderButton(idx int) *Button { return tv.group.Button(idx) }

// RailLen returns the total number of rail entries (destinations plus
// spacers and action buttons). Callers iterating the rail for hit-testing
// or rendering should use this rather than Stack().Count(), which only
// counts destinations.
func (tv *TabView) RailLen() int { return tv.group.Len() }

// EntryBounds returns the layout slot for rail entry idx, regardless of
// kind. Real buttons return their own Bounds(); spacers return the
// leftover-space rect they were given. Returns the empty rect when idx
// is out of range or layout hasn't run.
func (tv *TabView) EntryBounds(idx int) render.Rect { return tv.group.EntryBounds(idx) }

// Stack exposes the underlying StackedWidget.
func (tv *TabView) Stack() *StackedWidget { return tv.stack }

// Select activates the tab at idx (no-op if out of range or already active).
func (tv *TabView) Select(idx int) {
	tv.group.Select(idx)
}

// SetStepper switches the vertical rail between buttons and the composed
// step rail (see Stepper and Steps), relaying out so the swap shows at
// once. Vertical-only — with Vertical false the flag is stored but nothing
// changes until the rail runs down the side.
func (tv *TabView) SetStepper(on bool) {
	tv.Stepper = on
	tv.relayout()
	tv.Repaint()
}

// Variant reports the strip layout (Standard / FullWidth).
func (tv *TabView) Variant() TabVariant { return tv.variant }

// SetVariant switches the strip layout and relays out so the strip resizes
// at once.
func (tv *TabView) SetVariant(v TabVariant) {
	tv.variant = v
	tv.relayout()
	tv.Repaint()
}

// Steps returns the step rail Stepper mode shows: step i is destination tab
// i (stack page i — spacers and action entries have no step). Per-step
// state rides on the Stepper's own setters (SetStepCompleted, SetStepError,
// SetStepDisabled, SetStepOptional, SetStepIcon, SetNonLinear, and the keyed
// MarkCompletedThrough / SyncWorkflowState / SetActiveKey), which address
// steps by that destination index; a step reached there shows its page. The
// TabView keeps step labels, keys and the active step in line with its
// tabs. Never nil.
func (tv *TabView) Steps() *Stepper { return tv.steps }

// stepperRail reports whether the rail is the composed step rail: Stepper
// set on a vertical TabView.
func (tv *TabView) stepperRail() bool { return tv.Stepper && tv.Vertical }

// syncStepActive points the step rail at the shown page after a structural
// change that moved the page without a page-changed broadcast (a removal
// clamping the active index).
func (tv *TabView) syncStepActive() {
	if s := tv.stack.Active; s >= 0 && s < tv.steps.Count() && s != tv.steps.ActiveStep() {
		tv.steps.SetActiveStep(s)
	}
}
