# TabView

Part of `inputs` (catalog category `containers`) — category overview: [../index.md](../index.md).

Tab strip plus stacked content (Standard / FullWidth / Inline / Stepper).

<!-- seeded from the catalog summary; not yet written up -->

## Closable

`Closable` reserves a close slot at each tab's right end — a 16px × button
inset 4px from either edge — but nothing about a tab's extent depends on
hover or selection: tab widths, close-button bounds and hit regions stay
fixed, so no tab shifts under the pointer. The slot shows only where it is
used: the active tab always shows its × (its reserved slot is never
empty), a tab shows one while the pointer hovers either half of it, and a
visible badge claims the slot. A pointer that cannot hover — a finger on a
touch screen — has no hover to reveal the × with, so every closable tab
shows its × there instead; where a tab also has a badge, the × wins the
slot, exactly as on hover. The label button spans the whole tab at
rest, so its text centres on the tab; on the active or hovered tab — or one
whose badge claims the slot, or any closable tab without hover — it ends
before the slot instead.

## Strip menu

`SetStripMenu(icon, tooltip, items)` shows a second strip-end button for a
menu the host owns (a recently closed list, say): the button opens `items`
on click and reads them again on every open, so a later call replaces what
it shows. It sits before the "+": on a horizontal strip it takes the slot
to the left of the "+", on a vertical rail the slot above it; with no "+"
it takes the end slot itself. An empty list hides the button and frees its
space.

## Hidden entries

`SetTabHidden(idx, true)` removes an entry from layout, paint and hit-testing in both the vertical rail and the horizontal strip, in every variant, while keeping its index and every per-entry setting (icon, tooltip, badge, click handler) intact; `SetTabHidden(idx, false)` restores it. A hidden entry takes zero space in the horizontal strip just as in the vertical rail: it reserves no label, close-slot or badge width, receives no FullWidth share, and is skipped by scrolling and hit-testing. Use it for entries that exist only in some states (for example a voice entry that exists only while voice commands can run). Hiding the active destination selects the nearest visible destination; hiding an action entry leaves `Active()` unchanged.

## Action entries' on state

`SetActionOn(idx, true)` draws an action entry (added via `AddActionTab` / `AddMenuAction`) in the selected treatment a destination tab gets when active — the same indicator geometry and state-layer constant — without changing `Active()` or the stack page. Use it for an action that is engaged, such as a microphone while listening. It does nothing for a destination index.

## Inline

The **Inline** variant is for tabs that are one section of a longer page, such
as Comments and History under a ticket. It paints no strip, content surface or
frame, so the page behind it shows through, and it is as tall as the open tab.
The other horizontal shapes keep room for the tallest tab, which suits a panel
of fixed size and leaves a blank stretch in a page that scrolls as one column.

## Where tall content scrolls

A page taller than the host scrolls when its root Container has `OverflowY` Auto; the host lays the page out at its own rect and never squeezes it. The tab strip itself pans on wheel and chevrons when its headers overflow (`ScrollsX` / `ScrollsY` report it). A tab that becomes the active one, whoever selected it, is panned into sight.

## Count badge

`SetTabBadgeCount(idx, n)` shows a count badge on tab `idx` for `n > 0` (updating an existing count badge in place, replacing a non-count badge); `n <= 0` detaches it. Read it back with `TabBadgeCount(idx)`.

## Data states

While the first answer from a bound source is outstanding, the strip
shows skeleton tab segments. A failed fetch shows a compact error
icon in the strip — its hover text is the error — and clicking it asks
the source again. A failure never shows an empty strip.
