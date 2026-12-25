# FontPicker

Part of `inputs` — package overview: [../index.md](../index.md).

A `ComboBox` (in its autocomplete variant) pre-wired for font-family selection:
each dropdown row previews in its own typeface. `NewFontPicker(id)`.

**Variants:** inherits ComboBox's. Self-contained over three bundled families;
a host can extend it with a catalog-backed `QuerySource` for downloadable
Google fonts.

**Use when:** letting the user choose a font.

**Footer action.** Inherits ComboBox's optional pinned action row:
`SetFooterAction(label)` shows a row pinned below the scrolling families (and
below the create-new row when both show), `FooterAction()` reads its label, and
`SubscribeFooterAction(fn)` runs `fn` once when it is activated by click or
Enter and returns a cancel function. The row stays visible whatever is typed in
the filter, including when nothing matches; activating it closes the list
without changing the selected family or typed text and without firing
`Changed` or `Select`. It is not an option and never appears in `Options`,
`Selection` or `Value`. It is styled like the create-new row with a divider
above it.

**Catalog fields.** Every property a page saves is a catalog field under its Go name ([how a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
Fields: `Label`, `Placeholder`, `Selected`. Features: `FreeSolo`, `Multiple`,
`Clearable` (on by default, as for every editable combo), `SortOptions`,
`ChipDisplay`, `CreateNew`, `OpenAbove`. Style: `MinWidth`, `RowHeight`. These
are ComboBox's fields of the same names.

## Variants

- [Default](default.md) - font field with previews.

---
