# Tree widget — visual verification

Each section below pairs a PNG in `docs/shots/` with the state the variant
claims to demonstrate. Skim every section and flag any whose **Expect**
does not match the rendered image. Only after sign-off does the matching
PNG become a regression golden under `inputs/testdata/tree_goldens/`.

## tree-empty

![tree-empty](../shots/tree-empty.png)

**Config:** Tree with no rows; just header strip.

**Expect:** 1 header strip with column title 'Name'; body is empty Surface; outer border visible.

## tree-3rows-flat

![tree-3rows-flat](../shots/tree-3rows-flat.png)

**Config:** 3 flat rows under hidden root, no nesting, default chrome.

**Expect:** Header 'Name'; 3 rows: 'Apple', 'Banana', 'Cherry' with zebra stripe on row 2 (Banana).

## tree-3rows-nested

![tree-3rows-nested](../shots/tree-3rows-nested.png)

**Config:** 3 rows under hidden root; middle row 'Banana' expanded with 2 children (Cavendish, Plantain).

**Expect:** 5 visible row bands: Apple, Banana (caret ▼), >Cavendish indented, >Plantain indented, Cherry.

## tree-deep-nested

![tree-deep-nested](../shots/tree-deep-nested.png)

**Config:** 3 levels deep, all expanded; tests indent stacking on column 0.

**Expect:** 6 visible bands: A, >B, >>C, >>>D, >>>E, F. Each level indented 16px more than its parent.

## tree-many-rows-scrolled

![tree-many-rows-scrolled](../shots/tree-many-rows-scrolled.png)

**Config:** 30 rows with ScrollY=120 (3 rows scrolled off the top).

**Expect:** Header 'Item'; first visible body row reads 'Item 03' (rows 0–2 scrolled off); rows continue past viewport bottom.

## tree-overflow-auto

![tree-overflow-auto](../shots/tree-overflow-auto.png)

**Config:** 30 rows with OverflowY=OverflowAuto and a fixed 160px height — the Tree scrolls itself instead of growing and making its container scroll.

**Expect:** A 160px-tall table, not a 30-row one: header 'Item' pinned, rows clipped at the band's bottom edge, and a scrollbar gutter down the right inside the frame with the thumb parked at the top. The last column stops short of the gutter.

## tree-columns-scrolled-x

![tree-columns-scrolled-x](../shots/tree-columns-scrolled-x.png)

**Config:** Four pinned 160px columns in a 320px viewport with ScrollX=240 (columns overflow rather than being crushed; the host scrolls).

**Expect:** Leftmost 80px is the empty tail of 'Second' (its title and 'beta' cells scrolled off); then 'Third'/'gamma' in full and 'Fourth'/'delta' clipped at the right edge. Dividers line up with the cells; nothing paints outside the frame.

## tree-wrapped-rows-header-floor

![tree-wrapped-rows-header-floor](../shots/tree-wrapped-rows-header-floor.png)

**Config:** Long wrapping descriptions beside a narrow-valued 'Severity' column — the two clipping regressions in one frame.

**Expect:** Every header reads in full ('Severity' is NOT cut to 'Severit'); every wrapped line of both the name and the description is fully visible, including the last one — no line is sliced by the row below or by the row's own bottom edge.

## tree-selection-single

![tree-selection-single](../shots/tree-selection-single.png)

**Config:** Single-select mode; row 'Banana' selected.

**Expect:** Header 'Name'; 3 rows; 'Banana' has the M3 pressed-state overlay (slight tint over Surface).

## tree-selection-multi

![tree-selection-multi](../shots/tree-selection-multi.png)

**Config:** Multi-select mode; rows 'Apple' and 'Cherry' selected (non-contiguous).

**Expect:** Header 'Name'; 3 rows; both 'Apple' and 'Cherry' have the selected state overlay; 'Banana' between them is unselected.

## tree-selection-none

![tree-selection-none](../shots/tree-selection-none.png)

**Config:** Selection disabled; clicks do not produce a selection overlay.

**Expect:** Header 'Name'; 3 rows; no overlay on any row (display-only Tree).

## tree-table-mode

![tree-table-mode](../shots/tree-table-mode.png)

**Config:** SuppressHierarchy=true + HideRoot=true (Table preset). 3 rows, 2 columns.

**Expect:** Header 'Name | Size'; 3 rows; no caret column, no indent reservation; cells start at the column edge.

## tree-embedded

![tree-embedded](../shots/tree-embedded.png)

**Config:** TreeEmbedded variant — flat header + Soft (rounded) container, for a table embedded in editor prose.

**Expect:** No filled header band (title row + bottom rule only); rounded outer corners; hairline row dividers; 3 rows, 3 columns.

