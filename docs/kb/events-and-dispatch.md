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
