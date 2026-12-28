# Theme & tokens

Every color and dimension a glimmer widget paints with comes from a **design
token** — a named value in a central table — never from a literal baked into the
widget. A button doesn't know it's purple; it knows it fills with `Primary` and
labels with `OnPrimary`. Change what `Primary` resolves to and every widget that
references it follows. That indirection is what makes a glimmer app themeable
*globally* without touching widget code.

## What a token is

A token is one entry in `Tokens` — a flat struct of design primitives. There
are two kinds: **color tokens** (`color.RGBA` fields like `Primary`, `Surface`,
`Outline`) and **dimension tokens** (mostly `int` fields like `SpacingBase`,
`CalendarCellSize`, `MotionDurationShort`, plus a few `float64` ratios like
`DialogBackdropOpacity`). A theme is built from one `Tokens` recipe; widgets read
primitives from it rather than inlining their own.

The vocabulary takes its cues from Material 3 and MUI — the role names, the
surface ladder, the icon-size steps — but the values are glimmer's own and yours
to change.

## The token vocabulary

These are the categories you'll find in `Tokens`. The generated companion file
theme/tokens_gen.go lists each one as a color or dimension constant.

**Color roles** — every color field on `Tokens`, in struct order:

- `Primary`, `OnPrimary` — the sole brand fill and the text drawn on it.
  There is no tonal container role for the brand: neutral chrome (selected
  rows, chips, cards) uses a surface state layer instead. The interaction
  states derive once (see below) — read the slots, never re-derive.
- `LinkText`, `LinkHover` — the inline-link role, derived from `Primary` by
  convention.
- `Error`, `OnError`, `ErrorContainer`, `OnErrorContainer` — the saturated
  error fill, its text, and the soft tonal pair a standard banner paints.
- `SurfaceDim`, `OnSurface` — the dimmest surface, the ground every canvas
  and page paints behind content (Material 3 `surfaceDim`), and the text
  drawn on surfaces.
- `SurfaceVariant`, `OnSurfaceVariant` — the muted surface and its text.
- `SurfaceLow`, `Surface`, `SurfaceHigh`, `SurfaceHighest` — the elevation
  ladder, progressively lifted fills for stacked panels.
- `Outline`, `OutlineVariant` — hairlines and field rings.
- `InversePrimary`, `InverseSurface`, `InverseOnSurface` — the
  contrast-flipped trio for dark chips on light surfaces and vice versa.
- `Scrim`, `Shadow` — the modal backdrop tint and the shadow color.
- `Warning`, `OnWarning`, `WarningContainer`, `OnWarningContainer` — the
  amber severity and its soft pair.
- `Success`, `OnSuccess`, `SuccessContainer`, `OnSuccessContainer` — the
  green severity and its soft pair.
- `Info`, `OnInfo`, `InfoContainer`, `OnInfoContainer` — the informational
  severity and its soft pair.
- `Categorical` — the ten-slot categorical palette (chart series, label
  tags, avatars). It is an array, not ten colour roles, so its slots are not
  colour tokens: see Categorical palette below.

**The surface ladder and Material 3.** glimmer's five surface tones are
ordered by lightness in both themes (higher = lighter, see `elevation.md`):
M3's dim → bright axis, not its emphasis-ordered `surfaceContainer*` ladder,
which darkens as it rises in light. So only the ground takes an M3 name:

| glimmer | light | dark | M3 |
|---|---|---|---|
| `SurfaceDim` (ground) | `#ded8e0` | `#141218` | `surfaceDim` |
| `SurfaceLow` | `#e6e0e8` | `#1c1a20` | between dim and surface |
| `Surface` | `#eee8f0` | `#242228` | the resting content surface |
| `SurfaceHigh` | `#f6f0f8` | `#2c2a30` | |
| `SurfaceHighest` | `#fef8ff` | `#343238` | `surfaceBright` in light |

`SurfaceDim` was `SurfaceContainer` before 2026-11; the old name is retired.
Readers of persisted data map it through `theme.LegacyColorToken`; nothing
else accepts it, and a zero `SurfaceDim` derives from `Surface` (one ladder
step of 16 below), so a token set saved under the old name still paints an
opaque ground.

**Dimensions:**

