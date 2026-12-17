# Drag and drop

Dragging is a gesture that spans three widgets that don't know about each other:
the one you pick up, the one you drop onto, and the framework in the middle that
decides when a press has become a drag, who's under the cursor, and whether the
drop is allowed. glimmer puts that middle piece in one place — the
`dnd.DragController` — and gives the other two a small pair of interfaces to
implement. Widgets opt in; they don't reimplement the gesture.

This page covers the framework model. Host-side *drop-region* rules — which
part of a container a drop resolves to — build on top of this and are
documented by the host, not here.

## The two interfaces

A widget that can be picked up implements **`DragSource`**; a widget that can
receive a drop implements **`DropTarget`**. They meet through a **`Payload`**.

```go
type DragSource interface {
    StartDrag(at render.Point) *Payload // nil cancels the drag
}

type DropTarget interface {
    AcceptedTypes() []string      // MIME-style payload types this target wants
    OnDragEnter(*core.DragEvent)
    OnDragOver(*core.DragEvent)    // set ev.Accept = true to allow the drop here
    OnDragLeave(*core.DragEvent)
    OnDrop(*core.DropEvent) bool
}
```

The `Payload` is what flows across:

```go
type Payload struct {
    Type                string          // MIME-style id; targets match on this
    Data                interface{}     // opaque to the framework
    Ghost               canvas.Surface  // optional custom drag preview
    SuppressCursorGhost bool            // opt out of the cursor follower
}
```

The `Type` is a MIME-style string (`"application/x-glimmer-tree-rows"`) so a
target declares what it accepts **without reflection** — it lists strings, the
controller matches strings. `Data` is opaque; the source and target agree on its
concrete type out of band. A target only ever receives payloads whose type is in
its `AcceptedTypes()`, so an incompatible drag simply never resolves to it.

For the common cases you don't write a struct at all. `dnd.NewDraggable` wraps a
`BaseWidget` into a source from a MIME string and a data function;
`dnd.NewDropTarget` wraps one into an auto-accepting target from a list of MIMEs
and an `onDrop` callback. Reach for the full interfaces only when acceptance is
conditional or the drop needs the enter/over/leave lifecycle.

There is a third, rarer role: **`DragHoverObserver`**. A widget that wants
drag-hover notifications *without* becoming the drop target implements
`OnDragHover(at, payloadType, when)` — the controller calls it on every cursor
move during an active drag for each observer on the hit widget's parent chain,
regardless of which `DropTarget` owns the cursor. This is how a `TabView`
nested inside another drop target auto-switches tabs on header dwell while the
outer target keeps owning the eventual drop. Observers never affect target
resolution and must be idempotent across repeated calls.

## The lifecycle

The controller is a small state machine — idle → pressing → active — driven by
the dispatcher's mouse events:

1. **Press.** On a left-button-down, the controller walks up from the widget
   under the cursor to the **nearest `DragSource` in the parent chain** and arms
   it. The deepest hit widget is usually a *child* of the draggable thing (a Tree
   row's cell label is under the cursor, not the Tree), so arming an ancestor is
   the norm, not the exception. Nothing visible happens yet.
2. **Threshold.** The drag doesn't start until the cursor has moved more than
   **8 pixels** from the press point — matching desktop convention, so a sloppy
   click isn't a drag. When the threshold is crossed, the controller calls the
   armed source's `StartDrag`. Returning `nil` cancels: this is how a
   *press-gated* source (draggable only when the press landed on a handle) backs
   out — its own `OnMouseDown` stashed where the press was, and `StartDrag`
   returns nil when that spot wasn't draggable.
3. **Active.** With a payload in hand, the controller resolves the drop target on
   every cursor move and fires `OnDragEnter` / `OnDragOver` / `OnDragLeave` as the
   cursor crosses targets. `OnDragOver` is where a target sets `ev.Accept` — and
   acceptance can change moment to moment, so it's re-evaluated every frame.
   Each move also fans out to `DragHoverObserver`s on the hit chain, independent
   of the resolved target.
4. **Drop or cancel.** On mouse-up, if the current target's last `OnDragOver`
   accepted, `OnDrop` fires with a `DropEvent` localized to the target's own
   coordinate space. Otherwise the drag dies quietly (the target gets
   `OnDragLeave`). Pressing **Esc** mid-drag calls `Cancel`, which also fires
   `OnDragLeave` before clearing state — a drop target never gets stranded
   thinking a drag is still hovering.

On touch there is no mouse button: the dispatcher delivers the held left press
when the finger rests `TouchHoldFrames` (about 120 ms) or long-presses
(`LongPressFrames`, 500 ms), which arms the source, and the drag starts when
the finger then moves past the 8 px threshold. A finger that moves past slop
sooner scrolls the surrounding scroller instead.

## Target resolution: capture and hit-test drift

Picking the target under the cursor mirrors how clicks route, with two
deliberate wrinkles that exist because a drag lasts many frames while a click is
instantaneous:

- **Capture wins.** If a widget has captured the mouse — a modal dialog detaches
  from the tree and captures on show; the design canvas captures while moving a
  node — the controller hit-tests *into* the captured subtree first. Drop targets
  inside a modal wizard are reachable only this way; a root hit-test would never
  see them. Capture is exclusive, so a modal's drag can't leak to targets
  underneath it.
- **Drift is tolerated.** A widget that captured *for this drag* stays the target
  even when a live hit-test momentarily drifts off it. This matters because a
  target painting its own inline drop preview reflows the layout under the
  cursor — and a transient off-target hit would otherwise fire a spurious
  `OnDragLeave` that cancels the move mid-gesture. The captured widget's own chain
  is the fallback, so the drag stays glued to it. (`TestDragController_CapturedTargetSurvivesHitTestDrift`
  guards exactly this.)

## What the user sees

An active drag must always show **something** — an invisible drag reads as
"nothing is happening" even when the drop would land. The controller offers a
**cursor ghost**: a 50%-opacity copy of the source (its cached image, or the
payload's custom `Ghost`) following the cursor, so you feel like you're holding
the thing.

But a target can paint a better preview of the *destination* — the designer
canvas inserts a tinted placeholder of the widget at the exact drop index, with
siblings shifting to make room. When a target does that (it sets
`ev.PreviewPainted` in `OnDragOver`), the cursor ghost steps aside so the two
don't compete; move off that target and the cursor ghost reappears, keeping the
gesture continuous. A source whose UX never wants the follower sets
`SuppressCursorGhost`. `DragController.DragFeedbackVisible` reports whether *any*
cue is currently showing — the gesture harness asserts it on every active-drag
frame, so a regression that makes a drag invisible fails a test rather than
shipping.

## Showing where a drag may land

A drag should show every place it may land before the cursor gets there. The
idiom: while a drag is active, every target that would accept it draws the
faint ring, `dnd.DrawDropRing(s, w, bounds, false)` (it is *armed*), and the
one under the cursor draws the solid ring, `dnd.DrawDropRing(s, w, bounds,
true)` (it is *hovered*). A target that would not change anything — the place
the dragged thing came from — stays dark.

- A target finds out that a drag is active in its `Update`, through
  `dnd.ActivePayload()`: the active drag's payload, or nil when there is no
  active dispatcher, no active drag, or the drag layer is not a
  `DragController`. It checks the payload's `Type` and `Data` and arms itself
  when it would accept.
- The hovered flag follows `OnDragEnter` (on, when the payload would land),
  `OnDragLeave` and `OnDrop` (off).
- Both flags repaint only on change, so a frame where nothing changed costs a compare.
- Draw paints the ring after the target's own content, and nothing while
  neither flag is set.

The Kanban lane editor's columns are the glimmer exemplar
(`inputs/kanban_lane_editor.go`).

## Consumers as worked examples

- **Tree row drag-and-drop.** A `Tree` is both a `DragSource` and a `DropTarget`
  out of the box: it reorders and reparents rows, and moves rows between two
  trees (its payload's `Source` field distinguishes an intra-tree reorder from a
  cross-tree move). A widget that *embeds* `Tree` and owns its own semantics
  registers a `TreeDnDDelegate` via `SetDnDDelegate` — the dispatcher only ever
  resolves the embedded Tree, so the delegate is how it reaches the outer widget.
  While a delegate is registered the Tree forwards every entry point to it and
  runs no built-in fallback.
- **FileExplorer.** Built on Tree, it moves files by dragging rows, opting into
  row-move with its own drop handling for the filesystem semantics.
- **TabView hover-switch.** A `TabView` is a `DragHoverObserver`, not a
  `DropTarget`: dwelling ~400ms on an inactive destination header `Select()`s
  it, so a drag can cross tabs in one gesture and the (outer) drop target then
  resolves against the newly opened page. Spacers, action tabs, and the active
  tab never arm the dwell, and a >200ms hover gap restarts it.
- **Kanban.** A `Kanban` is both a `DragSource` (a press on a tile drags that
  card, carrying a fresh picture of the tile as its ghost) and the board's one
  `DropTarget`. With a `KanbanMoveGuide` each legal move shows as its own
  drop target row — two moves landing in one lane draw two rows at the top of
  that lane — and without one each lane draws one row at the drop index; every
  row draws the armed ring while a drag is active and the resolved one the
  solid ring. The board never permutes under a move source (fire-and-reconcile)
  and publishes one `MoveFailed` per declined move.
- **Kanban lane editor.** Each value chip is a `DragSource`
  (`KanbanValuePayloadType`, data the value key); the "Not on the board" pool
  and every lane column are `DropTarget`s for that type. A drop on a lane
  appends the value there, a drop on the pool takes it off the board, and a
  drop where the value already is changes nothing. It shows where a drag may
  land with the armed and hovered rings described above.
- **A host designer canvas.** The heavyweight consumer: dragging from the
  palette or moving an existing node, with the full drop-region resolution
  (which container, which slot) layered on top. That logic — and its heatmap
  spec — lives with the host, not here.

## Tracing

Drag bugs are timing bugs, so the controller emits a trace line at every state
transition (press armed / no source, threshold cross, `StartDrag` outcome,
target change, accept flip, drop, cancel). Nothing turns it on by default: a
host or harness assigns `dnd.Trace` (for example
`dnd.Trace = func(m string) { log.Println("dnd:", m) }`). While it is nil the
controller formats nothing, so tracing costs a nil check. The same trace doubles as a
stale-binary detector in the gesture harness — if the transitions don't appear,
you're running an old build.

## Enforcement

The contract is gated mechanically, not by convention:

- `dnd` unit tests pin the controller: the press→drag boundary
  (`TestPastThreshold`, shared via `PastThreshold` so canvas-style move
  engines read the gesture identically), capture/drift, and the
  enter/over/leave/drop routing.
- `tests/dnd_widgets_test.go` (`TestDnDWidgets`) drives a real
  gesture through `testutil.RunGesture` with the controller attached for
  every registered drag source and drop target — Tree, ButtonGroup,
  FileExplorer, Diagram and Kanban (a guide's row dragged to another lane
  reaches the board's move source exactly once carrying that row's target),
  plus the `DraggableWidget` / `DropTargetWidget`
  helpers — asserting a visible cue on every active frame
  (`testutil.AssertDragVisible`) and exactly one `OnDrop` on the accepting
  target. Widgets that cannot stage yet sit in `dndWidgetBacklog` with a
  reason and a stale check, never a skip; the list is empty today. The MIME-routing cases stay in
  `dnd_matrix_test.go`.
- `dock/dock_dnd_test.go` drives a real tab → other-group gesture
  and asserts the panel moved with the cue visible on every frame.
- Downstream, a host conformance package carries the `dnd-contract` rule
  (a type declaring any of `AcceptedTypes` / `OnDragEnter` / `OnDragOver` /
  `OnDragLeave` / `OnDrop` must declare all five and carry the `DropTarget`
  proof; a `StartDrag` declarer carries the `DragSource` proof; an
  `OnDragHover` declarer carries the `DragHoverObserver` proof) and the
  advisory `dnd-dead-target` rule (every accepted MIME has a producer
  somewhere in the scanned roots), and a host canvas runs its own
  `TestCanvasDnDMatrix`-style scene sweep over host states × payloads × gestures.

One contract, two engines: palette drags run through `DragController`;
canvas node moves run through the canvas's own move engine — removing the
node, the inline ghost and edge-align dwell are not the controller's
semantics, so the engine stays separate. But it honours the same observable
contract: a visible cue on every active frame (checked through
`DragFeedback()`), Esc cancels and restores, a `dnd.Trace` line at every
transition, and the same 8 px Chebyshev threshold via `PastThreshold`.
The shared scripting pieces — gesture construction and the every-frame
visibility assertion — live in `testutil` (`DragGesture`,
`ClickGesture`, `AssertDragVisible`) so host and glimmer drive the same
harness.

## See also

- [Events & dispatch](events-and-dispatch.md) — the mouse events and capture
  mechanism the controller sits on.
- [Core widget model](core-widget-model.md) — the widget tree the parent-chain
  walks traverse.
