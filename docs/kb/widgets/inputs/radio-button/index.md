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
