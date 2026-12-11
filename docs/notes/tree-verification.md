# Tree widget — visual verification

Each section below pairs a PNG in `shots/` with the state the variant
claims to demonstrate. Skim every section and flag any whose **Expect**
does not match the rendered image. Only after sign-off does the matching
PNG become a regression golden under `glimmer/inputs/testdata/tree_goldens/`.

## tree-empty

![tree-empty](shots/tree-empty.png)

**Config:** Tree with no rows; just header strip.

**Expect:** 1 header strip with column title 'Name'; body is empty Surface; outer border visible.

## tree-3rows-flat

![tree-3rows-flat](shots/tree-3rows-flat.png)

**Config:** 3 flat rows under hidden root, no nesting, default chrome.

**Expect:** Header 'Name'; 3 rows: 'Apple', 'Banana', 'Cherry' with zebra stripe on row 2 (Banana).

## tree-3rows-nested

![tree-3rows-nested](shots/tree-3rows-nested.png)

**Config:** 3 rows under hidden root; middle row 'Banana' expanded with 2 children (Cavendish, Plantain).

**Expect:** 5 visible row bands: Apple, Banana (caret ▼), >Cavendish indented, >Plantain indented, Cherry.

## tree-deep-nested

![tree-deep-nested](shots/tree-deep-nested.png)

**Config:** 3 levels deep, all expanded; tests indent stacking on column 0.

**Expect:** 6 visible bands: A, >B, >>C, >>>D, >>>E, F. Each level indented 16px more than its parent.

## tree-many-rows-scrolled

![tree-many-rows-scrolled](shots/tree-many-rows-scrolled.png)

**Config:** 30 rows with ScrollY=120 (3 rows scrolled off the top).

**Expect:** Header 'Item'; first visible body row reads 'Item 03' (rows 0–2 scrolled off); rows continue past viewport bottom.

## tree-overflow-auto

![tree-overflow-auto](shots/tree-overflow-auto.png)

**Config:** 30 rows with OverflowY=OverflowAuto and a fixed 160px height — the Tree scrolls itself instead of growing and making its container scroll.

**Expect:** A 160px-tall table, not a 30-row one: header 'Item' pinned, rows clipped at the band's bottom edge, and a scrollbar gutter down the right inside the frame with the thumb parked at the top. The last column stops short of the gutter.

## tree-columns-scrolled-x

![tree-columns-scrolled-x](shots/tree-columns-scrolled-x.png)

**Config:** Four pinned 160px columns in a 320px viewport with ScrollX=240 (columns overflow rather than being crushed; the host scrolls).

**Expect:** Leftmost 80px is the empty tail of 'Second' (its title and 'beta' cells scrolled off); then 'Third'/'gamma' in full and 'Fourth'/'delta' clipped at the right edge. Dividers line up with the cells; nothing paints outside the frame.

## tree-wrapped-rows-header-floor

![tree-wrapped-rows-header-floor](shots/tree-wrapped-rows-header-floor.png)

**Config:** Long wrapping descriptions beside a narrow-valued 'Severity' column — the two clipping regressions in one frame.

**Expect:** Every header reads in full ('Severity' is NOT cut to 'Severit'); every wrapped line of both the name and the description is fully visible, including the last one — no line is sliced by the row below or by the row's own bottom edge.

## tree-selection-single

![tree-selection-single](shots/tree-selection-single.png)

**Config:** Single-select mode; row 'Banana' selected.

**Expect:** Header 'Name'; 3 rows; 'Banana' has the M3 pressed-state overlay (slight tint over Surface).

## tree-selection-multi

![tree-selection-multi](shots/tree-selection-multi.png)

**Config:** Multi-select mode; rows 'Apple' and 'Cherry' selected (non-contiguous).

**Expect:** Header 'Name'; 3 rows; both 'Apple' and 'Cherry' have the selected state overlay; 'Banana' between them is unselected.

## tree-selection-none

![tree-selection-none](shots/tree-selection-none.png)

**Config:** Selection disabled; clicks do not produce a selection overlay.

**Expect:** Header 'Name'; 3 rows; no overlay on any row (display-only Tree).

## tree-table-mode

![tree-table-mode](shots/tree-table-mode.png)

**Config:** SuppressHierarchy=true + HideRoot=true (Table preset). 3 rows, 2 columns.

**Expect:** Header 'Name | Size'; 3 rows; no caret column, no indent reservation; cells start at the column edge.

## tree-embedded

