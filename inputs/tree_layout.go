package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Children returns the reachable cells in row-then-column order followed by
// the row and chrome widgets. The slice is reused by the next call — read
// it before calling Children again, never hold it.
//
// Under ActionsRevealOnHover a floating action column's cells are not among
// the cells: each shown row's action group (rowActionsShown, the predicate the
// row draw reads) is appended after every cell instead, so the dispatcher's
// last-to-first HitTest routes a press over the group to the group, never to
// the cell it floats over. A shown row's anchor cell (ActionsAnchor), which
// the group replaces, is left out.
func (tt *Tree) Children() []core.Widget {
	out := tt.childBuf[:0]
	bodyTop := tt.bodyViewport().Y
	groups, replaced := tt.shownActionGroups()
	for _, w := range tt.orderedCells() {
		if replaced != nil && replaced[w] {
			continue
		}
		if rowWidgetReachableFrom(w, bodyTop) {
			out = append(out, w)
		}
	}
	// The composed validation message rides right after the cells: it
	// paints after them and sits on top, so it must hit-test the same way.
	if tt.cellMsgLive {
		if _, text := tt.cellMessageTarget(); text != "" && tt.cellMessage != nil {
			if b := tt.cellMessage.Bounds(); b.W > 0 && b.H > 0 {
				out = append(out, tt.cellMessage)
			}
		}
	}
	// Only shown boxes are children (rowSelectBoxShown, the same predicate
	// the row draw reads): a hidden SelectionCheckboxOnHover box can't be
	// hovered, clicked or focused, so a press over its slot is a row press.
	if tt.selectionSlot() {
		for _, n := range tt.visible {
			if cb, ok := tt.selBoxes[n]; ok && tt.rowSelectBoxShown(n) && rowWidgetReachableFrom(cb, bodyTop) {
				out = append(out, cb)
			}
		}
	}
	for _, g := range groups {
		for _, w := range g {
			if rowWidgetReachableFrom(w, bodyTop) {
				out = append(out, w)
			}
		}
	}
	// The empty state, only while it fills the body (emptyStateShown, the
	// predicate Layout and Draw read), so its action button is clickable
	// and focusable then and unreachable otherwise.
	if tt.emptyStateShown() {
		out = append(out, tt.emptyStateFor())
	}
	if tt.addColBtn != nil && !tt.addColumnRect().IsEmpty() {
		out = append(out, tt.addColBtn)
	}
	// The header's select-all Checkbox, so the dispatcher routes its
	// clicks into the box (which selects all / clears) instead of the
	// header strip behind it. Only while shown (headerSelectBoxShown).
	if tt.headerSelectBoxShown() && tt.headerSelBox != nil {
		out = append(out, tt.headerSelBox)
	}
	// The filter bar and the trailing action group share the band above the
	// header; expose both as children so the dispatcher routes clicks
	// (chips, "Add filter", "Add row", "Delete (N)") into them. The funnel
	// popup is NOT here — it lives on the popup layer (see openFilterPopup).
	if tt.ShowFilter {
		out = append(out, tt.ensureFilterBar())
	}
	if tt.trailingGroup != nil && !tt.trailingGroupRect().IsEmpty() {
		out = append(out, tt.trailingGroup)
	}
	// The trailing trash slots of the rows that show one (rowShowsTrash: the hot
	// row, or — when hover is unavailable — a selected row), built on first use
	// so the dispatcher routes a press into the button instead of the row: a
	// touch tap on a selected row's trash must not be a dead control.
	for row := range tt.visible {
		if !tt.rowShowsTrash(row) {
			continue
		}
		if btn := tt.deleteBtnFor(tt.visible[row]); rowWidgetReachableFrom(btn, bodyTop) {
			out = append(out, btn)
		}
	}
	tt.childBuf = out
	// Capped so a caller's append reallocates instead of writing into the
	// reused buffer.
	return out[:len(out):len(out)]
}

