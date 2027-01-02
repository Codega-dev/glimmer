package dispatch

import (
	"math"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

const (
	doubleClickWindow = 300 * time.Millisecond
	// doubleClickRadius is the "same spot" allowance, in LOGICAL pixels — read
	// it through clickRadius(), never raw. Cursor positions and widget bounds
	// are both in physical pixels, and an app that lays out at the monitor's
	// device scale (the host does, so glyphs rasterise natively) gets two
	// physical pixels per logical one at 200%. A raw 5 would be ~2 logical
	// pixels of allowance there — tighter than any OS grants — and ordinary
	// clicks and double-clicks would be dropped on high-DPI displays.
	doubleClickRadius = 5

	// doubleTapRadius is the "same spot" allowance for touch double-taps, in
	// LOGICAL pixels — read it through doubleTapRadiusPx(), never raw. It
	// scales with render.UIScale() like doubleClickRadius and is a deliberately
	// fixed hit-slop value (docs/kb/theme-and-tokens.md "Deliberate exceptions").
	doubleTapRadius = 24

	// Held-key repeat thresholds. Tuned to feel like a desktop OS at the
	// default Ebiten 60 TPS: ~500ms initial delay before repeats start,
	// then ~30Hz while the key stays down.
	keyRepeatInitialFrames  = 30
	keyRepeatIntervalFrames = 2
)

// repeatableKeys is the curated set of editing/navigation keys that emit
// synthetic OnKeyDown events while held. Plain character keys are excluded
// because text input arrives via OnTextInput, which Ebiten already repeats.
var repeatableKeys = []core.Key{
	core.KeyBackspace, core.KeyDelete,
	core.KeyArrowLeft, core.KeyArrowRight, core.KeyArrowUp, core.KeyArrowDown,
	core.KeyHome, core.KeyEnd, core.KeyPageUp, core.KeyPageDown,
	core.KeyEnter, core.KeyTab,
}

// isModifierKey reports whether k is a modifier key itself; those never take
// part in the Meta-held tracking, only the keys pressed alongside them do.
func isModifierKey(k core.Key) bool {
	switch k {
	case core.KeyShift, core.KeyShiftLeft, core.KeyShiftRight, core.KeyControl, core.KeyAlt, core.KeyMeta:
		return true
	}
	return false
}

// Dispatcher routes input events from Ebiten polling APIs to widgets.
// It owns focus, hover, mouse-capture, and double-click bookkeeping.
//
// **invariant:** downTargets[btn] is non-nil only while the corresponding
// mouse button is held; captured is non-nil only while a widget has
// explicitly requested mouse capture via CaptureMouse.
//
// **invariant:** a key released on Meta's behalf gets no repeat and no
// second OnKeyUp until the source reports it pressed again.
type Dispatcher struct {
	focused core.Widget
	// pointerLast is set while the last thing pressed was the pointer rather than
	// a key; see FocusVisible.
	pointerLast bool
	// inKeyDown is set while a key press is handled; see SetFocus.
	inKeyDown bool
	// captureStack is the LIFO stack of widgets that have requested mouse
	// capture. Captured() returns the top (most-recently captured) entry.
	// A stack rather than a single slot so that nested captures restore
	// cleanly: a Dialog captures itself in Show, a chooser inside the
	// Dialog captures itself on a drag-start, the chooser releases on
	// drag-end → the dialog's capture is restored without anyone having
	// to remember to re-capture. Without the stack, a single ReleaseMouse
	// from any descendant blows away the modal's capture and every
	// subsequent click falls through to the main tree.
	captureStack []core.Widget
	hoverTarget  core.Widget
	lastCursor   render.ScreenPoint
	cursorValid  bool
	// frameAt is when this frame came, prevFrameAt when the one before did.
	frameAt, prevFrameAt time.Time
	downTargets          [3]core.Widget
	downPos              [3]render.ScreenPoint
	downPointer          [3]core.PointerKind
	mousePresses         [3]mousePressRecord
	lastClicks           [3]clickRecord
	pointer              touchPointer
	touchPan             touchPanState
	longPress            longPressState
	// longPressSuppressClick is set when a long-press fires and cleared by the
	// next primary touchPress: the lift delivers OnMouseUp but no click or
	// double-click and records no click for double-click pairing.
	longPressSuppressClick bool
	fling                  flingState
	// metaHeldKeys holds non-modifier keys that went down while Meta was held;
	// metaReleasedKeys holds keys already released on Meta's behalf. Browsers
	// send no keyup for a key released while Cmd is held, so without this a
	// key stays down in the repeat loop and never gets its release.
	metaHeldKeys     map[core.Key]bool
	metaReleasedKeys map[core.Key]bool
	// Layer slots wired by mainwindow. Nil until attached — callers that
	// fire before MainWindow is created get no-op behaviour (same as the
	// globalDispatcher == nil guard that existed before the split).
	popupLayer   PopupLayer
	overlayLayer OverlayLayer
	dragLayer    DragLayer
	resizeLayer  ResizeLayer
}

// clickRecord is the previous click on a mouse button, used to detect a
// double-click by time + position proximity (see handleMouseUp). A zero When
// means "no prior click"; the huge duration since the zero time never satisfies
// doubleClickWindow, so the first click is never spuriously paired.
type clickRecord struct {
	when time.Time
	pos  render.ScreenPoint
}

// mousePressRecord is the mouse press for one button, kept apart from the
// shared downTargets/downPos/downPointer slots because a touch press is
// delivered through the left-button slot and would overwrite them while the
// mouse press is still outstanding. It also remembers whether the press armed
// a drag, started a resize, or added a mouse capture, so a dropped release can
// undo only what belongs to the mouse press.
type mousePressRecord struct {
	active  bool
	when    time.Time
	target  core.Widget
	pos     render.ScreenPoint
	capture core.Widget
	resize  bool
	drag    bool
	// again is set when the press came in one frame with the release before it.
	// Its own release may have come in that frame too, and is then not reported:
	// the source tells of one release in a frame. The next frame shows which it
	// was. See endUnreportedPresses.
	again bool
}

func NewDispatcher() *Dispatcher { return &Dispatcher{} }

// Focused returns the currently focused widget, or nil.
func (d *Dispatcher) Focused() core.Widget { return d.focused }

// SetFocus moves keyboard focus, firing OnFocus on the previous and new targets.
func (d *Dispatcher) SetFocus(w core.Widget) {
	if d.focused == w {
		return
	}
	prev := d.focused
	d.focused = w
	if d.inKeyDown && w != nil {
		// Before OnFocus, which a ToolTip answers by showing or not.
		d.pointerLast = false
	}
	// Focus rings and carets follow the focused widget; see core.MarkFrameDirty.
	core.MarkFrameDirty()
	when := time.Now()
	if prev != nil {
		if cb := prev.Base().OnFocus; cb != nil {
			cb(&core.FocusEvent{ID: core.NextEventID(), Gained: false, When: when})
		}
	}
	if w != nil {
		if cb := w.Base().OnFocus; cb != nil {
			cb(&core.FocusEvent{ID: core.NextEventID(), Gained: true, When: when})
		}
	}
}

// FocusVisible reports whether the focus is to be shown: a ring, a tooltip, or
// whatever else tells a person at the keyboard where they are. It is false from
// a press of the mouse or a finger until the next key, so a focus that a click
// moved, or that a menu or a dialog gave back after one, is there but not
// marked. It is true before the first press. A key pressed with Ctrl, Alt or
// Meta is a shortcut, which people at the mouse use too, and changes nothing
// unless it moves the focus.
// This is the web's :focus-visible. A text field shows its focus either way: that
// is where typing goes.
func (d *Dispatcher) FocusVisible() bool { return !d.pointerLast }

// notePress records whether the pointer or a key was pressed last, and repaints
// the focused widget when that changes how it looks.
func (d *Dispatcher) notePress(pointer bool) {
	if d.pointerLast == pointer {
		return
	}
	d.pointerLast = pointer
	core.MarkFrameDirty()
	if d.focused != nil {
		d.focused.Base().Repaint()
	}
}

// Captured returns the top-of-stack widget that owns mouse capture, or
// nil when no widget has captured. Use this to ask "who currently sees
// every mouse event?"; it follows the standard LIFO discipline so a
// chooser that captures during a drag, then releases, restores the
// previously-captured widget (typically the modal dialog containing it).
func (d *Dispatcher) Captured() core.Widget {
	if n := len(d.captureStack); n > 0 {
		return d.captureStack[n-1]
	}
	return nil
}

// CaptureMouse pushes w onto the capture stack so all subsequent mouse
// events route to w until a matching ReleaseMouse. Used by widgets with
// popups/dropdowns whose hit area extends outside their normal bounds,
// and by drag handlers that need events while the cursor leaves the
// drag origin. Idempotent: re-capturing the widget already at the top
// of the stack is a no-op so that a handler that defensively calls
// CaptureMouse twice doesn't have to release twice.
func (d *Dispatcher) CaptureMouse(w core.Widget) {
	if w == nil {
		return
	}
	if n := len(d.captureStack); n > 0 && d.captureStack[n-1] == w {
		return
	}
	d.captureStack = append(d.captureStack, w)
}

// ReleaseMouse pops the top capture entry. Calling it from a widget
// that did NOT capture is harmless (the top entry, whoever it is, gets
// popped — but in practice every CaptureMouse is paired with exactly
// one ReleaseMouse so the entry that pops is always the caller). The
// previously-captured widget, if any, regains capture.
func (d *Dispatcher) ReleaseMouse() {
	if n := len(d.captureStack); n > 0 {
		d.captureStack = d.captureStack[:n-1]
	}
}

// ReleaseMouseFor pops w from the capture stack regardless of its
// position. Use it when a widget needs to relinquish capture but isn't
// sure it's at the top (a transient overlay may have stacked above it).
// No-op if w is not in the stack.
func (d *Dispatcher) ReleaseMouseFor(w core.Widget) {
	for i := len(d.captureStack) - 1; i >= 0; i-- {
		if d.captureStack[i] == w {
			d.captureStack = append(d.captureStack[:i], d.captureStack[i+1:]...)
			return
		}
	}
}

// SimulateMouseDown invokes the dispatcher's mouse-down handler with a
// synthesized event. Useful for integration tests and headless
// harnesses that need to drive a real click through the dispatcher's
// hit-test + popup-layer + capture routing — the path the live app's
// Ebiten input loop takes — without having to run the input poll.
func (d *Dispatcher) SimulateMouseDown(root core.Widget, btn core.MouseButton, cursor render.ScreenPoint, mods core.Modifiers, when time.Time) {
	d.handleMouseDown(root, btn, cursor, mods, when)
}

// SimulateMouseUp injects a synthetic button release through the same
// routing path SimulateMouseDown uses. Test harnesses pair the two to
// drive a full click (the dispatcher fires OnClick from handleMouseUp
// when downTarget == upTarget).
func (d *Dispatcher) SimulateMouseUp(root core.Widget, btn core.MouseButton, cursor render.ScreenPoint, mods core.Modifiers, when time.Time) {
	d.handleMouseUp(root, btn, cursor, mods, when)
}

// SimulateClick fires MouseDown followed by MouseUp at the same cursor
// position so the dispatcher's down/up pairing logic synthesises a
// click on the target. Convenience for tests that just want to click.
func (d *Dispatcher) SimulateClick(root core.Widget, btn core.MouseButton, cursor render.ScreenPoint, mods core.Modifiers, when time.Time) {
	d.handleMouseDown(root, btn, cursor, mods, when)
	d.handleMouseUp(root, btn, cursor, mods, when)
}

// DrawOverlays paints registered overlays, then popup widgets, then the drag
// ghost, in that order so the drag image is always on top. Popups paint above
// overlays because any live popup postdates the last overlay push (PushOverlay
// dismisses every DismissibleOverlay), so it was opened from the topmost
// overlay's own controls — a ComboBox dropdown inside a modal dialog must
// paint over the dialog, not under it. Called by MainWindow.DrawRoot.
func (d *Dispatcher) DrawOverlays(s canvas.Surface) {
	if d.overlayLayer != nil {
		d.overlayLayer.Draw(s)
	}
	if d.popupLayer != nil {
		d.popupLayer.Draw(s)
	}
	if d.dragLayer != nil {
		d.dragLayer.DrawOverlay(s)
	}
}

// DispatchFrame drains one frame of input from Ebiten and routes it to the
// widget tree rooted at root. Call once per frame from MainWindow.
func (d *Dispatcher) DispatchFrame(root core.Widget) {
	if root == nil {
		return
	}
	when := time.Now()
	d.prevFrameAt, d.frameAt = d.frameAt, when
	mx, my := input.CursorPosition()
	rawMouse := render.ScreenPoint{X: mx, Y: my}
	mods := readModifiers()
	touches := input.AppendTouches(nil)
	pf := d.pointer.resolveFrame(rawMouse, touches)
	pf.dragging = d.dragLayer != nil && d.dragLayer.Active()
	cursor := pf.cursor

	// Let go of focus, hover and capture held by widgets that left the tree
	// since the last frame, before this frame's events are routed.
	d.dropStaleTargets(root, cursor, when, pf.kind)
	d.endUnreportedPresses(root, mods, when)

	// Input is a frame change in itself: hover highlights, drag ghosts and
	// pointer-tracking widgets paint from it, so a frame with input is never
	// skipped (core.MarkFrameDirty). The per-kind marks sit below.
	if !d.cursorValid || cursor != d.lastCursor {
		core.MarkFrameDirty()
	}

	// Momentum from a pan lift steps once per frame, before this frame's touch
	// handling, so the lift frame that started it does not step it early. A new
	// touch stops the fling and is swallowed for its whole life (it delivers no
	// press, though it can still become a pan); a mouse press stops the fling
	// and is delivered as usual. The wheel does not stop a fling.
	stopFlingTouch := false
	if d.fling.active {
		if pf.touchPress {
			d.fling.active = false
			stopFlingTouch = true
		} else if anyMouseButtonJustPressed() {
			d.fling.active = false
		}
	}
	if d.fling.active {
		d.stepFling()
	}

	if src, ok := input.(dropSource); ok {
		if files := src.AppendDroppedFiles(nil); len(files) > 0 {
			ev := &core.FileDropEvent{Pos: cursor.Point(), Files: files}
			for w := d.capturedOrHitTest(root, cursor); w != nil; w = w.Parent() {
				if target, ok := w.(core.FileDropTarget); ok {
					target.DropFiles(ev)
					if ev.Handled {
						break
					}
				}
			}
			core.MarkFrameDirty()
		}
	}
	if pf.secondTouchDown {
		d.tryStartPinch(root, &pf, mods, when)
	}
	if pf.pinchActive || pf.pinchSuppressed {
		if pf.pinchEvent {
			d.dispatchPinch(&pf, when)
		}
		if pf.pinchAllUp {
			d.clearHover(pf.cursor, when, core.PointerTouch)
			core.MarkFrameDirty()
		}
		d.dispatchWheel(cursor, when)
		d.dispatchKeyboard(root, mods, when)
		d.lastCursor = cursor
		d.cursorValid = true
		return
	}

	if pf.touchDriven {
		touchDown := pf.touchPress
		classifierFrame := false
		if pf.touchPress {
			if d.beginTouchClassifier(root, pf.cursor) {
				d.touchPan.swallowed = stopFlingTouch
				pf.touchPress = false
				classifierFrame = true
			} else if stopFlingTouch {
				d.touchPan.inert = true
				pf.touchPress = false
				classifierFrame = true
			}
		} else if d.touchPan.held || d.touchPan.panning || d.touchPan.inert {
			d.stepTouchClassifier(root, &pf, mods, when)
			classifierFrame = true
		}
		d.stepLongPress(root, &pf, touchDown, mods, when)
		// Hover enters at the touch-down point (the touched widget gets
		// OnHover Entered), but does not follow the finger while the
		// classifier is holding or panning.
		if d.pointer.primaryDown && (!classifierFrame || touchDown) {
			d.updateHoverKind(root, cursor, when, pf.kind)
		}
		if pf.touchMove {
			d.dispatchMouseMoveKind(root, cursor, when, pf.kind)
		}
		buttonsPF := pf
		if classifierFrame {
			buttonsPF.touchPress = false
			buttonsPF.touchMove = false
			buttonsPF.touchRelease = false
			buttonsPF.touchCancel = false
		}
		d.dispatchMouseButtons(root, buttonsPF, mods, when)
		if pf.touchRelease && !d.pointer.primaryDown {
			d.clearHover(pf.releasePos, when, core.PointerTouch)
		}
		d.dispatchWheel(cursor, when)
		d.dispatchKeyboard(root, mods, when)
		d.lastCursor = cursor
		d.cursorValid = true
		return
	}

	if pf.present {
		d.updateHoverKind(root, cursor, when, core.PointerMouse)
		if !pf.mouseReacquired {
			d.dispatchMouseMoveKind(root, cursor, when, core.PointerMouse)
		}
	}
	d.dispatchMouseButtons(root, pf, mods, when)
	d.dispatchWheel(cursor, when)
	d.dispatchKeyboard(root, mods, when)

	d.lastCursor = cursor
	d.cursorValid = true
}

// widgetAttached reports whether w is still part of the tree the dispatcher
// routes input for: its Parent() chain reaches root, or a widget registered
// as an open overlay or popup. A shown modal dialog detaches from the page on
// Show and is re-rooted on the overlay layer instead, so its subtree stays
// attached; a widget removed from the tree has a chain ending at nil and is
// not. Only the chain is walked — at most a handful of widgets — never the
// tree's children.
func (d *Dispatcher) widgetAttached(w, root core.Widget) bool {
	var top core.Widget
	for x := w; x != nil; x = x.Parent() {
		if sameWidget(x, root) || d.overlayIsRegistered(x) {
			return true
		}
		top = x
	}
	if top == nil {
		return false
	}
	// A registered popup lives on the popup layer, detached from the page
	// tree, so its chain ends at the popup itself.
	return d.popupIsRegistered(top)
}

// sameWidget compares two widgets by their underlying BaseWidget. A widget's
// Parent() chain reaches the root's embedded BaseWidget, not the outer widget
// that embeds it (root may be an app struct like *orderlines.OrderLines), so
// interface identity alone misses the root.
func sameWidget(a, b core.Widget) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Base() == b.Base()
}

