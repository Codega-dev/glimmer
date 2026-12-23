# Breakpoints and responsive behavior

glimmer sizes to its granted constraints, not to the window — but sometimes a
widget must *change shape* below a width, not just shrink. This page collects
the project's size stops: the named viewport tiers, the three consumption
patterns, and what's still missing.

## The tiers

`core.Breakpoint` names five viewport-width tiers on MUI's xs/sm/md/lg/xl
scale: `BpXs` … `BpXl`, separated by `BreakpointSm = 600`, `BreakpointMd =
900`, `BreakpointLg = 1200`, `BreakpointXl = 1536` (vars, so a host can
retune). `BreakpointFor(c)` classifies a constraint window (`MaxW <= 0` reads
as unbounded → `BpXl`); `IsBelow` / `IsAtLeast` are the predicate forms. The
tiers describe *granted width*, never the screen — a dialog and a page read
different tiers from different constraints in the same frame.

## Three patterns

**Whole-subtree swap** — `layout.Responsive` picks one child by constraint
width (`Below(maxWidth, child)` cases plus a `Default`; only the active child
appears in `Children()`, so dispatch and paint see one subtree). This is the
mechanism behind the responsive date/time pickers, which switch Desktop and
Mobile flavors at 600dp. Reach for it when narrow and wide are genuinely
different widgets.

**Content-driven fit** — measure the content against the granted width and
degrade in place, with no tier involved. `ButtonGroup.CollapseToMenu` folds
trailing entries into a `⋮` menu when the rail doesn't fit; Tree's
`ActionsOverflow` (`ActionsOverflowNarrow`) folds action columns into a `⋮` kebab
column under the same rule (fold when the granted width is smaller than the
data columns' minimum widths plus the action columns' natural widths,
re-decided on every layout); Tree's soft
content columns yield and ellipsize for the same reason. Reach for it when the
content is the same widget at every width and only the *overflow policy*
changes.

**Content-driven columns** — the auto-fit grid (`layout.NewAutoGridLayout`, see
[Layout](layout.md)§Grid): the column count follows the granted width from a
minimum column width (a Space multiple), `Span n` or `SpanFull` per child, with
no tier involved. Reach for it for card grids and dashboards: the same cards at
every width, only the number per row changes.

The three compose: a page can swap subtrees at a tier *and* collapse a bar by
fit inside either subtree. Don't force content-fit problems through tiers (a
three-button bar doesn't care about 600dp) and don't force shape changes
through fit (a calendar popup is a different widget, not a folded one).

## Missing

- **Per-tier grid overrides** are not built: a grid item cannot yet change its
  Span, visibility or order at a named tier. The auto-fit grid covers card
  grids without them; tier overrides on top of it are a possible follow-up,
  and files carry no breakpoints today.
- **No consumer reads the tiers**: `BreakpointFor`, `IsBelow` and `IsAtLeast`
  have no production caller. The responsive date/time pickers use
  `layout.Responsive` with a direct 600dp threshold, and the demo and shot
  harnesses use it with `BreakpointSm`. Fixed-width hosts have had nothing to
  respond to, so nothing outside glimmer has needed the tiers — until a host
  does, they serve glimmer demos and tests only.

## See also

- [Layout](layout.md) — the `Responsive` algorithm, the grid section, and the
  containment guarantee.
- [Shape & density](shape-and-density.md) — the size scale stops pair with.
- [Dialog](widgets/dialogs/dialog/index.md) — `MaxWidthVariant`, the other
  named width stops.
- [ButtonGroup](widgets/inputs/button-group/index.md) — `CollapseToMenu`,
  the content-fit pattern.
