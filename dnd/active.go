package dnd

import "github.com/ricochet2200/glimmer/dispatch"

// ActivePayload returns the payload of the drag in progress on the active
// dispatcher, or nil when there is no active dispatcher, its drag layer is
// not a DragController, or no drag is active. A drop target calls it from
// Update to learn that a drag it would accept is under way, so it can draw
// the faint armed ring (DrawDropRing with hovered false) before the cursor
// reaches it.
//
// **invariant:** a non-nil result is the controller's live Payload, whose
// Type is non-empty; it is nil whenever DragController.Active is false.
func ActivePayload() *Payload {
	d := dispatch.ActiveDispatcher()
	if d == nil {
		return nil
	}
	dc, ok := d.DragLayer().(*DragController)
	if !ok || dc == nil || !dc.Active() {
		return nil
	}
	return dc.PayloadVal()
}
