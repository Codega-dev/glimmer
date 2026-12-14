# ToolTip

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

The MUI-style hover popup. Appears after a hover delay, anchored to its parent's
bounds (not the cursor), and escapes to the overlay layer when visible so its
tree position doesn't matter.

**Variants:** `ToolTipVariant` — `ToolTipPlain` (default inverse-surface chip) /
`ToolTipRich` (a card with optional subhead and action buttons); `Placement` —
`PlacementBottom` (default) / `Top` / `Left` / `Right`.

**Key props:** `Text`, `Placement`, `Arrow`, `HoverDelay` (frames before
showing, default 30), `LeaveDelay` (frames before hiding, default 0),
`DisableFocusListener` (anchor focus does not show it), `MaxWidth` (0 = the
theme token). Attach with
`AttachToolTip(parent, "text")` (or `NewToolTip(id, text)`).

**Use when:** brief hover help on an icon button or truncated label.

Labels and single-line text inputs host one of these automatically when their
text is dropped by the shared overflow seam (`inputs/overflow.go`) —
a lazily-created plain tooltip, beneath the widget, tracking its text. A Button
also hosts one from its `Tooltip` field (`SetTooltip`, or `b.Tooltip = "…"` in a
`.glimmer.go` `Build()`), through the same seam: the declared text wins over a
truncated label's, so one tooltip shows, and an empty field hosts none. Set it
on every icon-only button. Attach your own only for a rich tooltip or a
non-button anchor whose help text the widget cannot derive.

## Variants

- [Plain](plain.md) - short inverse-surface hint.
- [Rich](rich.md) - card with subhead and actions.
