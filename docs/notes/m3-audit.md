# Material 3 inspiration notes

**Reference:** https://m3.material.io/components — an **inspiration source**, not
a spec we must reproduce (see CLAUDE.md §5). Where M3 and MUI differ, we pick
whichever reads better for glimmer.
**Started:** 2026-06-04. Companion to [mui-audit.md](mui-audit.md) and
[mui-gap-report.md](mui-gap-report.md), which note where we draw on MUI; this
doc notes where we draw on **M3** (shape, sizing, state layers, color roles,
variants) and where glimmer intentionally diverges.

Legend: ✅ compliant · 🔧 fixed this pass · ⚠️ non-compliant (open) · 📝 missing
feature/field · ➕ missing variant · ❓ needs deeper per-widget review.

---

## 0. Token foundation — strong

`theme.Tokens` already encodes the M3 systems, so most compliance work is at
the per-widget level (does a widget *use* the right token), not the token
layer:

- **Color roles** ✅ — full M3 set: Primary/Secondary/Tertiary/Error + their
  Container/On pairs, Surface + SurfaceContainer{Lowest…Highest},
  SurfaceVariant, Outline/OutlineVariant, Inverse*, Scrim, Shadow.
- **Shape scale** ✅ (after this pass) — RadiusXS=4, **RadiusSm=8** (was a
  stale `4` fallback in build.go — 🔧 fixed to M3 Small=8; the real
  light/dark themes already set 8), RadiusMd=12, RadiusLg=16, RadiusXL=28,
  RadiusFull. Matches M3 None/XS/S/M/L/XL/Full.
- **State layers** ✅ — `display.StateHoverOpacity=0.08`,
  `StateFocusOpacity=0.10`, `StatePressedOpacity=0.10`,
  `DisabledContentOpacity=0.38`, `DisabledContainerOpacity=0.12` — exact M3.
- **Sizing** ✅ — IconSize{Sm16,Md20,Lg24,XL36}, ButtonH=40, ChipH=32/24,
  RowHeight{Dense36,Default40}, Slider 20/4, CellPadding=16, scrollbar 8.
- **Spacing** ✅ — XS/Sm/Md/Lg/XL/XXL scale on a 4dp grid.
- **Motion** ✅ — short/medium/long durations.
- **Typography** ✅ — M3/MUI variant set (display→label) on a 13px UI base.

**Token gaps (📝, not yet added):**
- No explicit **per-component shape tokens** (e.g. `ShapeButton`,
  `ShapeCard`). Today shape is chosen inline in the build.go style tables.
  Fine for now, but a `Shape*` alias layer would make per-component shape
  auditable in one place. Low priority.
- No **elevation token scale** (M3 levels 0–5 as dp). Elevation is passed as
  raw ints in the FAB/dialog style tables. Consider `Elevation0..5`.
- **IconButtonSize** is derived (`IconSize + 2·SpacingSm`); a named token
  would be clearer but isn't required.

---

## 1. Fixed this pass (🔧)

| Component | Was | Now (M3) | Where |
|---|---|---|---|
| **Common buttons** (Filled, Tonal, Outlined, Elevated, Text) | `RadiusXS` (4dp) | **`RadiusFull`** (pill) — M3 common-button shape is Full | [themes/build.go](../glimmer/themes/build.go) button factory (`btnRadius`) |
| **IconButton** | full-bounds state layer → pill when row-stretched; 20dp icon | centred **circle** state layer; **24dp** icon in **40dp** container | [inputs/button_icon.go](../glimmer/inputs/button_icon.go) |
| **RadiusSm fallback** | 4 | **8** (M3 Small) | [themes/build.go](../glimmer/themes/build.go) |
| **IconButton Tonal variant** | missing | added `IconButtonTonal` (SecondaryContainer circle, OnSecondaryContainer icon) — M3 lists 4 icon-button variants | [theme/theme.go](../glimmer/theme/theme.go) + [themes/build.go](../glimmer/themes/build.go) |

