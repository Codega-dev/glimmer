# Contributing

This page is for people hacking *on* glimmer — adding widgets, extending the
framework, fixing bugs in its internals. If you're building an app *with*
glimmer, the [Philosophy](philosophy.md) page covers the design bets you'll
care about; this one is the set of internal rules that keep those bets true.
They're enforced, not just suggested: most are checked by the conformance
gate: the styling rules below are Blocking; the page-composition rules (the
button rules among them) are Advisory heuristics that print findings but do
not fail the build (see [Testing and conformance](testing-and-conformance.md)).
A new gate also needs a `gateRules` entry in `rules_index_test.go` and a row
in the [rule index](conformance/rules.md).

## Documenting invariants

glimmer's doc convention surfaces the assumptions that travel *with a type* —
what must be true for an instance to be valid, and what callers can rely on. It
is not per-function pre/post-conditions; it's type- and package-level.

An invariant is true of every instance in its scope, and its proof is a
conformance check over that scope. What a component does in one situation is a
requirement, proved by test cases. Write as an invariant only what is meant to
hold always; see
[User Stories, requirements and invariants](context-files.md#user-stories-requirements-and-invariants).

- **Every package in the repository has a `doc.go`** whose package
  comment carries at least one `**invariant:**` line — or the literal phrase
  `**invariant:** none — see individual exported symbols.` when there honestly
  is no package-wide invariant. The `doc.go` should also name the package and
  explain its scope in a sentence or two.
- **Every exported stateful type** — an exported interface, or a struct with any
  unexported field — gets at least one `**invariant:**` line in its doc comment.
  Pure-data structs (all fields exported) don't need one.

```go
// FS is glimmer's async, backend-agnostic file-system contract.
//
// **invariant:** done is invoked exactly once per call, even on error.
// **invariant:** every Path an FS reports is addressable by a subsequent call.
type FS interface { ... }
```

One clause per line keeps it greppable. For a function whose behavior is genuinely
subtle, write a plain-prose paragraph — but reserve `**invariant:**` for types
and packages. And don't narrate *what* the code does in comments; good
identifiers already say that. Comments explain *why* the code might surprise a
reader: a hidden constraint, a workaround, a non-obvious invariant.

## Styling rules for widget code

These keep the whole theme editable: change a token and every widget that reads
it updates. They apply to widget packages (`inputs`, `charts`, `dialogs`, `dock`,
`editors`, `files`, `graphs`, `datetime`, `menus`, `uml`, …).
Each rule names the conformance rule that enforces it.

- **No raw colors** (`raw-color`). A colour must be changeable without
  editing code. No `image/color` composite whose channels are all constants
  (`color.RGBA`, `NRGBA`, `Gray`, keyed or positional, hex or decimal), and no
  named `color.Black` / `White` / `Transparent` in widget code. Every legal
  outcome is one of three rungs: a token (`theme.Active().Tokens.Primary`); a
  derivation of one (`render.WithOpacity(tok.OnSurface, …)`, or a tint whose
  channels are expressions over a token); or a variant-controlled field
  (`theme.ColorValue` on the widget, derived from tokens by default and
  overridable per variant or per instance), which is where a colour with no
  token relationship belongs. A fixed colour is legal only as the payload of a
  `theme.ColorValue` being authored, never once it reaches a `render.Draw*`
  call. `color.RGBA{}` is the "no fill" sentinel, not a colour. The only
  exempt directories are `themes/` (which defines the values) and
  `render/` (the drawing layer below the theme).
- **Component geometry is a `Space` multiple the widget owns**
  (`magic-geometry`, `custom-spacing`). Icon size, control and row height,
  scrollbar width, handle sizes, cell padding, inter-element spacing all
  resolve at draw time through `tk.Space(mult)`: `SpacingBase` is the one
  global grid unit and the multiple is a per-widget field with a sensible
  default in the constructor, settable by variants through `FieldOverrides`
  and registered in `InspectorFields` so the designer can override it per
  instance. Global retune means changing `SpacingBase`; per-widget, variant
  or instance retune means changing the multiple. The multiple for a layout
  gap or container inset is the role name from the
  [spacing scale](theme-and-tokens.md#spacing-scale) — `GapUnitTight` /
  `GapUnitDefault` / `GapUnitLoose` for gaps, `InsetUnitSm` / `InsetUnitMd` /
  `InsetUnitLg` / `InsetUnitXL` for insets, `ScreenMarginUnits` for the
  screen-edge margin — and `theme.SpaceUnitNames` is the table garnish's
  designer reads and writes (`space:<Name>`). `theme.Tokens` is not the
  home for component sizing: don't add an `IconSizeMd`-style token and don't
  hardcode a pixel literal. The rules flag a literal radius or stroke passed
  to `render.DrawRounded*` and a literal in a `render.Box`; both accept
   `Space(mult)`, and a literal `0` or `1` is allowed as a square or hairline
   sentinel. Two carve-outs stay: motion durations remain `MotionDuration*`
   tokens (temporal, not spatial), and corner radius remains a semantic shape
   role (`render.Sharp/Soft/Pill` via `SetShape`, resolved from the widget's own
   size by `theme.ShapeRadius`). There are no component-sizing tokens left —
   don't add new ones.
- **State layers from the `render` constants** (`state-layer-opacity`).
  Hover, focus, pressed and disabled overlays go through
  `render/statelayer.go`:
  `HoverColor`, `PressedColor`, `DisabledFill`, `DisabledContent`,
  `ApplyStateLayer`. The M3 opacities are package constants there
  (`render.StateHoverOpacity`, `StatePressedOpacity`, `StateFocusOpacity`, …),
  not fields on `theme.Tokens`. Don't reinvent the overlay math per widget,
  and never write the opacity as a bare number.
- **UI text reads a text role** (`scaled-text`, `raw-font-size`,
  `size-constant`, `mono-reference-text`). No widget picks its own font size:
  a `Label` names its role in `Typography`, and text a widget paints itself
  reads `theme.UIText(role)` (sizes from `theme.UITextMetrics(role)`).
  Unstyled text is the Body role and the small face is the Label role. The
  scaled-text APIs (`render.DrawUITextScaled`, `UILineHeightAtScale`,
  `BaseEm`, …) and the monospace reference face (`DrawBasicText`,
  `MeasureTextWidth`) belong to `render` and to the editor's document scale
  ([Text units](text-units.md)); a `render.TextAttr` size is a
  `theme.TextStyle`'s `FontSize`, never a literal or a constant. If no role
  fits, say so instead of pinning a size: a missing role is the owner's call.
- **One active signal per state** (`single-active-signal`). A checked or
  selected state is marked by one demarcation: its fill (a state layer over
  the widget's own fill) or, for a tab, its underline indicator. It does not
  also stroke an outline or focus ring on the same rect. A resting outline (an
  outlined `Chip`) belongs to the unchecked state and is dropped while
  checked.
- **Anti-alias every curved edge.** Rounded rectangles, pills, circles, arcs,
  and borders render through the AA vector primitives in `render`
  (`DrawRoundedFilled`, `DrawRoundedOutline`, `DrawArc`, `DrawCircleOutline`, …).
  Never rasterize a curved edge with a per-pixel mask or hand-drawn segments —
  that produces stair-stepped corners. Missing a primitive? Add it to
  `render` rather than rolling a one-off in widget code.
- **Elevation is semi-flat.** A raised surface both lightens (up the
  `SurfaceDim` ladder via `SurfaceAtElevation`) and casts a discrete
  `DrawElevationShadowRounded` halo. Model it as one `Elevation theme.DimValue`
  style field driving both; never hand-paint a shadow, and never add a
  separate `Floating` bool when `Elevation > 0` already names the look.
  Floating versus docked is a variant pinning `Elevation` and `Fill`. See
  [Semi-flat elevation](elevation.md).
- **Responsive is fit or swap.** Narrow-width behaviour is either content-driven
  fit (the same widget degrades in place) or a whole-subtree swap
  (`layout.Responsive` picking a child by granted width at the named tiers).
  Don't force fit problems through tiers or shape changes through fit. See
  [Breakpoints](breakpoints.md).
- **Time comes from `clock.Now`** (`TestWidgetCodeReadsTheClock`). Widget
  code never calls `time.Now`, `time.Since` or `time.Until`; tests and
  shot scenes pin the clock with `clock.Set(clock.Fixed(t))`.

These styling gates are enforced from a **downstream** conformance package, not
from glimmer's own conformance test — glimmer can't import a consumer, so the
shared checks live where they can scan both codebases. Downstream CI is where a raw
literal or magic constant will fail.

The icon-name rule above is the exception: `TestIconNameConformance` and
`TestCatalogIconValuesResolve` run in glimmer itself (they need no consumer
concepts). `TestIconNameConformance` parses every non-test Go file outside
`docs`, `testdata`, hidden directories and `icons/`, and requires every
semantic `theme.Icon*` constant and every non-empty string literal at an
icon site to be in `material.Names()`; `TestCatalogIconValuesResolve` checks
the catalog data that literal scan cannot see — every `FieldIcon` default
and every variant and descendant override on an icon field. An unknown name
shows the missing-icon glyph in the same slot, so a miss fails the build
rather than shipping silently. The known misses sit on the shrink-only
`iconBacklog` and `catalogIconBacklog`, keyed by site with a reason and a
staleness check: burn entries down by authoring the glyph or picking an
existing one, never add.

The text-role rule is the other exception: `TestUITextReadsARole`
(`type_conformance_test.go`) runs in glimmer itself; see
[Testing and conformance](testing-and-conformance.md#text-role-gate).

The same package judges the button rules by walking a laid-out page; they
are Advisory:
`single-primary`, `action-run`, `icon-first-action`, `icon-needs-label`,
`icon-button-tooltip` and `button-area-budget`.

## Variants, composition, and widgets

- **Variants are inspired, named, extensible, and cover style and behaviour.**
  Look to Material 3 and MUI for *which* variants a widget should offer and
  roughly how it is styled, then express them through glimmer tokens — don't
  reproduce either pixel-for-pixel. A variant is one `catalog.Variant` with
  three independent sections (structural `FieldOverrides`, `Descendants` for
  children built in code, and the `InspectorFields` allow-list); a variant
  never pins data. A variant may change structure through its `FieldOverrides`,
  which drive the widget's own setters (the `Tree` variants are the exemplar),
  but a variant itself does not add children; constructors such as `NewTable`,
  `NewList` and `NewDialogActionsGroup` build a widget's initial shape.
  [Variants & styles](variants-and-styles.md) is normative for all of this,
  including the Fields / Features / Style split and the style-field recipe
  every widget follows (a derivation function over tokens, `ColorValue` /
  `DimValue` fields overlaid with `.Or`, `eff<Slot>()` accessors, a
  `catalog.FieldSpec` per field, and a memoised `*render.Style` keyed on
  everything the derivation reads). Don't carve a "default + override knob" —
  define named variants, and list the ones you ship in the doc comment.
- **A container routes every child method, or none.** A widget that keeps
  children in its own fields overrides `AddChild`, `InsertChild` and
  `RemoveChild` together and declares `core.ChildHost`; the
  `child-host-contract` rule blocks a partial implementation. The reasoning
  is in [The core widget model](core-widget-model.md).
- **Constructors are `New*`, never `Make*`.** `Make*` is reserved for review
  mutants so they stay out of the catalog, palette, shots, and runtime rules
  with no exemptions (see [Review mutants](#review-mutants) below). Production
  widgets, tests, and examples all construct through `New*`.
- **Package init order must not depend on file-name order.** Register a
  widget's variants from the same `init` that registers the base — typically
  the per-widget catalog file's `init` — never from a later-sorted file that
  only works because the Go tool runs `init` functions in file-name order.
  An `init` that assumes another file's `init` already ran breaks the moment
  either file is renamed.
- **Compose, don't repaint.** If a glimmer widget already covers the use case
  (`Button` in its `Icon` variant, `DragHandle`, `Chip`, `Tooltip`, `Menu`, …), use it. Don't
  build an `Image+OnMouseDown` or `Label+OnMouseDown` clone — that loses
  ripple, focus ring, accessibility, and theme reactivity. In a host this is
  a hard gate (`hand-drawing`), not advice. [Widget grammar](widget-grammar.md)
  gives the paint-versus-compose verdict for a new widget, and
  `TestCompositionConformance` requires a `Build()` for a composite, including a widget that also paints.
- **Widgets own their size hints.** A widget knows how small it can usefully
  get: set its intrinsic `Hints.Min` in the constructor (or by flooring what
  `Measure` returns). A layout never crushes a non-stretch widget — when space
  is short only stretch children give it up, and every other child keeps its
  natural size while the host clips or scrolls the overflow — and `Min` is the
  floor of a stretch widget, so a shrinking parent never takes it below a
  legible size. `Hints.Max` stays unbounded unless the widget genuinely caps itself;
  `Hints.Preferred` is what `Measure` returns, not a separate knob. The
  designer therefore exposes only a Fixed size and a Stretch weight per
  instance. Give a new widget a sensible intrinsic min rather than relying on
  a designer to set one.
- **Buttons: one primary, icons where the glyph is known.** At most one
  Filled button among the buttons that share a container, and Filled is always
  a deliberate choice — `NewButton` returns Text — so a page with no obvious
  primary has none. Every
  icon-only button sets `Tooltip` to the verb it stands for. Use an icon only
  where the glyph is universally recognised and keep the label otherwise. See
     [Choosing a variant](widgets/inputs/button/index.md#choosing-a-variant).
- **No text glyph used as an icon.** If the glyph is not in Geist it draws in the fallback font or as a box; use the icon set (`canvas.MissingUIGlyphs` reports the boxes at run time).
- **An icon name must exist in the bundled set** (docs/kb/icons.md): an unknown name shows the missing-icon glyph, and the gates below fail on it.
- **A widget draws an icon through `theme.Active().ResolveIcon`, never `IconProvider.Get`** (TestIconsResolveThroughTheSeam).
- **A widget that paints text reports it** (`TestTextPaintersReportTheirText`): implement `core.TextPainter` so page checks can judge it.
- **A widget that holds a value honours access.** Read stops changes to data and leaves looking around (selection, activation, sorting, filtering, scrolling) free; `TestAccessConformance` enforces it for every own-value and fed-rows widget and the hidden rule for every widget.
- **No dead controls.** Hide a control that can't act in the current state; never render a no-op.
  But when one control of a set can act and its sibling can't (a stepper's + at the maximum while −
  still works), the inactive one stays and dims as a state signal; when none of the set can act (the
  field is read-only or disabled) the set hides. Document the show / hide / dim rule on the constructor.
- **Nothing is reachable only by hovering.** A control or read-out shown on hover also has a touch path (selection, a tap, or a long-press) when `core.HoverAvailable()` is false, and the widget's doc comment says which.
- **Collections never own their rows.** Tree/Table/List, Chat, Timeline,
  stamped Containers and Chart expose a `SetSource` seam over
  `data.PagedSource[T]`, ship a synchronous in-memory slice source for tests
  and local feeds, and drain a `data.Poller` from `Update()` for background
  sources. Add all three when adding a collection widget; without the seam a
  widget cannot be driven from a designed file. See
  [Files & catalog](glimmer-files-and-catalog.md).
- **Never filter, search or sort a partial set.** A bound source serves pages;
  the rows a widget has fetched are a window, not the data. A widget that
  filters, searches or sorts its items either hands the operation to the
  source (`FilteringSource` / `SortingSource` for a Tree, a `QuerySource`
  for type-to-search) or reads the complete set first (`data.FetchAll`, or
  the Tree's load-the-level fallback). Never a single `Page` call treated as
  "all": a sized source caps the window, a cursor source serves one page, and
  a server source may replace `limit <= 0` with its own page size. No
  opt-in marking either — where an operation applies follows from what the
  source can do. See the bound-filter contract in
  [the inputs catalog](widgets/inputs/index.md).

When adding a widget: check the grammar page for the paint-versus-compose
verdict; skim its M3/MUI counterpart for variant vocabulary; resolve gaps
through `tk.Space(mult)` with a per-widget multiple rather than a new token
(add a `Tokens` entry only for a genuinely global primitive) — pick the name
for the job, not the number: a layout gap or inset takes its role name from
the [spacing scale](theme-and-tokens.md#spacing-scale); a plain unit count is
only for geometry private to your widget. Read state-layer opacities from
the `render` constants; and give the widget its own style fields rather than
a shared table in `theme.go`, which no variant and no designer could edit.

## Tests for cross-component bugs

When you fix a bug that crossed a component boundary, write a regression test.
Per-function unit tests don't catch these — package invariants plus integration
tests do. Recent examples: `HitTest` recursing into a child whose bounds
extended past its parent (scrolled-out content stealing tab-strip clicks); a
vertical layout ignoring a wrapper's stretch weight. Reuse the
`testutil` helpers (`NewFakeLeaf`, `NewFakeContainer`,
`AssertBoundsContainment`, `AssertHitTestProperty`) where they fit.

## The framework discipline

A handful of structural rules keep glimmer a clean foundation layer:

- **No leaky abstractions.** glimmer never imports or references a downstream
  consumer. A generator that consumes glimmer's metadata lives in the consumer,
  not in glimmer.
- **No runtime reflection in public APIs.** glimmer is a TinyGo/wasm candidate;
  framework APIs use typed closures or codegen instead of `reflect.FieldByName`
  or runtime tag parsing.
- **Defer abstraction.** When only one consumer exists, push complexity into
  that consumer rather than baking a speculative abstraction into the framework.
- **No YAGNI escape hatches.** Don't add opt-in/opt-out tags or override knobs
  that no current code uses; tighten the convention rather than carve an
  exception.
- **Call out compile-time vs runtime data.** When you add data, say which is
  baked into the binary at build time and which is loaded from disk. Prefer
  `go generate` plus a CI drift check over a hand-maintained aggregation list.
- **Registries hand out deep copies.** A process-wide registry returns deep
  copies from `All()` and `Get()` and clones on register. Why: slices and maps
  hand out write access. Preserve nil versus empty, and recurse into `[]string`,
  `[]any` and `map[string]any`. Test by writing through what the getter
  returns, then asserting that the registry is unchanged.
- **Publishers, not callback fields.** Prefer `core.Publisher[T]` over
  function-valued callback fields. Hold it privately, expose
  `Subscribe<Event>(fn) func()` returning an unsubscribe handle, and use an
  exported `<Name>Event` struct for multi-value payloads. Why: the publisher
  inverts the dependency, so consumers listen without glimmer importing them.
  See [Signals & pub/sub](signals-and-pubsub.md).

## Review mutants

A review mutant (`inputs/<widget>_mut_<op>.go`) is a temporary,
uncommitted copy of one widget with exactly one defect applied, for live
side-by-side adjudication in a host's Review page. Rules:

- Embed the original (`type ButtonMutExample struct{ *Button }`) and
  override only the methods the defect touches. Everything else stays the
  real widget, so the mutant cannot rot except where upstream changes those
  methods — which fails the build loudly instead of drifting silently.
- Constructor is `Make*`, never `New*`: catalog-drift only matches `New*`,
  so mutants stay out of the catalog, palette, shots, and runtime rules
  with no exemptions.
- Static rules skip `*_mut.go` wholesale (see `walkFiles`); their literals
  are the defect under review.
- Re-derive from HEAD per review campaign and delete after. Never commit.

## Running the gate

```sh
go test ./...          # full suite, including conformance
go test -short ./...   # fast loop (conformance self-skips under -short)
```

CI runs `go build`, `go test`, and `go vet` on every push and PR. The
conformance test joins the `go test` run; failing it fails CI. That gate is the
enforcement — keep it green.

## See also

- [Philosophy](philosophy.md) — the user-facing rationale these rules protect.
- [Testing and conformance](testing-and-conformance.md) — the layered test
  approach and what the gate checks.
- [Theme & tokens](theme-and-tokens.md) — the token vocabulary widget code
  paints with.
