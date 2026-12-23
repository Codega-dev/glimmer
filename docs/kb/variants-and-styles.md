# Variants & styles

glimmer ships **one** Button, not a `FilledButton`, `OutlinedButton`, and
`TextButton`. The visual treatments are **variants** — named configurations
you select on the one widget. Learn the widget once and you have every look;
switch the look by naming a different variant rather than reaching for a
different type.

This page covers what a variant is, how you pick one, how to register your
own, and — the judgement call every widget author faces — whether an exposed
variable is a **field** (bindable data), a **feature** (capability toggle),
or a **style slot** (presentation).

## What a variant is

A variant is a `catalog.Variant`: a named, additive descriptor over a base
widget, with three independent sections, each of which may be empty:

- **Structural half (`FieldOverrides`)** — field values applied to a fresh
  instance through the base widget's registered `FieldSpec.Set` closures.
  A field is overridable only if it is a registered `FieldSpec`.
- **Descendant half (`Descendants`)** — style for the widget's children,
  for consumers whose children are built in code rather than declared in
  a designed file. Each rule names a child role the consumer tags and a
  child base whose `FieldSpec`s apply the overrides. See "Styling
  children" below.
- **Inspector half (`InspectorFields`)** — the subset of the base's field
  names the designer surfaces for instances using this variant. Empty means
  "show the base's full field set".

There is **no separate style half**. Style is expressed as field overrides
on the widget's own colour/dimension style fields (`theme.ColorValue` /
`theme.DimValue` are ordinary `FieldSpec`s), so a variant restyles purely by
overriding them. A variant covers style *and* structure: structure comes
through `FieldOverrides`, which drive the widget's own setters. The `Tree`
family (`Tree` / `Table` / `List`) is the exemplar: one variant reconfigures
hierarchy, header, and columns. There is no separate "preset" concept.

A variant coexists with the widget's typed `Variant` enum and its in-widget
`SetVariant` logic; it removes neither. The enum stays the drawing
mechanism, while the catalog variant is the named face the inspector picker
shows. `RegisterEnumVariants` lifts an enum into named built-ins whose sole
override sets the `Variant` field, routing selection through `SetVariant`.

## Selecting a variant: enum vs name

The typed enum covers the built-ins; the variant name (`"Table"`,
`"CompactDots"`, or a custom name you registered) is the extensible path.
`ApplyVariant` configures an already-constructed widget by running each
`FieldOverride` through the base's `FieldSpec.Set` — it never calls the
typed `SetVariant` directly, but an override targeting the `Variant` field
reaches it through the registered setter. List a family's full set
(built-ins plus custom variants) with `catalog.Variants(base)`.

## Registering a variant

A project adds its own variant of a built-in widget without forking it.
A variant is pure data, so it round-trips through a consumer's persistence
layer as a plain value:

```go
catalog.RegisterVariant(catalog.Variant{
    Base:    "Button",
    Name:    "Danger",
    Summary: "Error tone, saturated background.",
    FieldOverrides: []catalog.FieldOverride{
        {Field: "Fill", Value: theme.TokenColor(theme.ColorError)},
        {Field: "TextColor", Value: theme.TokenColor(theme.ColorOnError)},
    },
    InspectorFields: []string{"Text", "Fill", "TextColor"},
})
```

Registration panics on author mistakes (unknown base, or an override /
inspector entry the base does not declare as a `FieldSpec`), so malformed
variants fail loudly at startup. `RegisterBuiltinVariant` is the same shape
for a canonical shipped variant; a name that collides with a built-in is
rejected by `RegisterVariant`, so you can't shadow one.

## Variant pinning

"Pinning" is what `FieldOverrides` does: picking the variant *locks* each
listed field to its value. Two real examples:

- Timeline `CompactDots` pins `Variant = Compact` **and**
  `DotSize = 20` — choosing it forces small dots
  (`inputs/timeline_catalog.go`).
- Tree `Table` pins `Variant = TreeTable`, `StickyHeader = true`,
  `FlatHeader = false` — choosing it forces a sticky, filled header
  (`registerTreeVariants` in `inputs/lists_catalog_register.go`).