- **Spacing** — `SpacingBase` is the one grid unit (4 by default) and the
  *sole spacing token*: every spacing value resolves at draw time through
  `Space`, which takes a multiple — Space(3) is three grid units. The
  multiples are named constants in the `theme` package, not tokens. The
  *role-based* ones — the `InsetUnit*` and `GapUnit*` consts plus
  `ScreenMarginUnits` — name the job a pad or gap does, so the same job is
  written the same way in every widget; the table below is the authoritative
  list. The *component-sizing* ones — `IconUnitSm`/`IconUnitMd`/
  `IconUnitLg`/`IconUnitXL` for the 16 / 20 / 24 / 40 dp icon steps,
  `RowUnitDefault` and `RowUnitDense` for the 40 / 28 dp row steps,
  `IndentUnitDefault` for the 16 dp tree indent step, `ScrollbarUnits` for
  the 8 dp scrollbar gutter, `ScrollStepUnits` for the 32 dp wheel-notch
  step, `IconLabelGapUnits` for the 16 dp leading-icon gap — name sizes,
  not gaps. A widget with a per-instance setting keeps its own field and
  defaults it to the name (as `Tree.CellPad` does); a widget that needs a
  bespoke multiple passes its own number to `Space` instead of adding a
  token. `theme.SpaceUnitNames` is the machine-readable table that garnish's
  designer reads and writes (`space:<Name>`), so every exported grid-unit
  constant must be listed there.
- **Radii** — corners are a semantic shape role, not per-widget radii. The
  RadiusXS through RadiusFull consts (2, 4, 8, 12, 16, and 999 for a pill)
  back the roles, resolved per widget by `ShapeRadius` from the widget's own
  size; a widget pins its family through its shape setter and stores it in
  the `Shape` token when it follows the app-wide default. Never hardcode a
  corner radius at a call site.
- **Scrollbars** — colours come from `Theme.ScrollbarColors`; the thumb's
  corner shape follows the theme's global shape role through
  `theme.ScrollbarThumbRadius(w, h)`. Every scrollbar thumb (Container and
  Tree scrolling, dropdowns, multi-line text inputs, dialogs, the editor, the
  file explorer) reads these two resolvers, so none keeps its own radius.
  Tracks and gutters stay rectangles.
- **Motion** — `MotionDurationShort`, `MotionDurationMedium`,
  `MotionDurationLong`, expressed in frames at 60fps (6, 15 and 30 for the
  100 / 250 / 500 ms steps). Temporal, not spatial, so these stay tokens.
- **Specialized tokens** — each consumed by exactly one widget family and
  defaulted by the theme builder: `ChatBubbleMaxWidthPct` and
  `ChatInputMaxRows` for chat; `CalendarCellSize`, `CalendarCellGap`,
  `CalendarHeaderHeight` and `CalendarMonthGap` for calendars;
  `ClockFaceSize`, `ClockHandWidth` and `ClockHubRadius` for the analog
  clock; `DigitalClockRowHeight`, `DigitalClockMinWidth` and
  `DigitalClockSectionWidth` for the digital clock;
  `PickerToolbarHeight`, `PickerActionsHeight` and
  `PickerSurfaceMaxHeight` for composite pickers (the picker headline reads
  the Headline text role, not a token);
  `DialogBackdropOpacity` for the modal scrim; `SkeletonOpacityMin` and
  `SkeletonOpacityMax` for placeholder shimmer; `TooltipMaxWidth`,
  `TooltipRichMaxWidth`, `TooltipArrowSize`, `TooltipAnchorGap` and
  `TooltipLeaveDelay` for tooltips; `UndoCoalesceWindow` for the typing-run
  coalescing window.

## Spacing scale

The role-based spacing constants in `theme/theme.go`, in `SpacingBase` grid
units; px at the default `SpacingBase` of 4:

| name | units | px at base 4 | job | example widgets |
|---|---|---|---|---|
| `InsetUnitSm` | 2 | 8 | compact surfaces: popover and filter forms, menus, kanban lanes, pills, plain tooltip, chip content pad, toolbar outer pad | the chat composer, filter bar, kanban lanes, chips, the toolbar's outer pad |
| `InsetUnitMd` | 3 | 12 | panels, mid cards, field vertical padding, table cell padding | the Tree cell row pad (via `Tree.CellPad`), discussion rows, dock groups |
| `InsetUnitLg` | 4 | 16 | default container padding: Container/Card, Notice, rich tooltip horizontal, field horizontal padding, accordion header horizontal | Container, Notice, the rich tooltip, text fields, accordion headers |
| `InsetUnitXL` | 6 | 24 | dialog padding | the Dialog (title, edges and body) |
| `GapUnitTight` | 1 | 4 | dense stacks and inline items: chat messages and cards, notification stack, kanban tiles, inline chips, toolbar item gap, accordion panels, compact timeline | the chat transcript and attachment cards, the notification stack, toolbar items, kanban lanes, card slots |
| `GapUnitDefault` | 2 | 8 | standard stack, form fields, action buttons (dialog action gap), card slots, kanban lanes, default timeline | the dialog action row, form fields, kanban lanes, the default timeline, card slots |
| `GapUnitLoose` | 3 | 12 | thread and column breathing room: discussion timeline, filter panel columns | the discussion thread, the filter bar's columns |
| `ScreenMarginUnits` | 4 | 16 | minimum distance from the screen edge | the Dialog's screen-edge margin, toasts, the UML FAB/panel corner margin |

Pick the name for the job, not for the number: a 4px gap between toolbar items
is `GapUnitTight`, but a 4px inset has no role and stays `Space(1)`. A plain
unit count is only for geometry private to the widget (a size, an offset that
belongs to one drawing). Go code writes `tok.Space(theme.InsetUnitSm)` (or
`theme.Active().Tokens.Space(theme.InsetUnitSm)` in a `.glimmer.go` file).
`SpacingBase` stays the single spacing lever: changing it retunes the whole
scale, and no role is an editable token.

### Deliberate exceptions

Some fixed values must not scale with the theme: hairline and divider offsets,
half-pixel stroke alignment, optical nudges, hit slop and drag thresholds,
dash and dot patterns, print margins, sizes that are not spacing (a glyph
box, a scrollbar width), and anything a code comment or commit message says
must not scale. A site in one of those categories is kept as a documented
exception, marked one of two ways: a named constant in the widget with a
comment saying it is deliberately fixed and why, or
`// conformance:ignore custom-spacing <reason>` at the line. Everything else
is converted to the role name or a `Space` multiple.

**Typography** lives on the token set too, as named `TextStyle` sets:
`UITextStyles` (interface chrome: Title, Subtitle, Body, Strong, Label,
Caption, Button, …) and `EditorTextStyles` (document content: H1–H6,
Paragraph, Code). Every UI text reads one of these theme styles, never a
literal size or weight. One `BaseFontSize` token is 1 rem and each style's
`Rem` multiplies it. The `Code` role is the one look of code, inline and in
blocks. The roles, the code geometry and the editor's block treatments and
inline marks are in [Typography](typography.md).

No other sizing token exists. There is no SpacingXS … SpacingXXL ladder, no
compact-spacing token, no IconSizeMd, no RowHeightDense, no ScrollbarWidth, no
CellPadding, no ButtonH, no ChipH, and no Accent / Border / Disabled token:
component sizing is always a `Space` multiple owned by the widget, and
disabled / border treatments are derived overlays (see below), not seeds.

## Reading the active theme

There is one active theme at a time. Read it through `Active`, and reach the
tokens through its `Tokens` field:

```go
tk := theme.Active().Tokens
fill := tk.Primary
radius := tk.Space(4)
```

Widgets resolve tokens at draw time, so a theme swap is picked up on the next
paint.

## Where the values come from

A theme is assembled by the themes package. themes.Build takes a `Tokens`
recipe and fills in everything that follows from it — unset fields are derived
from the ones you did set (aliases, surface-lift steps, the rem-scaled type
sizes), so a minimal recipe still produces a complete, coherent theme. The
shipped light, dark, and MUI themes are built this way in themes/build.go.

theme/tokens_gen.go is generated (go generate on the theme package)
from the `Tokens` struct — it is the machine-readable index of token names,
not a place to edit values. The values live in the builder, and a drift test
fails if the generated index ever disagrees with the struct.

## Overriding the theme

