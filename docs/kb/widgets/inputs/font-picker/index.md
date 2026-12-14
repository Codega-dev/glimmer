# FontPicker

Part of `inputs` — package overview: [../index.md](../index.md).

A `ComboBox` (in its autocomplete variant) pre-wired for font-family selection:
each dropdown row previews in its own typeface. `NewFontPicker(id)`.

**Variants:** inherits ComboBox's. Self-contained over three bundled families;
a host can extend it with a catalog-backed `QuerySource` for downloadable
Google fonts.

**Use when:** letting the user choose a font.

**Catalog fields.** Every property a page saves is a catalog field under its Go name ([how a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
Fields: `Label`, `Placeholder`, `Selected`. Features: `FreeSolo`, `Multiple`,
`Clearable` (on by default, as for every editable combo), `SortOptions`,
`ChipDisplay`, `CreateNew`, `OpenAbove`. Style: `MinWidth`, `RowHeight`. These
are ComboBox's fields of the same names.

## Variants

- [Default](default.md) - font field with previews.

---