- NumberInput's stepper shape pins `SpinnerStyle` (a `Features` field, so
  pinnable): a "Stepper" variant sets `SpinnerStyle = Spinner`
  (`inputs/numberinput_catalog.go`). The units adornments
  (`Prefix` / `Suffix`) are content, not chrome — per-instance `Fields`
  members like `Label` and `Placeholder` — so bindings own them and no
  variant pins them.

The pinning question is the three-kind test below: *imagine a named
look for your widget ("Compact", "Borderless", "Dense"). Would that look
need to lock this variable to a specific value?* If yes, it is pinnable —
a style slot or a shape feature. No variant pins data: a look doesn't
lock content.

## Fields vs features vs style: the criteria

Every designer-editable variable is a `catalog.FieldSpec` in one of three
lists: `Fields` (data), `Features` (capabilities), `Style` (presentation).
Membership is the kind — there is no separate marker. Whether a variable
lands in Style follows three tests. A style slot passes **all three**:

1. **Paint test:** changing it alters pixels without altering content,
   structure, or behavior. `SuppressHeader` (skips a strip),
   `RowSeparator` (dividers vs zebra), `BarPad` (gap fraction) pass.
   `ShowSort` (adds an affordance with behavior), `Pagination` (adds paging
   chrome *and* paging behavior), `PointsPerPixel` (a perf budget) fail.
2. **Pinning test:** a named look would want to lock it (see above).
3. **No-behavior test:** it carries no interaction, data, or layout
   contract. Toggles that gate features stay plain even when they change
   the picture — they are feature flags, not chrome.

No judgement needed for the mechanical cases:

| Kind | Verdict |
|---|---|
| `theme.ColorValue` (`FieldColor`) / `theme.DimValue` (`FieldDim`) — `Fill`, `TextColor`, `BorderColor`, `BorderWidth`, `Elevation` | **Style** — put it in the `Style` list |
| The `Variant` enum field itself | **Feature** — it *selects* the derivation the style slots overlay |
| Content: `Text`, `Title`, `Body`, `Placeholder`, icon names, `Count` | **Fields** (data) — bindable, never variant-pinnable |
| Behavior / state: `Enabled`, `Open`, `Editable`, selection model, `Pagination`, callbacks, row counts | **Features** |

The pinning rule, enforced at registration: a variant override naming a
`Fields` member is refused (`RegisterVariant` panics, `TryRegisterVariant`
errors). Data is per-instance and per-row — bindings own it, never a look.
Feature and style pins keep working under the minimality norm below.

