# Chip

Part of `inputs` — package overview: [../index.md](../index.md).

A compact label, optionally with a leading icon and a trailing delete
affordance. Backed by `Button` for the pill + state-layer machinery.
`NewChip(id, label)`; a tag is one line: `NewLabelChip(id, text, slot)`.

Backed by `Button`, the chip's catalog also carries the button's fields:
`Align`, `Editable`, `Flat`, `FullWidth`, `IconAbove`, `Loading`, `Size`,
`Truncate`, `Typography`, `Variant` (the button treatment underneath the
chip look) and `Wrap`; the icon fields `IconName` / `EndIconName` with
`Tooltip`, `IconGap`, `IconSize`, `IconTint` and `SuppressTabIndicator`; and
the `BorderWidth` / `Elevation` style overrides. The chip's text is the
catalog field `Label`.

**Variants** (`ChipVariant`; Filled is 0 and Outlined 1, so saved files keep
their meaning; Soft and Label were appended):

| Variant | Paints | Use it for |
|---|---|---|
| `ChipSoft` | the `Color` role's pale `*Container` fill under its `On*Container` ink, no ring | **status in tables**: the status chip, at `ChipSizeSmall` in a Tree / Table cell. Reads at a glance without shouting; the pale fill separates from the page about as much as a Label chip's. |
| `ChipLabel` | palette slot `Slot`'s categorical tone: its `Soft` fill under its `Ink` (≥ 5:1), no ring; `Color` is ignored | **tags**: one hue per category, the same hue that slot's chart series and avatar wear, so a tag never reads as a status. `NewLabelChip(id, text, slot)` builds a Small Label chip; `Slot` wraps modulo 10. |
| `ChipOutlined` | a transparent body under a 1dp ring; ring and label in the role's `On*Container` | **filters** and selected values: a quiet, clickable choice. |
| `ChipFilled` (default) | the role's saturated fill under its on-colour (`OnError`, `OnPrimary`, …) | **emphasis**: the one chip in a region that must stand out. |

