# StackedWidget

Part of `inputs` (catalog category `containers`) — category overview: [../index.md](../index.md).

Single-active-page stack (Qt's QStackedWidget). TabView composes one internally.

<!-- seeded from the catalog summary; not yet written up -->

## Variants

- [Default](default.md) - one active page at a time.

## Where tall content scrolls

A page taller than the host scrolls when its root Container has `OverflowY` Auto; the host lays the page out at its own rect and never squeezes it. TabView and Stepper pages follow the same rule.