// popupIsRegistered reports whether w is a live popup on the attached popup
// layer. The attached layer answers by registration — an optional
// IsRegistered extension, which the application's popup layer implements —
// never by what a hit test at one point returns, so a second popup covering
// w's centre does not read as w being closed. A dismissed popup is no longer
// registered, so its stale subtree reports false.
//
// The centre-point hit test below is only a fallback for a layer that does
// not answer IsRegistered, and it is wrong whenever another popup covers the
// centre of w's bounds: the hit then belongs to the covering popup and w
// reports closed while still open. Layers should implement IsRegistered.
func (d *Dispatcher) popupIsRegistered(w core.Widget) bool {
	if w == nil || d.popupLayer == nil {
		return false
	}
	type registry interface {
		IsRegistered(core.Widget) bool
	}
	if r, ok := d.popupLayer.(registry); ok {
		return r.IsRegistered(w)
	}
	r := w.Bounds()
	if r.W <= 0 || r.H <= 0 {
		return false
	}
	at := render.ScreenPoint{X: r.X + r.W/2, Y: r.Y + r.H/2}
	hit := d.popupLayer.HitTest(at)
	for x := hit; x != nil; x = x.Parent() {
		if x == w {
			return true
		}
	}
	return false
}

// dropStaleTargets releases focus, hover and mouse capture held by widgets
// that are no longer attached to the frame's tree. It runs once per
// DispatchFrame before any event is routed, so a removed widget still gets
// the OnFocus(Gained: false) / OnHover(Entered: false) exit it would normally
// receive, and a removed capturer stops swallowing the pointer (the capture
// entry under it regains capture, as ReleaseMouseFor does).
//
// Press targets (downTargets) are deliberately left alone: a gesture whose
// press landed on a widget removed mid-drag must still deliver its release
// through to the attached capturer.
func (d *Dispatcher) dropStaleTargets(root core.Widget, cursor render.ScreenPoint, when time.Time, pointer core.PointerKind) {
	if d.focused != nil && !d.widgetAttached(d.focused, root) {
		d.SetFocus(nil)
	}
	if len(d.captureStack) > 0 {
		kept := d.captureStack[:0]
		for _, w := range d.captureStack {
			if d.widgetAttached(w, root) {
				kept = append(kept, w)
			}
		}
		for i := len(kept); i < len(d.captureStack); i++ {
			d.captureStack[i] = nil
		}
		d.captureStack = kept
	}
	if d.hoverTarget != nil && !d.widgetAttached(d.hoverTarget, root) {
		d.clearHover(cursor, when, pointer)
	}
}

