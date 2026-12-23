# MUI / Material 3 inspiration notes

**Date:** 2026-05-15 (last refresh). Notes where glimmer diverges from the
Material 3 / MUI references at https://mui.com/material-ui/all-components/ — we
look to them for inspiration (variants, styling), not as a spec to match. Each
finding has a file:line reference. Items marked ✅ are addressed; the rest are
candidate ideas, not required work.

The full doctrine lives in `CLAUDE.md` Section 5 — this document is the
inventory; CLAUDE.md is the rule.

## Working pipeline

`cmd/widget-shots` renders every MUI-aligned widget to a PNG under
`docs/shots/` using ebiten's offscreen surface, with the active theme set
to `themes.Light()` so the output reads against MUI's docs colour scheme.
Re-run after any visual change:

```sh
go run ./cmd/widget-shots
```

Then drop the PNG side-by-side with the corresponding MUI docs page (e.g.
https://mui.com/material-ui/react-switch/) and log any deltas in
§ "Visual fidelity log" below.

## 0. Sprint 2026-05-15: MUI parity sweep

Added 13 widgets glimmer was missing (now in the catalog, exposed in the
inspector, registered for both Light and Dark themes):

| Widget | File | MUI counterpart |
|---|---|---|
| Switch | [inputs/switch.go](../glimmer/inputs/switch.go) | https://mui.com/material-ui/react-switch/ |
| Chip | [inputs/chip.go](../glimmer/inputs/chip.go) | https://mui.com/material-ui/react-chip/ |
| Avatar | [display/avatar.go](../glimmer/display/avatar.go) | https://mui.com/material-ui/react-avatar/ |
| Alert | [display/alert.go](../glimmer/display/alert.go) | https://mui.com/material-ui/react-alert/ |
| Rating | [inputs/rating.go](../glimmer/inputs/rating.go) | https://mui.com/material-ui/react-rating/ |
| ToggleButtonGroup | [inputs/togglebutton.go](../glimmer/inputs/togglebutton.go) | https://mui.com/material-ui/react-toggle-button/ |
| Snackbar | [display/snackbar.go](../glimmer/display/snackbar.go) | https://mui.com/material-ui/react-snackbar/ |
| Stepper | [display/stepper.go](../glimmer/display/stepper.go) | https://mui.com/material-ui/react-stepper/ |
| Pagination | [inputs/pagination.go](../glimmer/inputs/pagination.go) | https://mui.com/material-ui/react-pagination/ |
| Backdrop | [display/backdrop.go](../glimmer/display/backdrop.go) | https://mui.com/material-ui/react-backdrop/ |
| Skeleton | [display/skeleton.go](../glimmer/display/skeleton.go) | https://mui.com/material-ui/react-skeleton/ |
| BottomNavigation | [containers/bottomnavigation.go](../glimmer/containers/bottomnavigation.go) | https://mui.com/material-ui/react-bottom-navigation/ |
| Drawer | [containers/drawer.go](../glimmer/containers/drawer.go) | https://mui.com/material-ui/react-drawer/ |

Side-by-side PNGs live under [docs/shots/](shots/).

### Visual deltas already addressed (this sprint)

- ✅ Switch off-state had invisible track (SurfaceContainerHighest ≈ Surface).
  Fixed in [inputs/switch.go](../glimmer/inputs/switch.go) — off-track now
  reads `Outline`, off-thumb reads `OnSurfaceVariant`; on-state thumb crosses
  to the on-content (e.g. OnPrimary) tone so it pops against the filled
  track. Theme override field [themes/build.go SwitchStyles] zeroed so the
  widget defaults take effect.
- ✅ Stepper completed step rendered Unicode "✓" — falls back to tofu in the
  UI font. Switched to the Material `check` icon via `theme.Active().Icons`
  ([display/stepper.go](../glimmer/display/stepper.go) `drawCircle`).
- ✅ Stepper horizontal connectors didn't span the gap between circles —
  fixed equal-column layout in `Draw`; inline-label mode starts the
  connector after the label end, alt-label mode starts after the circle.
  Connector colour now reflects completion (Primary up to ActiveStep,
  OutlineVariant beyond).
- ✅ Stepper vertical connector was 4px tall — bumped `stepRowH` 32→48 so
  the connector visibly bridges the rows.
- ✅ Rating empty stars invisible — glimmer's material set only ships
  `star` (no `star_border`). Empty positions now render the same glyph at
  35% opacity on the OnSurfaceVariant tone ([inputs/rating.go](../glimmer/inputs/rating.go)).
- ✅ Skeleton too faint at small scale (MUI's 0.11 alpha vs surface gives
  ~Δ25 RGB delta, invisible on PNG previews). Bumped base to 0.22 with a
  0.18–0.28 Pulse range ([display/skeleton.go](../glimmer/display/skeleton.go));
  Wave now actually animates a horizontal highlight band.

### Round 2 fixes (still 2026-05-15)

- ✅ **Switch** thumb drop shadow — soft 1dp-offset, 18% OnSurface disc
  painted before the thumb. Reads as elevated.
- ✅ **ToggleButtonGroup** shared segmented border — outer rounded outline
  drawn once around the whole group, square-cornered fills inside, 1dp
  dividers between cells. Matches MUI's segmented-control look.
- ✅ **Pagination** `Color WidgetColor` + `UseDefaultColor` + `HideNextButton`
  / `HidePrevButton`. Selected page now tints via the chosen role; the
  prev/next arrows are hideable.
- ✅ **Backdrop** fade animation — Update() drives `fade` 0→1 over
  MotionDurationShort; Draw applies `alpha*fade`.
- ✅ **BottomNavigation** pill slide — Update() eases `pillX` toward the
  selected column's centre; Draw paints the active pill once at that
  position instead of per-item. First-frame snap so cold starts don't
  ghost a pill at 0.
- ✅ **Drawer** slide-in — Update() drives `slide` 0→1; Draw translates
  the rect by `(1-slide)*size` along the Anchor axis. Permanent variants
  snap to slide=1 on first draw.
- ✅ **Alert Warning** foreground swapped from `OnPrimary` to `OnSurface`
  so dark text reads on the amber Warning background (MUI's contrast
  rule for warning surfaces).
- ✅ **Avatar** hash-derived background — initials map to a stable
  palette index via FNV-1a; AvatarGroup-style stacks now read with
  distinguishable per-face tones. Opt out with `AutoColorOff`.
- ✅ **Rating** partial fractional — `Precision=0.5` with `Value=3.5`
  now renders 3 full + 1 half + 1 empty star via SubImage clipping at
  `fraction * iconSize`.

### Known visual deltas — still open

| Widget | Delta | Where to fix |
|---|---|---|
| Switch | No ripple animation on click — instant state change. | [inputs/switch.go](../glimmer/inputs/switch.go) — track-layer pulse on toggle |
| Snackbar | Uses `InverseSurface`/`InverseOnSurface`/`InversePrimary` — may not be populated in custom themes (falls back gracefully). No slide-in transition. | [display/snackbar.go](../glimmer/display/snackbar.go); theme tokens to seed in [themes/build.go](../glimmer/themes/build.go) |
| Stepper | No StepContent (child-widget body slot for vertical content; `Descriptions` covers the simple supporting-text case). No nonlinear-mode click navigation. | [display/stepper.go](../glimmer/display/stepper.go) |
| Drawer | No SwipeArea / swipe-to-open (mobile gesture). | [containers/drawer.go](../glimmer/containers/drawer.go) |
| Avatar | No `src` (image URL) — compose with Image widget instead. No AvatarGroup wrapper for overlapping avatars. | [display/avatar.go](../glimmer/display/avatar.go) |
| Skeleton | No `inferChildren` mode (wrapping children with auto-derived placeholders). | Out of scope — composition concern |
| Stepper | Connector vertical line is 1dp; MUI uses 2dp dashed default. | [display/stepper.go](../glimmer/display/stepper.go) |
| BottomNavigation | Pill width is fixed at 64dp; MUI scales to label width. | [containers/bottomnavigation.go](../glimmer/containers/bottomnavigation.go) |

## Visual fidelity log

Add new findings here as you compare each widget against its MUI docs
page. Keep entries one-line and reference `file:line` for the fix site.

| Date | Widget | Delta | Fix location | Status |
|---|---|---|---|---|
| 2026-05-15 | Switch | Off-state track invisible | inputs/switch.go:Draw | ✅ |
| 2026-05-15 | Stepper | Tofu ✓ glyph | display/stepper.go:drawCircle | ✅ |
| 2026-05-15 | Stepper | Connectors didn't span | display/stepper.go:Draw | ✅ |
| 2026-05-15 | Rating | Empty stars missing | inputs/rating.go:Draw | ✅ |
| 2026-05-15 | Skeleton | Invisible against Surface | display/skeleton.go:Draw | ✅ |
| 2026-05-15 | TextInput | Floating-label overlaps value mid-animation | display/textinput.go | open |
| 2026-05-15 | Stepper | Inline-label mode wraps connector through label cell | display/stepper.go:Draw | ✅ (connector now starts after label) |
| 2026-05-15 | Switch | No thumb shadow — reads flat | inputs/switch.go:Draw | ✅ (soft 18% OnSurface disc) |
| 2026-05-15 | ToggleButtonGroup | Individual button outlines — not MUI's shared segment | inputs/togglebutton.go:Draw | ✅ (shared border + dividers) |
| 2026-05-15 | Alert | Warning fg uses OnPrimary (white-on-yellow = low contrast) | display/alert.go:severityColors | ✅ (now OnSurface dark text) |
| 2026-05-15 | Avatar | All initials share PrimaryContainer bg — AvatarGroup faces undistinguishable | display/avatar.go:Draw | ✅ (FNV-1a hash → 8-tone palette) |
| 2026-05-15 | Pagination | Selected page always Primary; no hide-arrow controls | inputs/pagination.go | ✅ (Color/UseDefaultColor + Hide* flags) |
| 2026-05-15 | Backdrop | Instant on/off — no fade | display/backdrop.go:Update/Draw | ✅ (MotionDurationShort ease) |
| 2026-05-15 | BottomNavigation | Selection pill snaps between cells | containers/bottomnavigation.go:Update/Draw | ✅ (pillX easing) |
| 2026-05-15 | Drawer | Instant slide — no transition | containers/drawer.go:Update/Draw | ✅ (slide tween 0→1) |
| 2026-05-15 | Rating | Half-star precision rendered as round-down | inputs/rating.go:Draw | ✅ (SubImage clip per-star) |
| 2026-05-15 | Stepper | No per-step Error / Description support | display/stepper.go | ✅ (Errors[] + Descriptions[] fields) |
| 2026-05-15 | Garnish PaletteItem | Tonal rounded pill per row → sawtooth gaps between stacked rows; reads as "always selected" vs. MUI list-row | [../garnish/pages/designer.go:NewPaletteItem](../../garnish/pages/designer.go) | ✅ (flat row, no persistent bg) |
| 2026-05-15 | Garnish inspector field rows | Each row wrapped in `containers.NewContainer` → carded surface + outlined border per field; the inspector body is itself a Card so this stacks "carded rows inside a card" | [../garnish/pages/inspector_fields.go:fieldStackedRow/fieldInlineRow](../../garnish/pages/inspector_fields.go) | ✅ (BaseWidget for layout-only) |
| 2026-05-15 | Garnish inspector | 0 vertical spacing between field rows | [../garnish/pages/designer_wiring.go:populateInspector](../../garnish/pages/designer_wiring.go) | ✅ (SpacingMd between rows) |
| 2026-05-15 | Garnish UML card rows | `fieldRowEditor` / `subscriberRowEditor` row + center wrappers were carded Containers nested inside an already-carded section body | [../garnish/widgets/domain_nodes.go](../../garnish/widgets/domain_nodes.go) | ✅ (BaseWidget) |
| 2026-05-15 | uml.Card section body | `buildSectionBody` used `containers.NewContainer` so every section painted its own tonal surface inside the card chrome | [uml/card.go:buildSectionBody](../glimmer/uml/card.go) | ✅ (BaseWidget) |
| 2026-05-15 | ComboBox dropdown arrow | `▾` / `▴` glyphs render as tofu in the mono UI font on systems whose glyph table doesn't carry them | [inputs/combobox.go:Draw](../glimmer/inputs/combobox.go) | ✅ (Material `expand_more` / `expand_less` icon) |
| 2026-05-15 | Garnish ConfirmDelete dialog | Both action buttons rendered as Filled Primary — destructive action visually indistinguishable from Cancel | [../garnish/widgets/confirm_dialog.go](../../garnish/widgets/confirm_dialog.go) | ✅ (Text variants, Delete tinted with `tok.Error`) |
| 2026-05-15 | TextInput | Renders text via `render.DrawBasicText` (mono `MainFace`); MUI TextField uses sans-serif (Roboto) for form inputs | [inputs/textinput.go](../glimmer/inputs/textinput.go) | open (widget-wide migration to `DrawUIText` + UIText metrics — affects cursor positioning, width measurement) |
| 2026-05-15 | FileExplorer | Row labels rendered through `DrawBasicText` (mono `MainFace`) — file tree read as "old-school terminal" rather than M3 list | [files/file_explorer.go:Draw](../glimmer/files/file_explorer.go) | ✅ (`DrawUIText` + `UITextHeight`/`UITextBaseline`) |



---

## 1. Per-widget MUI gaps

Grouped by package. Each entry is `path/file.go — Widget — gap vs MUI`.

### glimmer/inputs/

- [button.go](../glimmer/inputs/button.go) — **Button** — Phase 3 ✅:
  Size (Small / Medium / Large) via `SetSize`, `StartIcon` / `EndIcon`
  via `SetStartIcon` / `SetEndIcon` (Label gained an EndIcon slot),
  `Loading` state via `SetLoading` (renders an indeterminate
  CircularProgress and blocks click dispatch), `FullWidth` opt-in via
  `SetFullWidth`. M3 variants Filled / Tonal / Outlined / Elevated /
  Text were already present.
- [checkbox.go](../glimmer/inputs/checkbox.go) — **Checkbox** — Phase 7
  ✅: `Size` (Medium 18dp / Small 14dp box) and `Color` prop (WidgetColor)
  resolve through the shared `tokenPair` helper. Row height auto-adjusts
  per Size when RowHeight is unset. State-layer scales with the box.
- [combobox.go](../glimmer/inputs/combobox.go) — **ComboBox / Select** —
  Phase 6 ✅: `Multiple bool` enables multi-select (rows toggle in/out
  of `Selection()` and the dropdown stays open across picks),
  `GroupBy func(idx, value) string` clusters adjacent matches under a
  sticky-style header, `RenderValue func([]int) string` customises the
  trigger label. `ComboChangeEvent.Selected` now carries the full
  selection set.
- [autocomplete.go](../glimmer/inputs/autocomplete.go) — **Autocomplete**
  — Phase 6 ✅: `GroupBy func(idx, value) string` clusters matches
  under group headers, `DisablePortal bool` accepted for MUI parity
  (no-op since glimmer always paints into the overlay layer), row
  height now reads `Tokens.RowHeightDense` (replaces the
  `autocompleteRowH = 36` magic constant). FreeSolo unchanged.
- [slider.go](../glimmer/inputs/slider.go) — **Slider** — Phase 4 ✅:
  `Step` (snap to multiples), `Marks []SliderMark` + `MarksAuto` (tick
  dots with optional labels), `Range` + `Value2` (dual-handle with
  invariant-preserving swap on drag), `ValueLabelDisplay`
  (Off / Auto / On — bubble above the active handle), `ValueLabelFormat`
  custom formatter, `OnFocus` wired so Auto-mode reveals the bubble on
  keyboard focus. Sprint C ✅: `Track SliderTrackVariant`
  (Normal / Inverted / False) — Inverted swaps base/fill colours, False
  suppresses both rects (handle still renders).
- [radiobutton.go](../glimmer/inputs/radiobutton.go) — **Radio** —
  Phase 7 ✅: `Size` (Medium 20dp / Small 16dp ring) and `Color` prop
  (WidgetColor — Primary / Secondary / Success / Warning / Error / Info)
  resolve through the shared `tokenPair` helper. Row height auto-adjusts
  per Size when RowHeight is unset. `FormControlLabel` wrapper still
  open (glimmer's options-list API renders labels inline).
- [textinput.go](../glimmer/inputs/textinput.go) — **TextField** — Phase 2
  ✅: Variant (Outlined / Filled / Standard), Size (Medium / Small),
  Label (with notched-outline animation for Outlined), HelperText,
  ErrorText, Required asterisk, Multiline / MinRows / MaxRows, Type
  (Text / Password / Number / Email), MaxLength, ShowCounter,
  StartAdornment / EndAdornment. EditableLabel now defaults to
  Standard + Small for compact in-row use.
- [number_input.go](../glimmer/inputs/number_input.go) — **TextField
  type=number** — Phase 7 ✅: Min/Max/Step props were already present;
  added `HelperText` (rendered below the field in OnSurfaceVariant) and
  `ErrorText` (rendered in the Error tone when Error=true). Typing a
  value outside [Min, Max] auto-flips Error and seeds a derived
  "Must be between Min and Max" message when ErrorText is unset.
- [speeddial.go](../glimmer/inputs/speeddial.go) — **SpeedDial** —
  Phase 6 ✅: `TooltipPlacement` (Auto / Left / Right / Top / Bottom)
  per-action and dial-level — Auto resolves to "opposite expansion
  direction"; per-action TooltipPlacement overrides the dial-level
  default. `OnTooltipOpen` / `OnTooltipClose` callbacks per action fire
  on the frame the tooltip's visibility changes (driven by Update()).
- [color_chooser.go](../glimmer/inputs/color_chooser.go),
  [colorpicker.go](../glimmer/inputs/colorpicker.go) — no MUI equivalent
  (MUI ColorPicker is a separate package). Standalone is fine; magic
  geometry constants (`gap = 6`, `hueW = 18`, etc.) should move to tokens.
- [buttongroup.go](../glimmer/inputs/buttongroup.go) — **ButtonGroup** —
  Phase 6 ✅: `SetColor(ButtonGroupColor)` (Primary / Secondary /
  Success / Warning / Error / Info) maps to token roles and recolours
  every member; Filled / Tonal / Elevated swap background, Outlined /
  Text swap foreground + outline. `SetSize(theme.ButtonSize)` and
  `SetDisabled(bool)` propagate to all buttons; new buttons added via
  `AddButton` / `AddChild` inherit the group's current Variant / Size
  / Disabled. `Vertical` orientation already supported.
  Aria-label management still open.

### glimmer/display/

- [label.go](../glimmer/display/label.go) — **Typography** — Phase 4 ✅:
  `Label.Variant theme.TypographyVariant` reads
  `Tokens.Typography[variant]` (FontSize / Bold / Italic / Underline /
  UpperCase) and renders at the variant's font size + weight via the
  scaled-text path. M3 / MUI defaults populated in `themes/build.go`
  for H1-H6, Subtitle1/2, Body1/2, Caption, Overline (uppercase),
  Button (uppercase + bold). `TextAttr` still wins when set explicitly.
- [progressbar.go](../glimmer/display/progressbar.go) —
  **LinearProgress** — Phase 5 ✅: `Variant ProgressVariant` (Default /
  Secondary / Success / Warning / Error / Info) reads
  `Tokens.{Primary,Secondary,Success,Warning,Error,Tertiary}` for the
  fill colour. `Buffered` and `Indeterminate` flags already split modes
  (no Mode field). `strokeLinecap` not applicable to a rectangular bar.
- [circularprogress.go](../glimmer/display/circularprogress.go) —
  **CircularProgress** — Phase 5 ✅: same `Variant` enum (shares
  `ProgressVariant` with LinearProgress), per-instance `Thickness` ring
  width, `Size` diameter. Sprint C ✅: `Rounded bool` adds half-disk
  caps at the arc start and end (MUI `strokeLinecap="round"`).
- [tooltip.go](../glimmer/display/tooltip.go) — **Tooltip** — Phase 3
  ✅: max-width now via `Tokens.TooltipMaxWidth` (default 300dp;
  per-instance override via `MaxWidth`), `LeaveDelay` field +
  `Tokens.TooltipLeaveDelay` for interactive tooltips, focus-listener
  activation (shows on keyboard focus), `DisableFocusListener` opt-out.
- [separator.go](../glimmer/display/separator.go) — **Divider** —
  Phase 7 ✅: `Variant` (FullWidth / Middle / Inset) controls leading
  and trailing inset (Middle insets both ends by SpacingLg, Inset only
  the leading edge); `Text` + `TextAlign` (Left / Center / Right)
  embed an OnSurfaceVariant label in the line with M3 8dp gap on each
  side. Text-bearing dividers grow vertically to fit the label.
- [image.go](../glimmer/display/image.go) — **CardMedia (image)** —
  Sprint C ✅: `AspectRatio float64` enforced in Measure (clamps W/H);
  `Loading bool` paints a centered indeterminate CircularProgress
  placeholder while async source loads. `srcSet` deferred until a
  consumer asks.

### glimmer/containers/

- [accordion.go](../glimmer/containers/accordion.go) — **Accordion** —
  Phase 5 ✅: expand / collapse animation driven by `Update()` over
  `Tokens.MotionDurationShort` frames. Body stays in `Children()` and
  laid out at full natural height while `revealed > 0`; `Draw` clips
  the body to a `bodyHeight * revealed` rectangle via SubImage so the
  section animates open / closed without forcing a parent re-layout.
  Phase 6 ✅: `AccordionGroup` container composes multiple accordions
  with `Exclusive` mode (default true — opening one section auto-
  collapses the rest, MUI's expansion-controlled pattern) and
  configurable `Spacing`. `SetExclusive(false)` lets multiple sections
  coexist; flipping it back to true collapses all but the first
  currently-open section.
- [appbar.go](../glimmer/containers/appbar.go) — **AppBar** — Sprint C
  ✅: elevation already wired via per-variant `Style.Elevation` table
  (Primary=4, Surface=2, Transparent=0). No new tokens required.
- [tabview.go](../glimmer/containers/tabview.go) — **Tabs + TabPanel** —
  Sprint D ✅: `Variant TabVariant` (Standard / FullWidth / Scrollable)
  + `Centered bool` distribute the strip per-MUI; `SetTabIcon(idx,
  name)` attaches a Material Symbols icon via the underlying Button's
  StartIcon path. Scrollable variant scrolls horizontally on wheel.
- [sidebartabs.go](../glimmer/containers/sidebartabs.go) — vertical tab
  rail; M3 navigation rail pattern; no horizontal variant.
- MUI Grid → `layout.NewAutoGridLayout` (auto-fit columns, `Span n` /
  `SpanFull`); no per-breakpoint spans, offsets or hidden flags (possible
  follow-up).
- [splitter.go](../glimmer/containers/splitter.go) — no MUI equivalent
  (resizer is third-party in MUI). Keep, but consider double-click
  collapse.

### glimmer/dialogs/

- [dialog.go](../glimmer/dialogs/dialog.go) — **Dialog** — Phase 5 ✅:
  `MaxWidthVariant DialogMaxWidth` (XS=444 / SM=600 / MD=960 / LG=1280
  / XL=1920) caps width at named MUI breakpoints; `MaxWidthPx` for a
  literal pixel cap (wins over the variant). `Scrollable bool` (default
  true) caps the dialog height at `screenH - dlgScreenMargin*2 - title
  - actions` and routes mouse-wheel events to a vertical scroll on the
  body, with content drawn through a SubImage clip on the body band so
  it can't bleed over the title or actions footers. Sprint C ✅:
  `BackdropBlur bool` paints a three-pass alpha-stacked scrim (cheap
  approximation of Gaussian blur — ebiten has no shader); opacity from
  `Tokens.DialogBackdropOpacity` (M3 default 0.50).

### glimmer/lists/

After Phase 8 the list/table/tree widgets unified into a single
`TreeWidget` with thin `ListWidget` / `TableWidget` wrappers. The MUI
parity items below now live on TreeWidget and surface through the
wrappers as appropriate.

- [listwidget.go](../glimmer/lists/listwidget.go) — **List + ListItem**
  — Sprint D ✅: `SetDense(bool)` toggles MUI dense rows (RowH 40 → 32);
  `AppendSubheader(label)` inserts an MUI ListSubheader. Multiselect
  inherited from TreeWidget's `SelectionMulti` (Ctrl-toggle / Shift-
  range). Virtual scrolling deferred — `visibleRowRange` already clips
  cell paint to the screen sub-image, so per-frame cost is row-count
  dependent only at hit-test time.
- [tablewidget.go](../glimmer/lists/tablewidget.go) — **Table** —
  Sprint D ✅: `TreeColumn.Sortable` adds a clickable header that toggles
  `SortColumn` / `SortDir` and fires `OnSortChanged(col, dir)` (▲/▼
  caret rendered beside the title); `TreeColumn.Resizable` enables
  drag-to-resize on the column's right edge (clamps to MinWidth or
  32px); `StickyHeader bool` clips the row paint below the header band
  so rows can't bleed over the header during scroll. Pagination
  deferred — host apps own the slicing today.
- [treewidget.go](../glimmer/lists/treewidget.go) — **TreeView** —
  Sprint D ✅: `OnNodeToggle(node, expanded)` fires after every
  expand/collapse (mouse, keyboard, or programmatic);
  `SetDefaultExpanded(nodes...)` seeds initial open state (mirrors
  MUI's `defaultExpanded` array). Multi-select via the existing
  `Selection = SelectionMulti` mode. `TreeNode.IsSubheader` makes a
  row non-interactive (skips click selection, hover state, keyboard
  nav).

### glimmer/menus/

- [menu.go](../glimmer/menus/menu.go) — **Menu / MenuItem** — Phase 3
  ✅: `MenuItem.Disabled` (greys text, suppresses OnClick, keeps menu
  open after the dead click), `MenuItem.IconName` (Material Symbols
  icon rendered before the label, tinted with the row's text colour).
  Phase 6 ✅: `Menu.Dense bool` (rowHeight 22 → 18, MUI dense list);
  `ShowAnchored(anchor core.Widget)` aligns the menu against any
  widget's bounds via `AnchorOrigin` / `TransformOrigin` (MUI's
  `anchorOrigin` / `transformOrigin` — Top/Center/Bottom × Left/HCenter/
  Right). Defaults drop the menu beneath the anchor's left edge.
  Still open: `PaperProps` style overrides.

### glimmer/dock/, glimmer/files/, glimmer/graphs/, glimmer/uml/, glimmer/editors/

No direct MUI equivalents. Custom desktop / IDE patterns. They still
follow the no-raw-colors rule (see Section 2).

---

## 2. Hardcoded-styling violations

Grouped by package. Items with ✅ are fixed by this change; items without
remain open.

### glimmer/editors/ (was ~20 violations)

- [completion_popup.go:283-309](../glimmer/editors/completion_popup.go) —
  surface / border / highlight / label / detail colors → moved to
  `EditorStyles.Completion*`.
- [editor.go:742-750](../glimmer/editors/editor.go) — remote-cursor
  palette (8 named colours) — still hardcoded; M3 has no canonical
  collaboration palette. Tracked for follow-up.
- [editor.go:951, :1149, :1155, :1181, :1412-1427](../glimmer/editors/editor.go)
  — caret / placeholder / selection / diag colors → moved to
  `EditorStyles.{Caret, Selection, Diag*, Placeholder}`.
- [gutter.go:71-92](../glimmer/editors/gutter.go) — gutter background /
  line-number / active-line → moved to
  `EditorStyles.{GutterBackground, GutterText, GutterActiveText}`.
- [hover_popup.go:158-165](../glimmer/editors/hover_popup.go) — popup
  surface / border / text → moved to `EditorStyles.HoverPopup*`.
- [scroll.go:156-157](../glimmer/editors/scroll.go) — scrollbar track /
  thumb → moved to `EditorStyles.{ScrollbarTrack, ScrollbarThumb}`;
  `scrollbarWidth = 8` → `Tokens.ScrollbarWidth`.
- [node.go:313, :438, :498](../glimmer/editors/node.go) — text fallbacks
  → moved to `Tokens.OnSurface`.
- [toolbar.go:68-91](../glimmer/editors/toolbar.go) — toolbar bg / button
  colors → moved to existing `Tokens.SurfaceContainer*` / `Primary`.

### glimmer/inputs/

- [checkbox.go:116-119](../glimmer/inputs/checkbox.go) — border / fill /
  check / text → `CheckboxStyles` widened; pulls `Primary`,
  `OnPrimary`, `OnSurface`, `Outline`. ✅
- [checkbox.go:143](../glimmer/inputs/checkbox.go) — `40x40` hover circle
  → `Tokens.IconSizeMd * 2` with `Tokens.RadiusFull`. ✅
- [slider.go:51-52](../glimmer/inputs/slider.go) — `HandleSize: 20` /
  `TrackThick: 4` → `Tokens.SliderHandleSize` / `Tokens.SliderTrackThick`. ✅
- [slider.go:176-178](../glimmer/inputs/slider.go) — primary / secondary
  container colors → `Tokens.Primary` / `Tokens.SecondaryContainer`. ✅
- [slider.go:241-242](../glimmer/inputs/slider.go) — `40x40` / radius 20
  hover overlay → tokens. ✅
- [autocomplete.go:46](../glimmer/inputs/autocomplete.go) —
  `autocompleteRowH = 36` → `Tokens.RowHeightDense`. ✅ (Phase 6)
- [color_chooser.go:33-34, :449-452](../glimmer/inputs/color_chooser.go)
  — `gap = 6`, `hueW = 18`, `previewSize = 56`, `inputH = 22`, etc.
  Still hardcoded. (open — these are intra-widget layout constants;
  acceptable for now per CLAUDE.md "compose, don't repaint".)

### glimmer/display/

- [progressbar.go:64](../glimmer/display/progressbar.go) — `0x6750a4`
  fill → `Tokens.Primary`. ✅
- [circularprogress.go:53, :77](../glimmer/display/circularprogress.go)
  — `0x6750a4` fill / empty RGBA → `Tokens.Primary` /
  `Tokens.SurfaceContainerHighest`. ✅
- [label.go:148](../glimmer/display/label.go) — `0xffffff` fallback →
  `Tokens.OnSurface`. ✅
- [separator.go:59, :65](../glimmer/display/separator.go) — `0x808080`
  → `Tokens.OutlineVariant`. ✅

### glimmer/lists/

- [listview.go:64, :77, :106, :110](../glimmer/lists/listview.go) —
  divider / secondary text grays → `ListViewStyles.SecondaryTextColor`
  / `DividerColor` (the table already has these fields, callers were
  bypassing them). ✅

### glimmer/graphs/

- [graph.go:931, :999, :1025, :1051-1054, :1069, :1574](../glimmer/graphs/graph.go)
  — edge / port / selection colors. ✅ (Phase 7 verified): paths now
  read from `GraphStyles.{Edge,EdgeWidth,Arrowhead,EdgeLabel,Selection,
  PortHandle,Grid,...}` with token fallbacks; the root conformance test is
  clean for the package.

### glimmer/containers/

- [scrollarea.go:192-194](../glimmer/containers/scrollarea.go) — track /
  thumb colors → `ScrollAreaStyles.{Track, Thumb}` (table already
  exists, calls were inlining). ✅

### glimmer/dock/, glimmer/files/

- [dock/group.go:425](../glimmer/dock/group.go) — drop-zone preview
  opacity calc. ✅ (Phase 7): now reads from
  `DockStyles.DropZoneHot.BackgroundColor` first; the inline 0x55-alpha
  Primary calc is just a fallback for themes that haven't populated
  that style.
- [files/file_explorer.go:84](../glimmer/files/file_explorer.go) — hover
  overlay opacity → `Tokens.StateHoverOpacity`. ✅

### Magic geometry

- [editors/scroll.go:26](../glimmer/editors/scroll.go) `scrollbarWidth =
  8` → `Tokens.ScrollbarWidth`. ✅
- [editors/scroll.go:31](../glimmer/editors/scroll.go) `wheelLineStep =
  32` → `Tokens.ScrollWheelLineStep`. ✅ (Sprint B): editor reads from
  the token, defaulting to 32 when the theme doesn't set it.
- [editors/hover_popup.go:18](../glimmer/editors/hover_popup.go)
  `hoverIdleThreshold = 36` (frames) → `Tokens.MotionDurationLong` /
  60. (open — not strictly motion, it's a debounce; acceptable)
- [editors/editor.go:165](../glimmer/editors/editor.go) `debounceFrames =
  18` → similar; debounce, not motion. (open)
- [inputs/slider.go:51-52](../glimmer/inputs/slider.go) — covered above.
  ✅
- [inputs/autocomplete.go:46](../glimmer/inputs/autocomplete.go) —
  covered above. ✅ (Phase 6)

---

## 3. Garnish composition violations

Held to the same bar as glimmer (per CLAUDE.md Section 5).

- **Drop indicator hardcoded amber** at
  `internal/app/designer.go:1362, :1376, :1388` (RGB 255,192,64) →
  `Tokens.DropIndicator` (new token, populated from
  `Tokens.Tertiary` by default). ✅
- **`dragHandle` custom BaseWidget** at
  `internal/app/domain_nodes.go:287-369` reimplemented mouse capture
  for row reorder → replaced by `glimmer.DragHandle` (composed of
  `IconButton` + drag-reorder mouse capture). ✅
- **Row delete buttons** at `internal/app/domain_nodes.go:369` were
  `Image` widgets with `OnMouseDown` → `glimmer.IconButton`. ✅
- **Color swatches** at `internal/app/theme_builder.go:383` were
  `Label(24x24)` with `OnMouseDown` → `glimmer.ColorSwatchButton`. ✅
- **Direct `ebiten.Image` draws** at
  `internal/app/designer.go:1350-1395` (`drawSelectionRing`,
  `drawDropTargetRing`, `drawDropGhost`, `drawExpandedParentRing`)
  paint pixels instead of declarative styling — colours now pull from
  `Tokens.DropIndicator` / `Tokens.Primary`; widget-level overlays
  remain pixel-painted (canvas chrome). ✅ for colours, (open) for
  pixel painting.
- **Schema editor row stacking with hardcoded 28px min** at
  `internal/app/inspector.go:700-706` → `Tokens.SpacingCompact` (new
  density token). (open — affects layout shape, not just colour;
  tracked separately.)
- **Spacing exceptions:** drag handle width 16+4=20px (not 4-multiple);
  row height 40 hardcoded. ✅ (Phase 7): `domain_nodes.go` now reads
  `theme.Active().Tokens.RowHeightDefault` for both `fieldRowEditor`
  and `subscriberRowEditor` row heights and feeds it into
  `glimmer.NewDragHandle`, so theme density changes propagate without
  per-call overrides.

### Sprint 2026-05-15: Garnish widget snapshot audit

Same methodology as the glimmer widget sweep — render each garnish
design-time widget to PNG and compare against MUI references. The
renderer lives at [../../garnish/cmd/widget-shots/main.go](../../garnish/cmd/widget-shots/main.go);
output PNGs are written to `../../garnish/docs/shots/`.

Common findings (all ✅ fixed):

- **Carded-row stacking.** Three different sites built rows from
  `containers.NewContainer`, which paints the M3 Container chrome
  (tonal `SurfaceContainer` fill, `OutlineVariant` border, `RadiusMd`
  rounded corners, `SpacingMd` padding). When stacked inside an
  already-carded parent — inspector body, UML section body, UML card —
  this produced a wall of nested boxes with sawtooth gaps where the
  rounded corners didn't meet. MUI's list-row / form-field patterns
  are flat: layout-only. Fix: switch row + column wrappers to
  `core.NewBaseWidget` (no themed chrome) at:
  - [pages/inspector_fields.go:fieldStackedRow/fieldInlineRow](../../garnish/pages/inspector_fields.go)
  - [widgets/domain_nodes.go:fieldRowEditor/subscriberRowEditor](../../garnish/widgets/domain_nodes.go)
  - [glimmer/uml/card.go:buildSectionBody](../glimmer/uml/card.go)

- **PaletteItem tonal pill.** Each draggable palette row carried a
  `SurfaceContainer` background + `RadiusMd` rounded corners, so a
  vertical stack with zero spacing produced visible white sawtooth
  wedges between adjacent rounded corners. MUI's `<ListItemButton>`
  is flat — hover/focus/press affordances come from state-layer
  overlays applied by the dispatcher, not from a persistent fill that
  always reads "selected". Fix: drop the bg/radius at
  [pages/designer.go:NewPaletteItem](../../garnish/pages/designer.go).

- **Inspector vertical spacing.** The inspector body's
  `widgets/inspector.glimmer.go` scaffold sets `VerticalLayout(0)`;
  with the carded-row chrome removed the field stack collapsed onto
  one line. Fix: `populateInspector` now applies
  `SpacingMd` after looking up the body — overridden after construction
  rather than baking it into the .glimmer.go (which garnish's visual
  editor rewrites).

- **ConfirmDelete dialog actions.** Both Cancel and Delete were Filled
  Primary buttons — destructive action visually identical to the safe
  one. MUI dialog convention is Text-variant actions, with the
  destructive button tinted `color="error"`. Fix:
  [widgets/confirm_dialog.go:ShowConfirmDelete](../../garnish/widgets/confirm_dialog.go)
  now sets `Variant = ButtonText` on both and applies
  `NormalStyle.TextColor = Tokens.Error` to the confirm button.

- **ComboBox arrow tofu.** The `▾` / `▴` glyphs render through
  `DrawBasicText` (mono `MainFace`), and that font's glyph table
  doesn't carry them on every platform — they came out as tofu in the
  inspector's Variant row. Fix: use the Material `expand_more` /
  `expand_less` icon at
  [inputs/combobox.go:Draw](../glimmer/inputs/combobox.go).

- **Accordion was unusable in garnish's canvas.** Three independent
  bugs converged: (1) the header's `OnMouseDown` set `ev.Handled = true`,
  so the click never bubbled to the `CanvasNode` wrapper — clicking an
  accordion in the designer wouldn't select it or refresh the inspector;
  (2) the catalog entry had no `FieldSpec` list, so even if selection
  worked the inspector had nothing to show; (3) `NewAccordion` left
  `Body()` as `nil` until the first `AddChild`, so a freshly-dropped
  accordion was a header strip with no drop target — and dragging
  children into a non-existent body was the user's only way to
  populate one. Fixes at
  [containers/accordion.go](../glimmer/containers/accordion.go):
    - Header click toggles `expanded` but no longer marks the event
      handled — production has no listening ancestor, so bubbling is
      harmless, and design-time wrappers now receive the click.
    - `NewAccordion` seeds an empty vertical-layout `Container` body so
      `Body()` is non-nil from the moment the widget is constructed;
      added an `**invariant:**` line documenting this.
    - New `IconName string` and `IconPosition AccordionIconPosition`
      fields (`AccordionIconStart` / `AccordionIconEnd`) route onto the
      underlying header `Label`'s `IconName` / `EndIconName` via a
      `applyHeaderIcon()` sync called from `Draw`.
    - [containers/catalog_register.go](../glimmer/containers/catalog_register.go)
      now exposes `Title`, `IconName`, `IconPosition`, `Expanded` as
      `FieldSpec` entries so garnish's inspector renders editors for
      each. `New` constructs with a "Section" default title so dropped
      accordions read as something other than an empty pill.
    - Follow-up: the catalog `FieldSpec` route alone wasn't enough — the
      inspector reads from garnish's *generated* `widgetschema`, which
      uses reflection over **exported struct fields**. Renamed
      `Accordion.title` → `Title`, `Accordion.expanded` → `Expanded` so
      both fields are visible to reflection; `SetTitle` / `SetExpanded`
      now write the exported field. Tests + the existing
      `Title()` / `Expanded()` method-call sites in the wider tree were
      updated to direct field access. Garnish's
      `widgetschema_gen.go` regenerated so the inspector now renders
      Title (string), IconName (string), IconPosition (enum), and
      Expanded (bool) editors.
    - Body chrome dropped: the auto-created body Container's default
      style (tonal fill + `OutlineVariant` border + `RadiusMd` on all
      four corners + `SpacingMd` padding) visually double-stamped on
      top of the Accordion's own outer frame and gave the body
      rounded top corners that looked disconnected from the flush
      rectangular header. `NewAccordion` now sets a transparent style
      on the seeded body so the Accordion's frame is the only visible
      chrome.

- **FileExplorer row labels in mono font.** `files/file_explorer.go`
  rendered the tree's row labels through `DrawBasicText`, which pulls
  the mono `MainFace`. That face is reserved for the code editor; in
  a file tree it reads as a `1990s terminal` rather than an M3 list.
  Fix: switched to `DrawUIText` + `UITextHeight` / `UITextBaseline` at
  [files/file_explorer.go:Draw](../glimmer/files/file_explorer.go). The
  toolbar buttons in the same file were already using `DrawUIText`;
  this brings the row labels into line.

- **Inspector Border Width / Border Radius / hint rows blew up to
  full width.** `styleIntRow` and `sizePairRow` stacked a label over a
  NumberInput in a `VerticalLayout`, whose default `CrossAlign =
  AlignStretch` overrode the NumberInput's `SetMaxSize` cap and let it
  span the entire inspector pane — turning a 3-digit integer editor
  into a giant slider-style strip. Fix: set `CrossAlign = AlignStart`
  on those two helpers at
  [pages/inspector.go:styleIntRow](../../garnish/pages/inspector.go) and
  [pages/inspector.go:sizePairRow](../../garnish/pages/inspector.go) so
  the NumberInput respects its capped natural width.

- **Padding / Margin column captions disappeared on first keystroke.**
  `styleBoxRow` used per-input placeholder text ("L"/"T"/"R"/"B") to
  identify each side — fine when the field was empty, but the second
  the user typed a number the side hint vanished. Fix: added a row of
  persistent caption labels above the four inputs at
  [pages/inspector.go:styleBoxRow](../../garnish/pages/inspector.go);
  captions stay even after values are entered.

- **File-explorer context menu rendered as a stack of outlined boxes.**
  `lists.Tree.Draw` unconditionally painted (a) zebra stripes on odd
  rows via `SurfaceContainer` and (b) per-row bottom dividers via
  `OutlineVariant`. For a 5-row right-click menu the alternating fills
  + dividers read as five outlined boxes — MUI's `<Menu>` items are
  flat, with hover state-layer alone separating them. Fix: added
  `Tree.MinimalChrome bool` at
  [lists/tree.go](../glimmer/lists/tree.go) that gates both effects;
  the file-explorer context menu opts in at
  [files/file_explorer.go:newListContextMenu](../glimmer/files/file_explorer.go).
  Tables / DataGrid usages keep the existing zebra+divider chrome.

- **SpeedDial cluster read as muddy grey discs around a pale-pink anchor.**
  The central FAB pulled `tok.PrimaryContainer` (the M3 tonal container,
  light lavender) and the action mini-FABs pulled `tok.SurfaceContainerHigh`
  (a medium tonal grey). Side-by-side they had little contrast — the dial
  looked like a heap of pebbles rather than MUI's crisp white-on-purple
  cluster. MUI's `<SpeedDial>` uses `palette.primary.main` for the
  central FAB and `background.paper` (Surface, white in light mode) for
  the actions. Three follow-up problems surfaced once the colours were
  swapped:
    1. **Action icons disappeared.** The new white Surface discs hid the
       icons because `DrawOverlay` was using `drawCenteredIcon` (no tint),
       and the Material icon sheet ships its glyphs as white-on-transparent
       — so they painted white-on-white. Fix: use `drawTintedCenteredIcon`
       with `OnSurface` so the glyph picks up the FAB's foreground.
    2. **Icons too small.** `ActionSize/2` gave 20dp glyphs inside a 40dp
       disc; MUI's mini-FAB icon is 24dp. Bumped to `ActionSize * 3/5`.
    3. **Rectangular shadow leaked past the circular discs.**
       `render.DrawElevationShadow` paints translucent rectangles below
       the widget — fine for Cards/Buttons but for FABs it left a visible
       square shadow halo around each circle (the corner cut-off was
       obvious against the surrounding canvas). Fix: added
       `render.DrawElevationShadowRounded(r, radius, level)` at
       [render/draw.go](../glimmer/render/draw.go) which paints
       radius-matched rounded shadows. SpeedDial now passes
       `s.FABSize/2` / `s.ActionSize/2` so the shadow hugs the circle.
       `DrawElevationShadow` is preserved as a thin alias
       (`radius=0`) so existing rectangular callers (AppBar, dropdown
       menus) keep working unchanged.
    4. **Rounded shadow rings rendered as hard-edged solid bands instead
       of a soft graduated halo.** `render.DrawRoundedFilled` was using
       `screen.Set(x, y, c)` to write pixels — `Set` is a non-blending
       write, so each stacked shadow layer *overwrote* the previous one
       instead of compositing. Multiple translucent passes therefore
       produced a single sharp ring (the last layer's pixels won) rather
       than a fading shadow. Rectangular shadows looked fine because
       they used `ebitenutil.DrawRect`, which *does* alpha-blend. Fix:
       rewrote `DrawRoundedFilled` to build the masked shape on an
       offscreen image and blit it via `screen.DrawImage`, which honours
       the default source-over compositing — translucent stacks now
       blend correctly. State-layer overlays drawn through
       `DrawRoundedFilled` (Switch / Chip / RadioButton hover halos)
       also benefit.
  Fix site: [inputs/speeddial.go:Draw/DrawOverlay](../glimmer/inputs/speeddial.go),
  [render/draw.go:DrawRoundedFilled](../glimmer/render/draw.go).

Still open (deferred — wider refactors):

- **TextInput uses mono font.** `inputs/textinput.go` renders text via
  `DrawBasicText` (which uses the mono `MainFace`). MUI's `<TextField>`
  uses Roboto (sans-serif) for form inputs. Migration touches text
  metrics (`UITextHeight` / `UITextBaseline`), width measurement
  (`MeasureUITextWidth`), and cursor positioning. Tracked for a
  follow-up.

### Sprint 2026-05-15: Garnish resize audit

`widget-shots` was extended with three width tiers per resizable
widget (`-narrow`, `-tight`, `-wide`) so the layout behaviour at
splitter extremes is captured alongside the default snapshot. Findings:

| Widget | Widths tested | Result |
|---|---|---|
| Palette | 130 / 180 / 280 / 380 px | ✅ Items truncate gracefully, search bar stretches, accordion chrome scales. No overlap at any width. |
| Inspector | 170 / 220 / 320 / 440 px | ✅ from 220 dp up. Tight 170 dp has Spacing NumberInput's "+" clipped — below realistic splitter minimum. |
| UML card | 220 / 320 / 480 px | ✅ Header strip, sections, rows all stretch cleanly. Row content stays content-sized (correct). |

Resize-driven fixes (all ✅):

- **Bool field-row label duplication.** The inspector's `case "bool":`
  branch built a checkbox using the field name as its own label, on top
  of the row's left-column label that already showed the field name —
  producing "Enabled  ☑ Enabled". At narrow widths the right "Enabled"
  ran out of room and truncated to "E". Fix:
  [pages/inspector_fields.go:case "bool"](../../garnish/pages/inspector_fields.go)
  now passes `[]string{""}` so the checkbox renders only the box, and
  the row's column label provides the single identifier.

- **Inline-row label gutter.** `fieldInlineRow` reserved 80 dp for the
  label column, which left too little room for a number-input + buttons
  at the narrow splitter widths users actually drag to. Trimmed to
  64 dp at
  [pages/inspector_fields.go:fieldInlineRow](../../garnish/pages/inspector_fields.go) —
  6-char labels like "Spacing" / "Columns" still fit comfortably while
  the control side gains 16 dp of usable space.

Below-minimum behaviour (logged, not fixed): at extreme 170 dp inspector
width the Spacing NumberInput's "+" button still clips. The realistic
splitter minimum is 220 dp+; pursuing responsive stacked-fallback for
inline rows is tracked separately.

---

## 4. Conformance enforcement

The conformance test now scans widget-package `.go` files (excluding
tests, `theme/`, `themes/`, `render/`) for raw `color.RGBA{` / hex
literals. Violations fail CI. See
[glimmer/conformance_test.go](../glimmer/conformance_test.go).

Files with known-still-open violations are listed in the test's
`knownColorLiteralExemptions` allowlist. The list is shrink-only — no
PR may grow it without explicit reviewer sign-off.

---

## 5. Missing theme tokens

Added to `Tokens` in this change:

- **Component sizing:** `ScrollbarWidth`, `RowHeightDense`,
  `RowHeightDefault`, `IconSizeSm`, `IconSizeMd`, `IconSizeLg`,
  `SliderHandleSize`, `SliderTrackThick`, `SpacingCompact`.
- **Drop indicator:** `DropIndicator` color (defaults to Tertiary).

Added to `EditorStyles`:
`Placeholder`, `GutterBackground`, `GutterText`, `GutterActiveText`,
`ScrollbarTrack`, `ScrollbarThumb`, `HoverPopupSurface`,
`HoverPopupBorder`, `HoverPopupText`, `CompletionSurface`,
`CompletionBorder`, `CompletionHighlight`, `CompletionLabel`,
`CompletionDetail`, `RemoteCursorPalette`.

Added to `Theme`: new `CircularProgressStyles` table.

`themes/build.go` populates each of these from M3 surface and outline
tokens so any theme that calls `themes.Build` gets sensible defaults.

### Tokens added in Phase 2

- **Motion durations** (`MotionDurationShort=6 frames / 100ms`,
  `MotionDurationMedium=15 / 250ms`, `MotionDurationLong=30 / 500ms`).
  Used by the TextField notched-outline label animation; available to
  any future widget that wants theme-driven motion.

### Tokens added in Phase 4

- **Typography presets** (`Tokens.Typography[variant]`) — MUI Typography
  variants H1-H6, Subtitle1/2, Body1/2, Caption, Overline, Button each
  with FontSize / LineHeight / Bold / Italic / Underline / UpperCase.
  Consumed by `Label.Variant`.

### Tokens added in Sprint B / C

- `Tokens.ScrollWheelLineStep` (default 32) — pixels per wheel notch
  for the editor's vertical scroll. Replaces `wheelLineStep = 32`.
- `Tokens.DialogBackdropOpacity` (default 0.50) — alpha of the modal
  backdrop scrim when `Dialog.BackdropBlur` is enabled.

### Tokens deferred to later passes

Per [CLAUDE.md §4](../CLAUDE.md) "YAGNI escape hatches", these tokens are
**not** added until a widget actually consumes them:
- **Motion easings** (`MotionEasingStandard`, `MotionEasingEmphasized`)
  — current animations use linear interpolation. Add when a widget
  needs a non-linear curve.
- **State opacity tokens** (`StateHoverOpacity`, etc.) — already exist
  as `display` package constants and are read via
  `glimmer.StateHoverOpacity`. Promote to `Tokens` when a theme needs
  to override them per-platform.
- **Density** (`DensityCompact`, `DensityComfortable`,
  `DensitySpacious`) — no widget reads density yet. Tracked for the
  Inspector panel rework.
