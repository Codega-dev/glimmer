# Custom widgets

The built-in catalog is not a closed set. Writing your own widget — one that
composes glimmer's primitives and participates fully in layout, theming,
variants, input, and focus, exactly like a built-in — is an encouraged,
supported path. This page walks through the moving parts.

A custom widget done the glimmer way is indistinguishable from a built-in: it
slots into the same tree, paints with the same tokens, and tools can discover it
through the catalog. Done the wrong way — hand-painted colors, an
`Image + OnMouseDown` clone of something that already exists — it loses ripple,
focus ring, theme reactivity, and accessibility.

## Embed BaseWidget

Every widget embeds `*core.BaseWidget`, which supplies the bulk of the
`core.Widget` contract: identity, the parent/child links, bounds, the style
slot, repaint bubbling, event-callback fields, and default `Measure` / `Layout`
/ `Draw` implementations. You override only what your widget needs.

```go
type Stat struct {
    *core.BaseWidget
    label *display.Label // composed child
    count int
}

func NewStat(id string) *Stat {
    s := &Stat{BaseWidget: core.NewBaseWidget(id)}
    s.SetSelf(s) // see "Register self" below
    s.label = display.NewLabel(id+"_lbl", "")
    s.label.SetParent(s)
    s.SetMinSize(64, 24) // own your size hints — see below
    return s
}
```

`NewBaseWidget` returns a widget with `visible` and `enabled` both true and the
id set. Always give a widget a stable, unique id at construction.

## Override only what you need

`BaseWidget` already provides working defaults. Override a method only when your
widget's behavior differs:

- **`Measure(c render.Constraints) render.Size`** — return your natural content
  size, then pass it through `b.ClampToHints(natural, c)` so the widget's
  `Hints` and the incoming constraints are applied consistently.
  The container above remembers the answer until something marks, so a setter that
  changes your size calls `Repaint` (see
  [Remembered measurements](../../core-widget-model.md#remembered-measurements)).
- **`Layout(r render.Rect)`** — call `SetBounds(r)`, then position your children.
- **`Draw(screen *ebiten.Image)`** — paint your chrome and draw your children.
- **`Update()`** — runs once per frame; use it for animation ticks or to drain a
  bound data source.
- **`Children() []core.Widget`** — return the widgets the dispatcher and layout
  walks should see.

### The Children() / Draw() gotcha

Go has no virtual dispatch on an embedded method. `BaseWidget.Draw` paints the
children it knows about via its own internal slice — **not** through your
overridden `Children()`. So if you override `Children()` to expose widgets that
aren't in the base slice (a header you store in a field, a body you manage
yourself), the base `Draw` will silently never paint them.

**Rule: if you override `Children()`, you must also override `Draw()`** and paint
those children yourself (typically with `core.DrawChildrenClipped(screen,
b.Bounds(), b.Children())`). This bites real widgets — `Accordion`, `Splitter`,
and `StackedWidget` all override both together for exactly this reason.

### Register self

If your widget manages children (calls `AddChild` / `SetChildren`, or hands
children a parent pointer), call `b.SetSelf(s)` once in the constructor. Without
it, children get the embedded `*BaseWidget` as their `Parent()`, and the
dispatcher's parent-walks miss any interface your *outer* type implements. Leaf
widgets that hold no children don't need it.

## Own your size hints

A widget knows how small it can usefully get. A layout never crushes a
non-stretch widget — when space is short only stretch children give it up, and
every other child keeps its natural size while the host clips or scrolls the
overflow — and `Min` is the floor of a stretch widget. Set its intrinsic
minimum in the constructor so a shrinking parent layout never takes it below a
legible size:

```go
s.SetMinSize(64, 24)   // Hints.Min
```

`Hints.Max` stays unbounded unless the widget genuinely caps itself.
`Hints.Preferred` is the natural size your `Measure` already returns — not a
separate knob. Because widgets own their minimums, a host designer does not
expose min/max/preferred overrides; per instance it only chooses a **Fixed** size
(`SetFixedSize`, which pins `Min == Max` on an axis; 0 = auto) or a **Stretch**
weight (`SetStretch`).

## Paint with tokens, never literals

Pull every color and dimension from the active theme, not a hard-coded value:

```go
tok := theme.Active().Tokens
render.DrawRoundedFilled(screen, r, theme.ShapeRadius(s.Shape(), r.W, r.H), tok.SurfaceDim)
```

Raw `color.RGBA{...}`, hex literals, and bare geometry constants in widget code
are rejected by the conformance test. If a token you need doesn't exist, add it
to `theme.Tokens` rather than papering over it with a constant. Curved edges
(rounded rects, pills, circles, arcs) must render through the anti-aliased
primitives in `render` (`DrawRoundedFilled`, `DrawRoundedOutline`,
`DrawArc`, `DrawFilledCircle`, …) — never a per-pixel corner loop.

Corner radius is authored as a semantic shape role: call `s.SetShape(render.Soft)`
(or `Sharp` / `Pill`) in the constructor and derive the actual radius
at draw time with `theme.ShapeRadius(s.Shape(), w, h)`.

## Compose, don't re-implement

If a glimmer widget already covers part of your use case, embed or compose it.
Want a clickable glyph? That's an icon `Button` (the `theme.ButtonIcon` variant),
not an `Image + OnMouseDown`. Want hover help? `display.AttachToolTip(parent,
"text")`. Want a popup list? `display.NewPopover`. Composing gives you the state
layer, focus ring, theme reactivity, and accessibility for free. `Badge`, for
instance, is a tiny leaf — but `Link` composes `Label` to inherit its font and
text handling, and `TabView` composes a `ButtonGroup` plus a `StackedWidget`.

## A minimal real widget

`display.Badge` is about as small as a first-class widget gets, and shows the
shape of the whole thing: embed `BaseWidget`, define a variant enum, own a
default size, and paint only with tokens and AA primitives.

```go
type BadgeVariant int

const (
    BadgeDot   BadgeVariant = iota // small filled circle
    BadgeCount                     // numeric pill
)

type Badge struct {
    *core.BaseWidget
    Variant BadgeVariant
    Count   int
}

func NewBadge(id string) *Badge {
    b := &Badge{BaseWidget: core.NewBaseWidget(id), Variant: BadgeDot}
    b.SetShape(render.Pill)
    return b
}

func (b *Badge) Measure(c render.Constraints) render.Size {
    return b.ClampToHints(b.naturalSize(), c)
}

func (b *Badge) Draw(screen *ebiten.Image) {
    col := theme.Active().Tokens.Primary           // token, not a literal
    r := float64(b.naturalSize().W) / 2
    render.DrawFilledCircle(screen, cx, cy, r, col) // AA primitive, not a loop
}
```

(The real `Badge` adds a `Count` mode and a color override — see
`inputs/badge.go`.)

## Variants and the catalog (optional)

Two optional steps make a custom widget a fully native citizen:

**Register a variant.** If your widget has more than one visual treatment,
express those as named, token-derived variants rather than a "default + override
knob." A project can register its own variant of a built-in via
`catalog.RegisterVariant` (or `catalog.RegisterBuiltinVariant` for a canonical
built-in) and select it by name. Give the widget its own style fields
(`theme.ColorValue` / `theme.DimValue` slots, see the style-field recipe in
[Variants & styles](../../variants-and-styles.md)) and list the variants you
ship in your doc comment.

**Register with the catalog.** To let tools — notably a host designer —
discover and instantiate your widget, register it from an `init()` with
`catalog.Register(catalog.Widget{...})`. The entry carries the `Name`, a
one-line `Summary`, the `Category`, a `New func(id string) core.Widget`
constructor, and optional `Fields` / `Methods` / `Signals` that describe its
editable surface. `catalog.Register` is goroutine-safe and panics on a duplicate
name, so register each widget exactly once. Put the call in a per-widget
`<name>_catalog.go` file next to the widget (e.g.
`inputs/numberinput_catalog.go`) — see any of those for the full
shape. Shared enum option lists live once in `catalog_enum_options.go`; a widget's
built-in variants are registered by the same `init` that registers its base —
the per-widget `<name>_catalog.go` file — right after the `catalog.Register`
call, directly or through a `register<Name>Variants` helper the same `init`
calls. No `init` may rely on another file's `init` having run: init order
within a package is file-name order, and a rename would reorder it.

## Doc-comment convention

A stateful exported widget (a struct with unexported fields) carries at least one
`**invariant:**` line in its doc comment stating what must hold for every
instance. The conformance test enforces this for every package in the repository.
Keep invariants to type and package level — don't write
`requires:` / `ensures:` blocks on every method.

## See also

- [Philosophy](../../philosophy.md) — why custom widgets are a first-class path.
- [Widget reference](index.md) — the built-in catalog you compose from.