func (d *Dispatcher) updateHover(root core.Widget, cursor render.ScreenPoint, when time.Time) {
	d.updateHoverKind(root, cursor, when, core.PointerMouse)
}

func (d *Dispatcher) updateHoverKind(root core.Widget, cursor render.ScreenPoint, when time.Time, pointer core.PointerKind) {
	hoverTarget := d.capturedOrHitTest(root, cursor)
	if d.hoverTarget == hoverTarget {
		return
	}
	core.MarkFrameDirty()
	if d.hoverTarget != nil {
		if cb := d.hoverTarget.Base().OnHover; cb != nil {
			cb(&core.HoverEvent{ID: core.NextEventID(), Entered: false, Pos: cursorInWidgetSpace(d.hoverTarget, cursor), Pointer: pointer, When: when})
		}
	}
	if hoverTarget != nil {
		if cb := hoverTarget.Base().OnHover; cb != nil {
			cb(&core.HoverEvent{ID: core.NextEventID(), Entered: true, Pos: cursorInWidgetSpace(hoverTarget, cursor), Pointer: pointer, When: when})
		}
	}
	d.hoverTarget = hoverTarget
}

// clearHover clears the current hover target and notifies it that the pointer
// left, used after the primary touch lifts or is cancelled.
func (d *Dispatcher) clearHover(cursor render.ScreenPoint, when time.Time, pointer core.PointerKind) {
	if d.hoverTarget == nil {
		return
	}
	target := d.hoverTarget
	d.hoverTarget = nil
	core.MarkFrameDirty()
	if cb := target.Base().OnHover; cb != nil {
		cb(&core.HoverEvent{ID: core.NextEventID(), Entered: false, Pos: cursorInWidgetSpace(target, cursor), Pointer: pointer, When: when})
	}
}

func (d *Dispatcher) dispatchMouseMove(root core.Widget, cursor render.ScreenPoint, when time.Time) {
	d.dispatchMouseMoveKind(root, cursor, when, core.PointerMouse)
}

func (d *Dispatcher) dispatchMouseMoveKind(root core.Widget, cursor render.ScreenPoint, when time.Time, pointer core.PointerKind) {
	if !d.cursorValid || cursor == d.lastCursor {
		return
	}
	// A runtime resize drag short-circuits everything else: the cursor's
	// only job during the drag is to update the target's Preferred size.
	// Skipping the drag controller and OnMouseMove fan-out also keeps the
	// drag-source threshold logic from spuriously firing.
	if d.resizeLayer != nil && d.resizeLayer.Active() {
		d.resizeLayer.ApplyDelta(render.Point(cursor))
		return
	}
	// Drag controller sees the move first so it can transition states and
	// route DragEvents to drop targets. Regular OnMouseMove still fires
	// for non-drag move handlers.
	if d.dragLayer != nil {
		d.dragLayer.OnMouseMove(root, render.Point(cursor), when)
	}

	// Like the wheel, a move belongs to what the cursor is over. hoverTarget is
	// capture- and popup-scoped (see capturedOrHitTest), so a capturing widget
	// still receives the move — either directly, when the cursor is over it or
	// outside everything, or by bubble from its own child. Targeting the
	// capture directly instead left hover dead in an open dropdown: a Dialog
	// captures for as long as it is shown, so the popup list under the cursor
	// never got the move that sets its hot row, and no row ever highlighted.
	target := d.hoverTarget
	if target == nil {
		target = d.Captured()
	}
	if target == nil {
		return
	}
	// ev.Pos is in the receiving widget's local space; the bubble loop
	// overwrites it via cursorInWidgetSpace on every iteration. The
	// initial value seeded here is never read by handlers.
	ev := &core.MouseMoveEvent{
		ID:      core.NextEventID(),
		Pos:     render.Point(cursor),
		Delta:   render.Point{X: cursor.X - d.lastCursor.X, Y: cursor.Y - d.lastCursor.Y},
		Buttons: d.readMouseButtonMask(),
		Pointer: pointer,
		When:    when,
	}
	// Snapshot capture before dispatch — a handler can release it
	// mid-bubble and we still want bubbling to stop at the original
	// captured widget. See stopBubbleAtCapture's doc comment.
	captureFloor := d.Captured()
	overlayStop := d.overlayStopSet()
	for w := target; w != nil; w = w.Parent() {
		if cb := w.Base().OnMouseMove; cb != nil {
			ev.Pos = cursorInWidgetSpace(w, cursor)
			cb(ev)
		}
		if ev.Handled || stopBubbleAtCapture(captureFloor, w) || (overlayStop[w]) {
			break
		}
	}
}