// shownActionGroups returns the action group of every row whose actions are
// shown now (shownActionRows), in visible order, and the anchor cells those
// groups replace, keyed by widget (nil when none is). Both are empty under
// ActionsRevealAlways.
func (tt *Tree) shownActionGroups() ([][]core.Widget, map[core.Widget]bool) {
	rows := tt.shownActionRows()
	if len(rows) == 0 {
		return nil, nil
	}
	anchor := tt.rowActionsAnchorCol()
	var groups [][]core.Widget
	var replaced map[core.Widget]bool
	for _, n := range rows {
		g := tt.rowActionGroup(n)
		if len(g) == 0 {
			continue
		}
		groups = append(groups, g)
		// The anchor cell is found through the cell cache key orderedCells
		// reads, (row, column), not by scanning widgets.
		if anchor >= 0 {
			if w, ok := tt.cells[cellKey{node: n, col: anchor}]; ok && w != nil {
				if replaced == nil {
					replaced = map[core.Widget]bool{}
				}
				replaced[w] = true
			}
		}
	}
	return groups, replaced
}

// AllChildren returns every widget the Tree owns, whether or not it is on
// screen now: Children lists only what the dispatcher should route to (cells
// scrolled out of reach, the hot row's delete button, a band with no room for
// its action group are all left out), and a subtree walk that stopped there
// would never unmount the rest. Each of those widgets points back at the Tree
// as its parent, so one of them left holding a theme hook keeps the Tree, and
// the page it sits in, reachable for the life of the process.
//
// The totals row's Labels are display-only: Children never lists them (the
// dispatcher has nothing to route to them), and they are returned here.
//
// **invariant:** every widget the Tree builds with SetParent(tt) and keeps in
// a field is returned here. A new one that is left out is never unmounted.
func (tt *Tree) AllChildren() []core.Widget {
	seen := map[core.Widget]bool{}
	var out []core.Widget
	add := func(w core.Widget) {
		if w == nil || seen[w] {
			return
		}
		seen[w] = true
		out = append(out, w)
	}
	// What Children routes to first, in its order, so a lookup by id meets
	// the reachable widgets before the hidden ones.
	for _, w := range tt.Children() {
		add(w)
	}
	for _, w := range tt.orderedCells() {
		add(w)
	}
	rows := tt.cellRows()
	for _, n := range rows {
		if cb, ok := tt.selBoxes[n]; ok {
			add(cb)
		}
		if b, ok := tt.delBtns[n]; ok {
			add(b)
		}
	}
	// Entries for rows that are no longer listed: the caches are pruned
	// lazily, and until then the Tree still owns these.
	for _, w := range tt.cells {
		add(w)
	}
	for _, cb := range tt.selBoxes {
		add(cb)
	}
	for _, b := range tt.delBtns {
		add(b)
	}
	// add takes an interface, so a typed nil pointer must not reach it.
	if tt.addColBtn != nil {
		add(tt.addColBtn)
	}
	if tt.headerSelBox != nil {
		add(tt.headerSelBox)
	}
	if tt.filterBar != nil {
		add(tt.filterBar)
	}
	if tt.trailingGroup != nil {
		add(tt.trailingGroup)
	}
	if tt.trailingCount != nil {
		add(tt.trailingCount)
	}
	if tt.kebabProbe != nil {
		add(tt.kebabProbe)
	}
	if tt.cellMessage != nil {
		add(tt.cellMessage)
	}
	for _, w := range tt.totalsWidgets() {
		add(w)
	}
	if tt.empty.state != nil {
		add(tt.empty.state)
	}
	return out
}

func (tt *Tree) Measure(c render.Constraints) (size render.Size) {
	// Under ActionsOverflowNarrow the natural size is the UNFOLDED one: a Tree that
	// reported its folded width would let a content-sized parent grant exactly
	// that, and Layout would never see room to unfold.
	tt.withUnfoldedActions(func() { size = tt.measure(c) })
	return size
}

