# Stepper

Part of `inputs` (catalog category `containers`) — category overview: [../index.md](../index.md).

Ordered step progress: numbered nodes + connectors (Horizontal / Vertical, linear / non-linear).

<!-- seeded from the catalog summary; not yet written up -->

## Where tall content scrolls

A page taller than the host scrolls when its root Container has `OverflowY` Auto; the host lays the page out at its own rect and never squeezes it.

## Completed steps

`SetCompletedThrough(n)` marks steps 1 through `n` complete (and clears later steps) without moving the active step; `CompletedThrough()` reads the remembered value. It also applies to steps added afterwards.

## Data states

While the first answer from a bound source is outstanding, the rail
shows skeleton step segments. A failed fetch shows a compact error
icon in the rail — its hover text is the error — and clicking it asks
the source again. A failure never shows an empty rail.