func (d *Dispatcher) dispatchMouseButtons(root core.Widget, pf pointerFrame, mods core.Modifiers, when time.Time) {
	for _, btn := range []core.MouseButton{core.MouseButtonLeft, core.MouseButtonRight, core.MouseButtonMiddle} {
		if !pf.droppedReleases.IsPressed(btn) {
			continue
		}
		rec := d.mousePresses[btn]
		if !rec.active && d.downPointer[btn] == core.PointerMouse {
			// Defensive fallback for a press that was not tracked separately.
			rec = mousePressRecord{active: true, target: d.downTargets[btn], pos: d.downPos[btn]}
		}
		d.mousePresses[btn] = mousePressRecord{}
		// Clear the shared press slot only when it still belongs to the mouse
		// press; a live touch owns the left-button slot and must keep it.
		if d.downPointer[btn] == core.PointerMouse {
			d.downTargets[btn] = nil
			d.downPos[btn] = render.ScreenPoint{}
			d.downPointer[btn] = core.PointerMouse
		}
		if rec.resize && d.resizeLayer != nil && d.resizeLayer.Active() {
			d.resizeLayer.Finish()
		}
		if rec.drag && d.dragLayer != nil && d.dragLayer.Active() {
			d.dragLayer.Cancel()
		}
		d.deliverCancelledMouseUp(root, btn, rec.target, core.PointerMouse, pf.rawMouse, mods, when)
		if rec.target != nil {
			d.ReleaseMouseFor(rec.target)
		}
		if rec.capture != nil && rec.capture != rec.target {
			d.ReleaseMouseFor(rec.capture)
		}
	}
	if pf.touchRelease {
		core.MarkFrameDirty()
		if pf.touchCancel {
			d.handleTouchCancel(root, pf.releasePos, mods, when)
		} else {
			d.handleMouseUpKind(root, core.MouseButtonLeft, pf.releasePos, mods, when, core.PointerTouch)
		}
	}
	if pf.touchPress {
		core.MarkFrameDirty()
		d.handleMouseDownKind(root, core.MouseButtonLeft, pf.cursor, mods, when, core.PointerTouch)
	}
	if pf.suppressMouse {
		return
	}
	for _, btn := range []core.MouseButton{core.MouseButtonLeft, core.MouseButtonRight, core.MouseButtonMiddle} {
		down, up := pf.mouseDownMask.IsPressed(btn), pf.mouseUpMask.IsPressed(btn)
		// A frame that took long can hold both. After a press of a moment ago they
		// are its end and the start of the next one, as in a double click; else they
		// are one short click. A press that had lasted long before this frame may
		// have been let go where the program did not hear of it, as outside a
		// browser's window: it ends without a release, as when the next press comes
		// in a frame of its own.
		rec := d.mousePresses[btn]
		again := down && up && rec.active && d.prevFrameAt.Sub(rec.when) < doubleClickWindow
		if again {
			core.MarkFrameDirty()
			if btn == core.MouseButtonLeft && !pf.dragging && d.dragLayer != nil && d.dragLayer.Active() {
				// The move of this frame began a drag, but it may have been the way
				// from what was let go to what was pressed next: two clicks.
				d.dragLayer.Cancel()
			}
			d.handleMouseUpKind(root, btn, pf.cursor, mods, when, core.PointerMouse)
			up = false
		}
		if down {
			core.MarkFrameDirty()
			d.handleMouseDownKind(root, btn, pf.cursor, mods, when, core.PointerMouse)
			d.mousePresses[btn].again = again
		}
		if up {
			core.MarkFrameDirty()
			d.handleMouseUpKind(root, btn, pf.cursor, mods, when, core.PointerMouse)
		}
	}
}

// endUnreportedPresses ends a press whose release came in the frame of the press and
// was not reported (see mousePressRecord.again): the button is up now, or pressed
// anew, with no release in this frame. A button that is still down was not let go,
// and its release will be reported. It runs before the moves of this frame and
// lets go where the press was, since that is where the mouse was in that frame.
func (d *Dispatcher) endUnreportedPresses(root core.Widget, mods core.Modifiers, when time.Time) {
	for _, btn := range []core.MouseButton{core.MouseButtonLeft, core.MouseButtonRight, core.MouseButtonMiddle} {
		rec := d.mousePresses[btn]
		if !rec.active || !rec.again {
			continue
		}
		d.mousePresses[btn].again = false
		if input.IsMouseButtonJustReleased(btn) ||
			input.IsMouseButtonPressed(btn) && !input.IsMouseButtonJustPressed(btn) {
			continue
		}
		core.MarkFrameDirty()
		d.handleMouseUpKind(root, btn, rec.pos, mods, when, core.PointerMouse)
	}
}

func (d *Dispatcher) handleMouseDown(root core.Widget, btn core.MouseButton, cursor render.ScreenPoint, mods core.Modifiers, when time.Time) {
	d.handleMouseDownKind(root, btn, cursor, mods, when, core.PointerMouse)
}

func (d *Dispatcher) handleMouseDownKind(root core.Widget, btn core.MouseButton, cursor render.ScreenPoint, mods core.Modifiers, when time.Time, pointer core.PointerKind) {
	// Before anything else: a popup this press closes may give the focus back.
	d.notePress(true)
	if pointer == core.PointerTouch && btn == core.MouseButtonLeft {
		d.longPress.pressDelivered = true
	}
	// Click-outside-dismiss: any open popups that don't contain the
	// cursor get closed before the rest of the dispatch sees the click.
	// We deliberately do NOT consume the click — it still routes to its
	// target normally, matching the desktop convention that closing a
	// menu by clicking elsewhere also activates whatever was clicked.
	// Runs for every button, not just left: a right-click outside an open
	// context menu (e.g. on a different row that will spawn its own menu)
	// must close the first menu, otherwise both stack up open at once.
	if d.popupLayer != nil {
		d.popupLayer.DismissMissed(cursor)
	}
	target := d.capturedOrHitTest(root, cursor)
	d.downTargets[btn] = target
	d.downPos[btn] = cursor
	d.downPointer[btn] = pointer
	if pointer == core.PointerMouse {
		captureBefore := d.Captured()
		d.mousePresses[btn] = mousePressRecord{active: true, when: when, target: target, pos: cursor}
		defer func() {
			if d.mousePresses[btn].active {
				if after := d.Captured(); after != captureBefore {
					d.mousePresses[btn].capture = after
				}
			}
		}()
	}
	if btn == core.MouseButtonLeft {
		d.handleFocusOnClick(target)
		// Runtime resize handle wins over drag-start and user handlers.
		// If tryStartRuntimeResize captures, the drag-controller's
		// onMouseDown is skipped so a press on the handle isn't also
		// queued as a potential drag-source threshold-cross.
		ev := &core.MouseEvent{ID: core.NextEventID(), Pos: render.Point(cursor), ScreenPos: render.Point(cursor), Button: btn, Modifiers: mods, Pointer: pointer, When: when}
		if d.resizeLayer != nil && d.resizeLayer.TryStart(target, ev) {
			if pointer == core.PointerMouse {
				d.mousePresses[btn].resize = true
			} else if d.mousePresses[btn].active {
				// The touch press now owns the resize.
				d.mousePresses[btn].resize = false
			}
			return
		}
		if d.dragLayer != nil {
			d.dragLayer.OnMouseDown(target, render.Point(cursor))
			if pointer == core.PointerMouse {
				d.mousePresses[btn].drag = true
			} else if d.mousePresses[btn].active {
				// OnMouseDown reset the drag controller to the touch press.
				d.mousePresses[btn].drag = false
			}
		}
	}
	if target == nil {
		return
	}
	captureFloor := d.Captured()
	overlayStop := d.overlayStopSet()
	ev := &core.MouseEvent{ID: core.NextEventID(), Pos: render.Point(cursor), ScreenPos: render.Point(cursor), Button: btn, Modifiers: mods, Pointer: pointer, When: when}
	for w := target; w != nil; w = w.Parent() {
		if cb := w.Base().OnMouseDown; cb != nil {
			ev.Pos = cursorInWidgetSpace(w, cursor)
			cb(ev)
		}
		if ev.Handled || stopBubbleAtCapture(captureFloor, w) || (overlayStop[w]) {
			break
		}
	}
}

func (d *Dispatcher) handleMouseUp(root core.Widget, btn core.MouseButton, cursor render.ScreenPoint, mods core.Modifiers, when time.Time) {
	d.handleMouseUpKind(root, btn, cursor, mods, when, core.PointerMouse)
}

