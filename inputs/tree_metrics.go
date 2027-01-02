package inputs

import (
	"image"
	"sort"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// rowPad is the vertical padding multiple applied per side to rows and the
// header. NewTree seeds RowPadV to rowPadDefault; a raw struct literal reads 0.
func (tt *Tree) rowPad() int { return tt.RowPadV }

// textLineH is the single-line pixel height of the tree's body text — the
// content floor for a text row. It is the Body role's line height (the role
// the Tree's text cells paint in), read from the active theme at call time so
// a theme change re-measures every existing Tree.
func (tt *Tree) textLineH() int {
	h, _ := theme.UITextMetrics(theme.UITextStyleBody)
	return h
}

// headingLineH is the single-line pixel height of the header strip's titles
// and the section headings: the line height of the role they paint in, read
// through subheaderAttr so the measure and the paint cannot drift. A theme
// that leaves that role unpopulated falls back to the body line.
func (tt *Tree) headingLineH() int {
	if a := subheaderAttr(); a != nil {
		h, _ := render.RichTextMetrics(render.EnsureAttrDefaults(*a))
		return h
	}
	return tt.textLineH()
}

// rowH returns the height of a single-line row: the body text line height plus
// RowPadV padding on both sides. Rows whose content is taller (a control cell)
// or wraps (TruncateWrap) grow beyond this in rowHOf; this is the uniform
// baseline RowHeightPx reports to embedders doing single-line row-Y math.
func (tt *Tree) rowH() int {
	return tt.textLineH() + tt.rowPadPx()
}

// rowPadPx is the total vertical padding a row/header adds: 2*Space(RowPadV).
func (tt *Tree) rowPadPx() int {
	return 2 * theme.Active().Tokens.Space(float64(tt.rowPad()))
}

// separatorPadPx is the total vertical padding a separator row adds around
// its 1px rule: 2*Space(SeparatorPadV). A raw struct literal reads 0; a
// separator row's height is separatorPadPx()+1, whatever the row height.
func (tt *Tree) separatorPadPx() int {
	return 2 * theme.Active().Tokens.Space(float64(tt.SeparatorPadV))
}

// separatorRowH is a separator row's height: its own padding around the 1px
// rule, independent of RowPadV, SetRowHeight and RowHeightFn.
func (tt *Tree) separatorRowH() int { return tt.separatorPadPx() + 1 }

// RowHeightPx returns the resolved per-row height in pixels — the exported
// resolver for embedders in other packages (FileExplorer, OpenFileDialog) that
// do row-Y math and cannot reach the unexported rowH().
func (tt *Tree) RowHeightPx() int { return tt.rowH() }

// HeaderHeightPx returns the resolved header-strip height in pixels (0 when the
// header is suppressed). Exported resolver, see RowHeightPx.
func (tt *Tree) HeaderHeightPx() int { return tt.headerH() }

// IndentStepPx returns the resolved per-depth column-0 step in pixels. Exported
// resolver, see RowHeightPx.
func (tt *Tree) IndentStepPx() int { return tt.indentStep() }

// CellPadPx is the space a cell keeps on its left and on its right, in pixels.
func (tt *Tree) CellPadPx() int { return tt.cellPad() }

// Col0LeadPx returns the resolved column-0 content offset for a row at the
// given visual depth: the handle gutter, the per-depth indent and the caret
// slot as configured, plus the cell inset — the X a column-0 cell starts at,
// relative to the Tree's left edge. Depth counts rendered levels, so depth 0
// is the first visible level; negative reads as 0. Row-kind badges add width
// on top (see kindBadgeFull) and are not included. Exported resolver beside
// IndentStepPx / RowHeightPx for embedders seating chrome under a column-0
// row: a rule editor's adders sit at Col0LeadPx(0).
func (tt *Tree) Col0LeadPx(depth int) int {
	if depth < 0 {
		depth = 0
	}
	checkboxLead := tt.selectionSlot()
	indentCol0 := !tt.SuppressHierarchy && tt.hasAnyVisibleCaret()
	return tt.col0LeadAt(depth, checkboxLead, indentCol0) + tt.cellPad()
}

// indentStep returns the per-depth column-0 horizontal step: Space(Indent) when
// Indent is set, else Space(theme.IndentUnitDefault) (16dp).
func (tt *Tree) indentStep() int {
	tok := theme.Active().Tokens
	if tt.Indent > 0 {
		return tok.Space(float64(tt.Indent))
	}
	return tok.Space(theme.IndentUnitDefault)
}

// cellPad is the horizontal padding (per side) reserved between a row's column
// edges and the cell content. It equals the per-side VERTICAL padding
// (Space(RowPadV)) so a text cell has uniform margins on all four sides from one
// spacing multiple — the row's content inset is a single value, not a separate
// horizontal and vertical figure. Menu-mode trees (MinimalChrome or a popup's
// flat surface) pad cells horizontally by at least the InsetMd role, whatever
// their vertical row padding. A Tree with CellPad set overrides it (a
// dense, spreadsheet-style grid that wants its cell text closer to the column
// edge, breaking the symmetry deliberately). Every cell — text, embedded
// widget, checkbox — is laid out within it.
func (tt *Tree) cellPad() int {
	if tt.CellPad > 0 {
		return tt.CellPad
	}
	tok := theme.Active().Tokens
	pad := tok.Space(float64(tt.rowPad()))
	if tt.MinimalChrome || tt.flatSurface {
		return max(pad, tok.Space(theme.InsetUnitMd))
	}
	return pad
}

// checkboxW is the rendered width of a leading selection checkbox. Every
// row uses the same small checkbox, so it is measured once and cached.
func (tt *Tree) checkboxW() int {
	if tt.selCbW == 0 {
		cb := NewCheckbox(tt.ID()+"-sel-probe", []string{""})
		cb.Size = SelectableSizeSmall
		tt.selCbW = cb.Measure(render.Constraints{}).W
	}
	return tt.selCbW
}

// caretSlotW is the horizontal space reserved for a column-0 expand/
// collapse caret. Fixed at the icon size so caret rows and leaf rows
// share one content X.
func (tt *Tree) caretSlotW() int {
	return chevronIconSize()
}

// visualDepth is depthOf shifted so the first rendered level is depth 0.
// With HideRoot the structural root is not drawn, so its children — the
// top visible rows — sit at visual depth 0 and carry no nesting indent.
func (tt *Tree) visualDepth(node *TreeNode) int {
	d := tt.depthOf(node)
	if tt.HideRoot && d > 0 {
		d--
	}
	return d
}

// maxCol0Lead is the largest column-0 lead across the visible rows — the
// reservation the WIDEST-leading row needs before its cell content starts.
//
// Column 0 is one width for every row, but its lead is per row: nesting depth
// adds an indent step per level. Every width decision for column 0 therefore
// has to budget for the deepest visible row, or that row's cell is handed
// `width - lead` and clips. Walks the visible rows, so call it from the paths
// that already do (the cached content-width measurement), not per row.
func (tt *Tree) maxCol0Lead() int {
	if len(tt.columns) == 0 {
		return 0
	}
	indentCol0 := !tt.SuppressHierarchy && tt.hasAnyVisibleCaret()
	checkboxLead := tt.selectionSlot()
	if !indentCol0 && !checkboxLead && tt.rowHandleGutter() == 0 && len(tt.rowKinds()) == 0 {
		return 0
	}
	max := 0
	for _, node := range tt.visible {
		if lead := tt.col0LeadOffset(node, checkboxLead, indentCol0) + tt.kindBadgeFull(node); lead > max {
			max = lead
		}
	}
	return max
}

// col0LeadOffset is the column-0 distance from the row's left edge to the
// point cellPad before the cell content — i.e. what Layout adds to rect.X
// before the generic `+ cellPad` cell inset is applied. Every leading
// element (selection checkbox, caret) is separated from its neighbour by
// exactly cellPad; nesting depth adds Indent per level. The caret slot is
// reserved for every row when the tree shows carets, so leaf rows and
// caret rows share one content X; SuppressCaret releases the slot AND the
// pad that separated it, so a suppressed caret leaves no gap behind. The
// drag handle paints flush with its gutter's trailing edge (see
// drawRowReorderChrome), so the handle→content gap is the cell inset too. Row-kind chips (RowKinds) add their
// width on top via kindBadgeFull at the measure/layout call sites —
// never in here, so caret hit-testing and indent guides keep addressing
// pre-chip positions. Pass the checkboxLead / indentCol0
// flags Layout computed.
func (tt *Tree) col0LeadOffset(node *TreeNode, checkboxLead, indentCol0 bool) int {
	return tt.col0LeadAt(tt.visualDepth(node), checkboxLead, indentCol0)
}

// col0LeadAt is col0LeadOffset for a visual depth rather than a node: the one
// lead computation behind both the per-row layout and Col0LeadPx, so the
// exported resolver can never disagree with where cells actually land.
func (tt *Tree) col0LeadAt(depth int, checkboxLead, indentCol0 bool) int {
	pad := tt.cellPad()
	caret := indentCol0 && !tt.SuppressCaret
	// Leading drag-handle gutter (0 unless rows are reorderable), reserved
	// ahead of the checkbox/caret so the handle never overlaps content.
	x := tt.rowHandleGutter()
	if checkboxLead {
		x += pad + tt.checkboxW() // edge→checkbox = pad
		if caret {
			x += pad // checkbox→caret = pad
		}
	} else if caret {
		x += pad // edge→caret = pad
	}
	if indentCol0 {
		x += depth * tt.indentStep()
	}
	if caret {
		x += tt.caretSlotW()
	}
	return x
}

// caretXOf returns the screen X at which node's column-0 expand/collapse
// caret is drawn and hit-tested. Valid only for nodes that render a caret.
func (tt *Tree) caretXOf(node *TreeNode) int {
	cbLead := tt.selectionSlot()
	return tt.Bounds().X + tt.col0LeadOffset(node, cbLead, true) - tt.caretSlotW()
}

// CaretAt returns the row whose expand/collapse caret is at pos, nil when none
// is: a press there folds the row and does nothing else, so a host that opens
// something on a press asks here first. There is no caret in a flat table, in a
// row without children and with SuppressCaret.
func (tt *Tree) CaretAt(pos render.Point) *TreeNode {
	row, col := tt.rowColAt(pos)
	if row < 0 || row >= len(tt.visible) || col != 0 || tt.SuppressHierarchy || tt.SuppressCaret {
		return nil
	}
	node := tt.visible[row]
	if !tt.hasCaret(node) {
		return nil
	}
	if x := tt.caretXOf(node); pos.X < x || pos.X >= x+tt.caretSlotW()+tt.cellPad() {
		return nil
	}
	return node
}

// rowHOf returns the height of the row at the given visible index. A row hugs
// its content: an interactive control cell (a ComboBox, Checkbox, TextInput —
// any non-Label widget in node.Cells) contributes exactly its own height with
// NO vertical padding added, because the control already carries its internal
// padding and stacking another margin on top reads as a gap. Text contributes
// its height plus RowPadV on both sides, which also grows a wrapping
// multi-line label. The row is the larger of the two, so a control never
// strips the text beside it of its margin. When RowHeightFn is set it may grow
// the row further, but never below that.
func (tt *Tree) rowHOf(row int) int {
	if row < 0 || row >= len(tt.visible) {
		return tt.textLineH() + tt.rowPadPx()
	}
	node := tt.visible[row]
	if node.IsSeparator {
		return tt.separatorRowH()
	}
	h := tt.rowBoxH(node)
	if tt.RowHeightFn != nil {
		if hh := tt.RowHeightFn(node); hh > h {
			h = hh
		}
	}
	if h < 1 {
		h = 1
	}
	return h
}

// rowBoxH is the full height of a row, padding included. It splits the row's
// cells into text (Labels) and controls (any other widget) and takes the larger
// of what each needs. A control needs its own height PLUS the divider inset on
// both sides when the row draws separators: a control that fills the row to its
// edge touches both dividers, so the in-cell density contract (owner decision
// 2026-12-07) gives every control a Space(cellBoxGapUnits) band above and below
// — layout's centring then places the control that far from each divider. With
// RowNone (menus, RuleEditor, MinimalChrome lists) the control keeps its bare
// height. Text needs its height PLUS rowPadPx, because a glyph run has no
// padding of its own — the line box stops at the descender, so text laid out
// flush to the row edge has its descenders sitting on the boundary and the next
// row's ascenders directly beneath.
//
// Taking the max is what keeps those independent. Letting a control collapse the
// row to the bare text height (which is what "a control row hugs the control"
// used to mean) silently stripped every text cell beside it of its margin, so a
// table whose last column held a dropdown lost the breathing room under every
// wrapped description in the table.
func (tt *Tree) rowBoxH(node *TreeNode) int {
	textH, ctrlH := tt.rowCellHeights(node)
	h := ctrlH
	if ctrlH > 0 && tt.rowSeparator() != RowNone {
		h += 2 * theme.Active().Tokens.Space(cellBoxGapUnits)
	}
	// A two-line row (a second line below its first) carries the same top
	// and bottom padding as a one-line row of the same Size: the one-line
	// baseline is textLineH()+rowPadPx, so a two-line control cell (the
	// menu's avatar / submenu cells) takes that same per-side pad around
	// its two lines. A one-line control row keeps hugging its control.
	// A cell that already pads itself (notification row bodies carry
	// their own InnerPadding) reports its padded height, so a second
	// line there must not add the pad a second time.
	if ctrlH > 0 && node != nil && tt.rowHasSecondLine(node) && !tt.rowCellSelfPadded(node) {
		if padded := ctrlH + tt.rowPadPx(); padded > h {
			h = padded
		}
	}
	if textH > 0 {
		if padded := textH + tt.rowPadPx(); padded > h {
			h = padded
		}
	}
	if lh := tt.textLineH(); h < lh {
		h = lh
	}
	return h
}

// rowHasSecondLine reports whether node's row carries a second line: a
// Detail line, or a control cell that stacks two lines (the menu's avatar
// and submenu cells). A two-line row pads around both lines like a
// one-line row pads around its single line.
func (tt *Tree) rowHasSecondLine(node *TreeNode) bool {
	if node.Detail != "" {
		return true
	}
	for _, cell := range node.Cells {
		if two, ok := cell.(*menuTwoLineCell); ok && two.twoLine {
			return true
		}
	}
	return false
}

// rowCellSelfPadded reports whether node's row has a cell whose measured
// height already includes the row's vertical pad (a layout with
// InnerPadding Top/Bottom, e.g. the notification row body). Such a cell
// must not take rowPadPx again in rowBoxH.
func (tt *Tree) rowCellSelfPadded(node *TreeNode) bool {
	for col := range tt.columns {
		if tt.ActionsReveal == ActionsRevealOnHover && tt.isActionColumn(col) {
			continue
		}
		if tt.cellFolded(col) {
			continue
		}
		cell := tt.cellFor(node, col)
		if cell == nil {
			continue
		}
		if lay := cell.Base().LayoutEngine(); lay != nil {
			if p := lay.Padding(); p.Top > 0 || p.Bottom > 0 {
				return true
			}
		}
	}
	return false
}

// rowCellHeights returns the row's tallest text-cell height and tallest
// control-cell height, each measured at its resolved column inner width.
// Action columns under ActionsRevealOnHover are left out: they resolve to
// zero width and their cells float with the shown row's group, never sitting
// in the row.
//
// A per-node pre-built cell (the heterogeneous case — a property panel Value column
// with a Label on one row and a ComboBox on the next) is classified by type: a
// *Label counts as text, anything else as a control. A homogeneous
// source/CellFor/default column is classified the same way: a *Label column
// folds into textH at the memoized column floor — keeping a large
// single-line table at O(cols), not O(rows·cols), measurements — while a
// control column folds into ctrlH with no added padding. TruncateWrap
// forces per-row measurement of text cells so a wrapping label reports its true
// multi-line height.
func (tt *Tree) rowCellHeights(node *TreeNode) (textH, ctrlH int) {
	// A subheader paints as one Title line across the full row
	// (drawRowRange), so it is as tall as one heading line — the header's
	// height — and never depends on a column's width.
	if node != nil && node.IsSubheader {
		return tt.headingLineH(), 0
	}
	wrap := tt.CellTruncate == TruncateWrap
	widths := tt.columnWidths()
	pad := tt.cellPad()
	lineH := tt.textLineH()
	indentCol0 := !tt.SuppressHierarchy && tt.hasAnyVisibleCaret()
	checkboxLead := tt.selectionSlot()
	innerWOf := func(col int) int {
		innerW := 4096
		if col < len(widths) {
			innerW = widths[col] - 2*pad
			if col == 0 {
				innerW -= tt.col0LeadOffset(node, checkboxLead, indentCol0) + tt.kindBadgeFull(node)
			}
		}
		if innerW <= 0 {
			// No usable column width yet (a Tree with no column resolved):
			// fall back to unconstrained so text reports its natural single line
			// rather than wrapping to a width-1 tower.
			innerW = 4096
		}
		return innerW
	}
	for col := range tt.columns {
		// Under On hover an action column resolves to zero width and its cell
		// never sits in the row — the shown row's group floats over the cells —
		// so the column contributes nothing to the row height, folded or not.
		if tt.ActionsReveal == ActionsRevealOnHover && tt.isActionColumn(col) {
			continue
		}
		// A folded action column contributes only its host-supplied kebab or
		// nothing (the rest): node.Cells[col] is not what is drawn there.
		if tt.cellFolded(col) {
			if cell := tt.cellFor(node, col); cell != nil {
				h := cell.Measure(render.Constraints{MaxW: innerWOf(col), MaxH: 4096}).H
				if fh := cell.Base().Hints.Min.H; fh > h {
					h = fh
				}
				if h > ctrlH {
					ctrlH = h
				}
			}
			continue
		}
		// Heterogeneous per-node cell: measure and classify by widget type.
		// The test must be usesNodeCell, not a bare node.Cells lookup — cellFor
		// declines a supplied cell on an Editable tree and substitutes its own
		// editable Label, and measuring the one that is NOT drawn sizes the row
		// from a compact control while a wrapping Label paints in its place.
		if tt.usesNodeCell(node, col) {
			cell := node.Cells[col]
			_, isText := cell.(*Label)
			h := cell.Measure(render.Constraints{MaxW: innerWOf(col), MaxH: 4096}).H
			if fh := cell.Base().Hints.Min.H; fh > h {
				h = fh
			}
			if isText {
				if h > textH {
					textH = h
				}
			} else if h > ctrlH {
				ctrlH = h
			}
			continue
		}
		// A row carrying supporting text is NOT interchangeable with the other
		// rows of its column: its height is however far its own detail wraps,
		// so the column's memoized single-line floor below cannot describe it.
		// Measure this row's own cell, exactly as wrap mode does.
		if col == 0 && node.Detail != "" {
			if cell := tt.cellFor(node, col); cell != nil {
				h := cell.Measure(render.Constraints{MaxW: innerWOf(col), MaxH: 4096}).H
				if fh := cell.Base().Hints.Min.H; fh > h {
					h = fh
				}
				if h > textH {
					textH = h
				}
			}
			continue
		}
		// Homogeneous column: text renders at the memoized text floor (or a
		// wrapping row's own height in wrap mode); a control column hugs
		// its control with no added padding — the control already carries
		// its own, and stacking the row margin on top is the gap the rule
		// rows showed. In wrap mode the row's own lazy cell decides per
		// row; otherwise the column's memoized kind decides for all rows.
		if wrap {
			cell := tt.cellFor(node, col)
			if cell == nil {
				continue
			}
			h := cell.Measure(render.Constraints{MaxW: innerWOf(col), MaxH: 4096}).H
			if fh := cell.Base().Hints.Min.H; fh > h {
				h = fh
			}
			if treeTextCell(cell) {
				if h > textH {
					textH = h
				}
			} else if h > ctrlH {
				ctrlH = h
			}
			continue
		}
		if tt.columnCellIsText(col) {
			h := lineH
			if f := tt.columnContentMinHeight(col); f > h {
				h = f
			}
			if h > textH {
				textH = h
			}
		} else if f := tt.columnContentControlHeight(col); f > ctrlH {
			ctrlH = f
		}
	}
	return
}

// columnContentMinHeight returns the memoized row-height floor a homogeneous
// column's cell WIDGET declares (its Hints.Min.H), the vertical mirror of
// columnContentMinWidth. Cells in a source / CellFor / default column share a
// type, so probing the first visible cell is representative and O(1); the
// result is cached in colMinH (invalidated when the cell cache resets) so the
// per-row rowCellFloorH walk doesn't re-probe every frame.
func (tt *Tree) columnContentMinHeight(col int) int {
	if len(tt.colMinH) != len(tt.columns) {
		tt.colMinH = make([]int, len(tt.columns))
		for c := range tt.columns {
			tt.colMinH[c] = tt.probeColumnMinHeight(c)
		}
	}
	if col < 0 || col >= len(tt.colMinH) {
		return 0
	}
	return tt.colMinH[col]
}

// probeColumnCell returns the first visible row's homogeneous (lazy) cell
// in col — the representative the memoized floors derive from — or nil when
// every row carries its own per-node cell. Skips rows whose cell comes from
// a per-node Cells slot (those are probed directly in rowCellHeights) so the
// probe reflects only the column's homogeneous lazy cell.
func (tt *Tree) probeColumnCell(col int) core.Widget {
	for _, node := range tt.visible {
		if col < len(node.Cells) && node.Cells[col] != nil && !tt.templateOwnsCell(node, col) && !tt.textPartsOwnsCell(node, col) && !tt.valueIconOwnsCell(node, col) {
			continue
		}
		if cell := tt.cellFor(node, col); cell != nil {
			return cell
		}
	}
	return nil
}

// probeColumnMinHeight measures the first visible cell in col and returns its
// declared Hints.Min.H. Skips rows whose cell comes from a per-node Cells slot
// (those are probed directly in rowCellFloorH) so the probe reflects only the
// column's homogeneous lazy cell.
func (tt *Tree) probeColumnMinHeight(col int) int {
	cell := tt.probeColumnCell(col)
	if cell == nil {
		return 0
	}
	cell.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
	return cell.Base().Hints.Min.H
}

// columnCellIsText reports whether column col's homogeneous cell renders
// text (a *Label, or the Tree's own text-parts line of them — see
// treeTextCell): text rows pad around it, while a control column's rows
// hug the control. A column with no homogeneous cell reads as text, so rows
// whose cells all come from per-node slots keep their line-height floor
// exactly as before. Memoized beside the floors it classifies.
func (tt *Tree) columnCellIsText(col int) bool {
	if len(tt.colIsText) != len(tt.columns) {
		tt.colIsText = make([]bool, len(tt.columns))
		for c := range tt.columns {
			tt.colIsText[c] = true
			if cell := tt.probeColumnCell(c); cell != nil {
				tt.colIsText[c] = treeTextCell(cell)
			}
		}
	}
	if col < 0 || col >= len(tt.colIsText) {
		return true
	}
	return tt.colIsText[col]
}

// columnContentControlHeight returns the memoized row-height floor a
// homogeneous CONTROL column's cell widget declares: its measured height,
// floored at Hints.Min.H — the control counterpart to
// columnContentMinHeight, imposed with no added padding because the control
// already carries its own. The measured height matters, not just the hint:
// a row composite that sizes itself in Measure (a file row reporting
// RowHeightPx) carries no Min hint, and a hint-only floor would collapse
// it to the text line.
func (tt *Tree) columnContentControlHeight(col int) int {
	if len(tt.colCtrlH) != len(tt.columns) {
		tt.colCtrlH = make([]int, len(tt.columns))
		for c := range tt.columns {
			if !tt.columnCellIsText(c) {
				tt.colCtrlH[c] = tt.probeColumnControlHeight(c)
			}
		}
	}
	if col < 0 || col >= len(tt.colCtrlH) {
		return 0
	}
	return tt.colCtrlH[col]
}

// probeColumnControlHeight measures the first visible control cell in col
// and returns its height, floored at its declared Hints.Min.H.
func (tt *Tree) probeColumnControlHeight(col int) int {
	cell := tt.probeColumnCell(col)
	if cell == nil {
		return 0
	}
	h := cell.Measure(render.Constraints{MaxW: 4096, MaxH: 4096}).H
	if fh := cell.Base().Hints.Min.H; fh > h {
		h = fh
	}
	return h
}

// rowYOf returns the Y offset of row's top edge relative to bodyTop().
// Reads from the rowYs cache, rebuilding it first if it no longer matches
// the current layout.
func (tt *Tree) rowYOf(row int) int {
	if len(tt.rowYs) != len(tt.visible)+1 {
		tt.rebuildRowYs()
	}
	if row < 0 {
		return 0
	}
	if row > len(tt.visible) {
		row = len(tt.visible)
	}
	return tt.rowYs[row]
}

// rebuildRowYs recomputes the cumulative row-Y cache from rowHOf. An open
// drop gap is built into the cache — rows at or below dropGapRow shift down
// by dropGapH — so every consumer (painting, hit-testing, cell-widget
// layout) sees the parted list consistently.
func (tt *Tree) rebuildRowYs() {
	tt.rowYsWidths = append(tt.rowYsWidths[:0], tt.columnWidths()...)
	tt.rowYs = make([]int, len(tt.visible)+1)
	y := 0
	for i := range tt.visible {
		tt.rowYs[i] = y
		y += tt.rowHOf(i)
	}
	tt.rowYs[len(tt.visible)] = y
	if tt.dropGapRow >= 0 {
		for i := tt.dropGapRow; i <= len(tt.visible); i++ {
			tt.rowYs[i] += tt.dropGapH
		}
	}
}

// ensureRowYs rebuilds the row-Y cache if it no longer matches the current
// layout. Called once at the head of each pass that consumes the cache —
// Layout, Draw, and the event-rate hit-test paths — rather than from rowYOf,
// which runs per row and must stay O(1): detecting a width change means
// re-resolving every column, which probes a cell and measures a title apiece.
//
// A pass-level check is what keeps Draw honest. Draw positions rows from these
// prefix sums but paints each one at its live measured height, so a cache that
// outlives a column resize spaces rows at the old heights while the cells wrap
// to more lines, and every row slices the extra lines off the one above. The
// row COUNT is unchanged through all of that, which is why the cheap guard the
// readers use can't see it.
func (tt *Tree) ensureRowYs() {
	if tt.rowHeightsStale() {
		tt.rebuildRowYs()
	}
}

// rowHeightsStale reports whether the rowYs cache no longer matches the
// current layout — either the row count changed, or the resolved column widths
// did. Width matters because rowCellHeights measures a wrapping cell at its
// column's inner width: narrow the column and the same text needs another
// line, so every row below it moves.
func (tt *Tree) rowHeightsStale() bool {
	if len(tt.rowYs) != len(tt.visible)+1 {
		return true
	}
	widths := tt.columnWidths()
	if len(widths) != len(tt.rowYsWidths) {
		return true
	}
	for i, w := range widths {
		if w != tt.rowYsWidths[i] {
			return true
		}
	}
	return false
}

// rowAtBodyY returns the visible row index whose vertical span contains
// the body-local Y offset (relative to bodyTop()), or -1 when y is
// outside the body. Binary-searches the rowYs cache so the per-pointer-event
// cost is O(log rows) whether row heights are uniform or auto: mouse move,
// drag hover and click all route through here, and a flat table with tens of
// thousands of rows must not pay a full scan on every event.
//
// The search finds the first row whose BOTTOM is past y. Since rowYs is
// non-decreasing, that row's top is at or below y (the minimality of the
// search, plus the drop-gap branch below for row 0), so it is exactly the
// row the linear scan returns. A zero-height row can never be the result —
// its bottom equals its top, so the predicate is false for it — the row
// that actually contains y (the last of a run sharing its top with end > y)
// is what comes back. y at or past the cache's end finds no row and reads
// as -1.
func (tt *Tree) rowAtBodyY(y int) int {
	if y < 0 {
		return -1
	}
	tt.ensureRowYs()
	// A drop gap open above row 0 leaves a band before rowYs[0]; map it to
	// row 0 (its before-zone) so the hovered insert index stays stable
	// instead of flickering between "before first" and "no row".
	if len(tt.visible) > 0 && y < tt.rowYs[0] {
		return 0
	}
	// First row whose bottom (rowYs[i+1]) is past y. The predicate is
	// monotone in i, so sort.Search applies; a result of len(visible)
	// means y is at or past the end and no row contains it.
	i := sort.Search(len(tt.visible), func(i int) bool { return tt.rowYs[i+1] > y })
	if i >= len(tt.visible) {
		return -1
	}
	return i
}

// visibleRowRange returns the half-open [first, last) row interval that
// intersects clip, given the absolute Y of the first row (bodyTop). clip is
// typically screen.Bounds() — the parent scroll container's clipped sub-image.
// An empty clip falls back to the full visible list.
//
// It always reads the rowYs prefix sums (binary-searched, so a Source-mode
// tree with thousands of rows stays cheap). There is deliberately no
// uniform-height shortcut: rows are auto-sized from their cells (rowBoxH), and
// a row of compact controls is SHORTER than the text row height, so any
// estimate that divides the clip by one nominal pitch over-counts the space
// each row takes and culls the tail rows that in fact fit — the last handler
// row of a table whose rows hold ComboBoxes was positioned, laid out, and
// never painted. Draw already rebuilds the cache before painting, so reading
// it here costs nothing extra.
func (tt *Tree) visibleRowRange(clip image.Rectangle, bodyTop int) (first, last int) {
	last = len(tt.visible)
	if last == 0 || clip.Empty() {
		return 0, last
	}
	tt.ensureRowYs()
	yMin := clip.Min.Y - bodyTop
	yMax := clip.Max.Y - bodyTop
	// first: the first row whose bottom is below yMin. rowYs is
	// non-decreasing, so sort.Search finds it directly.
	first = sort.Search(len(tt.visible), func(i int) bool { return tt.rowYs[i+1] > yMin })
	// last: the first row whose top is at or past yMax.
	last = sort.Search(len(tt.visible), func(i int) bool { return tt.rowYs[i] >= yMax })
	if last < first {
		last = first
	}
	return first, last
}

// headerVisible reports whether the column header strip should be shown.
// Returns false when SuppressHeader is set, and also when there is no
// source and no host — in that state the tree is empty and the
// default "Column 1" header reads as a broken placeholder.
func (tt *Tree) headerVisible() bool {
	if tt.SuppressHeader {
		return false
	}
	// No source and no explicitly-set columns means the tree is empty/unconnected;
	// suppress the "Column 1" ghost header that appears in this state.
	if tt.source == nil && len(tt.columns) == 0 && !tt.designerAddColumnPub.HasSubscribers() {
		return false
	}
	return true
}

// headerH returns the effective header strip height: one Title line plus
// 2×Space(RowPadV), the same height as a section heading row, or 0 when the
// header is hidden. A title that WrapHeader wraps adds its other lines. List sets SuppressHeader so a single-column list reads as
// a flat list, not a table with a column header.
func (tt *Tree) headerH() int {
	if !tt.headerVisible() {
		return 0
	}
	// Header titles paint in the Title role, so the header is one Title line
	// (never shorter than a body line) plus RowPadV padding on both sides — the
	// same height as a section heading row.
	h := max(tt.textLineH(), tt.headingLineH()) + tt.rowPadPx()
	if tt.WrapHeader {
		h += (tt.wrappedTitles().most - 1) * tt.headingLineH()
	}
	return h
}

// ensureFilterBar lazily builds the Tree's own chip FilterBar, bound to the
// Tree itself. Deferred so trees that never filter (menus, dropdowns, plain
// lists) never pay for a bar or its subscription.
func (tt *Tree) ensureFilterBar() *FilterBar {
	if tt.filterBar == nil {
		tt.filterBar = NewFilterBar(tt.ID()+"-filterbar", tt)
		tt.filterBar.SetParent(tt) // Children returns it: its chain must reach the Tree
	}
	return tt.filterBar
}

// topBandInset is the padding around the internal top band, so its contents
// don't butt against the widget edges or the header rule.
func (tt *Tree) topBandInset() int { return theme.Active().Tokens.Space(1) }

// filterBarW is the width granted to the chip FilterBar in the top band: the
// inset-inner width less whatever the right-aligned trailing group claims, so
// wrapping chips reflow against the group rather than under it.
func (tt *Tree) filterBarW() int {
	inset := tt.topBandInset()
	w := tt.Bounds().W - 2*inset
	if w <= 0 {
		w = unboundedMeasureW // pre-layout: no width granted yet
	}
	if a := tt.trailingGroupSize(); a.W > 0 {
		w -= a.W + inset + tt.trailingCountSize().W
	}
	if w < 0 {
		w = 0
	}
	return w
}

// topBandH is the height reserved at the very top of the Tree for the band that
// hosts the chip FilterBar (left) and the trailing action group (right), or 0
// when the Tree has neither. Everything below — header, rows, footer — is
// offset by this band via coreBounds/headerTop/bodyTop, while Bounds() stays
// the full widget rect so hit-testing still routes band clicks into the Tree.
//
// The band is at least addRowHeight tall whenever it hosts the group, so the
// affordance keeps the chrome height it had as a bottom strip.
func (tt *Tree) topBandH() int {
	if !tt.ShowFilter && !tt.trailingGroupVisible() {
		// The band is gone but the group's flags may be stale (a cleared
		// selection hides nothing by itself) — sync the built group so a
		// resurrected band sizes against the fresh set. No group is built
		// here; plain trees stay lazy.
		if tt.trailingGroup != nil {
			tt.syncTrailingGroup()
		}
		return 0
	}
	h := 0
	if a := tt.trailingGroupSize(); a.W > 0 {
		h = a.H
		if h < addRowHeight {
			h = addRowHeight
		}
	}
	if tt.ShowFilter {
		if fh := tt.ensureFilterBar().Measure(render.Constraints{MaxW: tt.filterBarW()}).H; fh > h {
			h = fh
		}
	}
	return h + 2*tt.topBandInset()
}

// headerTop is the Y of the header strip's top — Bounds().Y pushed down past
// the internal filter bar band. Header geometry anchors here instead of
// Bounds().Y so the band sits above the header.
func (tt *Tree) headerTop() int { return tt.Bounds().Y + tt.topBandH() }

// columnRectInRow returns the rect a cell at (col, row) occupies.
// row is 0-indexed into the visible list (header + RowOffset excluded).
func (tt *Tree) columnRectInRow(col, row int) render.Rect {
	widths := tt.columnWidths()
	x := tt.columnLeftW(widths, col)
	y := tt.bodyTop() + tt.rowYOf(row)
	w := 0
	if col < len(widths) {
		w = widths[col]
	}
	return render.Rect{X: x, Y: y, W: w, H: tt.rowSpanH(row)}
}

// rowSpanH is the height the rowYs cache gives row — what rowHOf measured
// when the cache was built — so a caller positioning many cells reads the row
// heights instead of re-measuring every cell in the row per cell (rowHOf walks
// the row's cells; Layout asks once per cell, per frame). The drop gap rowYs
// opens above dropGapRow is not part of the row before it.
func (tt *Tree) rowSpanH(row int) int {
	if len(tt.rowYs) != len(tt.visible)+1 {
		tt.rebuildRowYs()
	}
	if row < 0 || row >= len(tt.visible) {
		return tt.rowHOf(row)
	}
	h := tt.rowYs[row+1] - tt.rowYs[row]
	if tt.dropGapRow >= 0 && row+1 == tt.dropGapRow {
		h -= tt.dropGapH
	}
	return h
}

// RowAt returns the visible row index at p, or -1 when p falls in the
// header strip or outside the body. Convenience wrapper over rowColAt
// for callers that don't care about the column.
func (tt *Tree) RowAt(p render.Point) int {
	r, _ := tt.rowColAt(p)
	return r
}

// RowCenterY returns the Y of the vertical centre of visible row
// `index` in the tree's own coordinate space — i.e., relative to
// whatever (X, Y) the tree's last Layout placed it at. Returns
// false when the index is out of range or the tree hasn't laid
// out yet. The "screen-ness" of the returned value depends on
// where the parent laid the tree out; inside a graphs.Graph
// frame the inner widget is laid out at node-local (0,0), so the
// value is node-local Y. Callers needing screen Y must add the
// tree's parent-chain offset themselves.
func (tt *Tree) RowCenterY(index int) (int, bool) {
	if index < 0 || index >= len(tt.visible) {
		return 0, false
	}
	if tt.Bounds().H == 0 {
		return 0, false
	}
	tt.ensureRowYs()
	return tt.bodyTop() + tt.rowYs[index] + tt.rowHOf(index)/2, true
}

// RowIndexByLabel returns the visible row index of the first row
// whose Label matches s, or -1. Stable label lookup for hosts
// that key rows by name (e.g., a column in a schema editor).
func (tt *Tree) RowIndexByLabel(s string) int {
	for i, n := range tt.visible {
		if n != nil && n.Label == s {
			return i
		}
	}
	return -1
}

// TotalRowsHeight is the sum of every visible row's height (excluding
// the header strip and "+ Add row" affordance). Useful for callers that
// implement their own scrollbar / scroll math around an embedded
// Tree.
func (tt *Tree) TotalRowsHeight() int { return tt.rowYOf(len(tt.visible)) }

// TotalColumnsWidth is the sum of every resolved column width — the
// horizontal peer of TotalRowsHeight, for callers driving their own
// ScrollX. Exceeds Bounds().W only when the columns could not shrink
// far enough to fit; that surplus is exactly what ScrollX reveals.
func (tt *Tree) TotalColumnsWidth() int {
	total := 0
	for _, w := range tt.columnWidths() {
		total += w
	}
	return total
}

// columnsOriginX is the absolute X of the scrollable column block's left
// edge — Bounds().X when nothing is frozen, shifted left by ScrollX. It is
// the anchor the scrollable columns derive from; frozen columns pin to
// Bounds().X via columnLeft and never consult it. Prefer columnLeft over
// this whenever a specific column's edge is needed.
func (tt *Tree) columnsOriginX() int { return tt.Bounds().X - tt.ScrollX }
