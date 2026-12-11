# Column menu (kebab) — visual verification

The Tree's built-in column menu, opened from the hover-revealed "⋮"
header affordance or a header right-click. It is a `menus.Menu` — the
same widget behind the FileExplorer context menu and MenuBar — so the
layout fixes below apply everywhere a menu is used.

Each section pairs a PNG in `shots/` with the state it demonstrates;
flag any whose **Expect** does not match the rendered image.
Reference: https://mui.com/x/react-data-grid/column-menu/.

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

