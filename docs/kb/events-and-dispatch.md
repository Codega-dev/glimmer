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
- **`WheelEvent`** — scroll-wheel movement, with `DX`/`DY` in wheel notches. A
  scrolling widget moves `ScrollStepUnits` for one notch. A browser reports the
  distance to scroll instead, so `mainwindow` hands on the notches that scroll as
  far: 12 CSS pixels asked for are 12 moved. A trackpad's events are small parts
  of a notch; a widget that moves in whole pixels, lines or rows adds them up
  with `core.WheelSteps`. A movement that is no number, or infinite, is none.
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
might be buried under a newer capture. Capture held by a widget that has left
the tree is dropped at the start of the next frame (see *Stale targets* under
[Focus and tab order](#focus-and-tab-order)), so a removed widget cannot keep
receiving every mouse event.

## Double-click and click identity

A double-click is identified by position, time and button, within a 5px radius, never by widget identity, because rows are rebuilt between the two clicks. A click pairs press and release by cursor position, so a relayout between the press and the release does not drop `OnClick`. When a frame takes so long that a release and the next press fall into it together, they are delivered in the order they happened, so a double click on a busy page is still one.

## Touch

One finger is the pointer. A touch that appears while no touch is down and no mouse button is held becomes the **primary touch** (the lowest ID when several appear in the same frame), and its position drives the pointer, pressing `MouseButtonLeft` in that frame. While it is down its moves are delivered as a left-button mouse drag; a frame in which its position did not change sends no `OnMouseMove`.

Each frame applies the rules in this order: the primary touch's lift or cancel first, then new touches, then moves. The frame in which the primary touch lifts reports it at its last position and delivers the left-button release there exactly as a mouse release — `OnMouseUp`, then `OnClick` / `OnDoubleClick` by the normal click rules.

A cancelled touch (the source reports `Cancelled` true for that one frame) delivers `OnMouseUp` at the last position so a widget that captured the press ends its drag, but fires no `OnClick` or `OnDoubleClick` and its press is not recorded for double-click pairing. That `OnMouseUp`, like the one a pinch sends when it takes over a delivered press, has `MouseEvent.Canceled` set: a handler that sees `Canceled` undoes any pressed state and does not act. An active drag layer is aborted with `DragLayer.Cancel()` as Escape does instead of dropping, an active resize layer is ended with `Finish()`, and mouse capture is released as after any release. A cancelled touch that is not the primary changes nothing.

Every other touch — a second finger while the primary is down, or a finger still down after the primary lifts — is ignored for its whole life unless it starts a pinch: it moves nothing, presses nothing, and never becomes primary. The next touch to appear after every finger is up is primary again.

Mouse and touch together: while the primary touch is down the mouse position and all mouse buttons are ignored, so no hover, move, press or release comes from the mouse. A mouse button that went down while the touch was down delivers neither its press nor, later, its release. A touch that appears while any mouse button is held is ignored for its whole life. The wheel and keys are unchanged; the wheel is delivered at the current pointer position.

After a lift or cancel the pointer is gone: the dispatcher sends `OnHover` with `Entered=false` to the hovered widget and ignores the mouse position (no hover) until the mouse position differs from its value at touch start. `Dispatcher.PointerPosition()` returns the primary touch while one is down, the last touch position while the mouse position is being ignored, and the mouse once it moves.

`MouseEvent`, `MouseMoveEvent` and `HoverEvent` carry a `Pointer` field (`core.PointerMouse`, the zero value, or `core.PointerTouch`). It is `PointerTouch` while the touch pointer drives the event, else `PointerMouse`. Mouse-only input behaves exactly as it did before touch existed.

### Swipe scrolling

A finger that goes down over or inside a scrolling widget may be a tap or a swipe, so the dispatcher classifies it **per axis** before delivering any press. On touch down it walks from the hit target outward and finds, separately for x and for y, the nearest ancestor (the hit target included) that implements `core.Scroller` and whose `CanScroll(at, 1, 0)` or `CanScroll(at, -1, 0)` (or `(at, 0, ±1)` for y) says it can scroll that axis from the touch point. `at` is the touch-down point in that widget's own coordinate space. A touch that lands in a `core.ScrollbarHit` widget's scrollbar, or that finds no scroller on either axis, gets its left press immediately — the thumb-drag path is unchanged. Otherwise the press is held and each later frame is classified in this order:

1. **Lift** before slop: a tap. The held press is delivered at the touch-down point, then the left release and click at the last position (within slop of the press) in that frame.
2. **Cancel**: nothing is delivered and the touch ends.
3. **Slop passed** — `max(|dx|, |dy|)` from the touch-down point exceeds `touchSlopPx()`: the dominant axis is the larger of `|dx|` and `|dy|`, with x winning a tie. If that axis has a scroller, the touch is a pan of that axis's scroller and no press is ever delivered; if not, the held press is delivered.
4. **`TouchHoldFrames` reached** — 7 frames counted from touch-down as frame 0 (about 120 ms at 60 fps, and deliberately fixed like `TouchSlop`) without passing slop: the held press is delivered at the touch-down point. Resting this long delivers an ordinary left press; resting `LongPressFrames` is a long-press (see [Long-press](#long-press) below).

A delivered held press is followed in the same frame by an `OnMouseMove` to the current finger position when it differs, and the touch continues as a pointer drag for the rest of its life. Once a press has been delivered the touch never becomes a pan, so a widget that captured the mouse on that press keeps every later move. A pan applies the whole movement since touch-down on its first pan frame, then each frame's finger delta to the chosen scroller so content follows the finger (a finger moving down by d asks `ScrollBy(0, -d)`). A frame in which the finger did not move calls no `ScrollBy`.

When the chosen scroller cannot scroll the other axis at the touch-down point (`CanScroll` false both ways on that axis), the pan is **locked** to its dominant axis and the other component of every frame's movement is dropped. Otherwise each frame's movement goes to the chosen scroller first and any remainder passes outward to the next `core.Scroller` ancestor that can take it, asked through `CanScroll` with the touch-down point mapped into that ancestor's space — the way the wheel bubbles today; an axis the pan is locked against is never passed on. `core.Scroller` takes whole pixels; momentum after a pan is the frame-stepped fling described below, and there is no rubber-band overscroll or scroll snapping.

While a touch is held or panning, the touched widget still gets `OnHover` `Entered` on touch down, but hover does not follow the finger during a pan, and no `OnMouseMove` or drag-layer `OnMouseMove` is sent until the press is delivered. After delivery, moves flow as for a mouse drag. A cancelled touch during a hold delivers nothing; a cancelled touch during a pan ends the pan where it is, with no press, click or momentum; a cancelled touch after its press was delivered follows the cancel rule above. The second-finger and mouse rules still hold: a second finger during a hold or pan is ignored, and the mouse is ignored while the touch is down.

Two values are deliberately fixed hit-slop values (see [Theme & tokens](theme-and-tokens.md) "Deliberate exceptions"), scaled by `render.UIScale()`: `dispatch.TouchSlop = 8` logical px, the Chebyshev distance from touch-down at which a finger has passed slop, and `doubleTapRadius = 24` logical px, the touch double-click pairing radius (the mouse keeps its 5px `doubleClickRadius`; both use the same 300 ms window).

Tests script touches through the input source: `ScriptInput.Touch(id, x, y)` puts finger `id` down or moves it, `Lift(id)` raises it, and `CancelTouch(id)` reports it cancelled for the current frame (the next frame removes it). Touches persist across `NextFrame` until lifted or cancelled. In `testutil.Gesture`, use the `GestureTouch`, `GestureLift` and `GestureCancel` steps with `Step.ID` naming the finger.

### Long-press

A resting finger opens the context menu after `dispatch.LongPressFrames = 30` frames, counted from the touch-down frame as 0 (500 ms at 60 fps, deliberately fixed and exported like `TouchSlop` and `TouchHoldFrames`). The long-press fires in frame `LongPressFrames` when the primary touch is still down, its press has been delivered (immediately, or at `TouchHoldFrames` inside a scroller), and neither the drag layer nor the resize layer is `Active()`. It fires at most once per touch.

It never fires for that touch if the finger was more than `touchSlopPx()` from its touch-down point in any frame before (even if it came back), if the touch became a pan, was swallowed or inert, was cancelled, or if any other touch went down. Mouse buttons pressed during the touch are already ignored and do not affect it.

Firing records the popup layer's `Depth()` when the layer implements `Depth() int` and `DismissAbove(n int)`, then bubbles `OnContextMenu` upward from the widget hit at the touch-down point exactly as a right-button release does: per-widget `Pos` in that widget's space at the current finger position, `ScreenPos` the finger, `Button = core.MouseButtonRight`, `Pointer = core.PointerTouch`, stopping at `Handled` or at mouse capture. If the bubble ends unhandled, the nearest widget from that target upward that sets `OnLongPress` is called, and no other; `OnLongPress` replaces `OnContextMenu` where there is no menu.

After a long-press, the first frame the finger moves more than `touchSlopPx()` from where it was at the long-press calls the popup layer's `DismissAbove(recorded depth)` once, closing only the popups opened above the recorded depth; finger moves keep flowing as the pointer drag they already are. The lift delivers `OnMouseUp` as today (a drop when a drag is active) but fires no `OnClick` or `OnDoubleClick`, and the press is not recorded for double-click pairing. A cancel after a long-press follows the cancel rule above and leaves any menu open.

Under touch, hover is unavailable (`core.HoverAvailable()` is false). A tooltip anchored to the long-pressed widget is the fallback where there is no context menu: a hover enter does not start its hover count and a focus gain does not show it while hover is unavailable, the dispatcher calls the anchor's `OnLongPress` to show it at the long-press moment, and the hover leave sent on lift hides it as usual.

### Pinch

A single other finger going down while the primary touch is down starts a **pinch** only where a widget handles it. In the frame the second finger goes down the dispatcher takes the hit target under the two fingers' midpoint (honoring capture and popups, as any hit test does) and walks up to the nearest widget whose `OnPinch` is set. If there is none, or a long-press already fired for this touch, or the drag layer or resize layer is `Active()`, the second finger is ignored exactly as above. Otherwise the pinch starts on that widget: a held, swallowed or inert primary never delivers its press, a panning primary ends its pan where it is with no fling, a delivered press is ended through the cancel path (one `OnMouseUp` with `Canceled`, no click, an active drag aborted), and any pending long-press is cancelled.

While the pinch runs, each frame in which either finger moved delivers one `PinchEvent` (`Pointer = core.PointerTouch`) to the pinch widget, bubbling up its ancestors until `Handled` or the capture floor. `Center` is the fingers' midpoint in the receiving widget's space (set per widget as the event bubbles, like `WheelEvent.Pos`), `Scale` is this frame's finger distance over the previous frame's (1 when the previous distance is 0), and `Pan` is the midpoint's movement since the previous frame in whole pixels. A frame in which neither finger moved sends nothing. Neither finger produces an `OnMouseMove`, hover change or `ScrollBy`. A third finger is ignored.

Lifting or cancelling either finger ends the pinch: nothing more is delivered for either finger, their lifts included, until every finger is up, and the next touch after that becomes primary as today. The mouse stays ignored while any finger is down, as today.

### Momentum after a swipe

A pan that lifts while moving keeps scrolling as a **fling**: momentum is frame-stepped, never wall-clock timed, so tests and screenshots stay deterministic. The feel is set by the fixed constant `flingFriction = 0.967`, the velocity multiplier applied at the end of every fling frame. A 30 px/frame fling travels about 900 px, since `30 / (1 − 0.967) ≈ 909`.

On the **lift** of a pan (not on a cancel, which starts no fling), the initial velocity `(vx, vy)` is the average of the pan's recorded frame deltas — the last 5, or all of them when the pan lasted fewer frames — negated into scroll direction as the pan applies them and with the pan's axis lock applied. A finger that rested before lifting records `(0, 0)` deltas, which slow the average; when `max(|vx|, |vy|)` is below 0.5 px/frame no fling starts.

Each `DispatchFrame` after the lift adds the velocity to the carried fraction, applies the whole-pixel part (truncated toward zero) through `ScrollBy` on the pan's scroller with the pan's outward chaining, keeps the remaining fraction as the carry, multiplies the velocity by `flingFriction`, and calls `core.MarkFrameDirty()`. A frame whose whole-pixel part is `(0, 0)` calls no `ScrollBy`.

A fling stops when:

- `max(|vx|, |vy|)` drops below 0.5 px/frame;
- on a frame with a non-zero whole-pixel delta, the scroller and its ancestors return all of it (an edge; a frame whose whole-pixel part is `(0, 0)` never counts as an edge);
- a **new touch** appears — the touch is swallowed and delivers no press, tap or click, so stopping a list never activates the row under the finger. Lifted before slop, rested or cancelled, it delivers nothing; moved past slop along an axis with a scroller, it pans as usual;
- a **mouse button is pressed** — the press is delivered as usual.

The wheel does not stop a fling.

### Hover on touch

`core.HoverAvailable()` answers whether the last pointer used can hover, the way CSS `(hover: hover)` answers it: true until a touch becomes the primary touch, false from that frame until the mouse is reacquired (its position moves away from its touch-start value). Package `dispatch` installs the reporter, and each dispatcher keeps its own state, so a fresh dispatcher starts with hover available; headless, with no dispatcher active, hover is available.

Where hover is unavailable, every hover-only affordance has a touch path:

- **Tooltips** — a hover enter does not start the hover count and a focus gain does not show it; a long-press on the anchor, where it has no context menu, shows the tooltip, and the hover leave sent on lift hides it.
- **Tree row actions and trash** — a row's action widgets and Deletable trash show on the **selected** row instead of the hovered row; every unselected row keeps them hidden.
- **TabView close** — every closable tab paints its ×, not only the active or hovered one.
- **Graph and UML edge labels** — with `EdgeLabelsOnHover`, the labels of every edge touching a selected node draw in place of the hover test.
- **Chart read-outs** — a tap pins the read-out at the tapped point, and the hover leave sent on lift does not clear it; Sankey bands were already tap-selectable.
- **BadgeLayer outline** — a tap on a badge pins the target's outline until a later click on the layer's content clears it.
- **Editor hover text** — a long-press at a position opens the hover popup with the HoverProvider's (and diagnostics') text; a hover leave keeps it, and the next press dismisses it.

## File drops

Files dropped on the window are delivered to the widget under the pointer as a
`core.FileDropEvent`, whose `Pos` is in the receiver's coordinate space just
like `MouseEvent.Pos`. The dispatcher finds the starting widget the same way a
mouse press does (`capturedOrHitTest`), then walks it and its `Parent()` chain,
calling `DropFiles` on every widget that implements `core.FileDropTarget`, until
a target sets `Handled` — setting `Handled` stops the event bubbling further.
If nobody handles the drop the files are discarded; `DropFiles` runs on the UI
goroutine.

Files are read in the frame they arrive. Each file is capped at 64 MiB
(`core.MaxDroppedFileBytes`): a larger file is delivered with
`core.ErrDroppedFileTooLarge` and no bytes. Folders are skipped.

For tests, set `ScriptInput.Drops`; `NextFrame` clears it so a drop is delivered
once.

## Asking for files

`browser.ChooseFiles` asks the person for files with the platform's own chooser and
answers with their names and bytes. `FileRequest` says which types to offer
(`Accept`), whether several may be chosen (`Multiple`) and above which size a file is
not read (`MaxBytes`; it then arrives with `browser.ErrFileTooLarge`).

```go
browser.ChooseFiles(browser.FileRequest{Accept: []string{".csv"}, MaxBytes: 1 << 20},
    func(files []browser.File) { inbox <- files }) // drained in Update
```

- The web build installs the browser's file chooser. The desktop build installs
  none: `HasFileChooser` is false there, `ChooseFiles` does nothing, and a widget
  shows [`files.OpenFileDialog`](widgets/files/open-file-dialog/index.md), which reads
  the disk itself. In a browser that dialog has a disk to read only if the host gives
  it one (`SetFS`).
- `browser.SetFileChooser` replaces the chooser: an application can bring the
  operating system's dialog to the desktop, and a test a fake.
- The answer comes on any goroutine, so a widget hands it to its next `Update`. When
  the person cancels, none comes.
- Call it straight from the handler of a click or a key. A browser opens a chooser
  only for a moment after one, and otherwise does nothing.

The editor's Insert Image and Replace… use it; see
[Images](widgets/editors/editor/images.md#choosing-a-file).

## Focus and tab order

The dispatcher owns keyboard focus. A left-click moves focus to the nearest
`Focusable` ancestor of whatever was clicked (or clears focus if none is). Key
events bubble from the focused widget up its parent chain; with nothing focused,
they fall back to the root so app-level shortcuts (Ctrl+S, undo) still fire. Text
input, by contrast, goes only to the focused widget.

Tab moves focus to the next `Focusable` widget in tree order, and Shift+Tab to the
previous, both wrapping around — unless a widget consumes the Tab itself (a
multi-line editor that wants Tab for indentation). The scrolling containers around
that widget scroll just far enough to show it.

Tab is **scoped to the tree the focused widget belongs to**: the scope's top is
found by walking `Parent()` from the focused widget until it is nil. When that top
is not the page root passed to the key handler (a shown dialog or other detached
overlay), Tab cycles only the focusable widgets inside that top and never moves
focus from an open modal dialog to a widget outside it. With nothing focused, the
scope is the topmost shown modal overlay when one is open, else the page root. A
non-modal (non-detached) dialog keeps the page-wide behaviour.

Within a scope, a widget is skipped when it is not visible, when it is not
enabled, or when any ancestor up to the scope top is not visible; a disabled
container does not by itself remove its enabled children (disabled is not
inherited). `SkipTabStop` widgets are skipped as before. If the scope has no
focusable widget, Tab does nothing and focus stays where it is.

**Whether the focus is shown:** `dispatch.FocusVisible()` is the web's
`:focus-visible`. It is false from a press of the mouse or a finger until the next
key, and true otherwise, also before the first press. A widget that marks its
focus with a ring, a tooltip or the like asks it when it draws, so a button that a
click focused, or that a menu or a dialog gave the focus back to after one, has
the focus and looks at rest. The next key shows it: the dispatcher repaints the
focused widget then. A key pressed with Ctrl, Alt or Meta is a shortcut and does
not count, unless it moves the focus: then the new place is shown. Text fields show their focus either way, for it is where typing goes.

**Focus restore:** `Dialog.Show` remembers the widget that had focus before it
took focus; `Dialog.Close` gives focus back to it when it is still attached to a
live tree (its parent chain reaches the page root or an open overlay) and visible,
and otherwise clears focus (`SetFocus(nil)`). Nested dialogs restore in stack
order (closing the inner one returns focus into the outer one). Closing a dialog
that is not the current focus owner (focus already moved elsewhere on purpose)
does not steal focus back.

**Stale targets:** once per `DispatchFrame`, before any event is routed, the
dispatcher checks the focused widget, the hovered widget and the mouse-capture
stack against one definition of *attached*: walking `Parent()` from the widget
must reach the page root given to `DispatchFrame`, or reach a widget registered
as an open overlay or popup (a shown modal dialog detaches from the page and
lives on the overlay layer; a popup lives on the popup layer). Registration is
asked of the layer itself (`IsRegistered`), never inferred from a hit test at a
point: a second popup covering the first popup's centre does not make the
first closed, and its subtree keeps focus. The walk is only the widget's
parent chain, never the tree. A widget that fails it:

- **focused** — focus is cleared with `SetFocus(nil)`, so the removed widget
  still receives `OnFocus` with `Gained: false`, and later key events bubble
  from the root rather than from a widget that is no longer on screen;
- **hovered** — the hover exit (`OnHover` with `Entered: false`) it would
  normally get is delivered, and the next hit-test picks the new target;
- **capturing** — its entry is removed from the capture stack, so it no longer
  swallows mouse events and the entry under it regains capture, as with
  `ReleaseMouseFor`.

Press targets (`downTargets`) are deliberately not cleared by this pass: a
gesture whose press landed on a widget removed mid-drag still delivers its
release through to the attached capturer.

## The primary modifier

The platform's primary key is Cmd on macOS and Ctrl everywhere else, decided by
`core.CurrentPlatform()`. On a Mac, Ctrl is left to macOS's own text keys. A
binding names this key with `core.ModPrimary`, which is a binding-only bit:
the dispatcher never sets it on an event, and an event is compared with a
binding through `core.Modifiers.Matches`, never `Has(core.ModPrimary)`. Tests
pin the platform with `core.SetPlatformForTest`; packages whose tests drive
Ctrl chords pin `core.PlatformOther` in a `TestMain`.

Cmd+Q, Cmd+W, Cmd+H, Cmd+M, Cmd+T and Cmd+N belong to macOS or the browser
(quit, close window or tab, hide, minimise, new tab, new window), and
Cmd+Space and Cmd+Tab belong to macOS. None of them reaches the page or the
app, and no glimmer binding uses them.

## Keyboard in the browser

The browser's Ebiten keydown handler appends the event's `key` as a typed rune
whenever it is one printable character, with no modifier check, so Ctrl+Z or
Cmd+Z also delivers `z` through `AppendInputChars` after the key-down. The
dispatcher therefore drops every rune of a frame whose modifiers hold
`ModMeta`, or hold `ModCtrl` without `ModAlt`, before any reach
`OnTextInput`; an Editor or TextInput would otherwise undo and then type `z`.
AltGr on Windows (Ctrl+Alt) and Option on a Mac (Alt) type real characters and
still deliver their runes, as do Shift and unmodified keys; on the desktop GLFW
sends no character for a Cmd chord and a control character for a Ctrl chord,
which every `OnTextInput` handler drops.

macOS browsers send no keyup for a key released while Cmd is held, and Ebiten
clears a key only on its keyup, so the key stays reported down and for the keys
in `repeatableKeys` the repeat loop keeps sending `Repeat` key-downs after the
user let go. The dispatcher records the non-modifier keys that go down in a
frame whose modifiers hold `ModMeta`. On the first frame whose modifiers lack
`ModMeta`, each recorded key that `IsKeyPressed` still reports down gets one
`OnKeyUp`, bubbled from the key-start widget with that frame's modifiers, and
moves to a released set that skips the repeat loop and suppresses the
`OnKeyUp` at the source's eventual release, until the source reports the key
released or just pressed again.

The web build also lets a fixed list of browser shortcuts through: reload
(Primary+R, Primary+Shift+R, F5), the address bar (Primary+L), zoom in
(Primary+=, Primary+Shift+= and numpad +), zoom out (Primary+- and numpad -),
zoom reset (Primary+0 and numpad 0), print (Primary+P), and the browser's find
(Primary+F, Primary+G, Primary+Shift+G), where Primary is Cmd on a Mac and Ctrl
elsewhere. Ebiten calls `preventDefault` on every key its canvas sees, so
without this none of them would reach the browser while glimmer has focus. A
listed chord passes only when nothing claims it: no widget on the focused
widget's parent chain declares it through `core.ChordClaimer`, and no host
action is bound to it. A chord holding Alt never passes, since AltGr arrives as
Ctrl+Alt. Some chords never reach a page at all: Cmd+W, Cmd+T, Cmd+N and Cmd+Q
on macOS, and Ctrl+W, Ctrl+T and Ctrl+N in Chrome, are taken by the browser or
the OS first. Every other key, text input, Tab and the arrows included, stays
with glimmer. Because a passed-through shortcut can move focus off the canvas
and the keyup may never come, in the web build the four modifier keys are read
from the browser's own event flags rather than Ebiten's key state.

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

A press that misses a popup closes it and then goes on to what it hit, so a click
beside a menu also does what was clicked. The one exception is the control that
opened the popup, where the press means "close". `popup.ClosedByPress()` lists what
the press being handled has closed, until its click has been delivered or a key is
pressed, since what a key opens is meant to open; a control
that opens a popup of its own asks it before it opens. For a `Popover` the question
is `inputs.PopoverClosedByPress(id, anchor)`. `Menu`, `MenuBar`, a `ComboBox` that
is not typed in, and the filter, bulk edit, board settings, date range and symbol
panels do. A date field is typed in, so a click on it leaves its calendar open.

Resolution order when routing a click: the popup layer (newest popup first —
popups paint above the main tree, so they hit-test above it), then the overlay
layer (HitTestable overlays, newest pushed first), then an active mouse
capture, then the main tree from the root. Two limits apply to the overlay
step: while a widget holds the capture and is itself a registered overlay (a
shown Dialog), only overlays pushed after it are asked; while any other widget
holds the capture, overlays are not asked at all. Overlays and the drag ghost
paint on top in that order so the drag image is always frontmost.

Within the main tree itself, z-order is just child order: `Children()` returns
widgets in render order (earliest drawn first, at the back; latest drawn last, in
front), and the hit-test walks them in reverse so the frontmost sibling wins.

## See also

- [The core widget model](core-widget-model.md) — the callback fields live on `BaseWidget`.
- [Layout](layout.md) — the containment invariant hit-testing relies on.
- [Architecture](architecture.md) — where dispatch sits in the stack.
- [Signals and pub/sub](signals-and-pubsub.md) — for widget-to-widget signals, distinct from input events.
