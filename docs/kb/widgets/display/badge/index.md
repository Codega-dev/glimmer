# Badge

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

A small status indicator anchored to a host widget — a dot or a numeric pill.
The host decides where to place it relative to its own bounds.

**Variants:** `BadgeDot` (binary "something is here", defaults to Primary) /
`BadgeCount` (numeric, defaults to Error, hides on zero).

A count is 16px tall (the Material 3 large badge; one digit is a 16px
circle); a dot is 6px. `SetSize` overrides either.

**Key props:** `Count`, `Max` (cap → "Max+"), `SetColor`, `SetSize`.
Constructor `NewBadge(id)`.

**Use when:** unread counts, notification dots, dirty-state markers on tabs.

## Badge on an icon: BadgeOverlay

`BadgeOverlay` (catalog `display`, constructor `NewBadgeOverlay(id, host,
badge)`) composes one host widget with one `Badge` floated along the
45° diagonal of one of its four corners — the bell-with-count, the
avatar presence dot. This is the piece to reach for when the badge
rides a host element (an icon button, an avatar, a label), as opposed
to being positioned by the host itself (TabView paints its own tab
badges).

A designed file declares the icon button, declares
`inputs.NewBadgeOverlay("Notifs", nil, nil)` (nil host leaves the
overlay empty; nil badge becomes a Count badge), `AddChild`s the button
into the overlay, and sets `Count` through the overlay's forwarded
field. The anchors are `BadgeTopRight` (the bell default),
`BadgeTopLeft`, `BadgeBottomRight`, `BadgeBottomLeft`; `Overlap`
shifts the badge centre along the outward diagonal in pixels
(positive = outside, negative = inside, 0 = centre exactly on the
corner), and the `OverlapUnits` style field offers the same shift as a
`Space` multiple for when `Overlap` is 0. The badge's `Count`,
`BadgeVariant`, `Max`, `Fill` and `TextColor` are all forwarded fields
on the overlay, each with an accessor pair (`Count`/`SetCount`,
`BadgeVariant`/`SetBadgeVariant`, …) so a designer save persists them.
Builtin variants: `Count` (numeric pill) and `Dot` (binary mark).

The overlay shows one host, the last one added: a second `AddChild`
covers the first (it stays parented, reachable from `AllChildren`), and
`RemoveChild` of the shown host brings the covered one back, so an
aborted designer drag leaves the overlay as it was. It never measures
below its host's natural size (or the largest covered host's), so a
tight parent cannot crush the icon under its badge.

`BadgeLayer` is the other badge-adjacent piece and is *not* for icon
badges: it wraps a whole content tree after the fact to annotate many
widgets at once (review marks, audit findings), without re-parenting
them. It stays a code-level tool with no catalog entry.
