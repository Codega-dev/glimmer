# Spacer

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

An empty flex spacer that pushes siblings apart by claiming the layout's leftover
space. Direction-agnostic: it grabs leftover width in a horizontal layout,
leftover height in a vertical one, and both otherwise. There is no separate H/V
spacer.

**Variants:** none.

**Key props:** `InDesigner` (paints a spring placeholder while authoring; always
false at runtime). Constructor `NewSpacer(id)`.

**Use when:** distributing space — pushing a trailing button to the right, or a
footer to the bottom.

## Variants

- [Default](default.md) - flexible gap along the parent's main axis.