func (tt *Tree) measure(c render.Constraints) render.Size {
	tt.syncAccess()
	rows := len(tt.visible)
	// emptyW / emptyH are the shown empty state's size (0 while none shows).
	// The empty state fills the body: a content-sized Tree's body is exactly
	// its height, so the whole block shows (a taller grant centres it, see
	// emptyStateRect).
	emptyW, emptyH := 0, 0
	if rows == 0 && tt.emptyStateShown() {
		es := tt.emptyStateSize(c.MaxW)
		emptyW, emptyH = es.W, es.H
	}
	// Natural width is the sum of each column's intrinsic width: a ColumnFixed
	// column contributes its Width, everything else the content width it would
	// fit to. Growers report their content basis rather than any share of
	// leftover space — Measure answers "how wide does this Tree want to be",
	// and leftover only exists once a parent has granted a width.
	// columnNaturalWidth owns the per-column calc so Measure and columnWidths
	// can't drift.
	w := 0
	for i, col := range tt.columns {
		// A folded action column contributes its kebab slot or nothing; a
		// floating one (ActionsRevealOnHover) nothing — its actions take no
		// layout width.
		if fw, folded := tt.foldedWidth(i); folded {
			w += fw
			continue
		}
		cw := tt.columnNaturalWidth(i)
		// A ColumnFixed column is pinned to Width, but never below what its own
		// header needs — resolveColumnWidths applies that floor unconditionally,
		// so counting the bare Width here would under-report a column whose title
		// is wider than its pin ("Filter" in a 36px column).
		if col.Sizing == ColumnFixed && col.Width > cw {
			cw = col.Width
		}
		// effMinWidth, not col.MinWidth: the resolver floors every column at the
		// effective minimum (the declared MinWidth raised to whatever the header
		// and the cell widgets actually need). Measuring against the raw MinWidth
		// promises a width the layout then exceeds, and the difference is cropped
		// off the last column with no error anywhere.
		w += clampWidth(cw, tt.effMinWidth(i), col.MaxWidth)
	}
	// The trailing slot columnWidths takes out before the columns: the
	// designer "+ Add column" and the Always-mode trash share it.
	w += tt.trailingReserveW()
	if len(tt.columns) == 0 && w < emptyTreeMinNaturalW() {
		w = emptyTreeMinNaturalW()
	}
	// A shown empty state is never narrower than its block, so the height
	// measured above (the hint wraps by width) is the height it lays out at.
	w = max(w, emptyW)
	// A fitted timeline has no natural width of its own (its bars measure
	// against a scale that is refitted at Layout): the Tree takes the width it
	// is offered, never less than its columns' floors.
	if tt.TimelineFit != nil {
		w = tt.fittedNaturalW(c.MaxW)
	}
	// Floor the natural width at what the top band's contents need. The band's
	// height is already reserved above, but a Tree whose columns are narrower
	// than its own chrome would hand the band too little room and elide the
	// group's labels ("Add row" → "Add"). This didn't arise while the affordance
	// was a full-width strip along the bottom, which took whatever width the
	// columns produced.
	if a := tt.trailingGroupSize(); a.W > 0 {
		if bandW := a.W + 2*tt.topBandInset(); w < bandW {
			w = bandW
		}
	}
	// Reserve the gutter a scrolling axis will claim. Measure runs before the
	// bar's visibility is known (that's decided in Layout, against the granted
	// height), so a Tree sized to its natural width would be handed exactly its
	// columns' width and then lose the gutter — the bar plus its tight gap —
	// to the bar, clipping the last column's text. Auto over-reserves when the
	// content turns out to fit; that costs the gutter on a content-sized tree
	// and is invisible on a stretched one.
	if tt.EffectiveOverflowY().scrolls() {
		w += theme.Active().Tokens.ScrollbarGutter(tt.scrollBarW())
	}
	// Rows are measured at the width being asked about: c.MaxW when bounded,
	// else the natural width, clamped by the Tree's own width hints. Columns
	// resolve against that width (colWidthsKey.measureW), not the last laid-out bounds, so
	// the first Measure before any Layout and a Measure at a new width answer
	// for the width asked.
	mw := c.MaxW
	if mw <= 0 {
		mw = w
	}
	mw = tt.ClampToHints(render.Size{W: mw, H: 0}, render.Constraints{MaxW: c.MaxW}).W
	prev := tt.colWidthsKey.measureW
	tt.colWidthsKey.measureW = mw
	defer func() { tt.colWidthsKey.measureW = prev }()
	// Sum the real per-row heights (rowHOf), not rows*rowH(): a row with a
	// control cell or wrapping text is taller than the single-line baseline, and
	// a Measure that undercounts leaves the tree's bounds too short for its own
	// laid-out cells (bounds-containment violations).
	h := tt.headerH()
	for i := 0; i < rows; i++ {
		h += tt.rowHOf(i)
	}
	// An open inline drop gap is real geometry: the parted rows need an
	// extra row of height, and the relayout setDropGap requests grants it.
	if tt.dropGapRow >= 0 && rows > 0 {
		h += tt.dropGapH
	}
	if rows == 0 && tt.emptyStateShown() {
		h += emptyH
	} else if rows == 0 {
		// Reserve one row's height so a freshly-dropped Tree with an empty root
		// is still visible.
		h += tt.rowH()
	}
	// Sticky bottom bands: the insert-draft footer, the pagination footer and
	// the totals row hold no rows in tt.visible, so their height is reserved here.
	h += tt.bottomChromeH()
	// Internal band above the header (filter bar, "Add row"); 0 without one.
	h += tt.topBandH()
	if tt.EffectiveOverflowX().scrolls() && (!tt.derivedX() || tt.derivedXBarShows(mw)) {
		h += theme.Active().Tokens.ScrollbarGutter(tt.scrollBarW())
	}
	natural := render.Size{W: w, H: h}
	result := tt.ClampToHints(natural, c)
	// A scrolling / clipping axis ABSORBS its overflow: report the clamped
	// (viewport) size and keep the excess inside, instead of propagating the
	// full content extent up to an ancestor that would grow to fit it. That
	// growth is exactly what made the page scroll instead of the table.
	//
	// OverflowVisible restores the natural extent, which is the historical
	// contract every existing caller relies on.
	// A fitted timeline has no sideways overflow to restore: its width is the
	// one offered, held to the Tree's own hints.
	if !tt.EffectiveOverflowX().absorbs() && tt.TimelineFit == nil && natural.W > result.W {
		result.W = natural.W
	}
	if !tt.EffectiveOverflowY().absorbs() && natural.H > result.H {
		result.H = natural.H
	}
	return result
}

