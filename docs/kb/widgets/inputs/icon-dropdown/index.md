# IconDropdown

Part of `inputs` — package overview: [../index.md](../index.md).

A space-conserving selector: one icon button showing the active option;
clicking it opens a menu of every option. `NewIconDropdown(id)`, options
via `AddOption` (icon + label + click).

**Variants:** none — selection is widget state (`Selected`, `Select`),
observed via `SubscribeChanged`. The bindable value is the selected
option's label (`Value` / `SetValue`, mirroring ComboBox); indices stay
widget state.

**Use when:** a mutually-exclusive cluster must read as one slot instead
of N (text alignment, line spacing) — standalone, or as the compact
representation of a collapsed [Toolbar](../toolbar/index.md) section,
which binds one per compacted group and syncs it from the group's
selection. Picks re-fire the option's own click (or the section button's),
so the menu is a detour, never a second path.

**Read state.** At `core.AccessRead` (own or inherited) the selected option's icon shows at full strength inside the same faint `OutlineVariant` ring a read-only text field has, clicks and keys open no menu and change nothing, and no hover or press layer paints; a disabled dropdown that is also read looks disabled.

## Variants

- [Default](default.md) - one icon button over an options menu.
