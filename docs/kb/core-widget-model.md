# The core widget model

Everything you see on screen in a glimmer app is a `core.Widget`. This page
covers the interface every widget satisfies, the `BaseWidget` that gives you most
of it for free, the one override gotcha that bites newcomers, and how a widget
decides how big it should be.

## The `core.Widget` interface

A widget is anything that implements `core.Widget`. The interface is small and
covers identity, tree structure, sizing, and painting:

```go
type Widget interface {
	ID() string
	Parent() Widget
	SetParent(Widget)
	Update()
	Repaint()
	Bounds() render.Rect
	Children() []Widget
	AddChild(Widget)
	RemoveChild(Widget)
	Measure(c render.Constraints) render.Size
	Layout(r render.Rect)
	Draw(screen *ebiten.Image)
	SetStyle(s *render.Style)
	Style() *render.Style
	Base() *BaseWidget
}
```

A few things to notice. A widget always knows its `Parent()` and its
`Children()`, so the tree can be walked in both directions. `Measure` and `Layout`
are the two-phase sizing pass (more below). `Draw` paints onto an Ebiten image.
And every widget can hand back its `Base()` — the embedded `BaseWidget` — which is
how the framework reaches shared machinery regardless of the concrete type.

`Bounds()` is only meaningful *after* `Layout` has run. Before that, a freshly
constructed widget reports the zero rectangle.

## `BaseWidget`: most of a widget, for free

You almost never implement all of `core.Widget` by hand. Instead you **embed**
`core.BaseWidget`, which supplies sane defaults for identity, the parent/child
links, bounds storage, repaint tracking, default measure/layout/draw, style
handling, and the event-callback fields. Construct one with
`core.NewBaseWidget(id)` — it starts visible and enabled.

```go
type MyWidget struct {
	*core.BaseWidget
	// your fields
}

func NewMyWidget(id string) *MyWidget {
	return &MyWidget{BaseWidget: core.NewBaseWidget(id)}
}
```

That's a working widget already: it has an ID, can hold children, lays them out,
and draws its background and border from its style. A bare `BaseWidget` paints
its background and border from the explicit style overlaid on the derived style
(`SetDerivedStyle`), so a widget whose whole look is derived — a colour swatch,
say — still shows its colour with no explicit style set. You then override only
the methods where your widget genuinely differs.

`BaseWidget` also carries the input callbacks — `OnClick`, `OnMouseDown`,
`OnKeyDown`, `OnHover`, `OnFocus`, and the rest — which the dispatcher fires when
your widget is the hit target. And it carries a few behavior flags: `Focusable`
(can take keyboard focus), `Resizable` (paints a runtime resize handle), and
`Inert` (hit-transparent — pointer events fall through to the nearest non-inert
ancestor).

Containers should call `SetSelf(w)` once in their constructor (typically
`w.SetSelf(w)`). This records the *outer* concrete widget so that children added
later get the outer type as their parent — not the embedded `BaseWidget` — which
matters when the outer type implements dispatcher-facing interfaces.

## The Children/Draw override gotcha

Go has no virtual dispatch through an embedded type's methods. If you override
`Children()` to return a custom child set but **don't** also override `Draw()`,
the inherited `BaseWidget.Draw` still calls *its own* notion of children and your
extra children never paint.

This is the single most common custom-widget bug. The rule is simple: **if you
override `Children()`, override `Draw()` too** (and have your `Draw` paint the
same children your `Children()` returns). The two must agree.

## Containers that keep children in their own fields

A widget that stores its children in its own fields — a TabView's rail and
page stack, a Dialog's body host, a Splitter's panes — must override
`AddChild`, `InsertChild` **and** `RemoveChild` together, and declare
`core.ChildHost`'s `HonorsChildIndex`. The promoted `BaseWidget` versions
write to a child list such a widget never lays out or draws, so overriding
only `AddChild` makes every later `InsertChild` / `RemoveChild` a silent
no-op: the child is accepted and simply isn't there.