Because widgets only ever read tokens, you retheme by changing what the tokens
hold — three levels of reach:

- **Tweak a value.** Build a theme from a `Tokens` recipe with a different
  `Primary` (or grid unit, or base font size) and every widget that
  references it updates.
- **Swap the whole theme.** Call `SetTheme` to replace the active theme;
  every live `SubscribeThemeChange` subscription fires so widgets re-resolve
  and repaint. A widget subscribes from its constructor and cancels through
  its unmount hook, so the registration never outlives the widget.
- **Restyle one widget without touching tokens.** Register a custom
  *variant* — see Variants & styles.

The default theme is a starting point. Nothing in widget code pins a color or
a dimension behind your back, so the token table is the one place you edit to
move the whole app.

## Interaction states

Hover, focus, pressed, dragged, selected, and disabled are not per-widget
colour choices. They are derivations of the resting fill, computed one way
in the render package's state-layer helpers — so two widgets in the same state
match exactly, and a theme change carries every state with it.

**State layers** are a semi-transparent overlay of the content color over the
surface, blended with `ApplyStateLayer`. The opacities are fixed — the M3 set,
referenced by named constant, never by literal (the state-layer-opacity
conformance rule rejects bare numbers). Hover reads 0.08, focus 0.10, pressed
0.10, dragged 0.16; selection overlays the on-color at 0.12 on surface-based
rows, while solid fills use the derived selected fill instead. Disabled
content drops to 38 percent emphasis and the disabled container to 12 percent.

**Fill derivation** shifts the resting fill toward or away from contrast, so
one rule stays visible on saturated fills and near-white surfaces alike
(`HoverColor`, `PressedColor`, and the disabled pair). Hover shifts toward
contrast; pressed shifts the opposite way, so pressed reads distinctly from
hover. Selection shifts the hover direction but further — a persistent cue
that must read distinctly from resting, hover, and pressed all at once.
Disabled desaturates toward gray and fades slightly; content drops to 38
percent emphasis.

**Selection** is persistent, which is what separates it from hover: it must
survive the pointer leaving. A selected row keeps its text and icon colors —
the fill changes, never the glyphs — and the fill spans the row with square
corners, a leading Primary bar marking the selected row, and both clipped to
the rounded shape of the surface the rows sit on. Selection must clear two
comparisons, not one: legible against its own resting state *and* against
the hover preview, so a user can tell "chosen" from "pointed at".

**Disabled** means inert: no focus ring, no hover or pressed response,
content at 38 percent — deemphasized but still distinguishable from enabled,
never invisible. A control that looks enabled but ignores input is the failure;
a control that vanishes is the overcorrection.

One state, one treatment, everywhere: the same state on two widgets in one
surface uses the same derivation. Two focus treatments in one widget — or
two selection fills in one list — is a defect even when each treatment alone
looks fine. The full statement of this lives in Cross-widget consistency.

## Derived-once slots: read, don't recompute

Some colours aren't tokens — they're computed once by the theme builder from
the seed and stored on the built `Theme`:

- `PrimaryStates` (`Hover`, `Selected`) — the brand role's interaction
  colours, via the state-layer rules above. Selected rows, checked toggles,
  the nav pill, and graph selection rings all read `Selected`.
- The ten categorical palette tones (`Strong`, `Soft`, `Ink` per slot) —
  read through `Theme.CategoricalTone(slot)`; see Categorical palette below.

The rule: if the builder already derived it, read the slot. Re-deriving
locally — a hand-rolled alpha mix, a second `ApplyStateLayer` call, or
reaching past the slot for the raw seed — silently forks the palette the
next time the seed changes: two "selected" surfaces that agreed on Monday
disagree after a Tuesday retheme. The designer UI edits only the seed
token, never these slots.

## Contrast

Emphasis is a ratio, not a shade. Body text holds WCAG AA 4.5:1 against its
background; large text and UI components — icons, controls, focus and
selection fills — hold 3:1. The text-contrast pagecheck enforces the 4.5:1
floor mechanically on opaque labels (background threaded down the tree from
`Surface`; semi-transparent fills are out of scope), while the contrast
audit lens judges the rest, including disabled states — exempt from the
ratio, but they must stay distinguishable from enabled — and overlays that
muddy their content. Reach for a stronger `OnSurface` token or shift the
surface; never fake emphasis with a raw color, which the raw-color rule
rejects anyway.