func (d *Dispatcher) handleMouseUpKind(root core.Widget, btn core.MouseButton, cursor render.ScreenPoint, mods core.Modifiers, when time.Time, pointer core.PointerKind) {
	defer d.endPress()
	downTarget := d.downTargets[btn]
	downPos := d.downPos[btn]
	pressPointer := d.downPointer[btn]
	if pointer == core.PointerMouse {
		if rec := d.mousePresses[btn]; rec.active {
			downTarget = rec.target
			downPos = rec.pos
			pressPointer = core.PointerMouse
			d.mousePresses[btn] = mousePressRecord{}
		}
	}
	d.downTargets[btn] = nil
	d.downPointer[btn] = core.PointerMouse

	// Runtime resize takes priority over drag-controller and click
	// synthesis. Releasing the button always ends the drag — same shape
	// as the drag controller's "drag was active → suppress click" rule.
	if btn == core.MouseButtonLeft && d.resizeLayer != nil && d.resizeLayer.Active() {
		d.resizeLayer.Finish()
		return
	}

	upTarget := d.capturedOrHitTest(root, cursor)
	// Snapshot capture BEFORE dispatching — handlers may release it
	// mid-bubble (a ComboBox's option-click collapses the popup), and
	// we still want the bubble to stop at the original captured widget
	// rather than leak into its ancestors.
	captureFloor := d.Captured()
	overlayStop := d.overlayStopSet()

	// If a drag was active, the controller consumes the up event and we
	// suppress the synthesized click + double-click chain — the user was
	// dragging, not clicking.
	if btn == core.MouseButtonLeft && d.dragLayer != nil && d.dragLayer.OnMouseUp(render.Point(cursor), when) {
		return
	}

	releaseTarget := downTarget
	if releaseTarget == nil {
		releaseTarget = upTarget
	}
	// A widget holding mouse capture owns the whole gesture, including the
	// release. If the press-target was pulled out of the tree mid-drag — the
	// design canvas removes the dragged node to build its inline move preview —
	// its parent chain no longer climbs back to the capturer, so the bubble
	// below would never reach it and the capturer's OnMouseUp (which commits
	// the move) would silently never fire. Detect that orphaned case and route
	// the release straight to the capturer.
	if captureFloor != nil && releaseTarget != nil {
		reachesCapturer := false
		for w := releaseTarget; w != nil; w = w.Parent() {
			if w == captureFloor {
				reachesCapturer = true
				break
			}
		}
		if !reachesCapturer {
			releaseTarget = captureFloor
		}
	}
	if releaseTarget != nil {
		ev := &core.MouseEvent{ID: core.NextEventID(), Pos: render.Point(cursor), ScreenPos: render.Point(cursor), Button: btn, Modifiers: mods, Pointer: pointer, When: when}
		for w := releaseTarget; w != nil; w = w.Parent() {
			if cb := w.Base().OnMouseUp; cb != nil {
				ev.Pos = cursorInWidgetSpace(w, cursor)
				cb(ev)
			}
			if ev.Handled || stopBubbleAtCapture(captureFloor, w) || (overlayStop[w]) {
				break
			}
		}
	}

	// A long-press consumed the gesture: its lift delivered OnMouseUp above
	// (and a drop when a drag was active) but synthesizes no click or
	// double-click and records nothing for double-click pairing.
	if btn == core.MouseButtonLeft && pointer == core.PointerTouch && d.longPressSuppressClick {
		return
	}

	// Pair press + release into a click, and deliver it to the widget the user
	// PRESSED (downTarget) rather than whatever a hit-test resolves at release.
	// Requiring downTarget == upTarget silently drops
	// clicks the instant the widget is relaid-out or rebuilt between the two
	// frames — the single-click analogue of the double-click identity bug fixed
	// just below. See clickPairs for what qualifies as "in place". downPos is
	// only meaningful while the button is held, which downTarget != nil
	// already guarantees.
	if downTarget == nil || !clickPairs(downTarget, downPos, cursor) {
		return
	}
	// Right-click on the same target: synthesize OnContextMenu in addition
	// to the normal OnClick. Both bubble; handlers can stop either chain
	// independently by setting Handled.
	if btn == core.MouseButtonRight {
		ctxEv := &core.MouseEvent{ID: core.NextEventID(), Pos: render.Point(cursor), ScreenPos: render.Point(cursor), Button: btn, Modifiers: mods, Pointer: pointer, When: when}
		for w := downTarget; w != nil; w = w.Parent() {
			if cb := w.Base().OnContextMenu; cb != nil {
				ctxEv.Pos = cursorInWidgetSpace(w, cursor)
				cb(ctxEv)
			}
			if ctxEv.Handled || stopBubbleAtCapture(captureFloor, w) || (overlayStop[w]) {
				break
			}
		}
	}
	clickEv := &core.MouseEvent{ID: core.NextEventID(), Pos: render.Point(cursor), ScreenPos: render.Point(cursor), Button: btn, Modifiers: mods, Pointer: pointer, When: when}
	for w := downTarget; w != nil; w = w.Parent() {
		if cb := w.Base().OnClick; cb != nil {
			clickEv.Pos = cursorInWidgetSpace(w, cursor)
			cb(clickEv)
		}
		if clickEv.Handled || stopBubbleAtCapture(captureFloor, w) || (overlayStop[w]) {
			break
		}
	}

	// Double-click detection is POSITION + TIME + button, not widget identity.
	// A second click within doubleClickWindow and doubleClickRadius of the last
	// one is a double-click, delivered (by bubbling) to whatever sits under the
	// cursor now — the OS model. Keying on the hit-widget INSTANCE
	// breaks whenever a list/tree rebuilds its row/cell widgets
	// between the two clicks (a background refresh, a data reload, a ComboBox
	// filter keystroke, virtualized recycling): the second click lands on a
	// fresh widget pointer for the same logical row, the identities mismatch,
	// and the open/activate gesture silently never fires. The radius is the "same target" guarantee: every row,
	// option, and control is taller and wider than it, so two clicks within it
	// are on the same one no matter how the widgets churn.
	last := d.lastClicks[btn]
	if !last.when.IsZero() &&
		when.Sub(last.when) < doubleClickWindow &&
		withinDoubleClickRadius(cursor, last.pos, pressPointer) {
		dblEv := &core.MouseEvent{ID: core.NextEventID(), Pos: render.Point(cursor), ScreenPos: render.Point(cursor), Button: btn, Modifiers: mods, Pointer: pointer, When: when}
		for w := downTarget; w != nil; w = w.Parent() {
			if cb := w.Base().OnDoubleClick; cb != nil {
				dblEv.Pos = cursorInWidgetSpace(w, cursor)
				cb(dblEv)
			}
			if dblEv.Handled || stopBubbleAtCapture(captureFloor, w) || (overlayStop[w]) {
				break
			}
		}
		d.lastClicks[btn] = clickRecord{}
	} else {
		d.lastClicks[btn] = clickRecord{when: when, pos: cursor}
	}
}

// endPress tells the popup layer, when it asks for that, that what it closed no
// longer counts as closed by the press: the press has been handled to its end,
// with its click or as one that was cancelled, or a key came in between.
func (d *Dispatcher) endPress() {
	if l, ok := d.popupLayer.(interface{ PressEnded() }); ok {
		l.PressEnded()
	}
}

// clickPairs reports whether a press at downPos and a release at cursor (both
// screen-space) add up to a click on target. Two ways to qualify, in the order
// the desktop convention sets them:
//
//  1. The release lands inside the widget that was pressed. Press and release
//     on the same control is a click, however far the cursor travelled in
//     between — every desktop toolkit works this way. Requiring near-zero
//     travel instead silently drops ordinary clicks: a
//     hand drifts a few pixels while pressing, and on a high-DPI display those
//     are physical pixels, so the allowance runs out at a movement the user
//     can't even perceive.
//  2. Failing that, the release is still within clickRadius of the press
//     point. The widget was relaid-out or rebuilt from under a stationary
//     cursor between the two frames (a property panel header refresh nudging its
//     gear, a list rebuilding its rows), so its current bounds no longer
//     answer for where the user actually pressed.
//
// A real drag both leaves the pressed widget and moves past the radius, so it
// still cancels the click (press a button, slide off, release → nothing).
func clickPairs(target core.Widget, downPos, cursor render.ScreenPoint) bool {
	if target == nil {
		return false
	}
	bounds := render.Rect(WidgetToScreenRect(target, target.Bounds()))
	if bounds.ContainsPoint(render.Point(cursor)) {
		return true
	}
	return withinClickRadius(cursor, downPos)
}

// withinClickRadius reports whether two screen points are close enough to count
// as the same spot — the "didn't move" test for both the click fallback above
// and double-click pairing.
func withinClickRadius(a, b render.ScreenPoint) bool {
	r := clickRadius()
	return render.AbsInt(a.X-b.X) <= r && render.AbsInt(a.Y-b.Y) <= r
}

// withinDoubleClickRadius reports whether two screen points are close enough
// to pair into a double-click: doubleTapRadiusPx for a touch press, clickRadius
// for a mouse press.
func withinDoubleClickRadius(a, b render.ScreenPoint, pointer core.PointerKind) bool {
	r := clickRadius()
	if pointer == core.PointerTouch {
		r = doubleTapRadiusPx()
	}
	return render.AbsInt(a.X-b.X) <= r && render.AbsInt(a.Y-b.Y) <= r
}

// clickRadius resolves doubleClickRadius into the physical-pixel space the
// cursor and widget bounds live in. See the constant's doc comment.
func clickRadius() int {
	scaled := int(math.Round(doubleClickRadius * render.UIScale()))
	if scaled < doubleClickRadius {
		return doubleClickRadius
	}
	return scaled
}

// doubleTapRadiusPx resolves doubleTapRadius into the physical-pixel space the
// cursor and widget bounds live in. The touch double-tap allowance is a
// deliberately fixed hit-slop value (docs/kb/theme-and-tokens.md "Deliberate
// exceptions"), scaled the same way clickRadius scales doubleClickRadius.
func doubleTapRadiusPx() int {
	scaled := int(math.Round(doubleTapRadius * render.UIScale()))
	if scaled < doubleTapRadius {
		return doubleTapRadius
	}
	return scaled
}

func (d *Dispatcher) handleFocusOnClick(target core.Widget) {
	for w := target; w != nil; w = w.Parent() {
		if w.Base().Focusable {
			d.SetFocus(w)
			return
		}
	}
	d.SetFocus(nil)
}

