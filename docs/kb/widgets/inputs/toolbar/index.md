# Toolbar

Part of `inputs` — package overview: [../index.md](../index.md).

A single-row command bar composed of **sections**: `ButtonGroup`s (each
with its own selection model — exclusive destinations, `MultiToggle`, or
actions), embedded field widgets, and dividers. `NewToolbar(id)`.

**Sections, not buttons.** A toolbar is a list of groups, not a big
group: some clusters are mutually exclusive, others multi-toggle, others
plain actions — one rail-wide selection model cannot hold all three.
Sections are the bar's children in order; dividers (`AddDivider`) split
them. Embedded widgets (a zoom `ComboBox`, a `FontPicker`, custom
controls) mount as sections too and never fold — a control with no menu
representation stays, bounding the bar's minimum width.

**Narrow widths:** group-aware, content-driven collapse — the bar never
wraps and never paints past its edge. Each section carries a priority
(`AddSection` / `SetSectionPriority`; negative pins the fixed head);
narrowing folds the lowest-priority sections first, ties
rightmost-first. A spilled section hides trailing buttons into the ⋮
menu (each pick re-fires the button's own click); a compacted section
hides wholly behind one [IconDropdown](../icon-dropdown/index.md) bound
to its options. Toggle clusters compact, action runs spill; dividers
with no visible section on either side hide themselves so a folded tail
leaves no stray rule. Past the hard minimum (pinned head + embedded
widgets) the remainder overpaints rather than dropping controls.

**Variants:** `Docked` (flat, fused with its surface) and `Floating`
(raised tonal fill plus a discrete shadow at `Elevation` 2 — the
semi-flat model in [Elevation](../../../elevation.md)). Both pin only
elevation-driven style slots, so theme edits cascade. `Fill` /
`Elevation` / `GapMult` / `PadMult` are `Style` fields; section
priorities and collapse modes are code-built (fold order, not look).

**Use when:** an editor or app command bar whose clusters have different
selection models and whose width varies. For a single-model rail of
buttons, reach for [ButtonGroup](../button-group/index.md) instead —
the toolbar composes groups, it doesn't replace them.