> Garnish exposes IconButton's `Variant` enum via generated widgetschema —
> run `go generate ./app/widgetschema/...` in garnish to surface Tonal in the
> inspector dropdown.

> Tab-strip buttons (`tabBtn`) intentionally stay rectangular — they are a
> tab indicator surface, not a common button.

**Second pass (2026-06-04, cont.):**

| Component | Was | Now (M3) | Where |
|---|---|---|---|
| **Chip** | pill (`height/2`, hardcoded) + pill-curve icon padding | **Small 8dp** (`tok.RadiusSm`) + flat padding; removed dead `edgeGap`/`curveInset` | [inputs/chip.go](../glimmer/inputs/chip.go) |
| **Filled text field** | 4dp all corners | **4dp top corners only** (square bottom for the underline) via per-corner `BorderRadiusTL/TR` | [themes/build.go](../glimmer/themes/build.go) `filledField` |
| **Extended FAB** | `RadiusFull` (pill) | **`RadiusLg` (16dp)** — M3 extended-FAB shape = Large | [inputs/fab.go](../glimmer/inputs/fab.go) |

Verified visually: chip is an 8dp rounded rect; filled field rounds only the
top; extended FAB has 16dp corners. Outlined text field (4dp all corners) and
FAB sizes (small 12 / regular 16 / large 28) were already compliant.

**Third pass (2026-06-04, inputs/containers M3 sweep):**

| Component | Was | Now (M3) | Where |
|---|---|---|---|
| **Switch** | MUI-styled (34×14 track, 20dp thumb, no outline) | **M3**: 52×32 track, handle 16dp → 24dp (grows + travels), **outlined off-state** (SurfaceContainerHighest fill + Outline stroke), Primary on-state, optional thumb `Icon` | [inputs/switch.go](../glimmer/inputs/switch.go) (full rewrite) |
| **Navigation drawer (modal)** | square | **16dp trailing corners** (anchor-dependent, Temporary variant only); modal divider removed (M3 modal floats on a scrim) | [containers/drawer.go](../glimmer/containers/drawer.go) |
| **Slider** | — | verified M3-compliant (Primary active track + handle, Primary/OnPrimary value label); no change needed | [inputs/slider.go](../glimmer/inputs/slider.go) |

Verified visually: switch off = outlined track + small dim handle; on =
Primary track + grown white handle; disabled dims correctly. Slider minor
polish (active-vs-inactive tick colour split; inactive-track tone
SecondaryContainer vs SurfaceContainerHighest) noted but left — both
defensible, low payoff.

**Token-hygiene decision (step "elevation + shape aliases"):** *not added.*
On inspection the elevation values in build.go are already **semantic M3
levels** (FAB resting=3, menu=2, card=1…) and shape already uses the
`RadiusXS…Full` semantic scale inline. Adding `Elevation0..5` / `ShapeButton`
token *aliases* would be pure indirection with no behaviour change — exactly
the speculative-knob abstraction CLAUDE.md §4 (YAGNI) warns against. The M3
level→dp interpretation lives in `render.DrawElevationShadowRounded`; values
spot-checked against M3 and are correct.

---

## 2. Shape compliance — by component

From the build.go style tables (M3 spec in parens):