// wheelDelta is v, or no movement when v is no number or infinite: no widget has
// to expect that.
func wheelDelta(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func (d *Dispatcher) dispatchWheel(cursor render.ScreenPoint, when time.Time) {
	wx, wy := input.Wheel()
	wx, wy = wheelDelta(wx), wheelDelta(wy)
	if wx == 0 && wy == 0 {
		return
	}
	core.MarkFrameDirty()
	// The wheel goes to what the cursor is OVER, not to whatever holds the
	// mouse capture. hoverTarget is already capture-scoped (capturedOrHitTest
	// hit-tests inside the captured subtree and falls back to the capturing
	// widget), so this keeps a modal exclusive — a wheel outside it still
	// resolves to the modal — while letting content inside it scroll. Sending
	// the wheel straight to the captured widget instead made a shown Dialog
	// swallow every scroll: a dialog captures for the whole time it is open,
	// so its scrollable content never saw a wheel event until an unrelated
	// click happened to drop the capture.
	target := d.hoverTarget
	if target == nil {
		target = d.Captured()
	}
	if target == nil {
		return
	}
	captureFloor := d.Captured()
	overlayStop := d.overlayStopSet()
	ev := &core.WheelEvent{ID: core.NextEventID(), Pos: render.Point(cursor), DX: wx, DY: wy, When: when}
	for w := target; w != nil; w = w.Parent() {
		if cb := w.Base().OnWheel; cb != nil {
			ev.Pos = cursorInWidgetSpace(w, cursor)
			cb(ev)
		}
		if ev.Handled || stopBubbleAtCapture(captureFloor, w) || (overlayStop[w]) {
			break
		}
	}
}

// keyStart returns where a key event begins bubbling: the focused widget,
// or the root when nothing is focused — common when the user last clicked a
// non-focusable widget (a canvas, a label). Falling back to the root keeps
// root-level shortcuts (Ctrl+S, undo, …) firing; OnTextInput stays
// focused-only since untargeted text input has no meaning.
func (d *Dispatcher) keyStart(root core.Widget) core.Widget {
	if d.focused != nil {
		return d.focused
	}
	return root
}

func keyDownOf(b *core.BaseWidget) func(*core.KeyEvent) { return b.OnKeyDown }

// bubbleKey walks start's parent chain calling pick's callback until the
// event is handled.
func (d *Dispatcher) bubbleKey(start core.Widget, ev *core.KeyEvent, pick func(*core.BaseWidget) func(*core.KeyEvent)) {
	for w := start; w != nil; w = w.Parent() {
		if cb := pick(w.Base()); cb != nil {
			cb(ev)
		}
		if ev.Handled {
			break
		}
	}
}

// handleKeyDown is the single key-down path: bubble from the focused widget
// (or root), then, if unhandled, offer the event to the action registry
// (a bound chord fires from the focused widget or the root), then Tab moves
// focus to the next (Shift+Tab: previous) focusable widget and Escape
// cancels an active drag.
func (d *Dispatcher) handleKeyDown(root core.Widget, ev *core.KeyEvent) {
	if !isModifierKey(ev.Key) && ev.Modifiers&(core.ModCtrl|core.ModAlt|core.ModMeta) == 0 {
		d.notePress(false)
	}
	if !isModifierKey(ev.Key) {
		// Also where the release of the press never came.
		d.endPress()
	}
	defer func(was bool) { d.inKeyDown = was }(d.inKeyDown)
	d.inKeyDown = true
	d.bubbleKey(d.keyStart(root), ev, keyDownOf)
	if ev.Handled {
		return
	}
	if d.fireActionKey(root, ev) {
		return
	}
	switch ev.Key {
	case core.KeyTab:
		if ev.Modifiers&core.ModShift != 0 {
			d.tabToPrev(root)
		} else {
			d.tabToNext(root)
		}
	case core.KeyEscape:
		if d.dragLayer != nil && d.dragLayer.Active() {
			d.dragLayer.Cancel()
		}
	}
}

func (d *Dispatcher) dispatchKeyboard(root core.Widget, mods core.Modifiers, when time.Time) {
	// Key events bubble from the focused widget up its parent chain. With
	// nothing focused — common when the user last clicked a non-focusable
	// widget (a canvas, a label) — keyboard input would otherwise be
	// dropped entirely, killing root-level shortcuts (Ctrl+S, undo, …).
	// Fall back to the root so those still fire; OnTextInput stays
	// focused-only since untargeted text input has no meaning.
	keyUp := func(b *core.BaseWidget) func(*core.KeyEvent) { return b.OnKeyUp }

	// Browsers send no keyup for a key released while Cmd is held, and Ebiten
	// clears a key only on its keyup, so the key stays reported pressed. On
	// the first frame without Meta, release every recorded key that is still
	// down with one synthetic OnKeyUp bubbled from the key-start widget, and
	// remember it so the repeat loop stops and its later real release is
	// swallowed.
	if mods&core.ModMeta == 0 && len(d.metaHeldKeys) > 0 {
		if d.metaReleasedKeys == nil {
			d.metaReleasedKeys = make(map[core.Key]bool)
		}
		for k := range d.metaHeldKeys {
			if !input.IsKeyPressed(k) {
				continue
			}
			d.bubbleKey(d.keyStart(root), &core.KeyEvent{ID: core.NextEventID(), Key: k, Modifiers: mods, When: when}, keyUp)
			d.metaReleasedKeys[k] = true
		}
		d.metaHeldKeys = nil
	}

	pressed := input.AppendJustPressedKeys(nil)
	if len(pressed) > 0 {
		core.MarkFrameDirty()
	}
	for _, k := range pressed {
		delete(d.metaReleasedKeys, k)
		if mods&core.ModMeta != 0 && !isModifierKey(k) {
			if d.metaHeldKeys == nil {
				d.metaHeldKeys = make(map[core.Key]bool)
			}
			d.metaHeldKeys[k] = true
		}
		ev := &core.KeyEvent{ID: core.NextEventID(), Key: k, Modifiers: mods, When: when}
		d.handleKeyDown(root, ev)
	}
	// Synthesize repeat events for held editing/navigation keys. Ebiten
	// already repeats character input via AppendInputChars, but it does
	// not auto-repeat the keys in `repeatableKeys` — so a user holding
	// Backspace would see a single delete without this loop. A key released
	// on Meta's behalf is skipped: the browser may still report it down long
	// after the user let go.
	for _, k := range repeatableKeys {
		if d.metaReleasedKeys[k] {
			continue
		}
		dur := input.KeyPressDuration(k)
		if dur <= keyRepeatInitialFrames {
			continue
		}
		if (dur-keyRepeatInitialFrames)%keyRepeatIntervalFrames != 0 {
			continue
		}
		core.MarkFrameDirty()
		d.bubbleKey(d.keyStart(root), &core.KeyEvent{ID: core.NextEventID(), Key: k, Modifiers: mods, Repeat: true, When: when}, keyDownOf)
	}
	released := input.AppendJustReleasedKeys(nil)
	if len(released) > 0 {
		core.MarkFrameDirty()
	}
	for _, k := range released {
		delete(d.metaHeldKeys, k)
		if d.metaReleasedKeys[k] {
			delete(d.metaReleasedKeys, k)
			continue
		}
		d.bubbleKey(d.keyStart(root), &core.KeyEvent{ID: core.NextEventID(), Key: k, Modifiers: mods, When: when}, keyUp)
	}
	chars := input.AppendInputChars(nil)
	// Browsers append a printable event.key as a typed rune with no modifier
	// check, so Ctrl+Z and Cmd+Z would type "z" after the shortcut ran; the
	// desktop sends nothing for Cmd and a control character for Ctrl that
	// OnTextInput handlers drop. AltGr (Ctrl+Alt) and Option (Alt) type real
	// characters, so only Meta, or Ctrl without Alt, drops the frame's runes.
	if mods&core.ModMeta != 0 || (mods&core.ModCtrl != 0 && mods&core.ModAlt == 0) {
		chars = nil
	}
	if len(chars) > 0 {
		core.MarkFrameDirty()
	}
	if len(chars) == 0 || d.focused == nil {
		return
	}
	if cb := d.focused.Base().OnTextInput; cb != nil {
		for _, c := range chars {
			cb(c)
		}
	}
}

// capturedOrHitTest returns the deepest widget at cursor that should
// receive the event. Resolution order:
//  1. Walk the popup layer (newest first). Any popup whose bounds
//     contain the cursor wins — popups paint above everything except
//     the drag ghost, so they hit-test above everything too.
//  2. Walk the overlay layer (HitTestable overlays, newest pushed first).
//     Two limits apply: while a non-overlay widget holds the capture,
//     overlays are not asked at all; while an overlay widget (a shown
//     Dialog) holds the capture, only overlays pushed after it are
//     asked.
//  3. If mouse capture is active, search within the captured widget's
//     subtree; descendants get the event if the cursor is over them,
//     otherwise the captured widget itself.
//  4. Otherwise, hit-test the main tree from the root.
//
// Popups win over capture because a live popup always belongs to the
// capturing context: pushing an overlay (the thing that captures —
// e.g. a modal dialog) dismisses every DismissibleOverlay popup first,
// so any popup alive during capture was opened by the captured
// widget's own controls — a ComboBox dropdown inside a dialog. Routing
// its row clicks to the captured dialog instead would make the
// dropdown read-only. Clicks that miss every popup still resolve
// through the capture (and DismissMissed has already dismissed the
// popups they missed).
func (d *Dispatcher) capturedOrHitTest(root core.Widget, cursor render.ScreenPoint) core.Widget {
	p := render.Point(cursor)
	if d.popupLayer != nil {
		if hit := d.popupLayer.HitTest(cursor); hit != nil {
			return hit
		}
	}
	// Overlays sit above the main tree but below popups. Limits:
	//  - a non-overlay capturer suppresses the overlay step entirely, so a
	//    drag passing over a toast is not interrupted;
	//  - an overlay capturer (a shown Dialog) only asks overlays pushed
	//    after it, so toasts under its scrim take no click.
	if d.overlayLayer != nil {
		askOverlays := true
		var floor core.Widget
		if cap := d.Captured(); cap != nil {
			if d.overlayIsRegistered(cap) {
				floor = cap
			} else {
				askOverlays = false
			}
		}
		if askOverlays {
			var hit core.Widget
			if floor == nil {
				hit = d.overlayLayer.HitTest(cursor)
			} else {
				hit = d.overlayHitTestAfter(cursor, floor)
			}
			if hit != nil {
				return hit
			}
		}
	}
	if cap := d.Captured(); cap != nil {
		if child := HitTest(cap, p); child != nil {
			return child
		}
		return cap
	}
	return HitTest(root, p)
}

// stopBubbleAtCapture reports whether a parent-chain bubble for a
// mouse event should terminate after firing on w. Mouse capture means
// exclusive delivery — handlers on ancestors above the captured widget
// must not see events that visually belong to the capturing widget.
//
// captureFloor must be the captured widget as it was AT THE START of
// the dispatch (snapshotted by the caller). A captured widget's
// handler can legitimately release the capture mid-bubble (a ComboBox
// option-click collapses the dropdown and calls ReleaseMouse), and we
// must still stop the bubble at it — using the live d.Captured() here
// would let the event leak into ancestors the moment the widget
// released capture.
func stopBubbleAtCapture(captureFloor, w core.Widget) bool {
	return captureFloor != nil && w == captureFloor
}

// CursorTransformer is implemented by widgets that host a coordinate-
// transformed subtree — e.g. a Graph node frame whose inner widget is
// laid out at native (zoom=1) dimensions in node-local space, while the
// frame itself sits in screen coordinates. HitTest checks for this
// interface and feeds children the transformed cursor so node-local
// bounds match the screen click.
//
// The signature is ScreenPoint → Point because we currently nest
// transformers only one level deep (every CursorTransformer in the
// chain has only screen-space ancestors). If transformer nesting
// becomes a real use case, this contract will need a parent-space
// input type instead.
//
// **invariant:** TransformCursor is the inverse of the layout
// transform the widget applies to its children — calling it on a
// screen-space point returns the matching point in the child subtree's
// coordinate space.
type CursorTransformer interface {
	TransformCursor(screen render.ScreenPoint) render.Point
}

// ScreenSpaceTransformer is the inverse direction of CursorTransformer:
// given a point in the children's coordinate space, return the matching
// point in screen coordinates. Optional — only widgets whose
// descendants paint into screen-space overlays (a ComboBox popup, a
// Tooltip) need this.
//
// **invariant:** LocalToScreen is the inverse of TransformCursor —
// LocalToScreen(TransformCursor(p)) == p for every p (modulo rounding).
type ScreenSpaceTransformer interface {
	LocalToScreen(local render.Point) render.ScreenPoint
}

// WidgetToScreenRect maps a rect expressed in w's own coordinate space
// (the space its Bounds and its children's Bounds use) to screen
// pixels by walking up the parent chain and applying every
// ScreenSpaceTransformer's LocalToScreen along the way. Outside a
// transformer subtree this is the identity, so callers can use it
// unconditionally without paying for it in the common case.
func WidgetToScreenRect(w core.Widget, r render.Rect) render.ScreenRect {
	if w == nil {
		return render.ScreenRect(r)
	}
	tl := render.ScreenPoint{X: r.X, Y: r.Y}
	br := render.ScreenPoint{X: r.X + r.W, Y: r.Y + r.H}
	for x := w.Parent(); x != nil; x = x.Parent() {
		if t, ok := x.(ScreenSpaceTransformer); ok {
			tl = t.LocalToScreen(render.Point(tl))
			br = t.LocalToScreen(render.Point(br))
		}
	}
	return render.ScreenRect{X: tl.X, Y: tl.Y, W: br.X - tl.X, H: br.Y - tl.Y}
}

// WidgetToScreenPoint is the point-valued companion to
// WidgetToScreenRect. It is the inverse of the dispatcher's per-widget
// cursor transform.
func WidgetToScreenPoint(w core.Widget, p render.Point) render.ScreenPoint {
	if w == nil {
		return render.ScreenPoint(p)
	}
	out := render.ScreenPoint(p)
	for x := w.Parent(); x != nil; x = x.Parent() {
		if t, ok := x.(ScreenSpaceTransformer); ok {
			out = t.LocalToScreen(render.Point(out))
		}
	}
	return out
}

// HitTest finds the deepest visible widget whose bounds contain p,
// walking children in reverse order so siblings drawn later (visually
// on top) win. The widget's own bounds are checked before recursing —
// without this guard, scrolled-out-of-view content (whose layout
// bounds extend past the scroll area's edge) would steal hits intended
// for widgets above the scroll container.
//
// p is in w's own coordinate space (the space w.Bounds() lives in).
// At the public entry point — when w is the root or a top-level popup
// — that space IS screen pixels, so callers obtain p with
// render.Point(screen). Inside the recursion, transformer-aware
// children see the transformed point.
//
// Widgets implementing CursorTransformer remap p before the recursion
// descends into their children — used by the Graph to bridge
// screen-space hit-tests into a node's native-coordinate inner widget
// tree.
func HitTest(w core.Widget, p render.Point) core.Widget {
	if w == nil || !w.Base().IsVisible() || !w.Bounds().ContainsPoint(p) {
		return nil
	}
	childP := p
	if t, ok := w.(CursorTransformer); ok {
		// p is in the transformer's parent-space — screen-space for
		// today's single-transformer model (graphNodeFrame always
		// lives under the screen-rooted Graph). The cast asserts that.
		childP = t.TransformCursor(render.ScreenPoint(p))
	}
	children := w.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if hit := HitTest(children[i], childP); hit != nil {
			return hit
		}
	}
	// Inert widgets are hit-transparent: a descendant may still claim the hit
	// (handled above), but the inert widget itself never does — the caller's
	// loop continues and the nearest non-inert ancestor becomes the target.
	if w.Base().Inert {
		return nil
	}
	return w
}

