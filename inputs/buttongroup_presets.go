package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/theme"
)

// This file holds ButtonGroup's shipped structural presets: the heterogeneous
// action-bar shapes (dialog footers, wizard footers) whose buttons carry
// different emphases, plus the per-button variant override that makes those
// shapes survive the group's connected-style rebuild.
//
// A catalog variant can only pin registered fields (Gap / Vertical / Variant /
// AllowNone) — it cannot add children, and the group applies one Variant to
// every member. The presets below therefore build the rail in code: two action
// entries (clickable, never selectable, so they never paint a checked state
// and never map to a StackedWidget page) around a spacer that pins the confirm
// entry to the trailing edge. Size the group wider than its natural row (e.g.
// stretch it in the parent) so the spacer has leftover space to claim; in a
// shrink-wrapped group the spacer collapses and the pair just sits together.
//
// Shipped shapes:
//   - DialogActions (NewDialogActionsGroup): Cancel(Outlined) + spacer +
//     Confirm(Filled) — the one save/cancel shape, so every dialog footer and
//     inline editor orders and weights the pair the same way.
//   - SaveCancel (NewSaveCancelGroup): DialogActions with the labels fixed to
//     "Cancel" and "Save", for every editor that saves — no caller words its
//     own save button.
//   - StackedActions (NewStackedActionsGroup): vertical DialogActions for
//     narrow dialogs (Material 3 stacked full-width actions).
//   - Switch (NewSwitchGroup): the pill-track multi-state switch. It
//     starts on the first option (Active() == 0); re-clicking the active
//     option keeps it, and AllowNone = true plus SetActive(-1) opts
//     into a none state.
//   - Segmented (NewSegmentedGroup): the pick-one-or-several strip — one
//     outlined strip, the chosen option filled. Active() is the state
//     (-1 = none); AllowNone lets a re-click rest at none.
//
// The rail-with-trailing-action pattern (destinations + spacer + settings
// action, the VS Code / Slack rail) needs no preset: AddButton / AddSpacer /
// AddActionButton already compose it, and its members share one variant.

// dialogActionsGap is the inter-button gap for the action-bar presets: the
// theme's spacing grid × 2 (8px at the default grid), matching MUI's
// DialogActions 8px gap. A positive gap also switches the group off
// connected-corner styling, so each action keeps independent rounding.
func dialogActionsGap() int {
	return theme.Active().Tokens.Space(2)
}

// newFooterGroup returns the shared action-bar base: horizontal unless
// vertical, gapped, Text-variant members, no selection state.
//
// addCancelAction adds the footer family's Cancel entry: an Outlined action,
// so the secondary choice still reads as a button beside the Filled confirm
// (a bare Text Cancel reads as a link). One helper, so every footer shape
// weighs Cancel identically.
func addCancelAction(bg *ButtonGroup, id, label string, onCancel func()) *Button {
	cancel := bg.AddActionButton(id, label, onCancel)
	bg.SetButtonVariant(cancel, theme.ButtonOutlined)
	return cancel
}

func newFooterGroup(id string, vertical bool) *ButtonGroup {
	bg := NewButtonGroup(id, theme.ButtonText)
	bg.Vertical = vertical
	bg.Gap = dialogActionsGap()
	return bg
}

// NewDialogActionsGroup builds the save/cancel footer: a Cancel action, a
// spacer, and a confirm action pinned to the trailing edge (Material 3 dialog
// actions, MUI DialogActions). Cancel is Outlined, confirm carries Filled
// emphasis — the same order and weights in every dialog and inline editor
// (prompts.Confirm, guard and routing editors, filter popovers). Both entries
// are actions — they fire their callback and never become the group's
// selection. Nil callbacks are no-ops. Stretch the group so the spacer has
// room to separate the pair.
func NewDialogActionsGroup(id, cancelLabel, confirmLabel string, onCancel, onConfirm func()) *ButtonGroup {
	bg := newFooterGroup(id, false)
	addCancelAction(bg, id+"-cancel", cancelLabel, onCancel)
	bg.AddSpacer()
	ok := bg.AddActionButton(id+"-confirm", confirmLabel, onConfirm)
	bg.SetButtonVariant(ok, theme.ButtonFilled)
	return bg
}

// NewSaveCancelGroup builds the save footer for an editor: the DialogActions
// shape with its labels fixed — "Cancel" (Outlined) on the leading edge,
// "Save" (Filled) pinned to the trailing edge — so every editor that saves
// reads the same. Use NewDialogActionsGroup only where the confirm action is
// not a save and its verb carries meaning (a confirm prompt's "Delete").
// Members are id+"-cancel" and id+"-confirm"; nil callbacks are no-ops.
func NewSaveCancelGroup(id string, onCancel, onSave func()) *ButtonGroup {
	return NewDialogActionsGroup(id, saveCancelLabelCancel, saveCancelLabelSave, onCancel, onSave)
}

// The SaveCancel labels are fixed, not parameters: a save footer that one
// caller words "Save guard" and another "Save routing" is the drift this
// shape exists to prevent.
const (
	saveCancelLabelCancel = "Cancel"
	saveCancelLabelSave   = "Save"
)