// derivedXBarShows reports whether a derived X axis would show the horizontal
// bar at the width being measured: the columns, resolved at that width with
// the vertical gutter taken out when the Y axis scrolls, still overflow it.
// An unbounded width cannot overflow. It mirrors the comparison
// updateScrollMetrics makes at Layout, so Measure at width W reserves the
// gutter exactly when Layout at width W shows the bar.
func (tt *Tree) derivedXBarShows(maxW int) bool {
	if maxW <= 0 {
		return false
	}
	vpW := maxW
	if tt.EffectiveOverflowY().scrolls() {
		vpW -= theme.Active().Tokens.ScrollbarGutter(tt.scrollBarW())
	}
	// The bar shows exactly when the columns' floors cannot fit the viewport:
	// resolved widths never go below the floors, and shrinkColumns only
	// reclaims slack above them, so TotalColumnsWidth() overflows only in
	// that case. Summing the floors directly avoids depending on the cached
	// gutterW() state from the last Layout.
	floors := tt.trailingReserveW()
	for i := range tt.columns {
		floors += tt.effMinWidth(i)
	}
	return floors > vpW
}

func (tt *Tree) Layout(r render.Rect) {
	tt.syncAccess()
	tt.SetBounds(r)
	tt.fitTimeline()
	// Repaint only when layout flips visible chrome: the fold decision and
	// scrollbar visibility. An unconditional repaint here re-rasterised the
	// whole tree at the frame rate; steady-state passes change neither.
	// (SetBounds above already dirties on geometry change, and cells dirty
	// themselves when laid out.)
	foldBefore, vBarBefore, hBarBefore := tt.actionsFold.narrowFolded, tt.showVBar, tt.showHBar
	// ActionsOverflowNarrow decides against the width just granted, before anything
	// below reads a column width or a cell.
	tt.reevaluateActionFold()
	// Decide once per layout whether column 0 must reserve caret + indent
	// space. The reservation is needed when hierarchy is rendered AND any
	// currently-visible node has a caret (expandable children). A "truly
	// flat" tree (no expandable rows in view) gets no indent reservation,
	// so its column-0 text aligns with the header title.
	// Totals switched on since the last source refresh decide their source
	// (delegated or loading the root) before anything is placed.
	tt.syncTotalsMode()
	indentCol0 := !tt.SuppressHierarchy && tt.hasAnyVisibleCaret()
	checkboxLead := tt.selectionSlot()
	// Re-measure row heights before positioning anything when the columns have
	// resized. Row heights depend on column widths (a wrapping cell needs more
	// lines in a narrower column), so laying cells out against a cache built at
	// the previous width clips the extra lines and misplaces every row below.
	tt.ensureRowYs()
	// Resolve the Tree's own scrollbars before any cell is positioned: the
	// gutters they claim narrow the columns, and a cell laid out against the
	// un-reserved width would sit under the vertical bar. Re-measures rows
	// itself when a gutter appears, so ensureRowYs above stays valid.
	tt.updateScrollMetrics()
	if tt.actionsFold.narrowFolded != foldBefore || tt.showVBar != vBarBefore || tt.showHBar != hBarBefore {
		tt.Repaint()
	}
	for row, node := range tt.visible {
		for col := range tt.columns {
			// A floating action column (ActionsRevealOnHover) has no width:
			// its cells are placed with the row's group by layoutRowActions.
			if tt.actionColumnFloats(col) {
				continue
			}
			cell := tt.cellFor(node, col)
			if cell == nil {
				continue
			}
			rect := tt.columnRectInRow(col, row)
			if col == 0 {
				lead := tt.col0LeadOffset(node, checkboxLead, indentCol0) + tt.kindBadgeFull(node)
				rect.X += lead
				rect.W -= lead
			}
			// The timeline cell is the whole column: a bar sits at its date's
			// offset from the column's left edge, so the cell may be neither
			// inset nor shrunk to the bar's own width.
			if tt.timelineActiveFor(col) {
				cell.Layout(rect)
				continue
			}
			pad := tt.cellPad()
			align := ColumnAlignLeft
			if col < len(tt.columns) {
				align = tt.columns[col].EffectiveAlign()
			}
			// An editor cell (TextInput / ComboBox / Autocomplete — any
			// widget implementing cellInsetEditor) is laid out by
			// layoutCellEditor (see inputs/tree_cellbox.go), which grows a
			// Bare editor's box outward around its text and keeps any other
			// editor inside the padded region.
			if ed, ok := cell.(cellInsetEditor); ok {
				tt.layoutCellEditor(cell, ed, rect)
				continue
			}
			// Every cell's content lives within the inset region
			// [rect.X+pad, rect.X+rect.W-pad] — cellPad is the consistent
			// margin between the column edges and the content, whatever the
			// widget. Within that region the cell is placed per ColumnAlign;
			// its width is the natural width clamped to the region (a long
			// Label or a wide widget fills it).
			innerW := rect.W - 2*pad
			if innerW <= 0 {
				continue
			}
			natural := cell.Measure(render.Constraints{MaxW: innerW, MaxH: rect.H})
			cellH, cellY := rect.H, rect.Y
			if natural.H > 0 && natural.H < rect.H {
				cellH = natural.H
				cellY += (rect.H - natural.H) / 2
			}
			cellW := natural.W
			if cell.Base().Hints.StretchH > 0 {
				// A stretchy cell fills its column: leftover width belongs to
				// the row (a message field absorbs it), not to dead space at
				// the row's edge that a narrow host must scroll to reveal.
				cellW = innerW
			} else if cellW <= 0 || cellW > innerW {
				cellW = innerW
			}
			cellX := rect.X + pad
			switch align {
			case ColumnAlignCenter:
				cellX += (innerW - cellW) / 2
			case ColumnAlignRight:
				cellX += innerW - cellW
			}
			cell.Layout(render.Rect{X: cellX, Y: cellY, W: cellW, H: cellH})
		}
		// Per-row selection checkbox (real widget, not glyph) whenever the
		// selection slot is reserved (selectionSlot). Laid out and synced
		// even while SelectionCheckboxOnHover hides it, so it is in place
		// the moment it is revealed. Left-aligned at cellPad so
		// edge→checkbox matches the rest of the column-0 leading rhythm.
		if checkboxLead {
			cb := tt.selectionCheckboxFor(node)
			rowRect := tt.columnRectInRow(0, row)
			natural := cb.Measure(render.Constraints{MaxH: rowRect.H})
			x := rowRect.X + tt.cellPad()
			y := rowRect.Y + (rowRect.H-natural.H)/2
			cb.Layout(render.Rect{X: x, Y: y, W: natural.W, H: natural.H})
		}
	}
	tt.layoutEmptyState()
	tt.layoutDraftFooter()
	tt.layoutTotals()
	// The trash in its reserved slot (ActionsRevealAlways), or every shown
	// row's floating action group (ActionsRevealOnHover); each is a no-op in
	// the other mode.
	tt.layoutDeleteBtn()
	tt.layoutShownRowActions()
	tt.layoutAddColBtn()
	tt.layoutHeaderSelectAll()
	tt.layoutTopBand(r)
	tt.layoutCellMessage()
}

