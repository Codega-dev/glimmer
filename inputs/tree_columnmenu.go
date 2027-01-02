package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Header affordance geometry. Each affordance occupies a fixed square
// box just inside the resize divider hot-zone. The hover-revealed "⋮"
// column-menu button takes the rightmost slot; the funnel — shown only
// while the column has an active filter — sits one slot to its left.
const (
	headerAffordBox  = 16 // hit + paint box per affordance (matches IconUnitSm)
	headerAffordRPad = 2  // conformance:ignore custom-spacing -- gap from the column's right edge, pinned by TestTree_HeaderAffordanceLayout pixel math; review before theming
)

// SetColumnTypeOptions supplies the cell-type vocabulary the column
// menu's Cell type picker offers. The host (e.g. the host) calls this
// with its widget-catalog type names; until it is non-empty the picker
// is omitted even when ShowColumnType is set.
func (tt *Tree) SetColumnTypeOptions(opts []string) {
	tt.columnTypeOptions = append([]string(nil), opts...)
}

// hasColumnMenu reports whether the built-in column menu has anything to
// show — i.e. whether the hover-revealed "⋮" header button should appear.
//
// ShowFilter is not a trigger: filtering left this menu for the top band's
// [FilterBar], so a Tree whose only enabled feature is filtering would paint a
// "⋮" that opens an empty menu.
func (tt *Tree) hasColumnMenu() bool {
	return tt.ShowSort || tt.ShowColumnAlign ||
		(tt.ShowColumnType && tt.hasCellTypeOptions()) ||
		tt.Designer.ExtraColumnMenuItems != nil
}

// hasCellTypeOptions reports whether the Cell type picker has anything to
// offer — either a global list (SetColumnTypeOptions) or a per-column
// provider (Designer.ColumnTypeOptionsFor).
func (tt *Tree) hasCellTypeOptions() bool {
	return len(tt.columnTypeOptions) > 0 || tt.Designer.ColumnTypeOptionsFor != nil
}

// cellTypeOptionsFor returns the cell-type vocabulary for column col: the
// host's per-column list when it supplies one, else the global list.
func (tt *Tree) cellTypeOptionsFor(col int) []string {
	if tt.Designer.ColumnTypeOptionsFor != nil {
		if opts := tt.Designer.ColumnTypeOptionsFor(col); opts != nil {
			return opts
		}
	}
	return tt.columnTypeOptions
}

// headerColBounds returns the left X and pixel width of column col's
// header cell. Width 0 means col is out of range.
func (tt *Tree) headerColBounds(col int) (x, w int) {
	widths := tt.columnWidths()
	for i, cw := range widths {
		if i == col {
			return tt.columnLeftW(widths, i), cw
		}
	}
	return tt.columnLeftW(widths, col), 0
}

// columnMenuRect returns the hit/paint rect for column col's "⋮" button,
// or an empty rect when the menu is disabled or the column is too narrow
// to host the affordance. The "⋮" takes the rightmost affordance slot.
func (tt *Tree) columnMenuRect(col int) render.Rect {
	if tt.SuppressHeader || !tt.hasColumnMenu() || col < 0 || col >= len(tt.columns) {
		return render.Rect{}
	}
	x, w := tt.headerColBounds(col)
	rx := x + w - headerAffordRPad - headerAffordBox
	if rx < x {
		return render.Rect{}
	}
	return render.Rect{X: rx, Y: tt.headerTop(), W: headerAffordBox, H: tt.headerH()}
}