// NewStackedActionsGroup builds a vertical dialog footer for narrow dialogs
// (Material 3 stacked actions): a Cancel action, a spacer, and a confirm action pinned
// to the bottom edge. Same emphases as NewDialogActionsGroup (Outlined +
// Filled).
// Both entries are actions; nil callbacks are no-ops.
func NewStackedActionsGroup(id, cancelLabel, confirmLabel string, onCancel, onConfirm func()) *ButtonGroup {
	bg := newFooterGroup(id, true)
	addCancelAction(bg, id+"-cancel", cancelLabel, onCancel)
	bg.AddSpacer()
	ok := bg.AddActionButton(id+"-confirm", confirmLabel, onConfirm)
	bg.SetButtonVariant(ok, theme.ButtonFilled)
	return bg
}

// NewToolbarGroup builds a compact icon toolbar rail: Text-variant Small
// members, flush (Gap 0, connected corners), horizontal or vertical. Add
// flat icon action buttons (SetFlat) with per-button tones where verdicts
// differ — tones survive connected-style rebuilds. Flipping Vertical after
// members exist needs RefreshConnectedStyles so corners re-seat; setting
// the field alone leaves horizontal rounding on a vertical rail.
func NewToolbarGroup(id string, vertical bool) *ButtonGroup {
	bg := NewButtonGroup(id, theme.ButtonText)
	bg.Vertical = vertical
	bg.Gap = 0
	bg.SetSize(theme.ButtonSizeSmall)
	return bg
}

// NewSwitchGroup builds a multi-state switch: a pill track dividing the
// granted width into equal segments, with a thumb over the active one.
// The switch starts on its first option (Active() == 0), and
// re-clicking the active option keeps it. An author who wants a none
// state sets AllowNone = true and calls SetActive(-1). This is the
// same shape the "Switch" catalog variant describes for a host-built
// group; the constructor is the code-built equivalent (a variant
// cannot add children).
func NewSwitchGroup(id string, labels ...string) *ButtonGroup {
	bg := NewButtonGroup(id, theme.ButtonOutlined)
	bg.Gap = 0
	bg.Look = ButtonGroupSwitch
	for i, l := range labels {
		bg.AddButton(id+"-opt-"+strconv.Itoa(i), l)
	}
	return bg
}

// NewSegmentedGroup builds the pick-one-of-N strip: one outlined strip, the
// chosen option filled with the group's selected pair (Material 3 segmented
// button). Active() is the state (-1 = none); AllowNone lets a re-click rest
// at none. This is the code-built form of the "Segmented" catalog variant
// (a variant cannot add children): set MultiToggle = true for a several-of-N
// strip (before or after adding labels), Vertical for a column, and pick the
// size with SetSize.
func NewSegmentedGroup(id string, labels ...string) *ButtonGroup {
	bg := NewButtonGroup(id, theme.ButtonOutlined)
	bg.Look = ButtonGroupSegmented
	bg.AllowNone = false
	for i, l := range labels {
		bg.AddButton(id+"-opt-"+strconv.Itoa(i), l)
	}
	return bg
}

// SwitchOn reports whether a 2-option switch group currently selects index 1
// (the "on" segment). Only meaningful for groups built as Off/On pairs;
// wider groups should read Active() directly.
func (bg *ButtonGroup) SwitchOn() bool { return bg.active == 1 }

// SetSwitchOn drives a 2-option switch group: true selects index 1 (on),
// false selects index 0 (off, not none). Only meaningful for Off/On pairs.
func (bg *ButtonGroup) SetSwitchOn(on bool) {
	if on {
		bg.Select(1)
		return
	}
	bg.Select(0)
}

// SetButtonVariant pins an explicit Material 3 variant on one member button, so a
// heterogeneous rail (Outlined Cancel beside Filled confirm) survives the group's
// connected-style rebuild — without this the next rebuild would reset every
// member to the group's Variant. The override is recorded, not just applied:
// later adds, SetSize / SetEnabled / SetColor, and Layout-triggered rebuilds
// keep deriving this button's chrome from v. Removing the button drops its
// override. No-op for a button that is not a member (beyond the plain variant
// set, which still applies).
func (bg *ButtonGroup) SetButtonVariant(btn *Button, v theme.ButtonVariant) {
	if btn == nil {
		return
	}
	btn.SetVariant(v)
	if bg.IndexOf(btn) < 0 {
		return
	}
	if bg.variantOverride == nil {
		bg.variantOverride = map[*Button]theme.ButtonVariant{}
	}
	bg.variantOverride[btn] = v
	bg.rebuildConnectedStyles()
	bg.Repaint()
}

// NewSplitButton builds a Filled split button: one pill whose label segment
// (member id+"-main") performs the primary action and whose square chevron
// segment opens a menu of the items (members id+"-item-<i>"), anchored under
// the whole control. Every member is an action entry: set icons on the
// returned group's members (Button(i).SetStartIcon) and subscribe
// ActionPressed or each member's click. With no items there is no chevron.
// This is the code-built form of the "Split" catalog variant (a variant
// cannot add children); the "SplitOutlined" variant restyles it.
func NewSplitButton(id, label string, items ...string) *ButtonGroup {
	bg := NewButtonGroup(id, theme.ButtonFilled)
	bg.Look = ButtonGroupSplit
	bg.Gap = 0
	bg.AllowNone = false
	bg.AddActionButton(id+"-main", label, nil)
	for i, it := range items {
		bg.AddActionButton(id+"-item-"+strconv.Itoa(i), it, nil)
	}
	return bg
}