// ScreenRooted is implemented by widgets whose Bounds — and their
// descendants' Bounds — live in screen-space regardless of the
// structural parent chain. Modal dialogs are the canonical example:
// Show positions the dialog frame and lays out Content using screen
// coordinates, even when the dialog happens to be reachable from the
// tree root via a CursorTransformer like ScrollArea.
//
// cursorInWidgetSpace stops walking parents at a ScreenRooted
// ancestor — no transformer above that point can apply to a
// descendant's events, because the descendant's bounds aren't in
// the transformed space.
//
// **invariant:** an implementation that returns true must lay out
// every descendant in screen-space, including any sub-tree it
// adopts via SetContent / AddChild.
type ScreenRooted interface {
	ScreenRooted() bool
}

// CursorInWidgetSpace is the public wrapper around cursorInWidgetSpace.
// Use it when you need to interpret an arbitrary screen-space point as
// if it had been delivered to w as an event — for example, when
// re-dispatching a cached cursor from outside the normal input loop.
// Inside an event handler you rarely need this: ev.Pos is already in
// the handler's space, and ev.ScreenPos is the original screen cursor.
func CursorInWidgetSpace(w core.Widget, screen render.ScreenPoint) render.Point {
	return cursorInWidgetSpace(w, screen)
}

// cursorInWidgetSpace maps the screen-space cursor into w's own
// coordinate space by applying the TransformCursor of every
// CursorTransformer that is a strict ancestor of w, stopping at the
// first ScreenRooted ancestor (the dialog frame, for example) if
// any. A w with no CursorTransformer ancestor inside that scope gets
// the cursor unchanged, so this is the identity for every widget
// outside a coordinate-remapping subtree (today, only graph node
// contents and screen-rooted overlays).
//
// Event dispatch uses it so a handler's ev.Pos is in the same space
// as the handler's own Bounds() — without it, a widget inside a graph
// node (whose inner tree is laid out in node-local coordinates)
// receives a screen-space Pos and its positional hit-tests silently
// fail, and a widget inside a screen-rooted overlay (a dialog
// mounted under a scrolled property panel pane) silently gets corrupted
// scroll-content coords.
func cursorInWidgetSpace(w core.Widget, screen render.ScreenPoint) render.Point {
	var chain []core.Widget
	for x := w; x != nil; x = x.Parent() {
		chain = append(chain, x)
		// Stop the walk at a screen-rooted ancestor. Anything above
		// this point isn't part of w's coordinate frame, even if it
		// has a TransformCursor — w's bounds are screen-space, so the
		// only honest answer is to return the screen cursor as-is
		// (modulo any transformer between w and the screen-rooted
		// ancestor, which we still want to apply).
		if sr, ok := x.(ScreenRooted); ok && sr.ScreenRooted() && x != w {
			break
		}
	}
	// chain is [w, ..., screen-rooted-ancestor-or-root]. A transformer
	// remaps points for its children, so apply every transformer from
	// the top of the chain down to w's parent — w's own transformer
	// (if any) does not apply to w itself.
	p := render.Point(screen)
	for i := len(chain) - 1; i >= 1; i-- {
		if t, ok := chain[i].(CursorTransformer); ok {
			p = render.Point(t.TransformCursor(render.ScreenPoint(p)))
		}
	}
	return p
}