![tree-embedded](shots/tree-embedded.png)

**Config:** TreeEmbedded variant — flat header + Soft (rounded) container, for a table embedded in editor prose.

**Expect:** No filled header band (title row + bottom rule only); rounded outer corners; hairline row dividers; 3 rows, 3 columns.

## tree-colorfield-cells

![tree-colorfield-cells](shots/tree-colorfield-cells.png)

**Config:** ColorField value cells in a tree — the inspector's Style table. Fields auto-bare inside the grid.

**Expect:** Each value cell shows swatch + '#' + full 8-digit hex on ONE baseline, no outline box around the field; taller rows keep the swatch vertically centred with the hex.

## tree-list-mode

![tree-list-mode](shots/tree-list-mode.png)

**Config:** HideRoot+SuppressHeader+SuppressHierarchy (List preset). Single-column flat list.

**Expect:** No header strip; 4 rows fill from the top edge; alternating zebra stripe; outer border framing the whole widget.

## tree-menu-mode

![tree-menu-mode](shots/tree-menu-mode.png)

**Config:** MinimalChrome=true (Menu preset) with dense rows (32px). No zebra stripe, no row dividers.

**Expect:** 4 rows fill the widget top-to-bottom with no slack below 'Delete'; all rows the same Surface color (no zebra); no horizontal divider between rows; outer border present.

## tree-1col

![tree-1col](shots/tree-1col.png)

**Config:** Single stretch column with 3 rows (HideRoot).

**Expect:** Header 'Title' spans full width; 3 rows fill the column.

## tree-3col

![tree-3col](shots/tree-3col.png)

**Config:** 3 columns Name/Size/Modified, all marked Sortable (header clickable).

**Expect:** 3 column headers separated by vertical dividers; no sort caret (no active sort column).

## tree-3col-sorted-asc

![tree-3col-sorted-asc](shots/tree-3col-sorted-asc.png)

**Config:** Same as tree-3col but SortColumn=1, SortDir=SortAsc (▲ caret on Size).

**Expect:** 'Size' header shows ' ▲' caret immediately after the title text; other headers unadorned.

## tree-3col-resizable

![tree-3col-resizable](shots/tree-3col-resizable.png)

**Config:** First two columns marked Resizable (drag-to-resize on right edge).

**Expect:** 3 column headers; vertical dividers between cols 0–1 and 1–2 are interactive (no special chrome — looks identical to tree-3col).

## tree-datagrid-filter-active

![tree-datagrid-filter-active](shots/tree-datagrid-filter-active.png)

**Config:** Datagrid with ShowFilter; the Size column has an active Contains="KB" filter.

**Expect:** Only the Size column shows a funnel, Primary-tinted (active filter); Name and Modified have none. Only the 2 KB-sized rows show — the MB row is filtered out.

## tree-datagrid-narrow-cols

![tree-datagrid-narrow-cols](shots/tree-datagrid-narrow-cols.png)

**Config:** Datagrid: wide stretch column + two fixed 80px columns, every column filtered, + Add column + Deletable reservations active.

**Expect:** Every header shows a Primary-tinted funnel, right-aligned one slot in from the column edge (the hover-gated ⋮ slot); the two 80px columns included; titles are clipped before the funnel.

## tree-column-menu

![tree-column-menu](shots/tree-column-menu.png)

**Config:** Datagrid with ShowSort + ShowColumnAlign + ShowColumnType + ShowFilter; the Name column's ⋮ menu is open.

**Expect:** A menu drops below the Name header: Sort ascending / Sort descending, divider, Align left (✓) / Align center / Align right, divider, Cell type…, divider, Filter…. Every label shares one left edge; the menu surface has rounded corners and a soft drop-shadow.

## tree-column-menu-clamped

![tree-column-menu-clamped](shots/tree-column-menu-clamped.png)

**Config:** Right-click on the Modified header 12px from the canvas's right edge — the at-cursor column menu would overflow the viewport.

**Expect:** The column menu opens but is clamped: its right edge sits flush inside the canvas's right edge instead of being painted half off-screen. Same item set as tree-column-menu.

## tree-column-menu-celltype

![tree-column-menu-celltype](shots/tree-column-menu-celltype.png)

**Config:** The column menu's 'Cell type…' item opens the chained type submenu (Text / Number / Chip / Checkbox / Date); the Name column's type is 'Chip'.

**Expect:** A single menu of the five cell types, dropped below the Name header where the column menu was; 'Chip' carries a leading check, the rest are blank but every label shares one left edge.