// columnFilterRect returns the hit/paint rect for column col's funnel
// icon. The funnel is an active-filter badge: the rect is empty unless
// the column has a filter set (and filtering is enabled, and the column
// is wide enough). It sits one slot left of the "⋮" button when the
// column menu is present, otherwise in the rightmost slot. It is the EDIT
// affordance for a filter that already exists — filters are added from the
// top band's [FilterBar] ("Add filter"), which is why the funnel stays hidden
// on an unfiltered column instead of standing in as a second add path.
func (tt *Tree) columnFilterRect(col int) render.Rect {
	if tt.SuppressHeader || !tt.ColumnFilterable(col) {
		return render.Rect{}
	}
	if _, active := tt.filters[col]; !active {
		return render.Rect{}
	}
	x, w := tt.headerColBounds(col)
	rx := x + w - headerAffordRPad - headerAffordBox
	if tt.hasColumnMenu() {
		rx -= headerAffordBox
	}
	if rx < x {
		return render.Rect{}
	}
	return render.Rect{X: rx, Y: tt.headerTop(), W: headerAffordBox, H: tt.headerH()}
}

// headerAffordanceReserve is the width column col's header keeps free on its
// right for the persistent affordance icons: the "⋮" menu and the funnel
// badge a filtered column shows. Counting the slots
// rather than measuring their rects keeps this independent of the column's
// resolved width, so it can feed the minimum-width calculation without
// recursing back into columnWidths.
//
// The hover-revealed state of "⋮" is deliberately ignored: reserving the slot
// only while hovered would make the title reflow under the pointer.
func (tt *Tree) headerAffordanceReserve(col int) int {
	if tt.SuppressHeader || col < 0 || col >= len(tt.columns) {
		return 0
	}
	slots := 0
	if tt.hasColumnMenu() {
		slots++
	}
	if tt.ColumnFilterable(col) {
		if _, active := tt.filters[col]; active {
			slots++
		}
	}
	if slots == 0 {
		return 0
	}
	return headerAffordRPad + slots*headerAffordBox
}

// headerAffordanceLeft returns the X of the leftmost header affordance
// (funnel / "⋮") for column col, or colRight when the column hosts
// none. The header title is clipped to stop here so it never overdraws
// the affordance icons. Both rects are hover-independent, so the title
// width stays stable whether or not the column is hovered.
func (tt *Tree) headerAffordanceLeft(col, colRight int) int {
	left := colRight
	if mr := tt.columnMenuRect(col); !mr.IsEmpty() && mr.X < left {
		left = mr.X
	}
	if fr := tt.columnFilterRect(col); !fr.IsEmpty() && fr.X < left {
		left = fr.X
	}
	return left
}

// drawHeaderAffordances paints the per-column funnel + "⋮" icons. The
// funnel is drawn only for a column with an active filter, lit in
// Primary as the active-filter badge. The "⋮" (rightmost slot) is drawn
// only for the header column under the pointer. Called from Draw after
// the titles.
func (tt *Tree) drawHeaderAffordances(screen canvas.Surface) {
	if tt.SuppressHeader {
		return
	}
	tok := theme.Active().Tokens
	for col := range tt.columns {
		if fr := tt.columnFilterRect(col); !fr.IsEmpty() {
			drawHeaderIcon(screen, theme.IconFilter, fr, tok.Primary)
		}
		if col == tt.hotHeaderCol {
			if mr := tt.columnMenuRect(col); !mr.IsEmpty() {
				drawHeaderIcon(screen, theme.IconMore, mr, tok.OnSurface)
			}
		}
	}
}

// drawHeaderIcon paints a themed icon centered in r, tinted to tint.
// Mirrors the icon-button glyph path.
func drawHeaderIcon(screen canvas.Surface, name string, r render.Rect, tint color.RGBA) {
	size := theme.Active().Tokens.Space(theme.IconUnitSm)
	icon := theme.Active().ResolveIcon(name, size)
	if icon == nil {
		return
	}
	iw, ih := icon.Bounds().Dx(), icon.Bounds().Dy()
	x := r.X + (r.W-iw)/2
	y := r.Y + (r.H-ih)/2
	screen.DrawImageRectTinted(icon, image.Rect(x, y, x+iw, y+ih), tint)
}

