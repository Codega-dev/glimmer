# Text units

Font sizes in glimmer are relative, on purpose: `1 rem` is body text, and
every type role is a multiple of it. A `FontSize` is not pixels — it is a
count of text units — and the paint layer converts it to a pixel em. This
page describes the chain.

## The chain: Rem → BaseFontSize → FontSize → painted em

1. Each `theme.TextStyle` carries a `Rem`: the role's size as a multiple of
   `Tokens.BaseFontSize` (18 by default; body = 1.0). When `Rem > 0` it is
   the source of truth.
2. The theme builder (`themes/normalize_type.go`) materializes
   `FontSize = round(BaseFontSize × Rem)` (and `LineHeight` from it) at
   build time. Roles with `Rem == 0` keep a directly-authored `FontSize`.
3. `theme.UIText` (`theme/uitext.go`, which `inputs.UITextAttr` delegates
   to) hands `ts.FontSize` straight into `render.TextAttr.FontSize` — no
   rescaling.
4. The render package's height-to-em conversion (`emForHeight` in
   `render/font.go`) maps that to a physical pixel em:

   `painted em = baseEmPx × FontSize / basicTextHeightLogical`

   where `basicTextHeightLogical` is the monospace reference line height
   measured once at init (16 with the bundled face) and never scaled, and
   `baseEmPx` is the 12 logical px base em (`baseEmLogicalPx`) times the
   current UI scale.

So at UI scale 1: Body (Rem 0.875, FontSize 16) paints a 12px em — which
unstyled text paints too, because unstyled text *is* Body (see below) — and
Title (Rem 1.125, FontSize 20) a 15px em.
The 18 → 12px default is intended — font sizes stay relative to the 18
base ("1 rem = body") rather than naming pixels.

## Text with no style

Text with no style is Body. The default UI face — everything that paints
through `render.DrawUIText`, `DrawUITextBold`, `DrawUITextStruck`,
`MeasureUITextWidth*`, `UITextCaretOffsets`, `FitUITextWithEllipsis`, and
the `UITextHeight` / `UITextBaseline` metrics, including every Label left at
`Typography` Inherit — is the active theme's Body role. The small face
(`DrawUITextSmall`, `MeasureUITextWidthSmall`, `UITextHeightSmall` /
`UITextBaselineSmall`: badges, chart axes, calendar week numbers, list
descriptions) is the Label role.

`theme.SetTheme` binds them: before its change hooks run it calls
`render.SetUITextSizes(Body FontSize, Label FontSize)` from the new theme's
tokens, so changing `BaseFontSize` moves every piece of UI text, styled or
not. A nil theme or an unpopulated role passes 0, which restores the
reference ems (12px body, 11px small) exactly. A `TextAttr` that sets no
`FontSize` resolves to the bound Body size too (`EnsureAttrDefaults`).

At the default `BaseFontSize` 18 the binding is invisible for body text:
Body is FontSize 16, the 12px reference em, pixel-identical to the unbound
face. The small face moves from the 11px reference to the Label role's
11.25px em (FontSize 15) — the same line height and ascent, slightly wider
advances.

FontSize units are unaffected. `emForHeight`, `BaseEm()`,
`basicTextHeightLogical`, the mono face and its `BasicText*` metrics, and
the scaled-text API (`emForScale`, `UILineHeightAtScale`,
`MeasureUITextScaled` — "scale × the reference em") all stay on the
reference em; `render.UIEm()` reports the bound default-face em. Widgets
outside `inputs` that paint a role-styled run themselves resolve it through
`theme.UIText` / `theme.UITextMetrics` (Inherit resolves to Body).

## The UI roles (at UI scale 1)

Painted ems are `12 × FontSize / 16`, rounded to one decimal:

| Role           | Rem    | FontSize | Painted em at scale 1 |
|----------------|--------|----------|-----------------------|
| Display Large  | 4.0    | 72       | 54px                  |
| Display Medium | 3.125  | 56       | 42px                  |
| Display Small  | 2.0    | 36       | 27px                  |
| Headline      | 1.5    | 27       | ≈20.2px               |
| Title         | 1.125  | 20       | ≈15px                 |
| Subtitle      | 1.0    | 18       | ≈13.5px               |
| Body          | 0.875  | 16       | ≈12px                 |
| Strong        | 0.875  | 16       | ≈12px                 |
| Label         | 0.8125 | 15       | ≈11.2px               |
| Caption       | 0.75   | 14       | ≈10.5px               |
| Button        | 0.875  | 16       | ≈12px                 |
| Overline      | 0.75   | 14       | ≈10.5px               |
| Placeholder   | 0.875  | 16       | ≈12px                 |