## tree-add-column-cell-fill

![tree-add-column-cell-fill](shots/tree-add-column-cell-fill.png)

**Config:** Designer datagrid (OnAddColumn + OnAdd wired); column 0 holds a ComboBox cell, the last column an outlined TextInput cell.

**Expect:** The header's last column stops short of the '+' add-column affordance, but the last column's TextInput cell extends all the way to the grid's right edge — no empty strip between the field and the border.

## tree-sticky-header

![tree-sticky-header](shots/tree-sticky-header.png)

**Config:** StickyHeader=true with ScrollY=80 (header stays pinned over scrolled rows).

**Expect:** Header 'Item' pinned at the top edge; first visible body row reads 'Item 02'; rows below the header NOT bleeding under it.

## tree-custom-rowheight

![tree-custom-rowheight](shots/tree-custom-rowheight.png)

**Config:** RowH=80 (2× default), HeaderH=64 (almost 2×), Indent=32 (2×).

**Expect:** Header noticeably taller than default 36px; rows ~80px tall (significantly bigger than the 40px in other shots); child 'Two-A' indented 32px under its parent.

## tree-with-add-row

![tree-with-add-row](shots/tree-with-add-row.png)

**Config:** Designer.OnAdd set — 'Add row' button in the top band, right-aligned.

**Expect:** 3 rows; above the header, a band with an 'Add row' text button (leading '+') right-aligned against the inner edge. Nothing below the last row: the bottom corners round with the container and the border runs unbroken all the way around.

## tree-deletable

![tree-deletable](shots/tree-deletable.png)

**Config:** Deletable=true. The hot-row '✕' affordance is hover-triggered — this shot does NOT force hover, so the ✕ is not visible.

**Expect:** 3 rows; no trailing ✕ visible (hover state required for that to render). State assertion verifies tt.Deletable==true. See tree-deletable-hover for the hover state.

## tree-deletable-hover

![tree-deletable-hover](shots/tree-deletable-hover.png)

**Config:** Deletable=true with the middle row ('Banana') hot-state forced via SetHot — drives the trailing '✕' IconButton visible on hover.

**Expect:** 3 rows; 'Banana' shows the hover state-layer overlay AND a trailing ✕ icon-button on its right edge. Other rows have no ✕.

## tree-with-row-menu

![tree-with-row-menu](shots/tree-with-row-menu.png)

**Config:** Designer.OnRowMenu set — right-click fires a row context menu. No visible affordance; this is a state-only check.

**Expect:** Identical to tree-3rows-flat visually. State assertion verifies tt.Designer.OnRowMenu != nil.

## tree-subheader

![tree-subheader](shots/tree-subheader.png)

**Config:** Two IsSubheader rows: 'FRUIT' at the top and 'STONE FRUIT' midway. Both styled identically; the run of content rows under each one starts on the same zebra phase.

**Expect:** 6 rows: [FRUIT subheader], Apple, Banana, [STONE FRUIT subheader], Cherry, Date. Subheader rows have the same darker fill + label color; zebra alternates within each group starting on even (no stripe on first row of each group).

## tree-unloaded-children

![tree-unloaded-children](shots/tree-unloaded-children.png)

**Config:** Row 'Folder' has HasUnloadedChildren=true (caret renders even with empty Children).

**Expect:** 3 rows. 'Folder' row shows a caret (►) despite no visible children — proves the lazy-load affordance.

## tree-drop-gap

![tree-drop-gap](shots/tree-drop-gap.png)

**Config:** A foreign field-drag hovering the top half of 'Banana': the inline drop-gap preview is open between Apple and Banana (rows parted, unlabeled Primary-tinted slot; the cursor ghost — not rendered here — carries the label).

**Expect:** Rows physically part between Apple and Banana; the opened band is a rounded Primary-tinted slot with a Primary outline; Banana and Cherry sit one row lower than their resting position.

## tree-drop-gap-labeled

![tree-drop-gap-labeled](shots/tree-drop-gap-labeled.png)

**Config:** An intra-tree row drag ('Cherry') hovering the top half of 'Banana': the slot between Apple and Banana carries the dragged row's label.

**Expect:** Rows part between Apple and Banana; the tinted slot shows the text 'Cherry'; the cursor ghost would be suppressed (the labeled slot is the single affordance).

## tree-source-loaded

![tree-source-loaded](shots/tree-source-loaded.png)