## tree-colorfield-cells

![tree-colorfield-cells](../shots/tree-colorfield-cells.png)

**Config:** ColorField value cells in a tree — the inspector's Style table. Fields auto-bare inside the grid.

**Expect:** Each value cell shows swatch + '#' + full 8-digit hex on ONE baseline, no outline box around the field; taller rows keep the swatch vertically centred with the hex.

## tree-list-mode

![tree-list-mode](../shots/tree-list-mode.png)

**Config:** HideRoot+SuppressHeader+SuppressHierarchy (List preset). Single-column flat list.

**Expect:** No header strip; 4 rows fill from the top edge; alternating zebra stripe; outer border framing the whole widget.

## tree-menu-mode

![tree-menu-mode](../shots/tree-menu-mode.png)

**Config:** MinimalChrome=true (Menu preset) with dense rows (32px). No zebra stripe, no row dividers.

**Expect:** 4 rows fill the widget top-to-bottom with no slack below 'Delete'; all rows the same Surface color (no zebra); no horizontal divider between rows; outer border present; cells pad horizontally by at least the InsetMd role whatever the dense RowPadV.

## tree-1col

![tree-1col](../shots/tree-1col.png)

**Config:** Single stretch column with 3 rows (HideRoot).

**Expect:** Header 'Title' spans full width; 3 rows fill the column.

## tree-3col

![tree-3col](../shots/tree-3col.png)

**Config:** 3 columns Name/Size/Modified, all marked Sortable (header clickable).

**Expect:** 3 column headers separated by vertical dividers; no sort caret (no active sort column).

## tree-3col-sorted-asc

![tree-3col-sorted-asc](../shots/tree-3col-sorted-asc.png)

**Config:** Same as tree-3col but SortColumn=1, SortDir=SortAsc (▲ caret on Size).

**Expect:** 'Size' header shows ' ▲' caret immediately after the title text; other headers unadorned.

## tree-3col-resizable

![tree-3col-resizable](../shots/tree-3col-resizable.png)

**Config:** First two columns marked Resizable (drag-to-resize on right edge).

**Expect:** 3 column headers; vertical dividers between cols 0–1 and 1–2 are interactive (no special chrome — looks identical to tree-3col).

## tree-datagrid-filter-active

![tree-datagrid-filter-active](../shots/tree-datagrid-filter-active.png)

**Config:** Datagrid with ShowFilter; the Size column has an active Contains="KB" filter.

**Expect:** Only the Size column shows a funnel, Primary-tinted (active filter); Name and Modified have none. Only the 2 KB-sized rows show — the MB row is filtered out.

## tree-datagrid-narrow-cols

![tree-datagrid-narrow-cols](../shots/tree-datagrid-narrow-cols.png)

**Config:** Datagrid: wide stretch column + two fixed 80px columns, every column filtered, + Add column + Deletable reservations active.

**Expect:** Every header shows a Primary-tinted funnel, right-aligned one slot in from the column edge (the hover-gated ⋮ slot); the two 80px columns included; titles are clipped before the funnel.

## tree-column-menu

![tree-column-menu](../shots/tree-column-menu.png)

**Config:** Datagrid with ShowSort + ShowColumnAlign + ShowColumnType; the Name column's ⋮ menu is open.

**Expect:** A menu drops below the Name header: Sort ascending / Sort descending, divider, Align left (✓) / Align center / Align right, divider, Cell type…. Every label shares one left edge; the menu surface has rounded corners and a soft drop-shadow.

## tree-column-menu-clamped

![tree-column-menu-clamped](../shots/tree-column-menu-clamped.png)

**Config:** Right-click on the Modified header 12px from the canvas's right edge — the at-cursor column menu would overflow the viewport.

**Expect:** The column menu opens but is clamped: its right edge sits flush inside the canvas's right edge instead of being painted half off-screen. Same item set as tree-column-menu.

## tree-column-menu-celltype

![tree-column-menu-celltype](../shots/tree-column-menu-celltype.png)

**Config:** The column menu's 'Cell type…' item opens the chained type submenu (Text / Number / Chip / Checkbox / Date); the Name column's type is 'Chip'.

**Expect:** A single menu of the five cell types, dropped below the Name header where the column menu was; 'Chip' carries a leading check, the rest are blank but every label shares one left edge.

## tree-add-column-cell-fill

![tree-add-column-cell-fill](../shots/tree-add-column-cell-fill.png)

**Config:** Designer datagrid (OnAddColumn + OnAdd wired); column 0 holds a ComboBox cell, the last column an outlined TextInput cell.

**Expect:** The header's last column stops short of the '+' add-column affordance, but the last column's TextInput cell extends all the way to the grid's right edge — no empty strip between the field and the border.

