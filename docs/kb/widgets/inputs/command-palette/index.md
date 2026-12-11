# CommandPalette

Part of `inputs` — package overview: [../index.md](../index.md).

Filter-as-you-type command picker: a filter field over card rows, with arrows, enter and escape.

**Use when:** users jump to any command by typing part of its name.

**From the registry:** `inputs.ActionPaletteItems(reg, from)` returns one
`PaletteItem` per action available from `from` with no required parameter —
the action's label with the bound chord's text as the hint, in declaration
order. The palette itself knows no registry: feed it these rows (already
context-filtered, re-sorted recent-first by the caller) and run the picked id
through the registry.

## Variants

- [Default](default.md) - filter field over command cards.
