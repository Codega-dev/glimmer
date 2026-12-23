# Diagram

Part of `uml` — package overview: [../index.md](../index.md).

UML class diagram canvas. No MUI counterpart.

**Variants:**

- [`Standard`](../../display/diagram/standard.md) â€” 50-unit grid, relationship labels always shown (the
  resting look). Shows every field in the inspector.
- [`Dense`](../../display/diagram/dense.md) â€” a finer 25-unit grid and relationship labels only on hover,
  for a diagram with many classes and edges. The inspector narrows to `ShowGrid`.

- [`Figure`](../../display/diagram/figure.md) — a read-only class diagram for a page:
  fits the width it is given, shows every method, has no add button and no editing.
  See [Read-only figure](../index.md#read-only-figure).

Each variant pins `GridSpacing` and `EdgeLabelsOnHover`, which the diagram forwards
to the `Graph` it wraps. The shots show an empty canvas, since the shot tool binds
no classes.

<!-- seeded from the catalog summary; not yet written up -->