// layoutTopBand positions the reserved band at the top of r, above the header:
// the chip FilterBar left-aligned, the trailing action group right-aligned,
// both centred on the band's midline so they share one horizon. No-op when
// the Tree has neither. What it lays out here fits within topBandH(), so the
// band coreBounds/headerTop carve off exactly contains both.
func (tt *Tree) layoutTopBand(r render.Rect) {
	bandH := tt.topBandH()
	if bandH == 0 {
		return
	}
	inset := tt.topBandInset()
	if a := tt.trailingGroupSize(); a.W > 0 {
		groupX := r.Right() - inset - a.W
		tt.trailingGroupFor().Layout(render.Rect{
			X: groupX,
			Y: r.Y + (bandH-a.H)/2,
			W: a.W,
			H: a.H,
		})
		if c := tt.trailingCountSize(); c.W > 0 {
			tt.trailingCount.Layout(render.Rect{
				X: groupX - c.W,
				Y: r.Y + (bandH-c.H)/2,
				W: c.W,
				H: c.H,
			})
		}
	}
	if tt.ShowFilter {
		bar := tt.ensureFilterBar()
		w := tt.filterBarW()
		nat := bar.Measure(render.Constraints{MaxW: w}).H
		bar.Layout(render.Rect{X: r.X + inset, Y: r.Y + (bandH-nat)/2, W: w, H: nat})
	}
}

