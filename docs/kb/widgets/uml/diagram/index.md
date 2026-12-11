# Diagram

Part of `uml` — package overview: [../index.md](../index.md).

UML class diagram canvas. No MUI counterpart.

**Variants:**

- [`Standard`](standard.md) â€” 50-unit grid, relationship labels always shown (the
  resting look). Shows every field in the inspector.
- [`Dense`](dense.md) â€” a finer 25-unit grid and relationship labels only on hover,
  for a diagram with many classes and edges. The inspector narrows to `ShowGrid`.

Each variant pins `GridSpacing` and `EdgeLabelsOnHover`, which the diagram forwards
to the `Graph` it wraps. The shots show an empty canvas, since the shot tool binds
no classes.

<!-- seeded from the catalog summary; not yet written up -->
