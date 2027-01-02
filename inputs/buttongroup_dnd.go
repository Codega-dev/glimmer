package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
)

// DragPayloadFor, when non-nil, makes the group a drag source: crossing
// the drag threshold over a member button asks for that member's payload,
// and a nil return cancels the drag (the press stays a click). Members
// the function returns nil for — spacers always, action buttons by the
// host's choice — are not draggable. Follows the Tree precedent (the
// container negotiates; the handle stays inert) rather than wrapping
// members, so group membership, selection, and styling are untouched.
func (bg *ButtonGroup) SetDragSource(payloadFor func(memberIdx int) *dnd.Payload) {
	bg.dragPayloadFor = payloadFor
}

// StartDrag implements dnd.DragSource. The pressed member resolves from
// the threshold-cross position localized into group space (members are
// live widgets with current bounds — no press-time stash needed).
func (bg *ButtonGroup) StartDrag(at render.Point) *dnd.Payload {
	if bg.dragPayloadFor == nil {
		return nil
	}
	idx := bg.memberIndexAt(at)
	if idx < 0 {
		return nil
	}
	return bg.dragPayloadFor(idx)
}

// memberIndexAt returns the index of the member button under the
// screen-space cursor, or -1. Spacers (nil entries) never hit.
func (bg *ButtonGroup) memberIndexAt(at render.Point) int {
	local := dispatch.CursorInWidgetSpace(bg, render.ScreenPoint(at))
	for i, btn := range bg.buttons {
		if btn == nil {
			continue
		}
		if btn.Bounds().ContainsPoint(local) {
			return i
		}
	}
	return -1
}

// SetDropTarget makes the group a drop target for the given MIME patterns
// (see dnd.mimeMatch — parameterized patterns constrain by instance) with
// auto-accept on hover and a single drop callback. Empty mimes (the
// default) accepts nothing, so non-participating groups behave exactly as
// before.
func (bg *ButtonGroup) SetDropTarget(mimes []string, onDrop func(*core.DropEvent) bool) {
	bg.dropMimes = append([]string(nil), mimes...)
	bg.onDropEvent = onDrop
}

// AcceptedTypes implements dnd.DropTarget.
func (bg *ButtonGroup) AcceptedTypes() []string { return bg.dropMimes }

// OnDragEnter implements dnd.DropTarget (no group-level affordance).
func (bg *ButtonGroup) OnDragEnter(_ *core.DragEvent) {}

// OnDragOver implements dnd.DropTarget: auto-accept, mirroring
// NewDropTarget. Type matching already gated the target; acceptance is
// about the gesture, and a compatible type over the group is always a
// legal hover.
func (bg *ButtonGroup) OnDragOver(ev *core.DragEvent) { ev.Accept = true }

// OnDragLeave implements dnd.DropTarget (no group-level affordance).
func (bg *ButtonGroup) OnDragLeave(_ *core.DragEvent) {}

// OnDrop implements dnd.DropTarget, delegating to the host callback. A
// nil callback rejects.
func (bg *ButtonGroup) OnDrop(ev *core.DropEvent) bool {
	if bg.onDropEvent == nil {
		return false
	}
	return bg.onDropEvent(ev)
}

// RemoveButton drops the entry at idx (destination / spacer / action). The
// active index is clamped: the previously-active destination stays selected
// unless it was the one removed, in which case the closest remaining
// destination gets selected. active goes to -1 when no destinations
// remain. No-op when idx is out of range.
func (bg *ButtonGroup) RemoveButton(idx int) {
	if idx < 0 || idx >= len(bg.buttons) {
		return
	}
	if removed := bg.buttons[idx]; removed != nil {
		removed.SetParent(nil)
		delete(bg.variantOverride, removed)
	}
	bg.buttons = append(bg.buttons[:idx], bg.buttons[idx+1:]...)
	if idx < len(bg.entryKind) {
		bg.entryKind = append(bg.entryKind[:idx], bg.entryKind[idx+1:]...)
	}
	switch {
	case bg.DestinationCount() == 0:
		bg.active = -1
	case bg.active == idx:
		bg.active = -1
		// Find nearest destination (prefer same idx, otherwise step back).
		newIdx := -1
		for i := idx; i < len(bg.buttons); i++ {
			if bg.kindAt(i) == kindButton {
				newIdx = i
				break
			}
		}
		if newIdx < 0 {
			for i := idx - 1; i >= 0; i-- {
				if bg.kindAt(i) == kindButton {
					newIdx = i
					break
				}
			}
		}
		if newIdx >= 0 && !bg.MultiToggle {
			bg.selectButton(newIdx)
		}
	case bg.active > idx:
		bg.active--
	}
	bg.rebuildConnectedStyles()
	bg.Repaint()
}

