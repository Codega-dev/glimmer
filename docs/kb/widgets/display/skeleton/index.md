# Skeleton

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

A loading-state placeholder shown while real content fetches — MUI Skeleton.

**Variants:** `Variant` — `SkeletonText` (default) / `SkeletonRectangular` /
`SkeletonRounded` / `SkeletonCircular`; `Animation` — `SkeletonAnimationPulse`
(default) / `Wave` / `None`.

**Key props:** `Width`, `Height` (0 → fill the constraint axis), `WidthUnits`,
`HeightUnits` (a value above 0 sizes that axis as a multiple of the theme's
Space unit and wins over `Width` / `Height`). Constructor `NewSkeleton(id)`.

**Use when:** content-shaped placeholders during async loads.