The judgement calls are bool / enum / int / float variables that affect the
look. Put look-affecting ones (Tree's `StickyHeader`, `FlatHeader`,
`RowSeparator`, `SelectionStyle`, `Shape`, and its `RowPadV` / `Indent` /
`CellGap` spacing multiples; Chart's toggles and `*Mult` spacing fields)
in the `Style` list, which renders them in the Style section and makes them
per-variant opt-in via `InspectorFields` — exactly like a `ColorValue` /
`DimValue` field. Capability toggles stay in `Features` even when they
change the picture.

Corollaries, kept consistent across widgets:

- **Forwarded trigger fields keep their list.** When a composer forwards a
  field to an embedded widget it owns (ComboBox `Size` / `Variant` to its
  trigger TextInput), the forwarded spec keeps the same label, options,
  default, and list membership (Features) as the source — the inspector,
  variants, and `.glimmer.go` files then round-trip it without reaching
  through `Trigger()`.

- **Spacing multiples are style.** Geometry resolving through the theme's
  grid unit (`tk.Space(mult)`) belongs in Style — Tree's `RowPadV` and
  Chart's `*Mult` fields are the pattern.
- **Feature toggles live in Features**, even when they change the picture:
  Tree's `ShowSort` / `ShowFilter` surface popovers with behavior, so they
  are features — the same bar Chart's toggles should meet.
- **Perf budgets are features.** Chart's `PointsPerPixel` changes rendering
  cost, not look intent.
- **Structural variants are sanctioned, not violations.** A variant *may*
  pin feature fields when the variant names a shape, not a look — Stepper's
  `Horizontal` / `Vertical` pin `Orientation`, Checkbox's
  `CheckboxTask` flips `StrikeOnComplete`, Tree's `Paginated` flips
  `Pagination`. Say so in the `Summary`, and keep the override minimal:
  pin what the shape decides, surface the rest through `InspectorFields`.

## How a widget owns its style fields

A widget derives its own chrome from tokens and exposes the slots as
fields (the style-field recipe):

1. A derivation function of `theme.Tokens` returning the resting
   appearance, read live so a theme edit cascades.
2. Style fields on the widget for the painted slots (`Fill`, `TextColor`,
   `BorderColor`, `BorderWidth`, `Elevation`); zero means "follow the
   derived default".
3. Overlay at the read site with `.Or(derived)`, an `eff<Slot>()` accessor
    returning the override else the derived value, and one
    `catalog.FieldSpec` per field in the `Style` list (`FieldColor` /
    `FieldDim` for colour slots, look-affecting non-colour fields
    alongside them).

Hover / focus / pressed / disabled overlays go through
`render/statelayer.go` (`HoverColor`, `PressedColor`,
`DisabledFill`, `ApplyStateLayer`) — one shared source, not per-widget
overlay math.

## Styling children

Four mechanisms cover four targets — pick by what varies, not by what
paints:

- **Own chrome** (the widget's box, frame, header strip): `Style` fields
  on the widget, pinned through `FieldOverrides`. `Frameless`,
  `FlatHeader`, `RowSeparator` live here.
- **Painted children** (cells a collection draws itself, with no widget
  instances behind them): a **virtual child kind** on the widget's
  catalog descriptor (`ChildKinds`), addressed from a variant's
  `Descendants` list. Tree's `TreeCell` (`CellBorder`, `CellBorderColor`,
  `CellGap`) is the pattern: the kind is a lens over the owner's fields,
  the owner maps the role to itself in `SetDescendantRules`, and no
  `Style` entry exists for those slots. Paint that varies per cell value
  stays in conditional formatting (`CondRules` / `CellStyleFor`), which
  answers "which cells" while the kind answers "what a cell looks like".
- **Built children** (widgets a consumer constructs in code — rule
  editor chips): `Descendants` rules naming the child's catalog base,
  matched by the `StyleRole` the builder tags. The consumer retains the
  rules and re-applies them on every rebuild; children that materialise
  lazily (behind a `Tree` `CellFor`) must be styled at *build* time, not
  in a post-refresh walk.
- **Declared children** (designed file): styled directly, never through
  a variant section.

The test that keeps the split honest: a slot the widget paints uniformly
for every child belongs to a kind (or the widget's own `Style` when the
paint is the widget's own box); a slot that varies per data value
belongs to conditional formatting; a slot on a real child widget belongs
to that widget's base specs. `CellBorder` failed the `Style` version of
this test the moment `Descendants` could address cells — uniform cell
chrome is children style, not self style.

## Every widget ships a variant

Every widget in the catalog ships at least one named built-in variant. The
minimum is one variant, registered with `catalog.RegisterBuiltinVariant`, that
pins the widget's resting look (an override of its default `Variant` enum, or
of whatever the constructor already sets) and carries a minimal
`InspectorFields` list: the style slots a designer should reach for first. A
widget with no named look gives the designer nothing to pick and gives
`Descendants` rules and the inspector no anchor, so "no variant" is unfinished
work, not a neutral default.

Two things check it, one in each repo:

- **`TestVariantConformance`** (`variant_conformance_test.go`) walks the
  live registry: every designer-facing widget has a built-in variant; every
  `InspectorFields` name is a spec its base registers; no `FieldOverrides`
  entry names a `Fields` (data) member; and every `Style` spec appears in some
  variant's `InspectorFields` (a variant with an *empty* list means "show
  everything" and satisfies this on its own). Structural entries with an
  empty `Category` (`BaseWidget`, `Notice`) are exempt. Widgets that do not
  meet the rules yet sit in the shrink-only `variantBacklog`, each with its
  reason; a widget that now conforms must be deleted from it in the same
  change.
- **`mci variant-audit`** measures the same surface statically across the
  catalog and adds what the registry cannot know: fields `Draw` reads that have
  no `FieldSpec` (needs-spec) and registered specs `Draw` never reads (dead).
  Its table is the worklist for the sweep that burns the backlog down (the
  mci knowledge base's variant-audit plugin page).

## See also

- [Theme & tokens](theme-and-tokens.md) — the token vocabulary the style
  fields derive from.
- [Shape & density](shape-and-density.md) — corner roles and the size scale
  that sit alongside variants.
- [Philosophy](philosophy.md) — why glimmer chooses fewer widgets expressed
  as variants.
