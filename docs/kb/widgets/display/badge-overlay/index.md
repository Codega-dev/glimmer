# BadgeOverlay

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

A host widget with a count or dot badge floated on one of its corners: the
bell with an unread count, an avatar with a presence dot. `NewBadgeOverlay(id,
host, badge)` composes exactly one host and one `Badge`; a nil host leaves the
overlay empty (it measures zero and draws nothing) and a nil badge becomes a
fresh Count badge, so the constructor never dereferences a nil pointer.

**Use when:** the badge rides a host element and the host should not have to
position it. For a bare indicator the host places itself, use [Badge](../badge/index.md);
TabView paints its own tab badges, for instance.

## Variants

- **`Count`** (default) — numeric pill on the host's corner; pins the badge to
  its Count form.
- **`Dot`** — binary dot on the host's corner; pins the badge to its Dot form.

The variant only pins `BadgeVariant`; it names the form and anchors
descendant styling. Both are set through `SetBadgeVariant` at runtime.

## Fields

The catalog groups them as follows (Fields, then Features, then Style):

| Group | Name | Default | What it does |
|---|---|---|---|
| Fields | `Count` | 0 | Unread count on the badge, forwarded to the badge; 0 hides it. Set with `SetCount`, read with `Count`. |
| Features | `BadgeVariant` | `BadgeCount` | Dot or Count form; forwarded to the badge. |
| Features | `Max` | 0 | Optional cap; a count above it renders as "Max+". 0 means no cap. |
| Features | `Anchor` | `BadgeTopRight` | The host corner the badge rides (`BadgeTopRight`, `BadgeTopLeft`, `BadgeBottomRight`, `BadgeBottomLeft`), along the outward 45° diagonal. |
| Features | `Overlap` | 0 | Diagonal badge offset in pixels; 0 uses `OverlapUnits`. |
| Style | `OverlapUnits` | 0 | The same offset as a spacing-grid multiple, used when `Overlap` is 0 (0 = badge centre on the corner). |
| Style | `Fill` | unset | Badge fill. Unset follows the badge variant (Primary for a dot, Error for a count). |
| Style | `TextColor` | unset | Digits of the count pill (unset = OnError). Only the count form paints text. |

Geometry: the badge's centre sits at the anchor corner shifted outward along
the diagonal by the overlap. A positive overlap pushes the badge outside the
host, a negative one pulls it inside, and zero sits its centre exactly on the
corner. The overlay's bounds match the host's, but the badge may paint outside
them, so the parent has to allocate the surrounding space.

## Signals and methods

No `Subscribe…` signal of its own: the badge is a passive indicator with no
interaction. The catalog lists one method, `SetCount(int)`, which is also the
`count` binding input.

## Keyboard

None. Nothing in the overlay is focusable or clickable; hit-testing routes
through the host.

## Children

`AddChild` / `InsertChild` push a new host *on top* of the ones it covers (they
stay parented and reachable from `AllChildren`), and `RemoveChild` uncovers the
one below, so an add followed by a remove leaves the overlay exactly as it was.
The badge is never a declared child — it is configured through the forwarded
fields above.

## Example

```go
bell := inputs.NewButton("bell", "")
bell.SetVariant(theme.ButtonIcon)
bell.SetStartIcon(theme.IconNotifications)

ov := inputs.NewBadgeOverlay("notifs", bell, nil)
ov.SetCount(5)
ov.Anchor = inputs.BadgeTopRight
ov.OverlapUnits = 0.5
root.AddChild(ov)
```

## Screenshots

The variant generator writes one page per variant with a shot per swept
setting: [Count](count.md) and [Dot](dot.md).