// DrawOverlay paints the Tree's floating column menu and chained
// cell-type menu. In a live app the dispatcher's overlay pass draws
// these — each menu pushes itself via overlay.PushOverlay on Show — so
// this method exists only for the dispatcher-less render paths (notably
// cmd/widget-shots) where an open-menu screenshot would otherwise miss
// the menu. Each menu's own DrawOverlay is a no-op while closed, so
// calling this unconditionally never double-paints.
func (tt *Tree) DrawOverlay(screen canvas.Surface) {
	if tt.colMenu != nil {
		tt.colMenu.DrawOverlay(screen)
	}
	if tt.typeMenu != nil {
		tt.typeMenu.DrawOverlay(screen)
	}
	// The funnel filter popup rides the same popup layer as the menus; in a
	// live app that layer paints it, so this branch serves only the
	// dispatcher-less shot harness.
	if tt.filterPop != nil {
		tt.filterPop.Draw(screen)
	}
	if tt.bulkEditPop != nil {
		tt.bulkEditPop.Draw(screen)
	}
}

// ColumnMenu returns the live column "⋮" Menu (the one openColumnMenu most
// recently built), or nil before any column menu has opened. Exposed for
// tooling / widget-shots that need to drive the open menu's items.
func (tt *Tree) ColumnMenu() *Menu { return tt.colMenu }

// headerAnchor is the point under a column's header that a popover of that column
// hangs from. It is the same widget for the same column, so that a second press on
// what opened the popover is known as one; see [PopoverClosedByPress].
type headerAnchor struct {
	col int
	w   *core.BaseWidget
}

// at puts the anchor for col at p.
func (a *headerAnchor) at(id string, col int, p render.Point) core.Widget {
	if a.w == nil || a.col != col {
		a.col, a.w = col, core.NewBaseWidget(id)
	}
	a.w.SetBounds(render.Rect{X: p.X, Y: p.Y})
	return a.w
}

// openColumnMenu builds and shows the built-in column menu for col at
// screen point at, which is where the header was clicked. No-op when the menu
// would be empty.
func (tt *Tree) openColumnMenu(col int, at render.Point) {
	if tt.fillColumnMenu(col) {
		tt.colMenu.Show(at)
	}
}

// openColumnMenuUnderButton is openColumnMenu for a press on the column's "⋮".
func (tt *Tree) openColumnMenuUnderButton(col int) {
	if tt.fillColumnMenu(col) {
		at := render.Point{X: tt.columnMenuRect(col).X, Y: tt.headerTop() + tt.headerH()}
		tt.colMenu.openWith(tt.colMenuAt.at(tt.ID()+"-colmenu_anchor", col, at), nil)
	}
}

// fillColumnMenu gives the column menu the items for col and reports whether there
// are any.
func (tt *Tree) fillColumnMenu(col int) bool {
	items := tt.buildColumnMenuItems(col)
	if len(items) == 0 {
		return false
	}
	if tt.colMenu == nil {
		tt.colMenu = NewMenu(tt.ID()+"-colmenu", items)
	} else {
		tt.colMenu.Items = items
	}
	return true
}

// buildColumnMenuItems assembles the column menu for col from the
// enabled Allow* flags, separating each feature group with a blank
// (separator) item, and appends Designer.ExtraColumnMenuItems last.
//
// Filtering is deliberately NOT here. A filterable Tree already mounts its chip
// [FilterBar] in the top band, whose "Add filter" opens the same editor with a
// column picker in front of it; a second entry point on every column header was
// the identical popover reached a different way.
func (tt *Tree) buildColumnMenuItems(col int) []menus.MenuItem {
	var groups [][]menus.MenuItem

	if tt.ShowSort {
		groups = append(groups, []menus.MenuItem{
			{Label: "Sort ascending", IconName: theme.IconArrowUp,
				OnClick: func() { tt.sortColumn(col, SortAsc) }},
			{Label: "Sort descending", IconName: theme.IconArrowDown,
				OnClick: func() { tt.sortColumn(col, SortDesc) }},
		})
	}
	if tt.ShowColumnAlign && col >= 0 && col < len(tt.columns) {
		cur := tt.columns[col].EffectiveAlign()
		mark := func(a ColumnAlign) string {
			if a == cur {
				return theme.IconCheck
			}
			return ""
		}
		groups = append(groups, []menus.MenuItem{
			{Label: "Align left", IconName: mark(ColumnAlignLeft),
				OnClick: func() { tt.applyColumnAlign(col, ColumnAlignLeft) }},
			{Label: "Align center", IconName: mark(ColumnAlignCenter),
				OnClick: func() { tt.applyColumnAlign(col, ColumnAlignCenter) }},
			{Label: "Align right", IconName: mark(ColumnAlignRight),
				OnClick: func() { tt.applyColumnAlign(col, ColumnAlignRight) }},
		})
	}
	if tt.ShowColumnType && len(tt.cellTypeOptionsFor(col)) > 0 {
		groups = append(groups, []menus.MenuItem{
			{Label: "Cell type…", IconName: theme.IconCode,
				OnClick: func() { tt.openCellTypeMenu(col) }},
		})
	}
	if tt.Designer.ExtraColumnMenuItems != nil {
		if extra := tt.Designer.ExtraColumnMenuItems(col); len(extra) > 0 {
			groups = append(groups, extra)
		}
	}

	var items []menus.MenuItem
	for gi, g := range groups {
		if gi > 0 {
			items = append(items, menus.MenuItem{}) // blank Label = separator
		}
		items = append(items, g...)
	}
	return items
}