## tree-sticky-header

![tree-sticky-header](../shots/tree-sticky-header.png)

**Config:** StickyHeader=true with ScrollY=80 (header stays pinned over scrolled rows).

**Expect:** Header 'Item' pinned at the top edge; first visible body row reads 'Item 02'; rows below the header NOT bleeding under it.

## tree-custom-rowheight

![tree-custom-rowheight](../shots/tree-custom-rowheight.png)

**Config:** RowH=80 (2× default), HeaderH=64 (almost 2×), Indent=32 (2×).

**Expect:** Header noticeably taller than default 36px; rows ~80px tall (significantly bigger than the 40px in other shots); child 'Two-A' indented 32px under its parent.

## tree-with-add-row

![tree-with-add-row](../shots/tree-with-add-row.png)

**Config:** Designer.OnAdd set — 'Add row' button in the top band, right-aligned.

**Expect:** 3 rows; above the header, a band with an 'Add row' text button (leading '+') right-aligned against the inner edge. Nothing below the last row: the bottom corners round with the container and the border runs unbroken all the way around.

## tree-deletable

![tree-deletable](../shots/tree-deletable.png)

**Config:** Deletable=true. The hot-row '✕' affordance is hover-triggered — this shot does NOT force hover, so the ✕ is not visible.

**Expect:** 3 rows; no trailing ✕ visible (hover state required for that to render). State assertion verifies tt.Deletable==true. See tree-deletable-hover for the hover state.

## tree-deletable-hover

![tree-deletable-hover](../shots/tree-deletable-hover.png)

**Config:** Deletable=true with the middle row ('Banana') hot-state forced via SetHot — drives the trailing '✕' IconButton visible on hover.

**Expect:** 3 rows; 'Banana' shows the hover state-layer overlay AND a trailing ✕ icon-button on its right edge. Other rows have no ✕.

## tree-actions-reveal-hover

![tree-actions-reveal-hover](../shots/tree-actions-reveal-hover.png)

**Config:** ActionsReveal = On hover with three icon-button action columns (edit, archive, delete; titles hidden) and the second row hot. The action columns take no width; the hot row's actions float over its trailing cells.

**Expect:** Header 'Issue | Owner | Status | Updated' with no action titles and no empty action columns; Issue is wide. Only row 2 ('Password reset email…') shows the edit / archive / delete icons, at the row's right edge over the Updated cell, on a scrim in the row's hover wash with a short fade to its left; no seam between the scrim and the rest of the row. Rows 1, 3, 4, 5 show no icons.

## tree-actions-reveal-idle

![tree-actions-reveal-idle](../shots/tree-actions-reveal-idle.png)

**Config:** ActionsReveal = On hover, nothing hot and no keyboard cursor: the same Table as tree-actions-reveal-hover at rest.

**Expect:** Five rows, no action icon on any row; the action columns take no width, so the Issue column takes the freed width (the long titles show more text than under Always) and Updated sits at the grid's right edge.

## tree-actions-reveal-anchor

![tree-actions-reveal-anchor](../shots/tree-actions-reveal-anchor.png)

**Config:** ActionsReveal = On hover with ActionsAnchor on Status and the second row hot: the hot row's actions replace its Status cell (the status is swapped for the actions).

**Expect:** Row 2 shows the edit / archive / delete icons right-aligned in the Status column on the row's hover wash, with no "In review" there; the group is wider than the Status column, so it runs left over the end of the Owner cell on the same fade and scrim. Row 2's date "Nov 26" stays visible in Updated, right of the icons. Every other row shows its status and date and no icons.

## tree-deletable-actions-always

![tree-deletable-actions-always](../shots/tree-deletable-actions-always.png)

**Config:** ActionsReveal = Always (the default), Deletable, with one action column last holding a pair of icon buttons (edit, archive) and the second row hot: the trash slot is reserved outside the columns, so the action column's body cells keep their header width.

**Expect:** Every row shows both the edit and the archive icon whole in the last column, its body edges matching its header; row 2 also shows the trash in its own slot right of that column. No icon is cut.

## tree-with-row-menu

![tree-with-row-menu](../shots/tree-with-row-menu.png)

**Config:** Designer.OnRowMenu set — right-click fires a row context menu. No visible affordance; this is a state-only check.

**Expect:** Identical to tree-3rows-flat visually. State assertion verifies tt.Designer.OnRowMenu != nil.

## tree-subheader

![tree-subheader](../shots/tree-subheader.png)

**Config:** Two IsSubheader rows: 'FRUIT' at the top and 'STONE FRUIT' midway. Both styled identically; the run of content rows under each one starts on the same zebra phase.