Appending on an insert is fine — say so by returning `false` from
`HonorsChildIndex`, and callers that mirror the tree will append to match. A
widget whose capacity depends on how it is configured (a radio group hosts
children as Cards, not as Rings) answers `core.ChildAcceptor.AcceptsChildren`
and refuses what it cannot show. The `child-host-contract` conformance rule
blocks a partial implementation, and every `core.ChildHost` in a package
belongs in that package's contract test
(`testutil.AssertChildHostContract`).

A widget that keeps children outside `AddChild` implements one of two exported
protocols so the tree walkers still find them. `core.AllChildrenOwner`
(`AllChildren() []Widget`) is for a widget with several child sets — TabView
pages, stacked pages — or one that leaves widgets it owns out of `Children()`
while they are not showing (a Tree's scrolled-away cells and band chrome), and
makes `FindByID` and `FireUnmount` visit every one, not just what `Children()`
returns. It lists the owned widgets themselves: a TabView returns its tab
group, not the group's buttons, or the group is never unmounted and its theme
hook keeps the whole tree above it alive. `core.LayoutChildrenOwner`
(`LayoutChildren() []Widget`) is for a layout (a grid) that owns widgets
directly; `Children()` includes them. Route every child method or none (see
above). The back-pointer a layout receives from `SetLayout` is internal to
layout attachment and not part of the protocol.

## A part returned from `Children()` has its parent set

A widget that returns a part from `Children()` (or `AllChildren()`, or through a
layout's `LayoutChildren()`) sets that part's parent itself, and cuts the link
when the part is replaced or removed. `AddChild` does it for the child set a
`BaseWidget` owns; a part kept in a field of your own (an adornment slot, a
composer's content, a filter bar, a helper's child list) needs an explicit
`part.Base().SetParent(owner)` where it is installed, as `TextInput.SetContent`
does. Call `SetSelf` first, so the parent is the outer type and not the embedded
`BaseWidget`.

Everything that walks up from a widget depends on it: the dispatcher's stale-focus
sweep drops focus, one frame after it gains it, from a focused widget whose
parent chain does not reach the frame's root, a registered overlay or a
registered popup; a press bubbles up the chain to the field that owns the part;
`core.EffectiveAccess` reads access from the chain; and `Repaint` bubbles along
it. A part without the link loses focus, ignores the host's access and cannot
repaint its owner. `tests/parent_chain_sweep_test.go` holds every catalog widget
and every scene to the rule (see [Testing & conformance](testing-and-conformance.md)).

## Removing, clearing, and moving children

Removal is terminal. `RemoveChild(w)` and `ClearChildren()` fire `FireUnmount`
on the dropped subtree (running `OnUnmount` down the subtree and cancelling its
theme colour bindings) and cut the parent link. Use them only when the widget is
not coming back. `SetChildren(children)` is terminal for what leaves: every child
in the old slice that is not in `children` by identity is unmounted and detached,
while a child present in both slices is left attached and mounted; nil entries in
`children` are skipped.

Moving or re-ordering a widget that stays alive is a detach, not a remove.
`DetachChild(w)` and `DetachChildren()` cut the child out and its parent link
without firing `FireUnmount`, so the widget can be re-attached here or under
another parent with its `OnUnmount` unrun and its theme bindings still live.
A container that re-adds a widget it is dropping must detach it first; a
container that keeps children outside `BaseWidget.children` (a `StackedWidget`'s
pages, a `Splitter`'s panes) must offer the same distinction for its own child
methods (`StackedWidget.DetachPage` for a page move).

## Revealing a widget through its ancestors

Navigation (`nav.Go`) does not just *find* a widget — it *shows* it. A target
buried on an inactive tab, inside a collapsed section, behind a closed drawer,
or below a scroll viewport's fold is found (via `FindByID`, which sees every
page) but still invisible. Each ancestor on `core.Path(w)` is therefore asked
to reveal the next widget on the path, through `core.Revealer`:

```go
type Revealer interface{ RevealChild(child Widget) bool }
```

A container implements `Revealer` only when it must change its own state for a
child to be seen: a TabView selects the tab whose page holds the child, a
StackedWidget shows that page, an Accordion expands its section, a Drawer
opens when temporary, and a clipping Container scrolls the child into its
viewport. A container that shows every child it holds implements nothing. Each
implementation publishes whatever it already publishes for that state change —
a tab select fires the tab's own signal — so revealing is never silent. See
[Navigation](navigation.md) for the router, the URL grammar, and history.

## Sizing: widgets own their size hints

A widget knows how small it can usefully get, and it's responsible for saying so.
This is a core principle: **widgets own their size hints.** A layout never
crushes a non-stretch widget: when space is short only stretch children give it
up, and every other child keeps its natural size on the layout's main axis (the
overflow is the host's to clip or scroll — see
[Layout](layout.md#where-scrolling-comes-from)). `Min` is the floor of a stretch
widget: a shrinking layout takes a stretch child down to its `Min` and no
further, so it can never go below a legible size, because the widget itself
declares that floor.

Hints live in `core.SizeHints`, reachable as `widget.Base().Hints`:

```go
type SizeHints struct {
	Min       render.Size
	Max       render.Size
	Preferred render.Size
	StretchH  int
	StretchV  int
}
```

- **`Min`** is a *hard* floor. When the available space would pull a widget below
  its `Min`, the result stays at `Min` — the constraint loses. This is what lets a
  child's minimum propagate up through the tree instead of being silently
  squashed by a tight parent.
- **`Max`** caps the widget; a zero `Max` on an axis means "unbounded."
- **`Preferred`** is the natural size — what `Measure` already returns — not a
  separate knob you usually set.
- **`StretchH` / `StretchV`** are relative weights. Stretch-aware layouts share
  leftover space along their axis in proportion to these weights, and when
  space is short they take it back only from these children (by natural size,
  each down to its `Min`); a child with no stretch on the main axis keeps its
  natural size.

Give a new widget a sensible intrinsic `Min` in its constructor (or by flooring
what `Measure` returns): a layout never crushes a non-stretch widget, and `Min`
is the floor a shrinking parent takes a stretch widget down to, so neither can
end up illegible.

### Fixed vs Stretch

For per-instance control, two convenience setters cover the common cases:

- **Fixed** — `SetFixedSize(w, h)` pins the widget to an exact size on an axis by
  setting `Min == Max` for that axis. A zero value leaves that axis auto: `SetFixedSize(200, 0)`
  fixes width to 200px and lets height size to content. A fixed Container keeps
  exactly that size: its `Measure` reports the fixed size, never its content's,
  and on a fixed axis whose Overflow is left at Default it clips content that is
  larger and scrolls it, reserving the scrollbar gutter only while the content
  overflows. An explicit Overflow (Visible, Hidden, Auto, Scroll) wins; see
  [Fixed size and overflow](layout.md#fixed-size-and-overflow).
- **Stretch** — `SetStretch(h, v)` sets the stretch weights so the widget absorbs
  leftover space along a stretch-aware layout's axis — and gives space up, down
  to its `Min`, when that axis is short.

There are also `SetMinSize`, `SetMaxSize`, and `SetPreferredSize` for direct hint
control when you need it. (A host designer deliberately exposes only Fixed
and Stretch per instance — it never offers raw min/max/preferred override knobs,
because well-behaved widgets already carry sensible intrinsics.)

## Measure and Arrange: the two-phase pass

Sizing happens in two steps each layout pass.

`Measure(c render.Constraints) render.Size` asks the widget how big it wants to be
within the given constraints (a min/max width and height window). The default
`BaseWidget.Measure` measures its children through its attached layout, adds its
own padding, and then clamps the result against the widget's `Hints` and the
constraints. Widgets that override `Measure` should clamp their natural content
size through `ClampToHints` so hint-and-constraint handling stays consistent.

`Layout(r render.Rect)` then assigns the widget a concrete rectangle and, if it's
a container, hands the inner area (after padding) to its layout's `Arrange`, which
positions each child.

So `Measure` is the *negotiation* and `Layout`/`Arrange` is the *commitment*.
A widget never paints anything during either; that's the separate `Draw` pass.

### Remembered measurements

A pass asks the same subtree for its size many times: every container measures its
children in `Measure` and again in `Layout`, and a row measures each child at the
width it offers and at the width it grants. A `Container` therefore remembers its
last few answers and gives them again until something changes.
Any invalidation makes every container forget, wherever it happened, except a widget
that only moved: a scroll step moves everything in the content and resizes nothing.

What this asks of a widget:

- **A change to what `Measure` reads marks**, as every visible change does (see
  [Repaint and frame skipping](#repaint-and-frame-skipping)). The size-hint setters
  (`SetMinSize`, `SetStretch`, …) and `ProbeVisible` make containers forget too,
  without marking the frame.
- **During Measure or Layout, change the hints of a widget further down than your own
  child through the setters**, not by writing `Hints` fields. A widget that writes
  other fields of what it holds (`Label.Text`, a layout's `Spacing`) to try one
  arrangement after another in a single `Measure` calls `core.ForgetMeasures` after
  each write.
- **Less, but sufficient, height gives the same size.** Under the same width limit, an
  answer for a taller `MaxH` also serves a shorter one the size fits in. An answer for
  no limit serves only that, so a widget may fill whatever height it is offered.

A window's layout pass starts by forgetting, unless nothing was marked since a scroll
step laid the content out, and `MainWindow.MeasureAndLayout` always does. A host that
measures a tree itself after a change nothing marked calls `core.ForgetMeasures`.

The `ClampSize` helper encodes the order of operations: prefer `Preferred` when
the natural size is smaller, then apply `Min`/`Max`, then the constraint window —
with `Min` winning over a tight constraint every time.

## Repaint and frame skipping

A live window draws a frame, and runs a layout pass, only when something could
have changed what is on screen. `MainWindow.DrawRootIfChanged` and
`MainWindow.LayoutIfChanged` compare `core.FrameGeneration` with the value they
saw last time and keep the previous frame when it has not moved. An idle window
therefore costs the GPU almost nothing. The host turns off ebiten's per-frame
screen clear so a skipped frame keeps its image.

The counter moves on every invalidation the widget model already has:
`Repaint`, `RepaintSelf`, `SetNeedsRepaint(true)`, a `SetBounds` that changes
the rect, a visibility, enabled or child-list change, and a new cache layer.
It also moves on input delivered by the dispatcher, on focus changes, and when
popups or overlays appear or leave. Anything else that changes pixels calls
`core.MarkFrameDirty`, which is atomic and safe from a fetch goroutine.

The rules that follow from this:

- **Every visible change marks.** A raw write to a field a widget paints from
  stays off screen until the next input unless the writer repaints. Use the
  widget's setter, or call `Repaint` after the write.
- **Steady-state Layout and Draw mark nothing.** A Layout that re-applies the
  same rect must leave the widget clean (`SetBounds` already does). Never call
  `Repaint` or `SetNeedsRepaint(true)` unconditionally from Layout or Draw; that
  keeps the window drawing every frame. Mark only on a real change: a setter or
  sync that Layout, Update or Draw calls compares first. `TestIdleSweep_Catalog`
  and `TestSceneSweep_GoesIdle` check every widget and scene.
- **Animations tick only while shown.** A widget that animates from `Update`
  invalidates each frame it moves, and gates that on `core.Shown` so a hidden
  spinner does not keep the window awake.
- **Cache expensive static chrome.** Anti-aliased fills and strokes are the
  costly draws on the GPU. Paint chrome through `DrawCachedSelf`, or through a
  keyed `core.SurfaceCache` when it sits at another depth than the widget's own
  background (a frame painted over the children) or should not re-rasterise
  when a descendant repaints. `TabView` and `Tree` are the worked examples. A
  widget whose background and border paint no pixel holds no cached layer for
  them (`BaseWidget.Draw` and `Container.Draw` skip `DrawCachedSelf` and drop
  any held layer), so a chrome-free layout container costs no texture.

Running garnish with `--perf` makes the host log, every 10 seconds, how many
frames it drew and skipped and which widgets marked them, with the call stack
that did. An idle window should report nearly every frame skipped.

## Two style slots

`SetStyle` / `Style()` is the owner's channel: the designer, a generated
`Build()`, page setup. A widget that derives its own chrome from its variant
and state calls `SetDerivedStyle`, never `SetStyle` on itself. It compares
with `DerivedStyle()` first, so that a settled widget returns a stable
pointer.

Resolution order is the explicit style, then the derived style, then the
theme. Paint-time reads use `EffectiveStyle()`. Why: Button once overwrote
the owner's colour on every layout pass. Test this kind of bug by painted
pixels.

## Events: publishers, not callback fields

Widget-to-widget signals are `core.Publisher[T]` broadcast points held
privately on the widget, subscribed through a per-signal
`Subscribe<Event>` method — never a function-pointer field. A field admits
exactly one listener, loses the previous one silently when reassigned, and
cannot be wired from a designed file's `// Wires` section; a publisher
supports any number of subscribers, each with its own unsubscribe handle.
`inputs` carries no `OnX func` callback fields: every widget event
(select, activate, expand, sort, grid exit, row drop, reload/update/create,
designer affordances, and the rest) publishes, including the per-option and
per-hook shapes that used to be callback bundles.

The input callbacks on `BaseWidget` (`OnClick`, `OnMouseDown`, `OnKeyDown`,
`OnHover`, `OnFocus`, and the rest) are the exception by design: they are
the dispatcher's delivery slots for *input*, with a different ownership
story. The pub/sub rule covers widget-to-widget *signals*, not input
handlers. See [Signals and pub/sub](signals-and-pubsub.md) for the
`Publisher[T]` contract and [Events and
dispatch](events-and-dispatch.md) for the input side.

## Text a widget paints itself

A Label is found by its type, but much of the text on screen is painted by the
widget that owns it: a Button's label, a Tree's header titles and group rows, a
list's options, a badge count, a field's value and placeholder. A widget that
paints text itself reports it through `core.TextPainter`:

```go
type TextPainter interface{ PaintedText() []TextRun }
```

Each `core.TextRun` carries the whole `Text` the widget means to show (before
any ellipsis it applies), the `Box` it is clipped to (in the same space as
`Bounds`, inside them), the `NaturalW` / `NaturalH` the text needs on one line
at its text role, the resolved text `Color`, and the opaque `Fill` painted
directly under it (zero when the text sits on its parent's background).
`PaintedText` reads only laid-out state: it returns what the next Draw paints,
draws nothing, builds no widget, and returns nil for a widget that paints no
text or is not laid out. A host's page checks read it to judge that text
without drawing — does it fit its box, does it contrast with its fill, are its
runes drawable. Draw and `PaintedText` share one rect helper per run
(`headerTitleBox`, `valueBox`, `titleRect`, …) so the report cannot drift from
the paint. An embedder inherits the report (Chip and RecordButton through
Button, Link through Label) unless it paints its text itself, as FAB does. The
gate is described in
[testing-and-conformance.md](testing-and-conformance.md#painted-text-gate).

## Source-bound widgets report their data state

A widget that loads through `data.FetchAll` (ComboBox, SelectableList,
ButtonGroup, Kanban, Chat, Timeline, Stepper, TabView) keeps one
`data.FetchState` instead of its own waiting / failed flags: `Begin` on a
fetch, `Succeed` on an answer (empty counts), `Fail` on an error. Any
widget that accepts a data source — including one that inherits
`SetSource` from an embedded widget such as Card through Container or
Checkbox through SelectableList — implements the optional
`data.StateReporter` (`DataState() (data.State, error)`) interface, so a
host can tell waiting, ready and failed apart. Its invariant is that
`Begin` leaves an already-populated widget on the state of the data it
holds, `Fail` reports failed with the error, `Succeed` reports ready, and
a widget that already holds rows keeps painting them during a later fetch
or reload. The waiting, empty and failed pictures must differ — see
[Testing and conformance](testing-and-conformance.md#data-state-gate).

## See also

- [Access](access.md) — write / read / hidden and the most-restrictive cascade.
- [Architecture](architecture.md) — where the widget model sits in the whole.
- [Layout](layout.md) — the algorithms that drive `Arrange`.
- [Events and dispatch](events-and-dispatch.md) — what fires those callback fields.
- [Signals and pub/sub](signals-and-pubsub.md) — lifecycle and inter-widget signals.
