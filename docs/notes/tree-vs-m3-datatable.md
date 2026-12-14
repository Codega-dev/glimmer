# Tree widget vs M3 data table / MUI DataGrid — gap analysis

**Date:** 2026-06-04. M3 has no *tree* component; its closest is the **Data
table** (https://m3.material.io/components/data-tables, largely carried from
M2). The richer cross-checks are MUI's **DataGrid** and **TreeView**. This
doc compares `glimmer/lists/tree.go` (the Tree + Table + List family) against
those.

## TL;DR

The Tree is a **superset** of M3's data table and covers most of MUI
DataGrid + TreeView. M3's data table is a *presentation* component (header,
rows, sort, select, paginate); the Tree is a *data* component (hierarchy,
columns, sort, filter, resize, reorder, inline edit, windowed/lazy source,
sticky header, virtualized scroll). **Keep the power.** The only gaps worth
closing are a handful of M3 *visual* conventions, not features.

---

## Where the Tree already matches M3 (no action)

- **Selection state** ✅ — selected rows use a SecondaryContainer tonal fill
  (M3 list-selection); hover uses OnSurface @ `StateHoverOpacity` (8%);
  disabled rows OnSurface @ 12%. Exactly the M3 state-layer model.
- **Selection checkbox** ✅ — a real `inputs.Checkbox` (state layer, focus
  ring, tri-state indeterminate for mixed parents), not a painted glyph.
- **Sortable columns** ✅ — clickable headers + ▲/▼ direction caret.
- **Sticky header** ✅ — `StickyHeader` (MUI `stickyHeader`).
- **Column alignment** ✅ — `ColumnAlign` Auto/Left/Center/Right, header +
  cells locked together; Auto (the zero value) right-aligns number columns.
- **Cell padding / row tokens** ✅ — `CellPad`, `RowH`, `HeaderH` are themed.
- **Carets / icons** ✅ — chevron icons via the icon set, OnSurfaceVariant.

## Where the Tree is *more* than M3/MUI (keep — this is the value)

- **Tree hierarchy** — M3 has no tree at all; MUI's is a separate (lab)
  component. The Tree unifies tree + table + list.
- **Windowed / lazy data source** (`Source`, `Loader`, `PageLimit`,
  `srcKids` windowing) — virtualized scroll instead of pagination.
- **Column filtering** (per-column funnel + popover), **resize**, **reorder**,
  **inline cell editing** (`grid_edit.go`, `tree_columnedit.go`), per-column
  **cell-type** widgets (`CellFor`, `CellType`). These are MUI DataGrid-Pro
  territory; M3's data table has none of them.

---

## Reasonable gaps to close (all visual / small)

### 1. Zebra striping → M3 row dividers  ✅ DONE
Added a `RowSeparator` enum **{RowDividers (default), RowZebra, RowNone}**
(tree.go) + a `rowSeparator()` helper (`MinimalChrome` overrides to
`RowNone`), exposed on Tree and Table in the catalog. The default is now M3
**dividers only** — the previous behaviour drew zebra *and* dividers
together. Zebra is opt-in (`RowSeparator = RowZebra`); state layers still
compose on top.

> Spreadsheet note: column dividers (vertical gridlines) are drawn
> independently for multi-column tables, so `RowDividers` + those = a full
> grid — the spreadsheet base. Use `RowSeparator = RowDividers` (default) +
> `GridEdit = true`; do **not** route a spreadsheet through `MinimalChrome`
> (it forces `RowNone` and removes the horizontal gridlines).

### 2. Density presets
`RowH=40 / HeaderH=36` is denser than M3 (row 52dp, header 56dp). 40dp is a
fine *compact* default, but M3 names three densities.
- *Suggestion:* a `Density` enum {Comfortable 52, Standard 44, Compact 40}
  feeding `RowH`/`HeaderH` from tokens (you already have `RowHeightDense=36`
  / `RowHeightDefault=40` — add a comfortable step). Keep 40 as the default
  if that's your house density; just expose the M3 options.

### 3. Numeric columns auto-right-align  ✅ DONE
M3/MUI right-align numeric columns by default. `ColumnAlignAuto` is now the
zero value of `ColumnAlign`, and `TreeColumn.EffectiveAlign` resolves it:
Right for a "number" / "NumberInput" `CellType`, or a plain cell whose
`ValueKind` is "number" / "currency" or whose `Editor` is `EditNumber`; Left
otherwise. An explicit `ColumnAlignLeft` still means left. A right-aligned
header draws its sort caret on the title's leading side.

### 4. Sort affordance polish (verify)
M3 shows the sort arrow only on the active/hovered sortable column and pairs
it with the header. Confirm the caret only renders for the active sort column
(not all sortable headers) and uses OnSurfaceVariant. *(Looks correct in the
code; flagged for a visual pass.)*

### 5. Header typography
M3 data-table headers use the `label-large`/medium-weight title in
OnSurfaceVariant. Confirm the header text pulls the medium/label typography
variant rather than body. Small.

---

## Deliberately *not* recommended (M3 has, but the Tree's approach is better)

- **Pagination controls.** M3 data tables paginate; the Tree
  virtualizes/windows and scrolls. Virtualized scroll is the stronger choice
  for large/lazy data — don't add a paginator to the Tree. If a paginated
  surface is ever needed, compose the standalone `Pagination` widget beneath
  it.
- **Fixed M3 row height.** The Tree's `RowHeightFn` (per-row height) is more
  flexible than M3's fixed density; keep it.

---

## Spreadsheet follow-up (the real one — not zebra/dividers)

Selection is **row-level** today (whole-row `SecondaryContainer` tonal fill).
A spreadsheet wants **cell / range** selection — an active cell (you have
this via `GridEdit`'s 2px Primary cursor) plus a draggable selected *block*
of cells with a range highlight. The whole-row tonal fill would fight a cell
selection, so spreadsheet mode should either run `Selection = SelectionNone`
(let `GridEdit` own selection) or grow a cell-range model. This — not the
striping — is the substantive spreadsheet gap.

## Suggested order (remaining)

1. ~~Zebra → dividers default~~ ✅ done (`RowSeparator`).
2. ~~Numeric auto-right-align~~ ✅ done (`ColumnAlignAuto`).
3. Density enum (exposes M3's 52/44/40 without losing your default).
4. Header typography + sort-caret visual pass (verify-and-tweak).
5. (Spreadsheet) cell/range selection model — see above.

None of these touch the Tree's power features; they only bring its *default
look* in line with M3's data table.