func readModifiers() core.Modifiers {
	var m core.Modifiers
	if input.IsKeyPressed(core.KeyShift) {
		m |= core.ModShift
	}
	if input.IsKeyPressed(core.KeyControl) {
		m |= core.ModCtrl
	}
	if input.IsKeyPressed(core.KeyAlt) {
		m |= core.ModAlt
	}
	if input.IsKeyPressed(core.KeyMeta) {
		m |= core.ModMeta
	}
	return m
}

func (d *Dispatcher) readMouseButtonMask() core.MouseButtonMask {
	if d.pointer.primaryDown {
		return core.MouseButtonMask(1) << uint(core.MouseButtonLeft)
	}
	var m core.MouseButtonMask
	for i, b := range []core.MouseButton{core.MouseButtonLeft, core.MouseButtonRight, core.MouseButtonMiddle} {
		if d.pointer.ignoredBtns[i] {
			continue
		}
		if input.IsMouseButtonPressed(b) {
			m |= core.MouseButtonMask(1) << uint(b)
		}
	}
	return m
}

// Package-level dispatcher singleton, set by NewMainWindow. Widgets call the
// helpers below to manage focus and capture without needing an explicit
// dispatcher reference.

var globalDispatcher *Dispatcher

// ActiveDispatcher returns the current package-level dispatcher, or nil if no
// MainWindow has been created.
func ActiveDispatcher() *Dispatcher { return globalDispatcher }

// SetActiveDispatcher overrides the package-level dispatcher singleton.
// Returns the previous value so callers can restore it (typically in a defer
// from a test setup).
func SetActiveDispatcher(d *Dispatcher) *Dispatcher {
	prev := globalDispatcher
	globalDispatcher = d
	return prev
}

// SetFocus moves keyboard focus on the active dispatcher.
func SetFocus(w core.Widget) {
	if globalDispatcher != nil {
		globalDispatcher.SetFocus(w)
	}
}

// Focused returns the focused widget on the active dispatcher.
func Focused() core.Widget {
	if globalDispatcher == nil {
		return nil
	}
	return globalDispatcher.Focused()
}

// FocusVisible reports whether the focus is to be shown on the active
// dispatcher (see Dispatcher.FocusVisible), and true when there is none.
func FocusVisible() bool {
	return globalDispatcher == nil || globalDispatcher.FocusVisible()
}

// CaptureMouse routes mouse events to w on the active dispatcher.
func CaptureMouse(w core.Widget) {
	if globalDispatcher != nil {
		globalDispatcher.CaptureMouse(w)
	}
}

// Captured returns the widget currently holding mouse capture on the active
// dispatcher, or nil. The drag controller consults it so a widget that
// captured the mouse for a drag (the design canvas mid node-move) stays the
// drop target even if the live hit-test transiently drifts off it.
func Captured() core.Widget {
	if globalDispatcher != nil {
		return globalDispatcher.Captured()
	}
	return nil
}

// ReleaseMouse pops the top capture entry on the active dispatcher.
func ReleaseMouse() {
	if globalDispatcher != nil {
		globalDispatcher.ReleaseMouse()
	}
}

// ReleaseMouseFor removes w from the capture stack on the active
// dispatcher, even if w is not currently at the top. Use it from a
// widget's Hide / Dismiss path so that a stacked overlay (Menu opened
// over a Dialog, Dialog opened over another Dialog) can drop its own
// capture entry without disturbing the entries above or below it.
// Plain ReleaseMouse pops the top, which is wrong when the widget
// being hidden was buried under newer captures.
func ReleaseMouseFor(w core.Widget) {
	if globalDispatcher != nil {
		globalDispatcher.ReleaseMouseFor(w)
	}
}

// ── Tab order ───────────────────────────────────────────────────────────────

// collectFocusable returns all widgets with Focusable=true in depth-first
// tree order, minus SkipTabStop widgets. This defines the natural tab
// order for the widget tree: interactive controls in layout order, with
// static text skipped (labels stay click-focusable for selection copy,
// but tabbing through every caption would stall keyboard navigation).
//
// A widget is skipped when it is not visible, when it is not enabled, or
// when any ancestor up to (but not including) the scope top is not
// visible: a hidden subtree contributes nothing to the tab order, and a
// hidden parent hides its descendants. Disabled is NOT inherited — a
// disabled container leaves its enabled children in the order, because
// SetEnabled does not propagate to descendants (glimmer does not treat
// disabled as inherited).
func collectFocusable(root core.Widget) []core.Widget {
	var out []core.Widget
	var walk func(core.Widget, bool)
	walk = func(w core.Widget, ancestorsVisible bool) {
		if w == nil {
			return
		}
		visible := ancestorsVisible && w.Base().IsVisible()
		if visible && w.Base().Focusable && !w.Base().SkipTabStop && w.Base().IsEnabled() {
			out = append(out, w)
		}
		for _, ch := range w.Children() {
			walk(ch, visible)
		}
	}
	walk(root, true)
	return out
}

// tabToNext moves keyboard focus to the next focusable widget in tree order,
// wrapping from last to first. Called by dispatchKeyboard when Tab is pressed
// and not consumed by a widget's own OnKeyDown handler.
// tabScope returns the root of the tree Tab cycles within for a key-down
// whose page root is root: the tree the focused widget belongs to, found by
// walking Parent() to its top. When nothing is focused, the topmost shown
// modal overlay (a dialog always takes focus in Show, so this is the
// fallback) when one is open, else the page root. A widget whose top is the
// page root keeps today's root-wide behaviour, which is what a non-modal
// (non-detached) dialog gets.
func (d *Dispatcher) tabScope(root core.Widget) core.Widget {
	if d.focused != nil {
		top := d.focused
		for top != nil && top.Parent() != nil {
			top = top.Parent()
		}
		if top != nil && top != root {
			return top
		}
		return root
	}
	// Nothing focused: prefer the topmost captured overlay, if any.
	if c := d.Captured(); c != nil {
		top := c
		for top != nil && top.Parent() != nil {
			top = top.Parent()
		}
		if top != nil && top != root {
			return top
		}
	}
	return root
}

func (d *Dispatcher) tabToNext(root core.Widget) {
	scope := d.tabScope(root)
	focusable := collectFocusable(scope)
	if len(focusable) == 0 {
		return
	}
	if d.focused == nil {
		d.tabTo(focusable[0])
		return
	}
	for i, w := range focusable {
		if w == d.focused {
			d.tabTo(focusable[(i+1)%len(focusable)])
			return
		}
	}
	d.tabTo(focusable[0])
}

// tabToPrev moves keyboard focus to the previous focusable widget in tree
// order, wrapping from first to last. Called for Shift+Tab.
func (d *Dispatcher) tabToPrev(root core.Widget) {
	scope := d.tabScope(root)
	focusable := collectFocusable(scope)
	n := len(focusable)
	if n == 0 {
		return
	}
	if d.focused == nil {
		d.tabTo(focusable[n-1])
		return
	}
	for i, w := range focusable {
		if w == d.focused {
			d.tabTo(focusable[(i-1+n)%n])
			return
		}
	}
	d.tabTo(focusable[n-1])
}

// tabTo focuses w and scrolls the containers around it just far enough to show it.
// Only the ones that scroll are asked: a widget in the Tab order is shown by its tabs
// and drawers already.
func (d *Dispatcher) tabTo(w core.Widget) {
	d.SetFocus(w)
	for _, up := range core.Path(w) {
		if _, scrolls := up.(core.Scroller); !scrolls {
			continue
		}
		if rv, ok := up.(core.Revealer); ok && up != w {
			rv.RevealChild(w)
		}
	}
}

// SimulateKeyDown fires a synthetic key-down event through the dispatcher's
// full keyboard path (bubble from focused widget + tab-order navigation for
// Tab). Used by integration tests and headless harnesses.
func (d *Dispatcher) SimulateKeyDown(root core.Widget, k core.Key, mods core.Modifiers) {
	d.handleKeyDown(root, &core.KeyEvent{ID: core.NextEventID(), Key: k, Modifiers: mods, When: time.Now()})
}
