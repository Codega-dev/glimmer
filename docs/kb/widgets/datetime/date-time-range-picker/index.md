# DateTimeRangePicker

Part of `datetime` — package overview: [../index.md](../index.md).

Start/end moment pair for spans that cross days. MUI X DateTimeRangePicker.

**Variants:** [`Picker`](picker.md) â€” two `DateTimeField`s side by side, start and
end (the resting look). The widget composes fields rather than painting, so there
is no scalar of its own to pin; the variant names the form and anchors descendant
styling.

**Responsive row:** Start and End share one row with a `Space(2)` gap, in three
arrangements. Wide (room for both natural widths plus the gap): side by side at
their natural widths, as before. Narrower: both fields split the row equally
with the gap kept, down to the width each field needs to show its longest value
(its placeholder pattern plus its own padding and icons, derived from the
field). Narrower still (below two such minimums plus the gap): End stacks under
Start with the same gap, each as wide as the picker. `Measure` reports the
arrangement chosen for the given `MaxW` (the side-by-side size with no `MaxW`);
the picker's minimum width is one field's minimum, and its minimum height is
the height of the arrangement at the width it is measured for: one field's
height while the fields sit side by side or share the row, both fields' heights
plus the gap once they stack. The picker sets both through SetMinSize,
derived from the fields and the row. The row is a plain container
(theme.ContainerPlain, no padding of its own), as DateRangePicker's Desktop
row is, and each field keeps its segments inside its frame at whatever rect it
is given.

**Catalog fields:** `Value`; features the shared `Variant`, `Size`, `Enabled`, `ReadOnly`.

<!-- seeded from the catalog summary; not yet written up -->