// openCellTypeMenu shows the chained second menu listing
// ColumnTypeOptions for col (menus.MenuItem has no nested-submenu
// support, so the type picker is a separate menu).
func (tt *Tree) openCellTypeMenu(col int) {
	opts := tt.cellTypeOptionsFor(col)
	if len(opts) == 0 {
		return
	}
	cur := ""
	if col >= 0 && col < len(tt.columns) {
		cur = tt.columns[col].CellType
	}
	items := make([]menus.MenuItem, 0, len(opts))
	for _, opt := range opts {
		o := opt
		icon := ""
		if o == cur {
			icon = theme.IconCheck
		}
		items = append(items, menus.MenuItem{
			Label:    o,
			IconName: icon,
			OnClick:  func() { tt.applyCellType(col, o) },
		})
	}
	if tt.typeMenu == nil {
		tt.typeMenu = NewMenu(tt.ID()+"-typemenu", items)
	} else {
		tt.typeMenu.Items = items
	}
	mr := tt.columnMenuRect(col)
	tt.typeMenu.Show(render.Point{X: mr.X, Y: tt.headerTop() + tt.headerH()})
}

// sortColumn sets the sort column + direction explicitly (the column
// menu's Sort items want a direction, not toggleSort's cycle). Static
// trees and fully loaded source levels re-sort in memory via refresh;
// paginated or lazy levels keep source order and delegate to the source
// — OnSortChanged fires so the host can re-query with ORDER BY +
// Reload. A source-backed sort resets to page 1 / scroll top.
func (tt *Tree) sortColumn(col int, dir SortDir) {
	tt.SortColumn = col
	tt.SortDir = dir
	tt.sortChangedPub.Publish(SortChangedEvent{Column: col, Dir: dir})
	if tt.source != nil {
		tt.resetPageOffset()
	}
	tt.refresh()
}

// applyColumnAlign sets a column's alignment, re-lays-out so the cells
// pick up the change immediately, and fires OnColumnAlignChanged.
func (tt *Tree) applyColumnAlign(col int, a ColumnAlign) {
	if col < 0 || col >= len(tt.columns) {
		return
	}
	tt.columns[col].Align = a
	tt.staleColumnWidths()
	tt.Layout(tt.Bounds())
	tt.Repaint()
}

// applyCellType sets a column's CellType, drops that column's cached
// cell widgets so the next paint rebuilds them through CellFromType,
// and relays out.
func (tt *Tree) applyCellType(col int, typeName string) {
	if col < 0 || col >= len(tt.columns) {
		return
	}
	tt.columns[col].CellType = typeName
	tt.staleColumnWidths()
	for k := range tt.cells {
		if k.col == col {
			delete(tt.cells, k)
			tt.staleChildOrder()
		}
	}
	tt.Layout(tt.Bounds())
	tt.Repaint()
}