**Expect:** 6 rows: [FRUIT subheader], Apple, Banana, [STONE FRUIT subheader], Cherry, Date. Subheader rows have the same darker fill + label color; zebra alternates within each group starting on even (no stripe on first row of each group).

## tree-unloaded-children

![tree-unloaded-children](../shots/tree-unloaded-children.png)

**Config:** Row 'Folder' has HasUnloadedChildren=true (caret renders even with empty Children).

**Expect:** 3 rows. 'Folder' row shows a caret (►) despite no visible children — proves the lazy-load affordance.

## tree-drop-gap

![tree-drop-gap](../shots/tree-drop-gap.png)

**Config:** A foreign field-drag hovering the top half of 'Banana': the inline drop-gap preview is open between Apple and Banana (rows parted, unlabeled Primary-tinted slot; the cursor ghost — not rendered here — carries the label).

**Expect:** Rows physically part between Apple and Banana; the opened band is a rounded Primary-tinted slot with a Primary outline; Banana and Cherry sit one row lower than their resting position.

## tree-drop-gap-labeled

![tree-drop-gap-labeled](../shots/tree-drop-gap-labeled.png)

**Config:** An intra-tree row drag ('Cherry') hovering the top half of 'Banana': the slot between Apple and Banana carries the dragged row's label.

**Expect:** Rows part between Apple and Banana; the tinted slot shows the text 'Cherry'; the cursor ghost would be suppressed (the labeled slot is the single affordance).

## tree-source-loaded

![tree-source-loaded](../shots/tree-source-loaded.png)

**Config:** Source mode (SliceSource) with 5 synchronously-resolved rows; columns supplied by the source.

**Expect:** Header 'Name | Size' (from source); 5 rows: A through E with their size strings; identical chrome to a Table.

## tree-selection-checkbox

![tree-selection-checkbox](../shots/tree-selection-checkbox.png)

**Config:** Multi-select with SelectionStyle=SelectionCheckbox; rows 'Apple' and 'Cherry' selected. The header carries the select-all box (indeterminate here).

**Expect:** Header 'Name' with an indeterminate header box, title starting past it; 3 rows; each row has a leading ☐/☑ glyph. Apple and Cherry show ☑ AND the tonal selection fill; Banana shows ☐ and no fill.

## tree-selection-checkbox-disabled

![tree-selection-checkbox-disabled](../shots/tree-selection-checkbox-disabled.png)

**Config:** Multi-select checkbox with one row Disabled. Disabled row paints at reduced opacity and click-toggle is suppressed; the header box reads indeterminate.

**Expect:** Header 'Name' with an indeterminate header box; 3 rows; Apple selected (☑); Banana DISABLED (☐ at ~38% opacity); Cherry interactive (☐).

## tree-selection-checkbox-indeterminate

![tree-selection-checkbox-indeterminate](../shots/tree-selection-checkbox-indeterminate.png)

**Config:** Parent row 'Fruit' shows indeterminate (tri-state) because one of its two children (Apple) is selected but the other (Banana) isn't. The header box reads indeterminate too.

**Expect:** Header 'Name' with an indeterminate header box; 3 visible rows; 'Fruit' (parent) shows ☑ with the indeterminate partial-fill, not the regular check; Apple shows ☑; Banana shows ☐.

## tree-selection-checkbox-hover-rest

![tree-selection-checkbox-hover-rest](../shots/tree-selection-checkbox-hover-rest.png)

**Config:** Multi-select with SelectionStyle=SelectionCheckboxOnHover, nothing selected or hovered: the selection slot stays reserved but every box is hidden.

**Expect:** Header 'Name' with its title starting past an empty slot (no header box); 6 rows with their labels indented by the same empty slot and no ☐ anywhere.

## tree-selection-checkbox-hover-row

![tree-selection-checkbox-hover-row](../shots/tree-selection-checkbox-hover-row.png)

**Config:** SelectionCheckboxOnHover with the 'Banana' row hot (SetHot): only the hovered row reveals its box.

**Expect:** No header box; 'Banana' shows the hover state layer and an unchecked ☐ in the slot; the other five rows show no box; no label moved compared with the at-rest shot.

## tree-selection-checkbox-hover-multi

![tree-selection-checkbox-hover-multi](../shots/tree-selection-checkbox-hover-multi.png)

**Config:** SelectionCheckboxOnHover with Apple and Banana selected: two selected rows reveal every selectable row's box and the header box.

**Expect:** Header box indeterminate; Apple and Banana show ☑ with the selection fill; the other four rows show ☐; label positions identical to the at-rest shot.

## tree-header-select-all-unchecked