// userShown returns the indices of entries that participate in layout:
// non-nil buttons the caller left visible. Overflow-hidden entries are
// included here — Measure / Layout decide the overflow set from this —
// while shownEntries (below) is the post-collapse set Children draws.
func (bg *ButtonGroup) userShown() []int {
	var out []int
	for i, btn := range bg.buttons {
		if btn == nil || !btn.Base().IsVisible() {
			continue
		}
		out = append(out, i)
	}
	return out
}

// shownEntries is userShown minus the overflow tail. Children, Draw and the
// layout pass all read this, so a button folded into the ⋮ menu takes no
// space, paints nothing, and receives no hits (the dispatcher additionally
// skips invisible widgets, but parents are responsible for layout space).
func (bg *ButtonGroup) shownEntries() []int {
	var out []int
	for i, btn := range bg.buttons {
		if btn == nil || !btn.Base().IsVisible() || bg.overflowHidden[i] {
			continue
		}
		out = append(out, i)
	}
	return out
}

// Children exposes the laid-out buttons for hit-testing. Spacer entries
// contribute nothing, and neither do caller-hidden or overflow-folded
// buttons. The active ⋮ overflow button is exposed last.
func (bg *ButtonGroup) Children() []core.Widget {
	shown := bg.shownEntries()
	out := make([]core.Widget, 0, len(shown)+1)
	for _, i := range shown {
		out = append(out, bg.buttons[i])
	}
	if bg.overflowActive && bg.overflowBtn != nil {
		out = append(out, bg.overflowBtn)
	}
	if bg.failedData() {
		out = append(out, bg.dataErrorFor().IconWidget())
	}
	return out
}
func (bg *ButtonGroup) selectButton(idx int) {
	// At read, clicks change nothing and fire no change event. The direct
	// TriggerClick path still toggles a checkable member's own checked
	// state before reaching here, so re-assert the selection as it was.
	if bg.isRead() {
		for i, btn := range bg.buttons {
			if btn != nil && btn.Checkable {
				btn.SetChecked(i == bg.active)
			}
		}
		return
	}
	// Only destination entries can be selected; spacers and actions are
	// silently ignored so the caller doesn't have to guard.
	if bg.kindAt(idx) != kindButton {
		return
	}
	if bg.isSplit() {
		// Every entry of a split button acts; none checks.
		if btn := bg.buttons[idx]; btn != nil {
			bg.actionPub.Publish(ButtonActionEvent{Index: idx, ID: btn.ID(), Label: btn.Text})
		}
		return
	}
	if bg.MultiToggle {
		if btn := bg.buttons[idx]; btn != nil {
			btn.SetChecked(!btn.Checked())
		}
		bg.changed.Publish(idx)
		return
	}
	if idx == bg.active {
		if bg.AllowNone {
			// Multi-state switch rest state: re-clicking the active
			// destination clears the rail to none (-1) and unchecks every
			// member. Publish -1 so wires observe the transition.
			bg.active = -1
			for _, btn := range bg.buttons {
				if btn == nil {
					continue
				}
				btn.SetChecked(false)
			}
			bg.changed.Publish(-1)
			return
		}
		// Re-clicking the active destination must not un-press it: the raw
		// click already toggled the member's own checked state before this
		// ran, so re-assert it. No Changed publish - nothing changed.
		if btn := bg.buttons[idx]; btn != nil {
			btn.SetChecked(true)
		}
		return
	}
	bg.active = idx
	for i, btn := range bg.buttons {
		if btn == nil {
			continue
		}
		// Action buttons have Checkable=false so SetChecked is a no-op for
		// them — they never paint the checked overlay.
		btn.SetChecked(i == idx)
	}
	bg.changed.Publish(idx)
}
