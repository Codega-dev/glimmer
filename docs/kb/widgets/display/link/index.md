# Link

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

Inline clickable text — MUI Link. Composes `Label` for text and font, adding a
hover/focus underline, keyboard activation (Enter / Space), and a `Clicked`
signal. Reach for this instead of a `Label + OnMouseDown` clone so the focus ring
and keyboard activation come for free.

**Variants:** `Underline` — `LinkUnderlineHover` (default) / `LinkUnderlineAlways`
/ `LinkUnderlineNone`.

**Key props:** colour defaults to theme Primary (override via `SetStyle`);
`SubscribeClicked`. Link embeds `Label`, so its text fields are promoted:
`Text`, `IconName` / `EndIconName`, `Align`, `Wrap`, `Truncate`, `Typography`,
`Editable`, `IconAbove`, `IconGap`, `IconSize` and `IconTint`. Constructor
`NewLink(id, text)`.

**Use when:** an inline navigational or actionable text run.

On activation the href routes through `nav.Open`: an app URL (`#/<page>`)
navigates in-app via the default router, a web scheme (`https://…`) opens in
the browser, and anchors / internal slugs stay with `Activated` subscribers.
See [Navigation](../../../navigation.md).

## Variants

- [Inline](inline.md) - underlined at rest.
- [Standalone](standalone.md) - plain until hovered.