Display Large (weight 300) is a display page's hero heading and Display Medium
(weight 300) the section headings on a display page, both above Display Small.
Display Small (weight 500) is for big dashboard numbers — KPI figures and the
funnel/flow chart counts. Headline (weight 600) is for page titles and
headline values such as the date-time picker's headline, which steps down
through Title, Subtitle and Body when the headline does not fit its toolbar.
Dialog titles use Title. Strong (weight 700) is emphasised text at Body
size — totals and the strong part of a line. Display Small and Headline were
appended after Placeholder, and Strong after Headline, so every older role
keeps its persisted enum value. Display Large and Display Medium were
appended after Strong as values 12 and 13 (owner decision, 2026-12-17), which
likewise leaves every older value unchanged. Display Small was renamed from
Display on 2026-12-17: value 9 unchanged, and `UITextStyleDisplay` is kept as
a deprecated alias for now.

## What SetUIScale changes

`render.SetUIScale` changes the physical em actually rasterized (`baseEmPx`
and the glyph atlases built from it), so text paints at native resolution
on high-DPI displays. The sizes `SetUITextSizes` bound stay bound: their ems
re-derive at the new scale. It never touches `FontSize` values: the denominator
in `emForHeight` is the unscaled logical reference, so every role's em
grows with the scale while its `FontSize` stays put. Geometry tokens scale
separately (a themes rebuild reads `UIScale`), so callers that change the
scale at runtime must rebuild the active theme and relayout afterwards.

## The editor document scale

Editor document text (markdown and rich-text flavors) is not a UI role.
Its paragraph em is `documentBodyRatio` (1.25) × the Body role's em,
`render.UIEm()` (owner decision 2026-11-25): reading text sits one step
above glanceable chrome and follows `BaseFontSize` with it. The editor
applies it as a multiplier over the reference em: `editorDocScale` =
1.25 × `UIEm()` / `BaseEm()`, and a run paints at `BaseEm() × scale`.
Monospace flavors (Go, JSON, plain text, logs) paint at 1× the Body em
(`UIEm()` / `BaseEm()`), the chrome's own size.

| BaseFontSize | Body em | Paragraph em (1.25 × Body) | H1 em (2.0 ×) |
|--------------|---------|----------------------------|---------------|
| 16           | 10.5px  | 13.125px                   | 26.25px       |
| 18 (default) | 12px    | 15px                       | 30px          |
| 22           | 14.25px | 17.8125px                  | 35.625px      |

The word-processor styles are `EditorTextStyles` ratios to the Paragraph
role (`editorRoleRatio`: `Rem` over the Paragraph's `Rem`), so they move
with the paragraph and never with `BaseFontSize` on their own:

| Role      | Ratio to paragraph | Default face | Painted em at base 18, scale 1 |
|-----------|--------------------|--------------|--------------------------------|
| H1        | 2.0                | serif        | 30px                           |
| H2        | 1.75               | serif        | 26.25px                        |
| H3        | 1.5                | serif        | 22.5px                         |
| H4        | 1.25               | serif        | 18.75px                        |
| H5        | 1.125              | serif        | 16.875px                       |
| H6        | 1.0                | serif        | 15px                           |
| Paragraph | 1.0                | sans         | 15px                           |
| Code      | 0.875              | mono         | 13.125px                       |

Both ems in the ratio are physical, so the document's logical size does not
depend on the UI scale: at UI scale 2 a paragraph paints a 30px physical
(15px logical) em, beside chrome that doubled with it.

## What EmPx is for

`TextAttr.EmPx`, when > 0, sets the exact em size in pixels, bypassing the
`FontSize` → em conversion — which rounds `FontSize` to an `int` and so
cannot represent a fractional scale like the editor's 1.25 × Body document
scale. The editor sets it so paint and measurement use the identical em
and inline runs stay pixel-aligned. `FontSize` is the fallback (and
`EnsureAttrDefaults` fills an unset `FontSize` with the bound Body size, or
with `basicTextHeightLogical` — exactly the reference em — while nothing is
bound).

## Rescaling the whole type scale

Changing `BaseFontSize` rescales every `Rem`-authored role at once, since
each resolves to `round(BaseFontSize × Rem)`. Roles with `Rem == 0` keep
their directly-authored `FontSize` and do not follow the base.

## See also

- Theme & tokens — the token table these styles live in.