| Component | M3 shape | glimmer | Status |
|---|---|---|---|
| Common buttons | Full (pill) | RadiusFull | ✅ 🔧 |
| Icon button | Full (circle) | RadiusFull | ✅ |
| FAB sizes (small/regular/large) | 12 / 16 / 28 | RadiusMd/Lg/XL | ✅ |
| Extended FAB | Large 16 | RadiusLg | ✅ 🔧 |
| Chip (assist/filter/input/suggestion) | Small 8dp | RadiusSm 8dp | ✅ 🔧 |
| Card | Medium 12 | RadiusMd | ✅ |
| Dialog | ExtraLarge 28 | DialogBorderRadius=RadiusXL | ✅ |
| Menu / dropdown | ExtraSmall 4 | RadiusXS | ✅ |
| Snackbar | ExtraSmall 4 | RadiusXS | ✅ |
| Tooltip (plain) | ExtraSmall 4 | RadiusXS | ✅ |
| Tooltip (rich) | Medium 12 | RadiusMd | ✅ |
| Text field (outlined) | ExtraSmall 4 (all corners) | RadiusXS all | ✅ |
| Text field (filled) | ExtraSmall 4 **top corners only** | RadiusXS top-only | ✅ 🔧 |
| Navigation drawer (modal) | Large 16 (trailing corners) | RadiusLg trailing (Temporary only) | ✅ 🔧 |
| Switch / Slider handles | Full | RadiusFull | ✅ |
| Bottom sheet | ExtraLarge 28 (top corners) | RadiusXL top | ✅ (added recently) |

**Top open shape item:** Chip → 8dp (currently pill). Not a one-liner:
[inputs/chip.go](../glimmer/inputs/chip.go) `Draw` hardcodes
`radius := d.height / 2` (a pill) and **ignores** `theme.ChipStyles.
BorderRadius`, and its leading-icon padding (`edgeGap`/`curveInset`) is
derived from that pill curve. A proper fix reads the token AND reworks the
curve-aware padding for an 8dp corner. (Magic-geometry / no-leaky-token
violation — see next note.)

**Cross-cutting finding — hardcoded `height/2` radii.** Several widgets pin
their corner radius to `height/2` in code instead of reading a shape token
(Chip is the clearest). That's both a CLAUDE.md "no magic geometry"
violation and what blocks theme-driven shape compliance. Audit `grep -rn
"height/2\|/ 2" glimmer/*/` for `BorderRadius` sites and route them through
`Tokens.Radius*`. Medium effort, improves auditability.

---

## 3. Variants — present vs M3

Glimmer already carries the M3 variant sets for the core components:

- **Button** ✅ all 5: Filled, Tonal (filled-tonal), Outlined, Elevated, Text.
- **IconButton** ✅ 🔧 all 4: Standard, Filled, Tonal (added this pass),
  Outlined.
- **FAB** ✅ Surface/Primary/Secondary/Tertiary container roles; sizes
  small/regular/large + Extended.
- **Card** ✅ Elevated/Filled/Outlined.
- **Chip** — has variants (filled/outlined). ❓ verify all four M3 chip
  *types* (assist/filter/input/suggestion) are expressible (selected state,
  leading/trailing icon, delete).
- **Switch** ✅ 🔧 — rewritten to M3 (52×32 track, 16→24dp growing handle,
  outlined off-state, Primary on-state, optional thumb `Icon`).
- **Snackbar** ✅ — already uses InverseSurface / InverseOnSurface /
  InversePrimary (M3 inverse-surface snackbar). Verified.
- **TabView** ✅ 🔧 — added the M3 **Emphasis** axis (TabSecondary, default,
  full-width indicator; TabPrimary, label-width indicator with rounded top
  corners), exposed in the catalog. Icon-above-label for primary is a
  remaining refinement (§7).
- **Progress** ✅ — fully-rounded track (M3 linear progress shape).
- **Badge** ✅ — dot + count pill (M3 small/large badge).
- **AppBar** ⚠️ — defaults to Primary fill; M3 top app bar is Surface. A
  default/product call (§7), not auto-flipped.
- **Alert / Avatar / Divider / Skeleton / Tooltip / Pagination** — each has
  a Variant enum; ❓ not yet deeply diffed against M3.

---

## 4. Missing components (➕ — M3 has, glimmer lacks; **not implemented**)

Carried from [mui-gap-report.md](mui-gap-report.md) plus M3-specific:

