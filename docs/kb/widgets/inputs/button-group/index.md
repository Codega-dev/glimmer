# ButtonGroup

Part of `inputs` — package overview: [../index.md](../index.md).

One widget, four looks, picked by `Look` (`inputs/buttongroup_look.go`):
which look a group paints is a named choice, not a flag. A group that
selects among options wears `Segmented` or `Switch`; a group that acts
wears `Actions` (the default: an action bar or toolbar whose members wear
`Variant`, connected when `Gap == 0`); a group that navigates among pages
wears `Navigation`. `NewButtonGroup(id, variant)` builds the default
Actions rail; `NewSegmentedGroup(id, labels...)` is the code-built form of
the "Segmented" catalog variant and `NewSwitchGroup(id, labels...)` of the
"Switch" variant (a variant cannot add children).

**Segmented** (Material 3 segmented button) is the pick-one-or-several
strip and the default selector look: segments are as tall as a lone Button
of the same `Size` (40px at Medium — `Space(10)` — 32px at Small, per the
Button floors), wear the Button text style, and share one 1px
Outline-token outline with single 1px dividers at each internal boundary —
never a doubled line. Only the strip's outer corners round (the Soft role
through `ShapeInherit`, 8px at the default theme); inner joints stay
square. The chosen option fills with the group's selected pair
(Primary/OnPrimary unless `SetColor` chose another role) while the rest
stay transparent with OnSurface labels; hover/pressed wash OnSurface at the
`render` state-layer opacities (`HoverColor`/`PressedColor` over the
selected fill); disabled dims the outline and dividers to
`DisabledContainerOpacity` and every label to `DisabledContentOpacity`.
The strip always lays out inside its grant: a horizontal strip divides the
granted width equally (wider stretches, narrower squeezes, and a squeezed
segment ellipsises its label as any Button does); a vertical strip takes
the granted width and divides a granted height shorter than its members'
natural heights equally. The host owns giving it room: reserve the group's
measured size in the host's own size hints.
Set `MultiToggle = true` for several-of-N (each option toggles on its own;
read with `CheckedIndices`) and `Vertical` for a column. The members are
real Buttons, so the group paints only frame chrome — the outline and the
dividers — while each segment keeps the Button sizes, hover/pressed
layers, focus, per-member disable, icons and tooltips.

**Read state.** At `core.AccessRead` (own or inherited) the selected segment shows at full strength, but member clicks and keys change nothing and fire no change event, and members show no hover or press layer; a disabled group that is also read looks disabled.

**Switch** is the multi-state switch: a pill track with a thumb over the
active segment and equal-width segments, on a horizontal flush rail only.

