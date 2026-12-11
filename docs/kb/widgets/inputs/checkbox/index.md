# Checkbox

Part of `inputs` — package overview: [../index.md](../index.md).

Multi-select option list with the M3 box indicator. `NewCheckbox(id, options)`.

**Variants:** Size Medium (18dp box) / Small (14dp box); Color tints the checked
fill (default Primary).

**Use when:** independent on/off choices. Supports an indeterminate state per row.

Bindable output: `checked` (bool) — read via `Checked()`, subscribed via `SubscribeChanged`; a condition refs it as `<id>.checked`.