An inline link is underlined, so it does not depend on its colour. A theme that
sets `EditorStyles.LinkUnderlineOnHover` gives that up for a page of quieter
text: the underline shows only under the pointer. Its `LinkText` then has to
hold 3:1 against `OnSurface` as well, because colour is all that marks a link at
rest, and on a touch screen all there ever is.

## Contrast by construction

The built theme meets those ratios by construction rather than by review:
the themes normaliser derives every role and soft pair so it passes, and
the contrast helpers live in `render` (`render/contrast.go`) so the rules
and their tests share one implementation. The targets are named constants —
`render.TextContrastMin` (4.5:1, text on its fill), `render.MarkContrastMin`
(3:1, non-text marks) — never literals.

**The ink rule.** Every role pair — `Primary`/`OnPrimary`, `Error`,
`Warning`, `Success`, `Info`, and `InverseSurface`/`InverseOnSurface` — is
built one way:

1. An authored ink wins: a theme that sets `OnWarning` keeps it.
2. A zero ink derives as whichever of the light ink (white) and the dark ink
   (near-black) has the higher contrast ratio on the fill
   (`render.BestInk`; a tie takes the dark ink). The choice is by WCAG ratio,
   not by luma, which is why the light theme's bright amber `Warning` gets
   dark ink.
3. The fill then moves — its HSL lightness only, hue and saturation kept
   (`render.EnsureContrast`) — until the pair reaches 4.5:1. The authored
   ink wins; the fill moves.

**One list of pairs.** `themes.ContrastPairs(t)` lists every fill / on-colour
pair of a built theme with its minimum: the six role pairs, the four soft
status pairs, and the surface pairs (`OnSurface` on each surface tone,
`OnSurfaceVariant` and `OnSurface` on `SurfaceVariant`). The normaliser's
final pass, the contrast tests and the garnish theme editor all read this
one list, so a pair added there is checked everywhere. Surface pairs are
report-only: the surface ladder is never nudged, so a surface below its
minimum is a theme bug the test fails on.

**Soft containers over the page.** A zero `ErrorContainer`,
`WarningContainer`, `SuccessContainer` or `InfoContainer` is its accent mixed
over the page (`Surface`) at `render.SoftToneWeight` (22%), with the weight
raised one percent at a time (to at most half) until the fill separates from
the page by `render.SoftToneMinContrast` (1.20:1) — `render.SoftOver`. A
soft fill is mixed over the page it sits on, never over a fixed white or
black, so it stays visible on both grounds.

**On*Container reads everywhere.** A zero `OnErrorContainer`,
`OnWarningContainer`, `OnSuccessContainer` or `OnInfoContainer` is its
accent moved toward `OnSurface` (`render.TowardContrast`, one percent at a
time) until it reads 4.5:1 on its own container *and* on every surface tone
(`SurfaceDim`, `SurfaceLow`, `Surface`, `SurfaceHigh`,
`SurfaceHighest`), so the same shade works on a soft banner and on the
transparent outlined forms that show the page through. Status colours used
as text or borders use the On*Container shade. The saturated `Error`,
`Warning`, `Success` and `Info` fills are for filled surfaces, where their
own On* ink is drawn on them.

## Categorical palette

`Tokens.Categorical` is the theme's categorical palette: ten hues in slot
order, shared by chart series, label tags and avatars. Categorical colours
come from `Theme.CategoricalTone(slot)` (the Strong, Soft and Ink tones),
never from a raw colour and never by indexing `Categorical`. The slots, the
tone derivation, the built ratios and the colour-vision checks are in
[Categorical palette](categorical-palette.md).

## See also

- Variants & styles — per-widget style tables and named, token-derived
  variants.
- Shape & density — semantic corner roles and the size scale.
- Cross-widget consistency — the one-system contract these states are
  judged against.
- Semi-flat elevation — how the surface ladder and `Shadow` express depth.
- Rendering — the drawing layer the tokens ultimately feed.
- Text units — `Rem × BaseFontSize → FontSize` → painted em, the intended
  16 → 12px mapping, and the UI role table.
