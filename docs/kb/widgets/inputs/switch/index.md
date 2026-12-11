# Switch

Part of `inputs` — package overview: [../index.md](../index.md).

The multi-state switch: a `ButtonGroup` variant of connected Outlined
segments, single-select, starting on the first option. `Active()` is
the selected destination index; `-1` only with `AllowNone`.
`NewSwitchGroup(id, labels...)` builds one in code with 2+ destinations
(the classic Off/On pair); the `Switch` catalog variant describes the same
shape for a designer-built group.

**Variants:** the `Switch` builtin (connected Outlined, first option selected); `Size`;
`Disabled`.

**Use when:** a setting with 2+ mutually exclusive choices that takes effect
immediately. A single on/off bool without a none state is a one-destination
`Checkbox`.

Bindable output: `checked` (bool) — the switch registration's bindable checkedness, subscribed via `SubscribeChanged`; a condition refs it as `<id>.checked`.
