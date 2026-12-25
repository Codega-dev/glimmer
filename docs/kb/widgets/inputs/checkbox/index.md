# Checkbox

Part of `inputs` — package overview: [../index.md](../index.md).

Multi-select option list with the M3 box indicator. `NewCheckbox(id, options)`.

**Variants:** Size Medium (18dp box) / Small (14dp box); Color tints the checked
fill (default Primary).

**Use when:** independent on/off choices. Supports an indeterminate state per row.

Bindable output: `checked` (bool) — read via `Checked()`, subscribed via `SubscribeChanged`; a condition refs it as `<id>.checked`.

**Read state.** At `core.AccessRead` (own or inherited) the checked marks show at full strength, clicks and hover change nothing and fire no change event, and no state layer paints; a disabled widget that is also read looks disabled.

**Catalog fields.** Every property a page saves is a catalog field under its Go name ([how a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
Fields: `Checked`, `Options`, `Descriptions`, `Trailing`, `OptionIcons`,
`SelectedIndex` (the saved single-select seed; the `Selected` map is runtime
state). Features: `Size`, `Color`, `Enabled`, `StrikeOnComplete`, `Indicator`,
`Mode`, `Orientation`, `RequireSelection`, `ContentInsetX` (a Tree cell
editor's alignment inset). Style: `TextColor`, `RowHeightMult`,
`OptionSpacingMult`. `SetEnabled` writes the
`Enabled` field, so `w.SetEnabled(v)` and `w.Enabled = v` agree.
