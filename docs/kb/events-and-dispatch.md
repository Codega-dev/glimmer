# Events and dispatch

Drawing pushes pixels out to the screen; **dispatch** pulls input in. Once a
frame, glimmer's dispatcher reads the current mouse, keyboard, and wheel state,
figures out which widget the input belongs to, and fires the matching callback.
This page covers the event types, how the dispatcher routes them, how hit-testing
finds the target, and how focus and z-order fit in.

## The events

Input arrives as typed event structs in `core`. The main ones:

- **`MouseEvent`** — a press, release, click, double-click, or context-menu
  trigger. Carries the cursor position in two spaces: `Pos`, in the receiving
  widget's own coordinate space (the same space as its `Bounds`, so
  `myRect.ContainsPoint(ev.Pos)` just works), and `ScreenPos`, the raw screen
  pixel. Reach for `Pos` almost always.
- **`MouseMoveEvent`** — a cursor movement, with a `Delta` and a bitmask of which
  buttons were down.
- **`WheelEvent`** — a scroll-wheel tick, with `DX`/`DY`.
- **`KeyEvent`** — a key press or release, with the `Key`, optional `Rune`,
  `Modifiers`, and a `Repeat` flag.
- **`FocusEvent`** — fires when a widget gains or loses keyboard focus.
- **`HoverEvent`** — fires when the cursor enters or leaves a widget.
- **`DragEvent` / `DropEvent`** — fire during drag-and-drop over a potential drop
  target.

You handle these by setting the matching callback field on a widget's
`BaseWidget` — `OnClick`, `OnMouseDown`, `OnWheel`, `OnKeyDown`, `OnHover`,
`OnFocus`, and so on. The dispatcher calls them.

## Bubbling and `Handled`

Mouse and key events **bubble**. The dispatcher delivers to the hit target first,
then walks up the parent chain, firing each ancestor's handler in turn — until a
handler sets the event's `Handled` field to `true`, which stops the walk. This is
how a button can consume a click while a click on empty space still reaches the
container behind it.

Not everything bubbles. **Hover, focus, and text input do not** — only the
immediate target is notified. That's deliberate: a hover-enter on a child isn't a
hover-enter on its parent.

## Hit-testing

To find the target under the cursor, the dispatcher **hit-tests** the tree:
`HitTest` returns the deepest visible widget whose bounds contain the point. It
walks children in reverse order so that siblings drawn later — visually on top —
win the hit.

There's a subtle but load-bearing rule here: **a widget's own bounds are checked
before the hit-test recurses into its children.** Without that guard, content that
has been scrolled out of view — whose layout bounds extend past its scroll area's
edge — would steal clicks meant for widgets sitting above the scroll container.
This is one of the framework's core invariants, and it depends on the layout
guarantee that a child's bounds stay within its parent's area (see
[Layout](layout.md)).

`Inert` widgets are hit-transparent: their descendants can still claim a hit, but
the inert widget itself never does, so the event falls through to the nearest
non-inert ancestor. A host design canvas uses this to make placed widgets
selectable rather than letting them trigger their own behavior.

A couple of widgets host coordinate-transformed subtrees (a graph node, a scroll
area). They implement `CursorTransformer` so the hit-test feeds their children a
remapped cursor, keeping the child's local bounds in sync with the screen click.
You rarely touch this directly — `ev.Pos` is already in the right space by the
time your handler runs.

## Mouse capture

Sometimes one widget needs *every* mouse event for the duration of a gesture — a
dropdown whose hit area extends beyond its bounds, or a drag that continues after
the cursor leaves the drag origin. That widget calls `CaptureMouse`; while
captured, the dispatcher routes mouse events to it (or to a descendant under the
cursor) instead of the global hit-test result.

Capture is a LIFO **stack**, not a single slot, so nested captures restore
cleanly: a dialog captures itself, a chooser inside it captures during a drag,
the chooser releases, and the dialog's capture comes back automatically.
`ReleaseMouse` pops the top; `ReleaseMouseFor(w)` pops a specific widget when it
might be buried under a newer capture.

## Double-click and click identity

A double-click is identified by position, time and button, within a 5px radius, never by widget identity, because rows are rebuilt between the two clicks. A click pairs press and release by cursor position, so a relayout between the press and the release does not drop `OnClick`.

## Touch

One finger is the pointer. A touch that appears while no touch is down and no mouse button is held becomes the **primary touch** (the lowest ID when several appear in the same frame), and its position drives the pointer, pressing `MouseButtonLeft` in that frame. While it is down its moves are delivered as a left-button mouse drag; a frame in which its position did not change sends no `OnMouseMove`.

Each frame applies the rules in this order: the primary touch's lift or cancel first, then new touches, then moves. The frame in which the primary touch lifts reports it at its last position and delivers the left-button release there exactly as a mouse release — `OnMouseUp`, then `OnClick` / `OnDoubleClick` by the normal click rules.