// trailingGroupFor returns the top band's trailing action group, building it
// on first use. Same lazy SetParent-without-AddChild pattern as addColBtnFor:
// the tree drives its position and paint, and exposes it via Children.
//
// The group carries the selection actions ("Edit (N)", "Delete (N)", and the
// clear icon), then the "Add row" action (an add subscriber, else the Insertable
// draft — see addRowEnabled). All are small entries with a group gap so they
// read as the FilterBar's "Add filter" pair across the band; syncTrailingGroup
// owns their visibility.
func (tt *Tree) trailingGroupFor() *ButtonGroup {
	if tt.trailingGroup != nil {
		return tt.trailingGroup
	}
	g := NewButtonGroup(tt.ID()+"-trailing", theme.ButtonText)
	g.SetSize(theme.ButtonSizeSmall)
	g.Gap = theme.Active().Tokens.Space(2)
	g.SetParent(tt)
	edit := g.AddActionButton(tt.ID()+"-edit-selected", "Edit", func() { tt.openBulkEdit() })
	del := g.AddActionButton(tt.ID()+"-delete-selected", "Delete", func() {
		tt.DeleteSelected()
	})
	del.TextColor = theme.TokenColor(theme.ColorError)
	clearSel := g.AddActionButton(tt.ID()+"-clear-selection", "", func() { tt.clearSelectionAndRepaint() })
	g.SetButtonVariant(clearSel, theme.ButtonIcon)
	clearSel.SetStartIcon(theme.IconClose)
	add := g.AddActionButton(tt.ID()+"-add-row", "Add row", func() {
		// Designer authoring wins when both are wired: a add
		// subscriber appends to the authored data, which is what a host
		// click means. On a plain Insertable tree the same button opens the
		// inline draft instead.
		switch {
		case tt.designerAddPub.HasSubscribers():
			tt.designerAddPub.Publish(struct{}{})
		case tt.Insertable:
			tt.beginDraft()
		}
	})
	add.SetStartIcon(theme.IconAdd)
	g.RefreshConnectedStyles() // Delete's tone is a field write; re-resolve it now
	tt.trailingGroup = g
	tt.trailingAddBtn = add
	tt.trailingDelBtn = del
	tt.trailingEditBtn = edit
	tt.trailingClearBtn = clearSel
	count := NewLabel(tt.ID()+"-selected-count", "")
	count.Typography = theme.UITextStyleLabel
	count.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
	count.SetParent(tt)
	tt.trailingCount = count
	tt.syncTrailingGroup()
	return g
}