- **NavigationBar** (M3 bottom nav is `BottomNavigation` — present ✅).
- **NavigationRail** — present ✅ (added recently).
- **Segmented button** (M3) — partially covered by ToggleButtonGroup; not a
  true M3 segmented button (connected, check icons).
- **Search bar / Search view** (M3) — none.
- **Bottom app bar** (M3) — AppBar is top-only.
- **Date/Time pickers** — present (datetime package) ✅; diff vs M3 pending.
- **Carousel** (M3 Expressive) — none.
- **Loading indicator** (M3 Expressive) — CircularProgress/ProgressBar
  present; not the new M3E animated indicator.
- MUI-only (no M3 equivalent, low priority): Breadcrumbs, Transfer List,
  Popover, AvatarGroup, Timeline, Masonry, Stack/Box.

---

## 5. Missing features/fields (📝 — from mui-gap-report, M3-relevant)

- **TextInput / TextField**: autoFocus, autoComplete, density `margin`.
- **Autocomplete**: multiple, loading, filterSelectedOptions,
  disableClearable, groupBy.
- **Slider**: valueLabelFormat, size density.
- **Snackbar**: action slot styling vs M3 (inverse surface), supporting text.
- **Tabs**: M3 primary vs secondary tab styles, scrollable affordances.

---

## 6. Per-package status (depth of this pass)

| Package | Files | Audited | Notes |
|---|---|---|---|
| inputs | 34 | core (button, iconbutton, chip, slider) | button shape 🔧; chip shape ⚠️; rest ❓ |
| display | 21 | tokens/state layers | alert/snackbar/badge/avatar shapes use scale ✅; deep diff ❓ |
| containers | 17 | card, drawer, bottomsheet, tabs | card ✅; tab shape ✅; rest ❓ |
| dialogs | 3 | shape | 28dp ✅ |
| menus | 3 | shape | 4dp ✅ |
| lists | 15 | row height, cell padding | tokens ✅; selection state-layer ❓ |
| datetime | 21 | tokens present | full M3 picker diff pending |
| dock / editors / graphs / uml / charts | 70 | — | app-specific surfaces; light M3 exposure |

Editors/graphs/uml/dock are largely app-specific canvases (not catalog M3
components); they should still pull color/spacing from tokens (enforced by
the conformance test) but don't map 1:1 to an M3 component.

---

## 7. Prioritized follow-ups (remaining)

1. **Tabs: icon-above-label for primary** (➕) — M3 primary tabs can stack an
   icon above the label (secondary keeps icon+label inline). The
   indicator-style axis is done (`Emphasis` Primary/Secondary); the
   icon-above layout is the remaining refinement.
2. **AppBar default** — M3 top app bars are **Surface**, not Primary; glimmer
   defaults `AppBarPrimary`. A product/default call (some apps want a coloured
   bar) — flip the default to `AppBarSurface` or leave + document. Not
   auto-changed.
3. **Slider minor polish** — active-vs-inactive tick colour split;
   inactive-track tone. Low payoff.
4. **Datetime** full M3 picker diff (21 files, untouched).
5. Missing components / fields in §4–§5 (M3 search bar, true segmented
   button, bottom app bar) — *build*, not theme.

**Note on a "conformance guardrail" for shape/elevation:** evaluated, *not
viable* as a static check — legitimate pills (slider/switch/avatar/badge)
correctly use `height/2`, indistinguishable statically from a mistaken pill,
and elevation ints live in the conformance-exempt `themes` package.

**Done across the M3 sweep:** buttons→pill, icon button circle+sizing+Tonal
variant, RadiusSm=8, chip→8dp (+dead-code cleanup), filled field top-only
corners, extended FAB→16dp, **Switch full M3 rewrite**, **drawer modal
trailing corners**, Slider verified. Elevation/shape token-alias layers
evaluated and **declined (YAGNI)** — values are already semantic M3 scales.