Size `ChipSizeMedium` (32dp) / `ChipSizeSmall` (24dp). Filled, Soft and
Label are pills (radius = height/2); Outlined uses the button corner shape
(the theme's Shape token, Soft = 8px).

**Color** (`WidgetColor`, default `WidgetColorDefault`): Primary, Success,
Warning, Error, Info, or the neutral Default.

- **The neutral default is visible.** A Default Filled or Soft chip's body
  is `OnSurface` at `render.SoftContainerOpacity`: a grey wash that follows
  whatever surface it sits on (≈1.35:1 on the light page, 1.5:1 on dark)
  under `OnSurface` text. Its hover, pressed and checked states add
  `StateHoverOpacity` / `StatePressedOpacity` / `StateSelectedOpacity` to
  that opacity rather than layering a state colour over a translucent
  fill. A Default Outlined chip keeps the `Outline` ring and an
  `OnSurfaceVariant` label.
- **The On\*Container rule.** A status colour drawn as text or a border on
  a surface (Outlined's ring and label, Soft's label) is the role's
  `On*Container` token (`OnWarningContainer`, …), which reads at 4.5:1 on
  its container and on every surface tone. The saturated role is only ever
  a fill, under its on-colour; amber text on the page would not read.
  Primary has no container token, so its soft pair is derived by the same
  rule (Primary mixed over the page; Primary moved toward `OnSurface`
  until it reads as text).

**Use when:** filters, tags, selected values, statuses. Independent
`Clickable` (fires `Clicked`) and `Deletable` (renders an X, fires
`Deleted`) flags. A selected chip paints its fill only, with no outline,
in every variant; the outlined variant's resting outline belongs to the
unselected state (see below). **Inside Tree / Table cells, set
`ChipSizeSmall`.**

## Status chips and Tone

`NewStatusChip(id, label, icon, tone Tone)` builds a `ChipSoft` / `ChipSizeSmall` chip keyed to one of the six `Tone` values (`ToneNeutral`, `ToneInfo`, `ToneSuccess`, `ToneWarning`, `ToneError`, `TonePrimary`). The tone selects a chip's soft fill and its text/icon ink:

| Tone | WidgetColor | Fill (soft) | Text/icon ink (onSoft) |
|---|---|---|---|
| `ToneNeutral` | `WidgetColorDefault` | `OnSurface` wash at `SoftContainerOpacity` | `OnSurface` |
| `ToneInfo` | `WidgetColorInfo` | `InfoContainer` (pale blue) | `OnInfoContainer` |
| `ToneSuccess` | `WidgetColorSuccess` | `SuccessContainer` (pale green) | `OnSuccessContainer` |
| `ToneWarning` | `WidgetColorWarning` | `WarningContainer` (pale amber) | `OnWarningContainer` |
| `ToneError` | `WidgetColorError` | `ErrorContainer` (pale red) | `OnErrorContainer` |
| `TonePrimary` | `WidgetColorPrimary` | `SoftOver(Surface, Primary)` (derived) | `TowardContrast(Primary, OnSurface)` (derived) |

- **Soft chip (`ChipSoft`):** body paints the role's `*Container` pale fill; label draws in the role's `On*Container` token (`OnInfoContainer`, `OnSuccessContainer`, …) so the pair always meets contrast. Primary has no container token; its soft pair is derived by mixing Primary over the page and moving it toward `OnSurface` until it reads as text.
- **Icon column in a Tree / Table:** `ValueIcon.Tone` tints the icon ink through the same `On*Container` token when `ValueIcon.Color` is zero (`ToneNeutral` keeps the column's text tone).

`ValueIcon.Tone` on a chip column selects the chip's soft fill; the chip variant writes the `onSoft` text automatically via the existing chip label-text path. `ValueIcon.Tone` on an icon column tints the icon ink when `ValueIcon.Color` is zero (`ToneNeutral`, the zero value, keeps the column's text tone).

**Kanban usage.** A Kanban board maps a record's status field to a `Tone` and passes it to `NewStatusChip` so each lane shows a colour-coded pill:

```go
statusTone := func(s Status) inputs.Tone {
    switch s {
    case StatusOpen: return inputs.ToneInfo
    case StatusDone: return inputs.ToneSuccess
    case StatusBlocked: return inputs.ToneError
    case StatusReview: return inputs.ToneWarning
    default: return inputs.ToneNeutral
    }
}
chip := inputs.NewStatusChip("status-"+id, statusLabel, statusIcon, statusTone(rec.Status))
```

## Selectable (filter) chips

A row of filters ("Mine / Open / This week") shows which are on by making
each chip selectable. Selection is a **state** of any chip, not a
`ChipVariant`: set `Checkable` (catalog feature "Selectable") and
`Clickable`, and a click toggles `Checked()`. The builtin **`Filter`**
variant (the Material 3 filter chip) pins exactly that shape:
`ChipVariant = Outlined`, `Checkable = true`, `Clickable = true`, with the
inspector narrowed to Label, Icon, Checked, Color and ChipSize.

While `Checkable && Checked()` the chip, whatever its variant:

- fills with the `Color` role's saturated fill under its on-colour (the
  Filled look). The neutral `WidgetColorDefault` takes **Primary /
  OnPrimary**, since a grey selected chip would not read as selected;
- draws **no outline**: the fill is the one active signal;
- leads with the **check** glyph (`theme.IconCheck`) in place of its own
  `Icon`; deselected, its `Icon` returns. The icon slot is the same size
  either way, so a chip with an `Icon` keeps its label in place, and one
  without grows by the slot when selected (the chip owns its width);
- hovers / presses with `render.HoverColor` / `render.PressedColor` of the
  selected fill.

An explicit `Fill` / `TextColor` still wins over the role.

`Checked` is a bindable data field ("Selected"): the catalog declares a
`checked` bool input through `SetChecked`, so a record column can drive it.
There is no extra signal: a click toggles the state **before** `Clicked`
publishes, so a wire reads `Checked()` from its `Clicked` handler.
Single-select among a group of chips is the host's wire; there is no chip
group widget.
