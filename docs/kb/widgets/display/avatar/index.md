# Avatar

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

A small portrait — initials or an icon — inside a circular, rounded, or square
frame. An icon avatar doubles as MUI's "icon in a coloured frame" badge.

**Variants:** `Variant` — `AvatarCircular` (default) / `AvatarRounded` /
`AvatarSquare`. Icon takes precedence over Label when both are set: an
unknown Icon yields to the initials, and with no Label the missing-icon
glyph is drawn.

**Shape:** `AvatarCircular` is a true circle in every theme (the Pill role
resolved against the avatar's own size), never the theme's rounded square;
`AvatarRounded` follows the theme's global Shape unless `Style().BorderRadius`
pins a radius; `AvatarSquare` stays square.

**Size:** `Size` drives the box — the intrinsic minimum follows it, so a
direct `Size` write, `SetSize`, and the catalog `Size` field all agree on the
measured size. An owner's own `SetMinSize` is never overwritten. The frame is
painted centred when the layout bounds exceed it.

**Colour:** without an explicit `Fill` the frame takes one of 20 tones from
the theme's categorical palette (`Tokens.Categorical`, the same ten hues chart
series and label tags read) by a stable hash of its label: tones 1–10 are each
palette slot's **Soft** fill with its **Ink** initials, the pair a label tag of
that slot paints; tones 11–20 are a second strength of the same hues (the
slot's Strong mixed into `Surface` at 0.48 in light, 0.16 in dark) with the
Strong hue moved until its initials read 4.5:1. Every tone sits within
1.15–2.5:1 of `Surface`, so none is invisible and none is loud, and the
initials are at least 4.5:1 on every tone in both themes. With no label, or
with `AutoColorOff`, the frame is `Primary`; on `Primary` or an overridden
`Fill`, initials pick whichever of `OnPrimary` and `OnSurface` has the higher
WCAG contrast ratio against the fill (ties go to `OnSurface`).

**Ring:** the `Ring` / `RingUnits` style fields paint a separating ring
**inside** `Size`: the whole frame is filled in `Ring` (unset = `Surface`),
then the avatar's own fill and its initials or icon sit in the inner frame,
inset by `Space(RingUnits)` on every side (the Circular inner frame stays a
true circle; Rounded's corner shrinks by the ring). `RingUnits` 0, the
default, paints no ring and renders exactly as before. A small ringed avatar
— an inner frame under twice the Body line height — draws its initials in the
bold `Caption` role, the same size for every label, so they stay clear of a
circle overlapping its edge. [AvatarGroup](../avatar-group/index.md) sets both on
every circle of its stack.

**Key props:** `Label` (initials), `Icon`, `Size` (default 40), `AutoColorOff`
(use the neutral container tone instead of a hash-derived background),
`Ring` / `RingUnits` (separating ring, off by default).
Constructor `NewAvatar(id, label)`.

**Use when:** user/person chips, list-row leading portraits. For several
people on one record (assignees, watchers), use an
[AvatarGroup](../avatar-group/index.md).