// layoutDeleteBtn positions the trailing trash icon buttons of the rows that
// show one (rowShowsTrash: the hot row, or — when hover is unavailable — a
// selected row), each centred within its affordance slot so the icon sits on
// the row's midline. Called from both Layout (initial / structural changes)
// and OnMouseMove (when hot shifts between rows) — the buttons are
// per-node, so a hot-row transition needs to position the NEW row's
// button before the next paint, otherwise it would draw at stale or
// zero bounds. A selection change without hover repositions the rows the
// selection revealed the same way (Layout calls it; on touch a tap that
// selects a row re-layouts before its trash can be tapped).
//
// Under ActionsRevealOnHover the trash has no slot of its own (rowDeleteRect is
// empty) and layoutRowActions places it with the row's other actions.
func (tt *Tree) layoutDeleteBtn() {
	for row := range tt.visible {
		if !tt.rowShowsTrash(row) {
			continue
		}
		n := tt.visible[row]
		tt.layoutTrash(tt.deleteBtnFor(n), tt.rowDeleteRect(row))
	}
}

// layoutTrash centres the trash button btn in its slot dr, clamped to it.
func (tt *Tree) layoutTrash(btn *Button, dr render.Rect) {
	if dr.IsEmpty() {
		return
	}
	natural := btn.Measure(render.Constraints{MaxW: dr.W, MaxH: dr.H})
	if natural.W <= 0 || natural.H <= 0 {
		btn.Layout(dr)
		return
	}
	// Clamp to the slot: the icon button's natural size can exceed the
	// trailing-affordance slot, and a button laid out wider than its slot
	// would overhang the grid's right border.
	cw, ch := natural.W, natural.H
	if cw > dr.W {
		cw = dr.W
	}
	if ch > dr.H {
		ch = dr.H
	}
	x := dr.X + (dr.W-cw)/2
	y := dr.Y + (dr.H-ch)/2
	btn.Layout(render.Rect{X: x, Y: y, W: cw, H: ch})
}

// addColBtnFor returns the header "+" icon button, building it on first use.
// Follows the same lazy pattern as deleteBtnFor: SetParent without AddChild
// so the tree drives positioning and drawing directly.
func (tt *Tree) addColBtnFor() *Button {
	if tt.addColBtn != nil {
		return tt.addColBtn
	}
	ib := NewButton(tt.ID()+"-add-col", "")
	ib.SetVariant(theme.ButtonIcon)
	ib.SetStartIcon(theme.IconAdd)
	ib.SetIconSize(deleteIconSize)
	ib.SetFlat(true)
	ib.SetParent(tt)
	ib.SubscribeClicked(func() {
		tt.designerAddColumnPub.Publish(struct{}{})
	})
	tt.addColBtn = ib
	return ib
}

// layoutAddColBtn positions the header "+" icon button within addColumnRect,
// centered the same way layoutDeleteBtn centers within the trailing row slot.
func (tt *Tree) layoutAddColBtn() {
	r := tt.addColumnRect()
	if r.IsEmpty() {
		return
	}
	btn := tt.addColBtnFor()
	natural := btn.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	cw, ch := natural.W, natural.H
	if cw > r.W {
		cw = r.W
	}
	if ch > r.H {
		ch = r.H
	}
	x := r.X + (r.W-cw)/2
	y := r.Y + (r.H-ch)/2
	btn.Layout(render.Rect{X: x, Y: y, W: cw, H: ch})
}

// layoutHeaderSelectAll positions the header's select-all Checkbox in
// column 0's selection slot: the same x as the row checkboxes below it
// (edge + cellPad), vertically centered in the header strip.
func (tt *Tree) layoutHeaderSelectAll() {
	if !tt.headerSelectAllVisible() {
		return
	}
	cb := tt.headerSelectAllFor()
	widths := tt.columnWidths()
	x := tt.columnLeftW(widths, 0) + tt.cellPad()
	h := tt.headerH()
	natural := cb.Measure(render.Constraints{MaxH: h})
	cw, ch := natural.W, natural.H
	if ch > h {
		ch = h
	}
	y := tt.headerTop() + (h-ch)/2
	cb.Layout(render.Rect{X: x, Y: y, W: cw, H: ch})
	tt.syncHeaderSelectAll()
}

// hasAnyVisibleCaret reports whether at least one visible row would render
// an expand/collapse caret. Layout uses this to decide whether column 0
// reserves indent space at all — a "flat" tree (no expandable rows) drops
// the reservation so cell text aligns with the header title.
func (tt *Tree) hasAnyVisibleCaret() bool {
	for _, n := range tt.visible {
		if tt.hasCaret(n) {
			return true
		}
	}
	return false
}
