# RadioButton

Part of `inputs` — package overview: [../index.md](../index.md).

Single-select option list with the M3 ring indicator. `NewRadioButton(id, options)`.

**Variants:** [Ring](ring.md) (ring + dot rows, the default) and
[Card](card.md) (outlined radio-card tiles); Size Medium (20dp ring) /
Small (16dp ring); Color.

**Use when:** one-of-N choices. For a segmented one-of-N strip use ButtonGroup
with `Segmented`. `SubscribeChanged` delivers a `RadioChangeEvent`
(index + value).

Bindable output: `value` (string) — read via `Value()`, subscribed via `SubscribeChanged`; a condition refs it as `<id>.value`.

**Read state.** At `core.AccessRead` (own or inherited) the selected ring and dot show at full strength, clicks and hover change nothing and fire no change event, and no state layer paints; a disabled widget that is also read looks disabled.

**Catalog fields.** Every property a page saves is a catalog field under its Go name ([how a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
Fields: `Options`, `Descriptions`, `Trailing`, `Value`, `OptionIcons`,
`SelectedIndex` (the saved seed; the `Selected` map is runtime state).
Features: `Variant`, `Size`, `Color`, `Mode`, `Orientation`,
`RequireSelection`, `Enabled`, `StrikeOnComplete`, `ContentInsetX`. Style:
`TextColor`, `RowHeightMult`, `OptionSpacingMult`. The saved `Indicator`
field is not a second catalog field: `Variant` addresses the same state
(Ring / Card), so `Indicator` is its alias.