![tree-header-select-all-unchecked](../shots/tree-header-select-all-unchecked.png)

**Config:** Multi-select checkbox table with nothing selected; the header carries the select-all box.

**Expect:** Header 'Name' with an unchecked ☐ select-all box aligned with the row boxes below it; 6 rows each with ☐ and no selection fill.

## tree-header-select-all-indeterminate

![tree-header-select-all-indeterminate](../shots/tree-header-select-all-indeterminate.png)

**Config:** Multi-select checkbox table with two of six rows selected; the header box reads indeterminate.

**Expect:** Header box shows the indeterminate partial-fill (not a check); Apple and Cherry show ☑ AND the tonal selection fill; the other four rows show ☐ and no fill.

## tree-header-select-all-checked

![tree-header-select-all-checked](../shots/tree-header-select-all-checked.png)

**Config:** Multi-select checkbox table with every row selected; the header box reads checked.

**Expect:** Header box shows ☑; all 6 rows show ☑ AND the tonal selection fill.

## tree-checkbox-shift-range

![tree-checkbox-shift-range](../shots/tree-checkbox-shift-range.png)

**Config:** A Shift+click on Delta's row checkbox with Apple as the anchor: every selectable row in the anchor range takes the clicked box's new state (Gmail), rows outside the range are untouched.

**Expect:** Apple through Delta show ☑ AND the tonal selection fill; Echo and Foxtrot show ☐ and no fill — the range stopped at the clicked row.

## tree-keyboard-cursor-ring

![tree-keyboard-cursor-ring](../shots/tree-keyboard-cursor-ring.png)

**Config:** Home then Shift+End from the keyboard with the tree focused: the whole list is selected and the keyboard cursor sits on the last row, drawn as the focus ring.

**Expect:** All 6 rows show ☑ AND the tonal selection fill; the last row ('Foxtrot') carries the Primary focus ring (a 2dp rounded outline inset in the row) marking the keyboard cursor.

## tree-disabled-row

![tree-disabled-row](../shots/tree-disabled-row.png)

**Config:** Standard fill-selection tree with one Disabled row ('Banana'). Single-select; Apple is currently selected.

**Expect:** Header 'Name'; 3 rows; Apple shows the tonal SecondaryContainer selection fill; Banana paints at reduced opacity and does not respond to clicks (asserted via state tests); Cherry is normal.

## tree-row-with-icon

![tree-row-with-icon](../shots/tree-row-with-icon.png)

**Config:** Rows where each cell is a Label with a leading icon resolved via theme.Active().Icons.

**Expect:** 3 rows; each row has a 24dp icon to the left of the text label (folder, document, mail).

## tree-row-icon-tone

![tree-row-icon-tone](../shots/tree-row-icon-tone.png)

**Config:** List with Order and Status columns; Status has RowIcon: true with paid/pending/overdue ValueIcons (success/warning/error tones). Four rows SO-1042..SO-1045.

**Expect:** Four rows: each Order cell leads with a toned icon (check_circle success for Paid, schedule warning for Pending, error error for Overdue), and the Status column reads as text ('Paid', 'Pending', 'Overdue').

## tree-row-with-button

![tree-row-with-button](../shots/tree-row-with-button.png)

**Config:** Each row carries a trailing action Button in a second column.

**Expect:** Header 'Name | Action'; 3 rows; each row's right column contains a filled Button ('Open') mounted Small and inset from the row dividers.

## tree-row-with-chip

![tree-row-with-chip](../shots/tree-row-with-chip.png)

**Config:** Each row carries a different small Chip variant in a trailing column: a closable (deletable) chip, an outlined chip, and a Primary-tinted filled chip. Chips in tables/trees use the Small size.

**Expect:** Header 'Task | Status'; 3 rows — row 1 a small neutral chip with a trailing ✕ (closable); row 2 a small outlined chip (border, transparent fill); row 3 a small Primary-coloured filled chip.

## tree-row-with-link

![tree-row-with-link](../shots/tree-row-with-link.png)

**Config:** Each row carries a link-styled Label (Primary color + underline) in a trailing column.

**Expect:** Header 'Doc | Link'; 3 rows; each row's right column has 'View →' rendered in the theme's Primary color with an underline.

## tree-row-with-dropdown

![tree-row-with-dropdown](../shots/tree-row-with-dropdown.png)

**Config:** Each row carries a borderless (spreadsheet-style) ComboBox in a trailing column — the trigger's TextInput is set to the Bare variant so it shows no chrome at idle.

**Expect:** Header 'Item | Priority'; 3 rows; each row's right column shows the current value (Low / Medium / High) with a trailing caret and NO field outline — it reads as inline cell text until interacted with.

