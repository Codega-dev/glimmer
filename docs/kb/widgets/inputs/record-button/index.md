# RecordButton

Part of `inputs` (catalog category `inputs`) — package overview: [../index.md](../index.md).

Press-and-hold voice-command affordance: a circular mic icon button that
publishes the recording gesture as signals. glimmer has no microphone access —
audio capture is the consumer's concern. This widget is pure UI: pressed-state
visuals, hold timing and pub/sub events. `NewRecordButton(id)`.

It is a [Button](../button/index.md) (the `Icon` variant with a tinted mic icon,
`Pill` shape, a 40dp square footprint), so its catalog carries the button's
fields.

**Use when:** the app knows how to capture audio. There is deliberately no
disabled state: a consumer that cannot record hides the widget rather than
showing an affordance that cannot act.

## Variants

- **`Default`** (default) — the circular press-and-hold microphone button; the
  widget has no look to vary. The recording state is not a variant: it is the
  gesture, drawn as an Error-tinted mic with a pulsing state layer and an
  elapsed mm:ss label.

## Fields

Grouped as the catalog groups them (all forwarded from Button):

| Group | Names |
|---|---|
| Fields | `IconName` (default `mic`), `EndIconName`, `Text`, `Tooltip` |
| Features | `Align`, `Checkable`, `Editable`, `Enabled`, `Flat`, `FullWidth`, `IconAbove`, `Loading`, `Size`, `Truncate`, `Typography`, `Variant`, `Wrap` |
| Style | `BorderColor`, `BorderWidth`, `Elevation`, `Fill`, `IconGap`, `IconSize`, `IconTint`, `SuppressTabIndicator`, `TextColor` |

## Signals

- `SubscribeRecordStart(func())` — a hold began.
- `SubscribeRecordStop(func(held time.Duration))` — a hold at least
  `Tokens.MotionDurationMedium` long ended; `held` is the full duration,
  including a release after dragging off the button.
- `SubscribeRecordCancel(func())` — a hold ended before that minimum (an
  accidental tap).

`Recording()` reports whether a hold is in progress. Each subscribe returns an
unsubscribe handle.

## Keyboard

No keyboard gesture: a click or Enter/Space tap has no meaning for a hold, so
the constructor clears the button's click and key handlers. The gesture is
pointer press-and-hold only.

## Example

```go
rec := inputs.NewRecordButton("voice")
rec.SubscribeRecordStart(func() { startCapture() })
rec.SubscribeRecordStop(func(held time.Duration) { stopCapture(held) })
rec.SubscribeRecordCancel(func() { discardCapture() })
root.AddChild(rec)
```

## Screenshots

The variant generator writes the Default page with its shot: [Default](default.md).
