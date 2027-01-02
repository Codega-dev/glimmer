# SelectableList

Part of `inputs` — package overview: [../index.md](../index.md).

Single/multi-select option list; the base that Checkbox and RadioButton compose.

**Use when:** a custom option list needs an indicator the facades do not offer, such as radio-card tiles. For a segmented strip of adjacent options use ButtonGroup with `Segmented`.

**Catalog fields.** Every property a page saves is a catalog field under its Go name ([how a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
Fields: `Options`, `Descriptions`, `Trailing`, `OptionIcons`, `SelectedIndex`
(the saved seed; the `Selected` map is runtime state). Features: `Indicator`,
`Mode`, `Orientation`, `Size`, `Color`, `Enabled`, `StrikeOnComplete`,
`RequireSelection`, `ContentInsetX`. Style: `RowHeightMult`,
`OptionSpacingMult`, `TextColor`. A page's `Variant()` / `SetVariant()` is the `Indicator`
field under another name. `SetEnabled` writes the `Enabled` field, so
`w.SetEnabled(v)` and `w.Enabled = v` agree.

## Variants

- [Checklist](checklist.md) - checkbox rows.
- [Radios](radios.md) - radio rows.
- [Cards](cards.md) - outlined radio-card tiles.

## Data states

While the first answer from a bound source is outstanding, the list
shows skeleton option rows. A failed fetch shows the shared error line
("Could not load data.") with a "Try again" button; the button's hover
text is the error, and clicking it asks the source again. A failure
never shows an empty list.