**Config:** Source mode (SliceSource) with 5 synchronously-resolved rows; columns supplied by the source.

**Expect:** Header 'Name | Size' (from source); 5 rows: A through E with their size strings; identical chrome to a Table.

## tree-selection-checkbox

![tree-selection-checkbox](shots/tree-selection-checkbox.png)

**Config:** Multi-select with SelectionStyle=SelectionCheckbox; rows 'Apple' and 'Cherry' selected.

**Expect:** Header 'Name'; 3 rows; each row has a leading ☐/☑ glyph. Apple and Cherry show ☑ AND the tonal selection fill; Banana shows ☐ and no fill.

## tree-selection-checkbox-disabled

![tree-selection-checkbox-disabled](shots/tree-selection-checkbox-disabled.png)

**Config:** Multi-select checkbox with one row Disabled. Disabled row paints at reduced opacity and click-toggle is suppressed.

**Expect:** Header 'Name'; 3 rows; Apple selected (☑); Banana DISABLED (☐ at ~38% opacity); Cherry interactive (☐).

## tree-selection-checkbox-indeterminate

![tree-selection-checkbox-indeterminate](shots/tree-selection-checkbox-indeterminate.png)

**Config:** Parent row 'Fruit' shows indeterminate (tri-state) because one of its two children (Apple) is selected but the other (Banana) isn't.

**Expect:** Header 'Name'; 3 visible rows; 'Fruit' (parent) shows ☑ with the indeterminate partial-fill, not the regular check; Apple shows ☑; Banana shows ☐.

## tree-disabled-row

![tree-disabled-row](shots/tree-disabled-row.png)

**Config:** Standard fill-selection tree with one Disabled row ('Banana'). Single-select; Apple is currently selected.

**Expect:** Header 'Name'; 3 rows; Apple shows the tonal SecondaryContainer selection fill; Banana paints at reduced opacity and does not respond to clicks (asserted via state tests); Cherry is normal.

## tree-row-with-icon

![tree-row-with-icon](shots/tree-row-with-icon.png)

**Config:** Rows where each cell is a Label with a leading icon resolved via theme.Active().Icons.

**Expect:** 3 rows; each row has a 24dp icon to the left of the text label (folder, document, mail).

## tree-row-with-button

![tree-row-with-button](shots/tree-row-with-button.png)

**Config:** Each row carries a trailing action Button in a second column.

**Expect:** Header 'Name | Action'; 3 rows; each row's right column contains a filled Button (e.g., 'Open').

## tree-row-with-chip

![tree-row-with-chip](shots/tree-row-with-chip.png)

**Config:** Each row carries a different small Chip variant in a trailing column: a closable (deletable) chip, an outlined chip, and a Primary-tinted filled chip. Chips in tables/trees use the Small size.

**Expect:** Header 'Task | Status'; 3 rows — row 1 a small neutral chip with a trailing ✕ (closable); row 2 a small outlined chip (border, transparent fill); row 3 a small Primary-coloured filled chip.

## tree-row-with-link

![tree-row-with-link](shots/tree-row-with-link.png)

**Config:** Each row carries a link-styled Label (Primary color + underline) in a trailing column.

**Expect:** Header 'Doc | Link'; 3 rows; each row's right column has 'View →' rendered in the theme's Primary color with an underline.

## tree-row-with-dropdown

![tree-row-with-dropdown](shots/tree-row-with-dropdown.png)

**Config:** Each row carries a borderless (spreadsheet-style) ComboBox in a trailing column — the trigger's TextInput is set to the Bare variant so it shows no chrome at idle.

**Expect:** Header 'Item | Priority'; 3 rows; each row's right column shows the current value (Low / Medium / High) with a trailing caret and NO field outline — it reads as inline cell text until interacted with.

## tree-row-with-avatar

![tree-row-with-avatar](shots/tree-row-with-avatar.png)

**Config:** Contacts grid: column 0 is a 28dp Avatar (initials), columns 1–2 are name + email Labels.

**Expect:** 3 columns (blank | Name | Email); 3 rows; each row's first column shows a circular 28dp Avatar with initials, vertically centred on the row; auto-derived background tints differ per person.

## tree-row-with-progress

![tree-row-with-progress](shots/tree-row-with-progress.png)

