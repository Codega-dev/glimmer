# FAB

Part of `inputs` — package overview: [../index.md](../index.md).

Floating Action Button — a circular (or pill, when extended) primary-action
affordance backed by an icon. `NewFAB(id, iconName)`.

**Variants:** colour — `FABSurface` (default), `FABPrimary`, `FABSecondary`,
`FABTertiary`. **Size:** `FABSizeSmall` (40dp), `FABSizeMedium` (56dp, default),
`FABSizeLarge` (96dp). Calling `SetLabel(text)` switches to the **Extended FAB**
(icon + trailing label, fixed 56dp height).

Backed by `Button`, the FAB's catalog also carries the button's fields:
`Align`, `Checkable`, `Editable`, `Enabled`, `Flat`, `FullWidth`,
`IconAbove`, `Loading`, `Size`, `Truncate`, `Typography`, `Variant` and
`Wrap`; `IconName` / `EndIconName`, `Tooltip`, `Text` (the embedded button's
label — the extended pill's text is the `Label` field), `IconGap`,
`IconSize`, `IconTint`, `SuppressTabIndicator`, `BorderColor` and
`BorderWidth`.

**Use when:** the single most important action on a screen.

## Variants

- [Small](small.md) - compact circular FAB.
- [Standard](standard.md) - regular circular FAB.
- [Large](large.md) - prominent circular FAB.
- [Extended](extended.md) - pill FAB with a label.