**Navigation** (Material 3 navigation drawer) is the nav list: vertical or
horizontal, items are destinations, one is the current page. There is no
outline and no dividers; the current page reads by its pill alone. Each
member is a real Button styled by the group: transparent at rest with an
`OnSurfaceVariant` icon beside a left-aligned label (`InsetUnitLg` start /
`InsetUnitXL` end / `InsetUnitSm` top and bottom insets, the Material 3
drawer item's 16 / 24 / 8dp), hover/pressed washing `OnSurface` at the `render`
state-layer opacities, the current item under a `Pill` highlight of the
group's selected role (Primary by default) at `SoftContainerOpacity` with
icon and label in that role (hover/pressed add the state opacity on top),
disabled per the `render` disabled constants. Members keep the Button
sizes, hover/pressed layers, focus, per-member disable, icons and tooltips;
spacer, divider and action entries keep their Actions behaviour.

**Split** is the split button: one primary action with close alternatives
(Save with "Save and close", "Save as draft"). It is one pill, not two
controls. Entry 0 is the label segment and performs the primary action;
entries 1..n are the rows of a menu that the square chevron segment opens.
Every entry acts and none checks (an action entry in a Segmented strip is the
same); a Split group with one entry is a plain button with no chevron. Spacers,
dividers, `CollapseToMenu`, `PinnedCount`, `Gap` and `Vertical` are ignored by
this look.

*Shape.* The pill is as tall as the label segment at the group's Size, with
equal top and bottom padding. The chevron segment is the group's own overflow
button restyled: icon-only `expand_more`, as wide as the pill is tall, with
square inner corners; the outer corners take the variant's radius. A 1px
divider sits between the segments, inset `Space(2)` from top and bottom.

*Filled and Outlined* come from one implementation (the "Split" and
"SplitOutlined" builtins differ only in Variant): Filled draws the divider in
the segments' on-colour at `render.DisabledContentOpacity` over the fill;
Outlined draws one outline round the pill and the divider in the Outline
colour.

*The menu* is anchored under the whole group, its leading edge at the group's
leading edge, not under the chevron. Each row shows the member's label and
leading icon and re-fires the member's click, so `ActionPressed` carries the
member's index. Enter or Space on the focused chevron opens it, the menu
keyboard takes over, and Escape returns focus to the chevron.
`NewSplitButton(id, label, items...)` builds the Filled shape with action
members `id-main` and `id-item-<i>`; set icons on the members.

Use Navigation for navigation among pages; use Segmented for choosing a
value among options (one or several of N); use TabView's NavRail for the
icon-above navigation-rail cell. Navigation does not reuse the `ButtonNav`
Button variant on purpose: `ButtonNav` is the Material 3 navigation-rail
cell (icon above the label, a neutral `scCheckedFill` pill with an
`OnSurface` label), and TabView's NavRail depends on exactly that. A nav
list wants the icon beside the label with a Primary label on a
Primary-tinted pill, so the look is a group-applied member style — like
Segmented and Switch style their members — not a new `ButtonVariant`.

**Use when:** a navigation rail / tab strip. Three entry kinds share one index
space (sparse indexing):
  - Destination (`AddButton`): a selectable, checkable button. Clicking
    it sets active and publishes via `SubscribeChanged`. The default kind.
  - Spacer (`AddSpacer`): a nil entry that consumes leftover main-axis
    space and is not interactive.
  - Divider (`AddDivider`): a nil entry that paints a fixed-width vertical
    (horizontal rail) divider line. Unlike a spacer it never flexes and
    never folds: it is chrome with a fixed measure, not space.
  - Action (`AddActionButton`): a clickable button that fires a per-entry
    callback instead of selecting. Never becomes active; doesn't show
    the checked / underline indicator. Useful for "settings" or "menu"
    buttons at the end of a tab rail (the VS Code / Slack / Figma
    pattern).

Indices stay stable across kind changes: a destination at index 3 keeps
that index whether or not entries before it are spacers or actions.

**Selection API:** `Select` is the user-equivalent action observers must
see (it publishes `Changed`); `SetActive` is the programmatic restore path
(a form loading a saved value, a clock syncing to `SetValue`) that sets
the selection — or clears it with -1 — without publishing.
`CheckedIndices` returns the ascending checked destinations (`[Active()]`
or empty in single-select); `SetCheckedIndices` checks exactly a set,
silently, on a MultiToggle rail.

**Catalog fields.** Every property a page saves is a catalog field under its Go name ([how a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
The selection saves as `Active` (`SetActive`, default -1) and, on a
MultiToggle rail, `CheckedIndices` (`SetCheckedIndices`), both in Fields
beside `Checked`. A page's `SwitchOn()` / `SetSwitchOn()` is the `Checked`
field under another name.

**Choosing:** one-of-N → `Segmented`, several-of-N → `SegmentedMulti`,
on/off or multi-state → `Switch`, moving between pages → `Navigation`,
a primary action with close alternatives → `Split`,
commands → the action-bar looks.

**Folded in:** `ToggleButtonGroup` and the `RadioButton` Segmented face were
folded into this widget: one implementation, with the differences specified
via variants.

Shipped structural constructors pre-populate the
heterogeneous rails a catalog field-variant cannot express (mixed per-button
emphasis + spacer + action-kind entries): `DialogActions` (Cancel + confirm)
and `StackedActions` (vertical DialogActions). The catalog also carries
the DialogActions / StackedActions field shapes for host-built groups, plus
the `SegmentedMulti` several-of-N shape. The rail-with-trailing-action
pattern needs no constructor: `AddButton` / `AddSpacer` / `AddActionButton`
already compose it.
The `Switch` / `Segmented` builtins pin the look, `Gap` and `AllowNone`
false (and `MultiToggle` for `SegmentedMulti`); the `Navigation` builtin pins the
Navigation look with `AllowNone` false, `MultiToggle` false and `Gap` 0;
the `Split` / `SplitOutlined` builtins pin the Split look (Filled / Outlined) with
`Gap` 0 and `Vertical` false;
the enum faces (`Filled`, `Outlined`, `Elevated`, `Text`), `DialogActions`,
`StackedActions` and `ToolbarFloating` pin the Actions look.
Per-button emphasis via `SetButtonVariant`.

**Set CollapseToMenu** on a horizontal group to fold trailing entries that
don't fit into a "⋮" menu instead of painting past the edge (an action
bar that degrades gracefully in a narrow band). Every action click —
visible or folded — also publishes via `SubscribeActionPressed`, so one
wire can serve the whole bar. Segmented and Switch ignore `CollapseToMenu`,
spacers and divider entries (a selector strip is destinations only); an
action entry in a Segmented strip is a segment that never checks. A folded
row shows the member's leading icon beside its label.

**Dividers & frames:** `AddDivider` appends a fixed-width painted divider
line between groups — unlike a spacer (flexible leftover space, never
rendered) a divider never flexes and never folds. Setting `Fill` or
`Elevation` paints the rail as a bar (rounded tonal fill plus a discrete
shadow — the `ToolbarFloating` variant is this shape); zero keeps the
historical transparent rail. (The Segmented strip paints its own
Outline-token ring instead; the Switch paints its track.)

**Narrow widths:** `CollapseToMenu` folds trailing entries that don't fit into
a `⋮` menu instead of painting past the edge. `PinnedCount` exempts the
leading entries (the fixed head folds last — never). The fit is
content-driven, not tier-driven — for the named viewport tiers and when
to swap whole subtrees instead, see [Breakpoints](../../../breakpoints.md).

**Use when:** a navigation rail / tab strip, or one section of a
[Toolbar](../toolbar/index.md) — which composes groups (mixed selection
models), embedded widgets, and dividers with group-aware collapse. A
toolbar is a list of groups, not a big group.

**Where toolbars went:** ButtonGroup no longer ships a `Toolbar`
variant — a group renders only Button children, so anything beyond
buttons (combos, number inputs, nested groups) belongs in an
`inputs.Toolbar`, with each ButtonGroup riding as one section. The
code-built icon rail constructor (`NewToolbarGroup`) is unchanged; the
`ToolbarFloating` variant stays for the raised single-model rail.

## Data states

While the first answer from a bound source is outstanding, the rail
shows skeleton destination segments. A failed fetch shows a compact
error icon in the rail — its hover text is the error — and clicking it
asks the source again. A failure never shows an empty rail.