A cancelled touch (the source reports `Cancelled` true for that one frame) delivers `OnMouseUp` at the last position so a widget that captured the press ends its drag, but fires no `OnClick` or `OnDoubleClick` and its press is not recorded for double-click pairing. An active drag layer is aborted with `DragLayer.Cancel()` as Escape does instead of dropping, an active resize layer is ended with `Finish()`, and mouse capture is released as after any release. A cancelled touch that is not the primary changes nothing.

Every other touch — a second finger while the primary is down, or a finger still down after the primary lifts — is ignored for its whole life: it moves nothing, presses nothing, and never becomes primary. The next touch to appear after every finger is up is primary again.

Mouse and touch together: while the primary touch is down the mouse position and all mouse buttons are ignored, so no hover, move, press or release comes from the mouse. A mouse button that went down while the touch was down delivers neither its press nor, later, its release. A touch that appears while any mouse button is held is ignored for its whole life. The wheel and keys are unchanged; the wheel is delivered at the current pointer position.

After a lift or cancel the pointer is gone: the dispatcher sends `OnHover` with `Entered=false` to the hovered widget and ignores the mouse position (no hover) until the mouse position differs from its value at touch start. `Dispatcher.PointerPosition()` returns the primary touch while one is down, the last touch position while the mouse position is being ignored, and the mouse once it moves.

`MouseEvent`, `MouseMoveEvent` and `HoverEvent` carry a `Pointer` field (`core.PointerMouse`, the zero value, or `core.PointerTouch`). It is `PointerTouch` while the touch pointer drives the event, else `PointerMouse`. Mouse-only input behaves exactly as it did before touch existed.

Two values are deliberately fixed hit-slop values (see [Theme & tokens](theme-and-tokens.md) "Deliberate exceptions"), scaled by `render.UIScale()`: `dispatch.TouchSlop = 8` logical px, the Chebyshev distance from touch-down at which a finger has passed slop, and `doubleTapRadius = 24` logical px, the touch double-click pairing radius (the mouse keeps its 5px `doubleClickRadius`; both use the same 300 ms window).

Tests script touches through the input source: `ScriptInput.Touch(id, x, y)` puts finger `id` down or moves it, `Lift(id)` raises it, and `CancelTouch(id)` reports it cancelled for the current frame (the next frame removes it). Touches persist across `NextFrame` until lifted or cancelled. In `testutil.Gesture`, use the `GestureTouch`, `GestureLift` and `GestureCancel` steps with `Step.ID` naming the finger.

## Focus and tab order

The dispatcher owns keyboard focus. A left-click moves focus to the nearest
`Focusable` ancestor of whatever was clicked (or clears focus if none is). Key
events bubble from the focused widget up its parent chain; with nothing focused,
they fall back to the root so app-level shortcuts (Ctrl+S, undo) still fire. Text
input, by contrast, goes only to the focused widget.

Tab moves focus to the next `Focusable` widget in tree order, and Shift+Tab to the
previous, both wrapping around — unless a widget consumes the Tab itself (a
multi-line editor that wants Tab for indentation).

## Action shortcuts

`dispatch.SetActions(reg)` wires the registry's chords into the single
key-down path: after an unhandled key-down bubbles past every widget and
before the built-in Tab/Escape handling, the dispatcher offers the event to
`reg.HandleKey` from the focused widget (or the root when nothing is
focused) and marks it handled when it ran. A widget that handles the key
first still wins — typing in a text field never fires actions — and repeat
events never fire them. Nil removes the registry.

## Layers and z-order

Some things draw — and therefore hit-test — *above* the main tree: popups,
overlays, the drag ghost, and runtime resize handles. The dispatcher reaches these
through a set of **layer** interfaces (`PopupLayer`, `OverlayLayer`, `DragLayer`,
`ResizeLayer`) that the main window plugs in.

The `DragLayer` contract includes `Active() bool` and `Cancel()` beside the mouse
hooks: the dispatcher's single key-down path (shared by real input and
`SimulateKeyDown`) calls `Cancel` on an unhandled Escape while a drag is active.
The package-level popup and overlay helpers find their layer through
`dispatch.ActiveDispatcher()`, so a dispatcher is the one place a live layer lives.

Resolution order when routing a click: an active mouse capture wins first, then
the popup layer (newest popup first — popups paint above the main tree, so they
hit-test above it), then the main tree from the root. Overlays and the drag ghost
paint on top in that order so the drag image is always frontmost.

Within the main tree itself, z-order is just child order: `Children()` returns
widgets in render order (earliest drawn first, at the back; latest drawn last, in
front), and the hit-test walks them in reverse so the frontmost sibling wins.

## See also

- [The core widget model](core-widget-model.md) — the callback fields live on `BaseWidget`.
- [Layout](layout.md) — the containment invariant hit-testing relies on.
- [Architecture](architecture.md) — where dispatch sits in the stack.
- [Signals and pub/sub](signals-and-pubsub.md) — for widget-to-widget signals, distinct from input events.