## tree-row-with-avatar

![tree-row-with-avatar](../shots/tree-row-with-avatar.png)

**Config:** Contacts grid: column 0 is a 28dp Avatar (initials), columns 1–2 are name + email Labels.

**Expect:** 3 columns (blank | Name | Email); 3 rows; each row's first column shows a circular 28dp Avatar with initials, vertically centred on the row; auto-derived background tints differ per person.

## tree-row-with-progress

![tree-row-with-progress](../shots/tree-row-with-progress.png)

**Config:** Each row carries a determinate ProgressBar in a trailing column (MUI DataGrid's canonical progress cell).

**Expect:** Header 'Job | Progress'; 3 rows; each row's right column has a full-width thin track with a Primary fill at 30% / 70% / 100%, vertically centred.

## tree-row-with-switch

![tree-row-with-switch](../shots/tree-row-with-switch.png)

**Config:** Each row carries a small Off/On switch group in a trailing column for a per-row toggle.

**Expect:** Header 'Setting | On'; 3 rows; each row's right column has an Off/On switch group — Wi-Fi with On checked, Bluetooth and Airplane mode with Off checked; centred.

## tree-row-with-textinput

![tree-row-with-textinput](../shots/tree-row-with-textinput.png)

**Config:** Editable cells using the Bare TextInput variant (the grid-cell default) — no field outline at idle, so each cell reads as plain inline text.

**Expect:** Header 'Field | Value'; 3 rows; each row's right column shows the value as plain text with no field box — indistinguishable from a Label cell until interacted with.

## tree-row-with-textinput-focused

![tree-row-with-textinput-focused](../shots/tree-row-with-textinput-focused.png)

**Config:** Bare editable cells with the 'Last name' row's TextInput focused (active). The Bare variant shows its rectangular outline + text caret only while being edited.

**Expect:** Header 'Field | Value'; 3 rows; the 'Last name' value cell shows a full rectangular outline and a text caret; the other two value cells stay borderless.

## tree-row-with-iconbutton

![tree-row-with-iconbutton](../shots/tree-row-with-iconbutton.png)

**Config:** Each row carries an IconButton (edit glyph) in a trailing action column. The icon glyph is sized just slightly above the body font so it reads as a compact inline action.

**Expect:** Header 'File | Edit'; 3 rows; each row's right column has a small 'edit' pencil glyph (≈16dp — a touch larger than the row text), centred on the row.

## tree-row-mixed

![tree-row-mixed](../shots/tree-row-mixed.png)

**Config:** Mixed row: Avatar, name Label, and ProgressBar across 3 columns at RowH=56.

**Expect:** Header ' | Project | Progress'; 3 tall (56px) rows; each row shows a 36dp Avatar, a name, and a progress bar — all vertically centred on the row midline.

## tree-filter-popup

![tree-filter-popup](../shots/tree-filter-popup.png)

**Config:** Filter popup open on the Size column (pre-filled: Contains='KB'); no other active filter so the AND/OR toggle is absent.

**Expect:** Below the Size column header: a bordered panel with a ComboBox reading 'Contains', a text field showing 'KB', and a row of two small buttons — 'Clear' (text) on the left and 'Apply' (filled) on the right.

## tree-filter-popup-set

![tree-filter-popup-set](../shots/tree-filter-popup-set.png)

**Config:** Filter popup on the Status column with the 'Is one of' operator selected and two values picked (Paid, Refunded).

**Expect:** Below the Status header: a panel whose operator list has 'Is one of' selected, and a single value field carrying two chip pills — 'Paid' and 'Refunded' — instead of the one-value combo; Clear / Apply below.

## tree-filter-popup-or

![tree-filter-popup-or](../shots/tree-filter-popup-or.png)

**Config:** Filter popup for the Name column when another column (Size) also has an active filter; the popup opens with a segmented AND / OR choice and a caption above the editor.

**Expect:** A segmented AND / OR choice with the caption 'Combine with other filters' above the editor; below: operator ComboBox, value field, Clear/Apply buttons.

## tree-bulk-actions

![tree-bulk-actions](../shots/tree-bulk-actions.png)

**Config:** Multi-select table with three rows checked: selection actions in the top band.

**Expect:** Right side of the top band, in order: '3 selected', Edit (3), red Delete (3), an X icon, a hairline, then Add row. The filter icon stays on the left and the header does not move.

## tree-bulk-edit-popup

![tree-bulk-edit-popup](../shots/tree-bulk-edit-popup.png)

**Config:** Bulk edit panel over three selected rows that share two moves.

**Expect:** Panel under Edit (3): title 'Edit 3 selected', Owner field reading Mixed, State field reading 'Choose a move...', and Cancel in the footer. Apply stays hidden until a pick.

## tree-bulk-edit-popup-no-common

![tree-bulk-edit-popup-no-common](../shots/tree-bulk-edit-popup-no-common.png)

**Config:** Bulk edit panel when the selected rows share no State move.

**Expect:** State row reads 'No common move' in muted italics with no dropdown; Owner still offers its dropdown.

## tree-filter-or-logic

![tree-filter-or-logic](../shots/tree-filter-or-logic.png)

**Config:** FilterLogicOr: Name starts-with 'a' OR Size contains 'MB'; both matching rows pass, the non-matching row is hidden.

**Expect:** 2 rows visible: 'apple / 24 KB' (name match) and 'video.mp4 / 4.2 MB' (size match); 'banana / 120 KB' is filtered out. Both the Name and Size column headers show lit funnels.

## tree-celltypes

![tree-celltypes](../shots/tree-celltypes.png)

**Config:** Read-only table with CellType number / boolean / date columns; default formatCellText applies — no CellFor override.

**Expect:** Qty column right-aligned, header 'Qty' included: '42', '7.50', '100' share a right edge. Active column: 'Yes', 'No', 'Yes'. Created column: 'Jan 15, 2024', 'Mar 1, 2024', 'Dec 25, 2024'.

## tree-value-icons

![tree-value-icons](../shots/tree-value-icons.png)

**Config:** Flat table with value-icon columns: a Kind icon column with no header word maps page/widget/card to icons in the theme Primary, Connected maps true/false to Success/Error icons, one Kind row has no icon.

**Expect:** Header with a blank first column, then 'Name | Connected'; 4 rows: Kind shows 'description', 'widgets' and 'label' icons in Primary for 'page', 'widget' and 'card' but the text 'embed' for the row with no entry; Connected shows 'check_circle' in Success for true rows and 'remove' in Error for false rows.

## tree-status-column

![tree-status-column](../shots/tree-status-column.png)

**Config:** Flat table whose Status column is in chip style: each value is a small Soft status chip in its tone with its icon; an unmapped value is a neutral chip of the raw text; an empty value draws nothing.

**Expect:** Header 'Title | Status'; 6 rows: Open (neutral), In review (info), Blocked (error), Done (success) chips with icons, 'escalated' as a neutral icon-less chip, and an empty Status cell.

## tree-status-column-dropdown

![tree-status-column-dropdown](../shots/tree-status-column-dropdown.png)

**Config:** The Status column of tree-status-column with a Choice editor: the second row's dropdown is open and lists every option as the same status chip the cell draws.

**Expect:** Row 'Review patch' shows its In review chip in the trigger; below it an open list of five chip rows in Options order: Open, In review, Blocked, Done, escalated (neutral, no icon).

## tree-filter-popup-chips

![tree-filter-popup-chips](../shots/tree-filter-popup-chips.png)

**Config:** Filter popup on the chip-style Status column with 'Is one of' selected and In review and Blocked picked: the values are the same status chips the cells draw.

**Expect:** Below the Status header: a panel with 'Is one of' selected and a value field holding two chips, In review (info) and Blocked (error); Clear / Apply below.

## tree-textparts-inbox

![tree-textparts-inbox](../shots/tree-textparts-inbox.png)

**Config:** Inbox table: a fixed From column and a Message column whose TextParts show a Strong subject then a Muted snippet on one line, Space(2) apart; the second row's snippet is too long for the column.

**Expect:** Header 'From | Message'; 3 rows: 'Dana Whitfield' / bold 'Quarterly report' then a muted 'Hi team, attached is the Q3 summary.'; 'Sam Ortiz' / bold 'Design review moved' then a muted snippet that ends in '…' at the column's right edge; 'Priya Natarajan' / bold 'Lunch?' then a muted 'Trying the new place on 5th.'. Subjects are darker than snippets; nothing paints past the table's right edge.

## tree-textparts-separator

![tree-textparts-separator](../shots/tree-textparts-separator.png)

**Config:** A Person column whose TextParts show a Body name then a Caption email after the separator ' · ' (Space(1) either side); the row with no email drops the email run and its separator.

**Expect:** Header 'Person'; 2 rows: 'Ada Lovelace · ada@example.com' with the dot and the email smaller and muted, sharing the name's baseline; 'Grace Hopper' alone with no dangling dot.

## tree-totals

![tree-totals](../shots/tree-totals.png)

**Config:** Order table with ShowTotals: Qty and Amount declare AggregateSum, so a totals row sits under the body (SurfaceLow fill, 1px OutlineVariant top rule) with each sum in its column and the bold 'Total' caption in Item, the first column without an aggregate.

**Expect:** Header 'Item | Qty | Amount'; 3 rows: 'Office chair 2 480.00', 'Standing desk 5 600.00', 'Monitor arm 1 160.00'; under them a slightly darker band with a thin rule on top reading bold 'Total' under Item, bold '8' under Qty and bold '1240.00' under Amount, each value starting at its column's left text edge like the body cells above it.

## tree-totals-right-aligned

![tree-totals-right-aligned](../shots/tree-totals-right-aligned.png)

**Config:** The order table with its numeric columns right-aligned (ColumnAlignRight): the totals row's sums follow each column's Align, flush with the body's right-aligned numbers.

**Expect:** Header 'Item | Qty | Amount' with Qty and Amount titles right-aligned; 3 rows with right-aligned quantities and amounts; under them the totals band with bold 'Total' under Item, bold '8' flush right under the quantities and bold '1240.00' flush right under the amounts, their right edges lined up with the numbers above.

## tree-grid-edit

![tree-grid-edit](../shots/tree-grid-edit.png)

**Config:** GridEdit=true; cursor at row 1 col 0 ('Banana'). Arrow keys / Enter / Tab move the cursor; Ctrl+C copies the cell.

**Expect:** Table with 3 rows; the 'Banana' cell in the Name column has a Primary-color border cursor ring; all other cells have no ring.

## tree-saved-idle

![tree-saved-idle](../shots/tree-saved-idle.png)

**Config:** Saved-filter picker idle: the 'My open bugs' view is active over a bug list.

**Expect:** Top band opens with a bookmarked 'My open bugs' button with a dropdown arrow, then the filter icon and a 'Status is Open' chip; only the two Open rows show.

## tree-saved-edited

![tree-saved-edited](../shots/tree-saved-edited.png)

**Config:** Saved-filter picker edited: the active view's chip was changed to Blocked.

**Expect:** Picker button reads 'My open bugs •' with a dot, followed by muted 'Edited' plus Save and Revert buttons; the filter icon comes next and the chip after it reads 'Status is Blocked'; only the Blocked row shows.

## tree-saved-menu

![tree-saved-menu](../shots/tree-saved-menu.png)

**Config:** Saved-filter picker menu open beneath the picker button, with private and shared filters.

**Expect:** Menu below the picker: checked 'My open bugs' (second line 'default'), a divider, the Sales section — 'Blocked across team' ('Sales') and 'Stale > 30d' ('Sales · Alex') — a divider, the Support section — 'Triage queue' ('Support · Priya') — a divider, 'All rows (no filter)', a divider, then 'Save as new…', 'Edit…', 'Stop using as my default' and 'Delete "My open bugs"' — no Save changes / Revert while unedited.

## tree-saved-menu-error

![tree-saved-menu-error](../shots/tree-saved-menu-error.png)

**Config:** Saved-filter picker menu, with one private filter and none active, open after a failed store write, with the error as a wrapped line beneath the rows.

**Expect:** All five menu rows without a scrollbar — 'My open bugs', a divider, 'All rows (no filter)', a divider, 'Save as new…' — followed beneath the last row by a red error icon and a wrapped red caption carrying the whole GraphQL error across several lines, with no hover wash and no dimmed row for the error; the paper ends clear of the canvas bottom.

## tree-saved-save

![tree-saved-save](../shots/tree-saved-save.png)

**Config:** Save filter popover open over an edited query with a Created sort.

**Expect:** Popover under the picker titled 'Save filter': a Name field, a 'Visible to' select reading 'Only me', a 'Make my default' checkbox, a 'Saves: 1 filter, sort Created ↓' line, and Cancel / Save buttons.

## tree-saved-shared

![tree-saved-shared](../shots/tree-saved-shared.png)

**Config:** Another author's read-only shared filter is active and edited.

**Expect:** Picker button reads 'Stale > 30d •' with a dot, followed by muted 'Edited' and a Revert button only — no inline Save, the filter is read-only; the chip reads 'Status is Open' and the two Open rows show.

## tree-saved-save-shared

![tree-saved-save-shared](../shots/tree-saved-save-shared.png)

**Config:** Save filter popover with its Visible to dropdown open inside it.

**Expect:** Popover under the picker titled 'Save filter': the Name field, then the 'Visible to' select with its dropdown open above the popover listing 'Only me', 'Sales', 'Support' in that order; the checkbox, summary and buttons stay in the popover beneath.

## tree-row-access

![tree-row-access](../shots/tree-row-access.png)

**Config:** One editable column, three rows: the same column writable, read-only and hidden by field access.

**Expect:** First row shows the editable text cell, second row shows the same value as plain text, third row shows only a lock icon in muted colour with no value.