**Config:** Each row carries a determinate ProgressBar in a trailing column (MUI DataGrid's canonical progress cell).

**Expect:** Header 'Job | Progress'; 3 rows; each row's right column has a full-width thin track with a Primary fill at 30% / 70% / 100%, vertically centred.

## tree-row-with-switch

![tree-row-with-switch](shots/tree-row-with-switch.png)

**Config:** Each row carries a small Off/On switch group in a trailing column for a per-row toggle.

**Expect:** Header 'Setting | On'; 3 rows; each row's right column has an Off/On switch group — Wi-Fi with On checked, Bluetooth and Airplane mode with Off checked; centred.

## tree-row-with-textinput

![tree-row-with-textinput](shots/tree-row-with-textinput.png)

**Config:** Editable cells using the Bare TextInput variant (the grid-cell default) — no field outline at idle, so each cell reads as plain inline text.

**Expect:** Header 'Field | Value'; 3 rows; each row's right column shows the value as plain text with no field box — indistinguishable from a Label cell until interacted with.

## tree-row-with-textinput-focused

![tree-row-with-textinput-focused](shots/tree-row-with-textinput-focused.png)

**Config:** Bare editable cells with the 'Last name' row's TextInput focused (active). The Bare variant shows its rectangular outline + text caret only while being edited.

**Expect:** Header 'Field | Value'; 3 rows; the 'Last name' value cell shows a full rectangular outline and a text caret; the other two value cells stay borderless.

## tree-row-with-iconbutton

![tree-row-with-iconbutton](shots/tree-row-with-iconbutton.png)

**Config:** Each row carries an IconButton (edit glyph) in a trailing action column. The icon glyph is sized just slightly above the body font so it reads as a compact inline action.

**Expect:** Header 'File | Edit'; 3 rows; each row's right column has a small 'edit' pencil glyph (≈16dp — a touch larger than the row text), centred on the row.

## tree-row-mixed

![tree-row-mixed](shots/tree-row-mixed.png)

**Config:** Mixed row: Avatar, name Label, and ProgressBar across 3 columns at RowH=56.

**Expect:** Header ' | Project | Progress'; 3 tall (56px) rows; each row shows a 36dp Avatar, a name, and a progress bar — all vertically centred on the row midline.

## tree-filter-popup

![tree-filter-popup](shots/tree-filter-popup.png)

**Config:** Filter popup open on the Size column (pre-filled: Contains='KB'); no other active filter so the AND/OR toggle is absent.

**Expect:** Below the Size column header: a bordered panel with a ComboBox reading 'Contains', a text field showing 'KB', and a row of two small buttons — 'Clear' (text) on the left and 'Apply' (filled) on the right.

## tree-filter-popup-set

![tree-filter-popup-set](shots/tree-filter-popup-set.png)

**Config:** Filter popup on the Status column with the 'Is one of' operator selected and two values picked (Paid, Refunded).

**Expect:** Below the Status header: a panel whose operator list has 'Is one of' selected, and a single value field carrying two chip pills — 'Paid' and 'Refunded' — instead of the one-value combo; Clear / Apply below.

## tree-filter-popup-or

![tree-filter-popup-or](shots/tree-filter-popup-or.png)

**Config:** Filter popup for the Name column when another column (Size) also has an active filter; shows AND/OR toggle at the top.

**Expect:** Popup top row has two small buttons — filled 'AND' (active) and text 'OR'; below: operator ComboBox, value field, Clear/Apply buttons.

## tree-filter-or-logic

![tree-filter-or-logic](shots/tree-filter-or-logic.png)

**Config:** FilterLogicOr: Name starts-with 'a' OR Size contains 'MB'; both matching rows pass, the non-matching row is hidden.

**Expect:** 2 rows visible: 'apple / 24 KB' (name match) and 'video.mp4 / 4.2 MB' (size match); 'banana / 120 KB' is filtered out. Both the Name and Size column headers show lit funnels.

## tree-celltypes

![tree-celltypes](shots/tree-celltypes.png)

**Config:** Read-only table with CellType number / boolean / date columns; default formatCellText applies — no CellFor override.

**Expect:** Qty column: '42', '7.50', '100'. Active column: 'Yes', 'No', 'Yes'. Created column: 'Jan 15, 2024', 'Mar 1, 2024', 'Dec 25, 2024'.

## tree-grid-edit

![tree-grid-edit](shots/tree-grid-edit.png)

**Config:** GridEdit=true; cursor at row 1 col 0 ('Banana'). Arrow keys / Enter / Tab move the cursor; Ctrl+C copies the cell.

**Expect:** Table with 3 rows; the 'Banana' cell in the Name column has a Primary-color border cursor ring; all other cells have no ring.

