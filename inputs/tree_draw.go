package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// treeDrawState carries the frame, style, and theme values Draw resolves
// once for its section painters.
type treeDrawState struct {
	th          *theme.Theme
	tok         theme.Tokens
	b           render.Rect
	core        render.Rect
	frame       render.Rect
	headerFrame render.Rect
	inner       canvas.Surface
	st          *render.Style
	headerH     int
	band        render.Rect
	bandRounded bool
	bandRadius  int
	widths      []int
}

func (tt *Tree) Draw(s canvas.Surface) {
	tt.syncAccess()
	if f := tt.frameless(); f != tt.paintedFrameless {
		tt.paintedFrameless = f
		tt.Repaint()
	}
	ds := tt.prepareDraw(s)
	tt.drawTopBand(ds)
	tt.drawHeaderStrip(ds)
	rowsTarget, firstRow, lastRow, bodyTop := tt.bodyRowsTarget(ds)
	tt.fillSourcePages(firstRow, lastRow)
	// A source that answered at once has changed the rows.
	firstRow, lastRow = tt.visibleRowRange(rowsTarget.Bounds(), bodyTop)
	if tt.waitingSkeletonRows() {
		tt.drawDataSkeletonRows(rowsTarget, ds, bodyTop)
	} else {
		tt.drawRowRange(rowsTarget, ds, firstRow, lastRow, bodyTop)
		tt.drawDataError(rowsTarget)
	}
	// The composed validation message and its Error ring paint after the
	// cells, on the body clip, so the box sits on top of the rows below.
	tt.drawCellMessage(rowsTarget, ds)
	// The empty state, over the body background and inside the body clip.
	tt.drawEmptyState(rowsTarget)
	tt.drawBodyChrome(rowsTarget, ds, firstRow, lastRow)
	tt.drawTreeFrame(s, ds)
}

// prepareDraw resolves the theme, style, frame, header band, and interior
// clip Draw's section painters share.
func (tt *Tree) prepareDraw(s canvas.Surface) treeDrawState {
	// Re-measure before anything reads a row position. A host may repaint
	// without re-laying the tree out — data landed, a cell's text was edited,
	// the theme's metrics changed — and painting rows at stale spacing is what
	// clips a wrapped cell against the row below it.
	tt.ensureRowYs()
	th := theme.Active()
	tok := th.Tokens
	b := tt.Bounds()
	core := tt.coreBounds() // header + rows live below the filter band
	st := tt.themedStyle()

	// Outer frame follows the widget's shape role — the same source the row
	// fills already use (theme.ShapeRadius below) — when the host hasn't
	// pinned an explicit BorderRadius. A Sharp Tree keeps square corners
	// (radius 0, unchanged); a Soft/Pill one (e.g. the TreeEmbedded variant)
	// rounds its container. Copy the style so the shared themed default isn't
	// mutated.
	//
	// The radius resolves against the WIDTH, not min(w, h): a table's corner
	// rounding is a property of the container, not of how many rows it holds, so
	// a 1-row table and a 30-row table of the same width must round identically.
	// Passing the content-driven height would shrink a short table's corners
	// below a tall one's — two property panel tables side by side would visibly
	// mismatch.
	// However, clamp to half the actual height to prevent the corner radius from
	// clipping row content on short tables.
	if st.BorderRadius == 0 {
		if r := theme.ShapeRadius(tt.Shape(), b.W, b.W); r > 0 {
			// For short tables, don't let the radius exceed half the height
			if r > b.H/2 {
				r = b.H / 2
			}
			cp := *st
			cp.BorderRadius = r
			st = &cp
		}
	}

	// Background + outer border. DrawBackgroundBorder honours
	// st.BackgroundColor, st.BorderColor/Width, and st.BorderRadius so
	// host-set Style overrides (set on the Style panel)
	// actually paint here instead of being silently ignored. Skipped for a
	// flat-surface List (dropdown/menu content) — its Popover paper is the
	// surface, so painting our own box double-draws and bands the padding —
	// and for a frameless tree (explicit, or framed by an ancestor), whose
	// page surface shows straight through.
	//
	// The header band (see the header strip below) rides in the same cached
	// layer as the background: both are static between style and layout
	// changes, and the band's anti-aliased top corners are the costliest
	// thing the header paints.
	frameless := tt.frameless()
	headerFrame := b
	if !frameless {
		headerFrame = tt.frameInner(st)
	}
	headerH := tt.headerH()
	var band render.Rect
	bandRounded, bandRadius := false, 0
	if tt.headerVisible() && !tt.FlatHeader && tok.SurfaceHigh.A > 0 {
		// With no top band above it the header IS the widget's top edge, so
		// its fill has to round with the container — a square band there
		// left a Soft/Pill table square on top and rounded on the bottom.
		// The band spans the frame, not the column area. coreBounds reserves
		// the vertical scrollbar's gutter out of the width, but that bar's
		// track is the BODY viewport — it starts below the header — so
		// stopping the band at the gutter left a bare strip of body surface
		// between the header and the frame, a vertical seam running the
		// header's height that read as a second border around the header.
		band = render.Rect{X: headerFrame.X, Y: core.Y, W: headerFrame.W, H: headerH}.Intersect(headerFrame)
		if r := st.BorderRadius; r > 0 && core.Y == b.Y {
			// Inside the frame the corner is the border's radius less the
			// border width — the same inner radius DrawBackgroundBorder
			// gives the widget's own background fill.
			bandRounded, bandRadius = true, max(r-st.BorderWidth, 0)
		}
	}
	if !frameless {
		key := treeChromeKey{
			bg:          st.PaintKey(),
			frame:       render.Rect{X: headerFrame.X - b.X, Y: headerFrame.Y - b.Y, W: headerFrame.W, H: headerFrame.H},
			bandRounded: bandRounded,
			bandRadius:  bandRadius,
			bandColor:   tok.SurfaceHigh,
		}
		if band.W > 0 && band.H > 0 {
			key.band = render.Rect{X: band.X - b.X, Y: band.Y - b.Y, W: band.W, H: band.H}
		}
		tt.drawBackgroundChrome(s, st, key)
	}
	// The frame is authoritative, not defended: every interior painter below —
	// bands, titles, rows, dividers, scrollbars, footer, drag feedback — draws
	// through `inner`, a sub-surface clipped to the box the border encloses, so
	// none of them CAN touch the straight runs of the frame; and the frame
	// itself is painted once more, last, with full coverage (see the end of
	// this method), which settles the corner arcs the rectangular clip can't
	// protect. A flat-surface List paints no frame of its own — its Popover
	// paper is the surface — so inner is the screen itself there. A frameless
	// tree likewise paints no frame: its page surface shows straight through.
	frame := headerFrame
	inner := s
	if frame != b {
		inner = s.SubSurface(image.Rect(frame.X, frame.Y, frame.Right(), frame.Bottom()))
	}
	widths := tt.columnWidths()
	return treeDrawState{
		th:          th,
		tok:         tok,
		b:           b,
		core:        core,
		frame:       frame,
		headerFrame: headerFrame,
		inner:       inner,
		st:          st,
		headerH:     headerH,
		band:        band,
		bandRounded: bandRounded,
		bandRadius:  bandRadius,
		widths:      widths,
	}
}

// drawTopBand paints the filter bar and trailing action group, then the rule
// under them where the header does not already mark the band's lower edge.
func (tt *Tree) drawTopBand(ds treeDrawState) {
	// The top band: the Tree's own chip FilterBar on the left, the trailing
	// action group on the right (both laid out by layoutTopBand). Painted
	// over the body fill, which is what keeps the container's top corners
	// rounded — the band adds no fill of its own.
	if tt.ShowFilter && tt.filterBar != nil {
		tt.filterBar.Draw(ds.inner)
	}
	if tt.trailingGroup != nil && !tt.trailingGroupRect().IsEmpty() {
		tt.trailingGroup.Draw(ds.inner)
		tt.drawTrailingDivider(ds)
	}
	if tt.trailingCountShown() {
		tt.trailingCount.Draw(ds.inner)
	}
	tt.drawTopBandRule(ds)
}

// drawTopBandRule paints the hairline that closes the top band off from the
// table below it. A filled header band marks that edge by itself, so the rule
// paints only where the band would otherwise run straight into titles or rows
// with nothing between them: a suppressed header, or a FlatHeader one.
//
// The rule is Outline, the boundary tone the frame itself is drawn in, not
// the OutlineVariant of the row dividers: controls-versus-data is a stronger
// division than row-versus-row, and a line in the dividers' tone read as one
// more row line.
func (tt *Tree) drawTopBandRule(ds treeDrawState) {
	if !tt.topBandRuled(ds) {
		return
	}
	// Full frame width for the same reason as the header rule: one stopping at
	// the scrollbar gutter leaves a notch beside the frame.
	rule := tt.topBandRuleRect(ds.frame)
	ds.inner.FillRect(image.Rect(rule.X, rule.Y, rule.Right(), rule.Bottom()), ds.tok.Outline)
}

// topBandRuled reports whether the top band needs its own bottom rule: the
// band exists, the theme has a boundary tone, and no filled header band sits
// directly under it.
func (tt *Tree) topBandRuled(ds treeDrawState) bool {
	if tt.topBandH() == 0 || ds.tok.Outline.A == 0 {
		return false
	}
	return ds.band.W <= 0 || ds.band.H <= 0
}

// topBandRuleRect is the 1px rule along the top band's lower edge, spanning
// frame. It is the last row of the band, so it never takes a pixel from the
// header or the rows.
func (tt *Tree) topBandRuleRect(frame render.Rect) render.Rect {
	return render.Rect{X: frame.X, Y: tt.headerTop() - 1, W: frame.W, H: 1}.Intersect(frame)
}

// drawTrailingDivider paints the hairline between the selection actions and
// "Add row", centred in the gap between them. It shows only while both sides
// do. The group cannot draw it: its divider entries have no hidden state, and
// this one must vanish with the selection.
func (tt *Tree) drawTrailingDivider(ds treeDrawState) {
	if !tt.addRowEnabled() || !tt.selectionActionsVisible() {
		return
	}
	add := tt.trailingAddBtn.Bounds()
	x := add.X - tt.trailingGroup.Gap/2
	pad := ds.tok.Space(1)
	ds.inner.FillRect(image.Rect(x, add.Y+pad, x+1, add.Bottom()-pad), ds.tok.OutlineVariant)
}

// drawHeaderStrip paints the header titles, affordances, and bottom rule.
func (tt *Tree) drawHeaderStrip(ds treeDrawState) {
	// Header strip with column titles. Skipped when SuppressHeader is set
	// (List) — a single-column list reads as a flat list.
	// Column dividers are drawn LATER, after the row paint, so zebra
	// stripes and selection overlays don't paint over them and leave the
	// dividers showing on every row except the highlighted one.
	if tt.headerVisible() {
		// SurfaceHigh sits one rung above the body's Surface fill, so the
		// header reads as raised without leaving the table's own elevation
		// band. SurfaceHighest is the top of the ramp — popover and menu
		// paper — and a header up there read as pasted on rather than part
		// of the table. FlatHeader callers drop the band and rely on the
		// bottom rule alone. A framed tree painted the band with its cached
		// background above; a frameless one has no cached background, so its
		// band paints here.
		if tt.frameless() && ds.band.W > 0 && ds.band.H > 0 {
			if ds.bandRounded {
				render.DrawRoundedFilledCornersAA(ds.inner, ds.band, ds.bandRadius, ds.bandRadius, 0, 0, ds.tok.SurfaceHigh)
			} else {
				ds.inner.FillRect(image.Rect(ds.band.X, ds.band.Y, ds.band.Right(), ds.band.Bottom()), ds.tok.SurfaceHigh)
			}
		}
		// Header title color: respect the user-set Style.TextColor
		// override (resolved via themedStyle) so a host who recolored
		// "Text Color" in the property panel sees it on the column titles
		// Tree paints itself. Falls back to OnSurface when nothing's set.
		titleCol := ds.tok.OnSurface
		if ds.st.TextColor != nil {
			titleCol = *ds.st.TextColor
		}
		for i, c := range tt.columns {
			// A folded action column paints no title: its cells are gone, or
			// replaced by a kebab the title would only mislabel. A floating one
			// (ActionsRevealOnHover) has no width to paint it in.
			if tt.cellFolded(i) || tt.actionColumnFloats(i) {
				continue
			}
			title := c.Title
			colW := ds.widths[i]
			x := tt.columnLeftW(ds.widths, i)
			// A hidden title leaves the header cell blank (the funnel and "⋮"
			// affordances still paint below): Title keeps naming the column
			// everywhere else, so only the word — and the sort caret anchored
			// to it — goes. A hidden title is never renamed, so there is no
			// live buffer to substitute either.
			if c.HideTitle {
				title = ""
			}
			// Timeline column: the dual-tier date header replaces the
			// plain title. It reads the same TimelineScale the bars do,
			// so header ticks and bar positions can never disagree.
			if tt.timelineActiveFor(i) {
				tt.paintTimelineHeader(ds.inner, ds.core, ds.headerH, x, colW)
				continue
			}
			// Rename-in-progress: the live buffer replaces the title and
			// alignment is forced to Left so the caret stays predictable
			// as the buffer grows past the column's stored width.
			editing := tt.IsEditingColumn(i)
			if editing {
				title = string(tt.editBuf)
			}
			if title != "" || editing {
				titleStart, contentRight := tt.headerTitleSpan(ds.widths, i)
				// Elide a too-wide title with an ellipsis rather than hard-
				// clipping mid-glyph ("Status" → "St"). Skipped while renaming:
				// the live buffer must stay whole so the caret math lines up.
				lines := []string{title}
				if !editing {
					fitW := contentRight - titleStart
					if fitW <= 0 {
						title = ""
					} else if wrapped := tt.wrappedTitles().lines[i]; len(wrapped) > 1 {
						lines = wrapped
					} else {
						title = fitSubheaderText(title, fitW)
						lines[0] = title
					}
				}
				tw := 0
				for _, ln := range lines {
					tw = max(tw, measureSubheaderText(ln))
				}
				tx := titleStart
				align := c.EffectiveAlign()
				if !editing {
					switch align {
					case ColumnAlignCenter:
						tx = titleStart + (contentRight-titleStart-tw)/2
					case ColumnAlignRight:
						tx = contentRight - tw
					}
				}
				if tx < titleStart {
					tx = titleStart
				}
				// Clip every header-title paint to [x, contentRight] so the
				// text is cut off cleanly at the affordance zone rather
				// than overdrawing the funnel / "⋮".
				titleTarget := ds.inner
				if contentRight > x {
					box, ok := tt.headerTitleBox(ds.widths, i)
					if !ok {
						continue
					}
					titleTarget = ds.inner.SubSurface(image.Rect(box.X, box.Y, box.Right(), box.Bottom()))
				}
				if editing && tt.selectAll && tw > 0 {
					// Translucent highlight behind the whole title to
					// signal "select all" — the next type / Backspace
					// replaces everything.
					cy, ch := subheaderTextBox(render.Rect{X: ds.core.X, Y: ds.core.Y, W: ds.core.W, H: ds.headerH})
					hi := render.WithOpacity(titleCol, render.SelectionWashOpacity)
					titleTarget.FillRect(image.Rect(tx, cy, tx+tw, cy+ch), hi)
				}
				if title != "" {
					lineH := tt.headingLineH()
					y := ds.core.Y + (ds.headerH-len(lines)*lineH)/2
					for k, ln := range lines {
						lx := tx
						switch align {
						case ColumnAlignCenter:
							lx += (tw - measureSubheaderText(ln)) / 2
						case ColumnAlignRight:
							lx += tw - measureSubheaderText(ln)
						}
						drawSubheaderText(titleTarget, ln, lx,
							render.Rect{X: ds.core.X, Y: y + k*lineH, W: ds.core.W, H: lineH}, titleCol)
					}
				}
				if editing && !tt.selectAll {
					// Caret: 1dp vertical bar at the cursor position
					// (suppressed while the title is select-all
					// highlighted; the highlight implies the caret
					// would replace the whole string).
					pre := string(tt.editBuf[:tt.editCursor])
					px := tx + measureSubheaderText(pre)
					cy, ch := subheaderTextBox(render.Rect{X: ds.core.X, Y: ds.core.Y, W: ds.core.W, H: ds.headerH})
					titleTarget.FillRect(image.Rect(px, cy, px+1, cy+ch), titleCol)
				} else if !editing && (tt.ShowSort || c.Sortable) && i == tt.SortColumn && tt.SortDir != SortNone {
					sortIconName := theme.IconKeyboardArrowUp
					if tt.SortDir == SortDesc {
						sortIconName = theme.IconKeyboardArrowDown
					}
					sortImg := theme.Active().ResolveIcon(sortIconName, chevronIconSize())
					// Tinted Primary and nudged away from the title by half a
					// cell-pad so the active-sort caret reads as an affordance
					// detached from the header title rather than part of the
					// text. A right-aligned title keeps the caret on its
					// leading side, so the title stays flush with the numbers
					// below and the caret is not clipped at contentRight.
					caretX := tx + tw + chevronIconSize()/2 + tt.cellPad()/2
					if align == ColumnAlignRight {
						caretX = tx - tt.cellPad()/2 - chevronIconSize()/2
					}
					render.DrawIcon(titleTarget, sortImg,
						caretX,
						ds.core.Y+ds.headerH/2,
						ds.tok.Primary)
				}
			}
			x += colW
		}
		// Designer "+ Add column" affordance at the right edge of the
		// header strip. columnWidths already reserved this slot, so
		// drawing here doesn't overlap a column.
		if !tt.addColumnRect().IsEmpty() {
			tt.addColBtnFor().Draw(ds.inner)
		}
		// Per-column funnel + hover-revealed "⋮" affordances. Clipped to the
		// header strip: these ride their column, so under ScrollX a
		// scrolled-out column's icons would otherwise paint outside the Tree.
		affordanceTarget := ds.inner
		if strip := image.Rect(ds.core.X, ds.core.Y, ds.core.X+ds.core.W, ds.core.Y+ds.headerH); !strip.Empty() {
			affordanceTarget = ds.inner.SubSurface(strip)
		}
		tt.drawHeaderAffordances(affordanceTarget)
		// Header select-all Checkbox in column 0's selection slot, aligned
		// with the row checkboxes below it. Painted after the titles so it
		// reads on top; the column-0 title already starts past its slot
		// (see headerTitleStart), so the two never overlap.
		// Drawn only while shown (headerSelectBoxShown, as in Children).
		if tt.headerSelectAllVisible() {
			cb := tt.headerSelectAllFor()
			tt.syncHeaderSelectAll()
			if tt.headerSelectBoxShown() {
				cb.Draw(ds.inner)
			}
		}
		// Header bottom border. FlatHeader keeps it (only the band goes);
		// SuppressHeaderRule drops it for a header of pure titles.
		if !tt.SuppressHeaderRule && ds.tok.OutlineVariant.A > 0 {
			// Full width for the same reason as the band above: a rule stopping
			// at the gutter leaves a notch beside the frame.
			rule := render.Rect{X: ds.frame.X, Y: ds.core.Y + ds.headerH - 1, W: ds.frame.W, H: 1}.Intersect(ds.frame)
			ds.inner.FillRect(image.Rect(rule.X, rule.Y, rule.Right(), rule.Bottom()), ds.tok.OutlineVariant)
		}
	}
}

// bodyRowsTarget clips the row paint to the body viewport and reports the
// visible row range.
func (tt *Tree) bodyRowsTarget(ds treeDrawState) (canvas.Surface, int, int, int) {
	// Rows: per-row separator and per-cell widget draws.
	// Clip the row paint to the body area (below the header) regardless of
	// StickyHeader / ScrollY. Without this, ScrollY > 0 lets the top-most
	// scrolled-off rows bleed across the header and even outside the
	// widget — see tree-many-rows-scrolled where Item 02 was visible above
	// the tree.
	bodyTop := tt.bodyTop()
	// Always clip the row paint to the tree's body rect — not only when a
	// header / RowOffset / footer reserves vertical space. Horizontally the
	// clip is the tree's own width, so it is also the last-resort guarantee
	// that a cell in an overflowing column (a content-sized column too narrow
	// to fit its content beside a fixed trailing column) can never paint past the
	// right edge into the parent — the "type chip escaping the Available pane"
	// bug. The footer band (sticky insert draft) is reserved at the bottom, so
	// the scrolling body stops above it and rows can't bleed underneath.
	rowsTarget := ds.inner
	bodyClip := image.Rect(ds.core.X, ds.core.Y+ds.headerH+tt.RowOffset, ds.core.X+ds.core.W, ds.core.Bottom()-tt.bottomChromeH())
	if bodyClip.Dx() > 0 && bodyClip.Dy() > 0 {
		rowsTarget = ds.inner.SubSurface(bodyClip) // SubSurface intersects with ds.inner's clip
	}
	firstRow, lastRow := tt.visibleRowRange(rowsTarget.Bounds(), bodyTop)
	return rowsTarget, firstRow, lastRow, bodyTop
}

// fillSourcePages asks the DataSource to fill sentinels scrolled into view.
func (tt *Tree) fillSourcePages(firstRow, lastRow int) {
	// In Source mode, ask the DataSource to fill in any sentinels that
	// just scrolled into view (no-op for already-arrived / in-flight
	// pages; cleared failed bits get a retry).
	if tt.source != nil {
		for i := firstRow; i < lastRow; i++ {
			tt.ensurePageForRow(i)
		}
	}
}

// drawRowRange paints the visible body rows with their washes and cells.
func (tt *Tree) drawRowRange(rowsTarget canvas.Surface, ds treeDrawState, firstRow, lastRow, bodyTop int) {
	// Zebra alternation is computed against this counter (not row index)
	// so a subheader resets the stripe pattern back to "even" for the
	// content rows that follow it. Matches MUI's behaviour of grouping
	// content rows under each section header independently.
	zebra := 0
	// Resolved once for every row's reveal check (rowActionsShownWith); only
	// ActionsRevealOnHover reads them.
	var focusedChild core.Widget
	if tt.ActionsReveal == ActionsRevealOnHover {
		focusedChild = tt.focusedOwnChild()
	}
	anchorCol := tt.rowActionsAnchorCol()
	for row := firstRow; row < lastRow; row++ {
		node := tt.visible[row]
		rowY := bodyTop + tt.rowYOf(row)
		rowH := tt.rowHOf(row)
		// A sentinel whose page failed is replaced by the error line:
		// do not paint a leftover skeleton placeholder for it.
		if tt.isSkeletonRow(row) && tt.sentinelPageFailed(row) {
			continue
		}
		// Source-mode sentinel: paint a skeleton row and skip the rest of
		// the per-row paint (no zebra, no hover overlay, no cells).
		if tt.isSkeletonRow(row) {
			tt.drawSkeletonRow(rowsTarget, render.Rect{X: ds.b.X, Y: rowY, W: ds.b.W, H: rowH})
			zebra++
			continue
		}
		// Subheader rows: skip zebra/hover/selection so they read as static
		// separators, and reset the zebra counter so the run of rows under
		// the next subheader starts on the same stripe phase.
		if node.IsSubheader {
			// A subheader IS the column-header strip repeated mid-table, so
			// it paints the identical treatment: the same SurfaceHigh band
			// (dropped under FlatHeader, exactly as the header drops it), the
			// same resolved text color, the same bold proportional UI face.
			// This deliberately ignores ListViewStyles.Subheader — that style
			// pairs a SurfaceLow band with dimmed OnSurfaceVariant text, which
			// made a section heading read *quieter* than the content rows it
			// introduces and disagreed with the header strip above it.
			if !tt.FlatHeader && ds.tok.SurfaceHigh.A > 0 {
				rowsTarget.FillRect(image.Rect(ds.b.X, rowY, ds.b.X+ds.b.W, rowY+rowH), ds.tok.SurfaceHigh)
			}
			labelCol := ds.tok.OnSurface
			if ds.st.TextColor != nil {
				labelCol = *ds.st.TextColor
			}
			rowRect := render.Rect{X: ds.b.X, Y: rowY, W: ds.b.W, H: rowH}
			labelBox := tt.subheaderLabelBox(rowRect)
			// A column that is still too narrow (a user-resized or
			// fixed-width tree) ends the heading in an ellipsis, never
			// mid-glyph — the same fit the header strip applies to titles.
			label := node.Label
			if avail := labelBox.W; avail <= 0 {
				label = ""
			} else {
				label = fitSubheaderText(node.Label, avail)
			}
			drawSubheaderText(rowsTarget, label, labelBox.X, rowRect, labelCol)
			// Bottom divider so the subheader reads as a section break
			// from the content rows beneath it.
			if ds.tok.OutlineVariant.A > 0 {
				rowsTarget.FillRect(image.Rect(ds.b.X, rowY+rowH-1, ds.b.X+ds.b.W, rowY+rowH), ds.tok.OutlineVariant)
			}
			zebra = 0
			continue
		}
		// Separator rows: a thin centered rule (Material 3 menu/list divider),
		// non-interactive. Callers mark separator nodes Disabled so the
		// selection / hover guards already skip them; here we only swap the
		// label paint for the divider line.
		if node.IsSeparator {
			if ds.tok.OutlineVariant.A > 0 {
				dy := rowY + tt.separatorPadPx()/2
				rowsTarget.FillRect(image.Rect(ds.b.X+tt.cellPad(), dy, ds.b.X+ds.b.W-tt.cellPad(), dy+1), ds.tok.OutlineVariant)
			}
			zebra = 0
			continue
		}
		// Opt-in zebra stripe for odd rows, one rung BELOW the body's Surface
		// fill so the stripe reads as a recessed band. It cannot be Surface —
		// that is the body fill itself, so the stripe would be invisible — and
		// going up instead of down would collide with the SurfaceHigh header.
		// Material 3 default (RowDividers) uses per-row dividers instead, drawn below.
		zebraOdd := tt.rowSeparator() == RowZebra && zebra%2 == 1 && ds.tok.SurfaceLow.A > 0
		if zebraOdd {
			rowsTarget.FillRect(image.Rect(ds.b.X, rowY, ds.b.X+ds.b.W, rowY+rowH), ds.tok.SurfaceLow)
		}
		zebra++
		// Per-row fill (RowFill and its conditions) sits under the selection
		// and hover washes, so a formatted row still reads as selected.
		fill := tt.rowFillFor(node)
		if fill.A > 0 {
			rowsTarget.FillRect(image.Rect(ds.b.X, rowY, ds.b.X+ds.b.W, rowY+rowH), fill)
		}
		// The row's base fill before its state layer: what rowWash lays the
		// layer over, for the wash below and a shown row's action scrim.
		base := tt.rowBaseFill(ds, zebraOdd, fill)
		// Material 3 selection: selected rows use the Primary selected state as a
		// translucent state layer (the Secondary accent family was dropped from the
		// palette). Hot rows still use a translucent state-layer overlay.
		// Selected dominates hot when both apply. Disabled rows skip both
		// washes (they can't be selected interactively): the empty branch
		// keeps them out of the selection fill, and the row reads as
		// disabled through its dimmed cells (see syncDisabledCell) rather
		// than a container wash — the 12% container value is for disabled
		// fills, while list content dims to the 38% content emphasis.
		//
		// Selected row = the precomputed Primary selected state, laid over the
		// row as a translucent state LAYER rather than an opaque fill. Painting
		// full-strength Primary under the cells would leave the OnSurface cells
		// at ~1.5:1 in dark, ~2.7:1 in light, both illegible. At
		// render.StateSelectedOpacity the row keeps its Surface tone with a
		// Primary cast, so OnSurface text and the leading accent bar survive.
		// A hot row takes the same treatment at the weaker hover opacity, so
		// hover reads as the lighter of the two. rowStateLayer owns the choice.
		//
		// Under ActionsRevealOnHover the layer is painted already resolved —
		// rowWash, the opaque colour the layer composites to over base — so the
		// scrim a shown row's actions float on is that same colour and the
		// overlay shows no seam. ActionsRevealAlways keeps the translucent
		// paint it has always had.
		if on, opacity, selected, ok := tt.rowStateLayer(node); ok {
			c := render.WithOpacity(on, opacity)
			if tt.ActionsReveal == ActionsRevealOnHover {
				c = tt.rowWash(node, base)
			}
			tt.drawRowWash(rowsTarget, ds, row, rowY, rowH, c, selected)
		}
		// Per-cell chrome (conditional fills + the uniform border ring) paints
		// behind the cell widgets, over the row washes above. See
		// tree_cellchrome.go.
		for col := range tt.columns {
			tt.paintCellChrome(rowsTarget, node, col, row)
		}
		// Indent guides: a subtle 1px vertical rule per ancestor level so
		// deep nesting stays scannable. Each rule aligns with an ancestor's
		// column-0 caret slot (the same Indent step the caret already uses).
		if tt.IndentGuides && !tt.SuppressHierarchy && ds.tok.OutlineVariant.A > 0 {
			if d := tt.visualDepth(node); d > 0 {
				cbLead := tt.selectionSlot()
				step := tt.indentStep()
				// The depth-0 caret slot — or, with SuppressCaret, the
				// depth-0 lead itself, since no slot was reserved.
				guide0 := ds.b.X + tt.col0LeadAt(0, cbLead, true)
				if !tt.SuppressCaret {
					guide0 -= tt.caretSlotW()
				}
				for k := 0; k < d; k++ {
					gx := guide0 + k*step
					rowsTarget.FillRect(image.Rect(gx, rowY, gx+1, rowY+rowH), ds.tok.OutlineVariant)
				}
			}
		}
		// Leading checkbox column 0 — when the selection slot is reserved
		// (SelectionCheckbox or SelectionCheckboxOnHover). Uses the real Checkbox widget
		// (built/cached in selectionCheckboxFor) so we get state-layer,
		// focus ring, Indeterminate (tri-state for parents with mixed-
		// selected descendants), per-node Disabled, and theme reactivity
		// for free — composing instead of glyph-painting per CLAUDE.md.
		// Drawn only while shown (rowSelectBoxShown, the predicate Children
		// reads too); synced either way so a reveal paints current state.
		if tt.selectionSlot() {
			cb := tt.selectionCheckboxFor(node)
			tt.syncCheckboxState(cb, node)
			if tt.rowSelectBoxShown(node) {
				cb.Draw(rowsTarget)
			}
		}
		// Caret in column 0 — skipped when hierarchy is suppressed, and when
		// carets are suppressed (the slot is released, so nothing paints).
		if !tt.SuppressHierarchy && !tt.SuppressCaret && tt.hasCaret(node) {
			iconName := chevronCollapsedIcon
			if node.Expanded {
				iconName = chevronExpandedIcon
			}
			img := theme.Active().ResolveIcon(iconName, chevronIconSize())
			cx := tt.caretXOf(node) + chevronIconSize()/2
			cy := rowY + rowH/2
			render.DrawIcon(rowsTarget, img, cx, cy, ds.tok.OnSurfaceVariant)
		}
		// Row-kind chip leading the label (RowKinds). Painted with the row
		// chrome, positioned from base lead so it sits between caret and
		// label exactly where the layout reserved it.
		tt.paintRowKind(rowsTarget, node, rowY, rowH)
		rowHasFocusedEditor := false
		tint := tt.rowTextColorFor(node)
		// A shown row's floating actions (ActionsRevealOnHover) replace the
		// anchor column's cell, when one is set, and float over the rest.
		var actions []core.Widget
		if tt.ActionsReveal == ActionsRevealOnHover && tt.rowActionsShownWith(node, focusedChild) {
			actions = tt.rowActionGroup(node)
		}
		for col := range tt.columns {
			// A floating action column draws only inside the row's group.
			if tt.actionColumnFloats(col) || (len(actions) > 0 && col == anchorCol) {
				continue
			}
			if cell := tt.cellFor(node, col); cell != nil {
				tt.tintDefaultCell(cell, node, col, tint)
				tt.syncDisabledCell(cell, node, col, ds.tok)
				cellTarget, ok := tt.frozenCellTarget(rowsTarget, ds.widths, col, row)
				if !ok {
					continue
				}
				cell.Draw(cellTarget)
				if ti, ok := cell.(*TextInput); ok && ti.IsFocused() {
					rowHasFocusedEditor = true
				}
			}
		}
		// Trailing trash delete button on the row that shows it (rowShowsTrash:
		// the hovered row, or a selected row when hover is unavailable) when
		// Deletable — drawn over the cells so a wide last-column cell doesn't
		// hide it. Under ActionsRevealOnHover it is part of the floating group
		// instead.
		if tt.rowShowsTrash(row) {
			tt.deleteBtnFor(node).Draw(rowsTarget)
		}
		if len(actions) > 0 {
			tt.drawRowActions(rowsTarget, ds, node, actions, tt.rowWash(node, base))
		}
		// Row bottom divider. Suppressed in MinimalChrome — Menu and
		// flat-List patterns rely on hover-overlay alone for row
		// separation, not horizontal rules. Also suppressed when the row
		// hosts a focused cell editor: the editor's outline already frames
		// the row, and a divider painted over its bottom edge would hide
		// that edge (the highlight would read as touching only 3 sides).
		// The final row draws no bottom divider: it's redundant with the outer
		// border and, on a rounded container (Soft/Pill shape), a full-width
		// line at the bottom edge cuts straight across the rounded corners.
		if tt.rowSeparator() == RowDividers && !rowHasFocusedEditor && ds.tok.OutlineVariant.A > 0 && row < len(tt.visible)-1 {
			rowsTarget.FillRect(image.Rect(ds.b.X, rowY+rowH-1, ds.b.X+ds.b.W, rowY+rowH), ds.tok.OutlineVariant)
		}
	}
}

// rowStateLayer is the state layer node's row lays over its base fill:
// selected (the Primary selected state at render.StateSelectedOpacity) takes
// precedence over hot (the Primary hover state at render.StateHoverOpacity). A
// disabled row takes neither — its dimmed cells carry the disabled read — and
// ok is false for it and for a row in neither state. The row draw and rowWash
// both read this one choice.
func (tt *Tree) rowStateLayer(node *TreeNode) (on color.RGBA, opacity float64, selected, ok bool) {
	th := theme.Active()
	switch {
	case node == nil || node.Disabled:
		return color.RGBA{}, 0, false, false
	case tt.selected[node]:
		return th.PrimaryStates.Selected, render.StateSelectedOpacity, true, true
	case tt.hot == node:
		return th.PrimaryStates.Hover, render.StateHoverOpacity, false, true
	}
	return color.RGBA{}, 0, false, false
}

// drawRowWash paints a row's state-layer wash as a square-cornered rectangle
// spanning the full row, with the leading Primary accent bar for a selected
// row. Adjacent rows therefore join with no gap or notch. Only a row that
// touches a rounded corner of the surface the rows sit on — the Tree's own
// frame, or a Popover paper when this Tree is popup content — is clipped to
// that surface's rounded outline, so neither the wash nor the bar paints over
// a corner arc.
func (tt *Tree) drawRowWash(target canvas.Surface, ds treeDrawState, row, rowY, rowH int, c color.RGBA, selected bool) {
	rowRect := render.Rect{X: ds.b.X, Y: rowY, W: ds.b.W, H: rowH}
	clipRect, corners := tt.rowWashClip(ds, row, rowY, rowH, rowRect)
	paint := func(layer canvas.Surface, local image.Rectangle) {
		layer.FillRect(local, c)
		if selected && ds.tok.Primary.A > 0 {
			layer.FillRect(image.Rect(local.Min.X, local.Min.Y, local.Min.X+ds.tok.Space(0.75), local.Max.Y), ds.tok.Primary)
		}
	}
	if corners.IsZero() {
		paint(target.SubSurface(clipRect), clipRect)
		return
	}
	render.PaintRoundedClipped(target, clipRect, corners, paint)
}

// rowWashClip returns the rect the wash and bar are painted in and the
// rounded corners they clip to. A row that does not reach a surface corner
// keeps the full row rect and all-square corners. A framed Tree's rows
// clip to the frame's inner rounded rect, inset by the border width so the
// arc centres line up with the frame's; a popup List's first and last rows
// clip to the Popover paper's arc, with the radius shrunk by the paper's
// pads so the clip stays inside the paper's outline.
func (tt *Tree) rowWashClip(ds treeDrawState, row, rowY, rowH int, rowRect render.Rect) (image.Rectangle, render.Corners) {
	clip := image.Rect(rowRect.X, rowRect.Y, rowRect.Right(), rowRect.Bottom())
	var corners render.Corners
	if !tt.frameless() {
		r := max(ds.st.BorderRadius-ds.st.BorderWidth, 0)
		if r <= 0 {
			return clip, corners
		}
		bw := ds.st.BorderWidth
		if 2*bw >= rowRect.W {
			return clip, corners
		}
		// Clip to the frame's inner rect (bounds inset by the border width):
		// the arc centres then line up with the frame's inner rounded rect.
		clip = image.Rect(rowRect.X, rowRect.Y, rowRect.Right(), rowRect.Bottom()).Intersect(
			image.Rect(ds.b.X+bw, ds.b.Y+bw, ds.b.Right()-bw, ds.b.Bottom()-bw))
		if clip.Empty() {
			return clip, corners
		}
		if clip.Min.Y < ds.b.Y+bw+r && clip.Max.Y > ds.b.Y+bw {
			corners.TL, corners.TR = r, r
		}
		if clip.Max.Y > ds.b.Bottom()-bw-r && clip.Min.Y < ds.b.Bottom()-bw {
			corners.BL, corners.BR = r, r
		}
		return clip, corners
	}
	if tt.popupPaperRadius <= 0 {
		return clip, corners
	}
	r := max(tt.popupPaperRadius-tt.popupPaperPad, 0)
	if r <= 0 {
		return clip, corners
	}
	top, bottom := tt.popupPaperY+tt.popupPaperPad, tt.popupPaperY+tt.popupPaperH-tt.popupPaperPad
	if rowY < top+r && rowY+rowH > top {
		corners.TL, corners.TR = r, r
	}
	if rowY+rowH > bottom-r && rowY < bottom {
		corners.BL, corners.BR = r, r
	}
	return clip, corners
}

// rowBaseFill is the opaque colour under node's state layer: the body fill
// (the Tree's resolved background, else Surface), SurfaceLow on a zebra
// stripe, with the row's own RowFill composited over it.
func (tt *Tree) rowBaseFill(ds treeDrawState, zebraOdd bool, fill color.RGBA) color.RGBA {
	base := ds.tok.Surface
	if bg := ds.st.BackgroundColor; bg != nil && bg.A == 0xff {
		base = *bg
	}
	if zebraOdd {
		base = ds.tok.SurfaceLow
	}
	if fill.A > 0 {
		base = render.MixRGB(base, fill, float64(fill.A)/0xff)
	}
	return render.Opaque(base)
}

// rowWash is the colour node's row is painted under its cells: base with the
// row's state layer (rowStateLayer) applied through render.ApplyStateLayer, or
// base itself for a row in no state. It is opaque, so it can be painted as a
// solid scrim.
//
// **invariant:** under ActionsRevealOnHover the row draw paints its state layer
// as exactly this colour and a shown row's action scrim is this colour, so the
// scrim equals the row's painted fill and the overlay shows no seam.
func (tt *Tree) rowWash(node *TreeNode, base color.RGBA) color.RGBA {
	on, opacity, _, ok := tt.rowStateLayer(node)
	if !ok {
		return render.Opaque(base)
	}
	return render.Opaque(render.ApplyStateLayer(base, on, opacity*float64(on.A)/0xff))
}

// drawRowActions paints a shown row's floating action group under
// ActionsRevealOnHover: an opaque scrim in the row's own wash under the group
// (padded by the inset on either side), a horizontal fade the fade width wide
// to its left from the wash at alpha 0 to the wash, then the group's widgets.
// The cells under it were drawn first and are only covered, never skipped
// (the anchor column's cell aside: the row draw leaves it out on purpose).
func (tt *Tree) drawRowActions(target canvas.Surface, ds treeDrawState, node *TreeNode, actions []core.Widget, wash color.RGBA) {
	g := tt.layoutRowActions(node)
	if g.IsEmpty() {
		return
	}
	inset := ds.tok.Space(rowActionsInsetMult)
	fadeW := ds.tok.Space(rowActionsFadeMult)
	left, right := ds.b.X, ds.b.Right()-tt.gutterW()
	scrim := render.Rect{X: g.X - inset, Y: g.Y, W: g.W + 2*inset, H: g.H}
	if scrim.X < left {
		scrim.W -= left - scrim.X
		scrim.X = left
	}
	if scrim.Right() > right {
		scrim.W = right - scrim.X
	}
	if scrim.W <= 0 || scrim.H <= 0 {
		return
	}
	fade := render.Rect{X: scrim.X - fadeW, Y: g.Y, W: fadeW, H: g.H}
	if fade.X < left {
		fade.W -= left - fade.X
		fade.X = left
	}
	if fade.W > 0 {
		render.DrawBackgroundBorder(target, &render.Style{BackgroundGradient: &render.Gradient{
			Start:     render.WithAlpha(wash, 0),
			End:       wash,
			Direction: "horizontal",
		}}, fade)
	}
	// At the row's own trailing edge a rounded row's wash rounds its right
	// corners; the scrim follows them so it does not square them off.
	if r := theme.ShapeRadius(tt.Shape(), ds.b.W, g.H); r > 0 && scrim.Right() >= ds.b.Right() {
		render.DrawRoundedFilledCornersAA(target, scrim, 0, r, r, 0, wash)
	} else {
		target.FillRect(image.Rect(scrim.X, scrim.Y, scrim.Right(), scrim.Bottom()), wash)
	}
	for _, w := range actions {
		w.Draw(target)
	}
}

// drawBodyChrome paints the reorder affordances, cell cursor, dividers,
// overlay, scrollbars, the totals band and the footers over the rows.
func (tt *Tree) drawBodyChrome(rowsTarget canvas.Surface, ds treeDrawState, firstRow, lastRow int) {
	// Row-reorder chrome: hover-revealed drag handle + live drop indicator,
	// clipped to the body like the rows themselves.
	tt.drawRowReorderChrome(rowsTarget, firstRow, lastRow)

	// Cell cursor highlight — a 2px Primary outline around the cursor cell
	// in grid-edit mode. Drawn after rows so it sits above zebra/selection.
	if tt.GridEdit && tt.cursorRow >= 0 && tt.cursorRow < len(tt.visible) &&
		tt.cursorCol >= 0 && tt.cursorCol < len(ds.widths) {
		cr := tt.columnRectInRow(tt.cursorCol, tt.cursorRow)
		if cr.W > 0 && cr.H > 0 {
			render.DrawRoundedOutline(ds.inner, cr, 0, ds.tok.Space(0.5), ds.tok.Primary)
		}
	}

	// Keyboard cursor ring — the focus-visible outline for the keyboard
	// cursor row (see cursorRingVisible). The same treatment as Button's
	// focus ring (Primary, 2dp, at the shape radius), composed through
	// render.DrawRoundedOutline rather than hand-drawn, inset within the
	// row so stacked rows keep their own outline. Drawn after the rows so
	// it sits above zebra/selection/hover.
	if tt.cursorRingVisible() {
		row := tt.indexOf(tt.keyCursor)
		if row >= firstRow && row < lastRow {
			rowY := tt.bodyTop() + tt.rowYOf(row)
			rowH := tt.rowHOf(row)
			gap := ds.tok.Space(0.5)
			ring := render.Rect{X: ds.b.X + gap, Y: rowY + gap, W: ds.b.W - 2*gap, H: rowH - 2*gap}
			if ring.W > 0 && ring.H > 0 {
				render.DrawRoundedOutline(rowsTarget, ring, theme.ShapeRadius(tt.Shape(), ds.b.W, rowH), ds.tok.Space(0.5), ds.tok.Primary)
			}
		}
	}

	// Column dividers — drawn AFTER the row paint so zebra stripes and
	// selection overlays don't overpaint them. The dividers run the full
	// height of the widget body (header + rows). Skipped when the header
	// is suppressed because single-column lists don't carry visible
	// column boundaries either.
	if tt.ColumnDividers && tt.headerVisible() && ds.tok.OutlineVariant.A > 0 && len(ds.widths) > 1 {
		for i, w := range ds.widths[:len(ds.widths)-1] {
			// A collapsed column's right edge is its neighbour's: drawing it
			// again would double the translucent rule.
			if tt.columnCollapsed(i) {
				continue
			}
			x := tt.columnLeftW(ds.widths, i) + w
			ds.inner.FillRect(image.Rect(x-1, ds.core.Y, x, ds.core.Y+ds.core.H), ds.tok.OutlineVariant)
			_ = i
		}
	}

	// The Tree's own scrollbars, when it scrolls itself (OverflowX/OverflowY),
	// and the sticky insert-draft footer — painted after the rows (thumbs above
	// them, footer fill over the column dividers within its band), through the
	// same interior clip as everything else. The footer draws to inner rather
	// than the body-clipped rowsTarget so it stays pinned while the body
	// scrolls.
	// The Gantt overlay (dependency arrows, today + boundary lines) paints
	// here too: above the rows it annotates, below the scrollbars and frame.
	tt.drawGanttOverlay(ds.inner, ds.widths)
	if tt.scrollsAny() {
		tt.scroll.DrawScrollbars(ds.inner)
	}
	// The totals band sits directly under the body, above the page band
	// and the draft band; like them it is pinned while the rows scroll.
	tt.drawTotalsBand(ds.inner)
	tt.drawAxisFooter(ds)
	tt.drawDraftFooter(ds.inner)
	tt.drawPaginationFooter(ds.inner)
}

// drawTreeFrame repaints the outer frame last, then the reorder indicator.
func (tt *Tree) drawTreeFrame(s canvas.Surface, ds treeDrawState) {
	// The frame, painted last — authoritative, not repaired. The interior clip
	// above keeps every band off the straight runs, but the corner ARCS curve
	// inside that rectangular clip, so content can still overpaint them (a
	// selected last row squares across the bottom corners). Painting the ring
	// once more, over everything, settles the arcs too — and does it with
	// DrawRoundedFrame, whose stroke lands full-coverage ink exactly on the
	// ring's pixels. The old code ended with DrawRoundedOutline here, whose
	// boundary-centred stroke covers each straight edge at only HALF opacity:
	// over an opaque band that "repair" reads as a washed, lighter border —
	// the header-height seam this used to leave.
	// Final frame repaint — skipped for frameless trees, which paint no frame
	// of their own (see above).
	if !tt.frameless() && ds.st.BorderWidth > 0 && ds.st.BorderColor != nil {
		bw := ds.st.BorderWidth
		c := *ds.st.BorderColor
		if ds.st.BorderRadius > 0 {
			tt.drawFrameChrome(s, treeFrameKey{radius: ds.st.BorderRadius, width: bw, color: c})
		} else {
			s.FillRect(image.Rect(ds.b.X, ds.b.Y, ds.b.X+ds.b.W, ds.b.Y+bw), c)
			s.FillRect(image.Rect(ds.b.X, ds.b.Bottom()-bw, ds.b.X+ds.b.W, ds.b.Bottom()), c)
			s.FillRect(image.Rect(ds.b.X, ds.b.Y, ds.b.X+bw, ds.b.Y+ds.b.H), c)
			s.FillRect(image.Rect(ds.b.Right()-bw, ds.b.Y, ds.b.Right(), ds.b.Y+ds.b.H), c)
		}
	}

	// The filter popup is NOT painted here — it lives on the popup layer and
	// draws above the whole widget tree (see openFilterPopup / DrawOverlay), so
	// it overflows a short table instead of clipping inside it.

	// Column-reorder drag feedback, painted last so it sits above the
	// header titles and rows.
	if tt.reorderActive {
		tt.drawColumnReorderIndicator(ds.inner)
	}
}

// drawDraftFooter paints the sticky insert-draft band at the bottom of the
// tree. Drawn straight to screen (not the body-clipped sub-image) so it stays
// pinned while the body scrolls. No-op when the tree isn't Insertable.
//
// Two states:
//   - Resting (empty + no draft cell focused): a centered "+ Add row" call-to-
//     action so the band reads unmistakably as an add affordance rather than a
//     stray empty row — matching the host's "+ Add row" affordance and the
//     Notion / Airtable inline-add pattern. The editor cells stay laid out
//     beneath it, so a click focuses one and flips to the editing state.
//   - Editing (a cell focused, or text entered): the editor cells plus column
//     dividers so the inputs read as separate columns, like the body rows.
func (tt *Tree) drawDraftFooter(screen canvas.Surface) {
	if tt.footerH() == 0 || tt.draftNode == nil {
		return
	}
	tok := theme.Active().Tokens
	fr := tt.footerRect()
	// Band fill (so scrolled body rows don't show through) + top divider
	// separating it from the scrolling body — both states.
	if tok.SurfaceLow.A > 0 {
		screen.FillRect(image.Rect(fr.X, fr.Y, fr.X+fr.W, fr.Y+fr.H), tok.SurfaceLow)
	}
	if tok.OutlineVariant.A > 0 {
		screen.FillRect(image.Rect(fr.X, fr.Y, fr.X+fr.W, fr.Y+1), tok.OutlineVariant)
	}
	// Column dividers so the inputs read as distinct columns (the band
	// fill above covered the body's full-height dividers within the band).
	widths := tt.columnWidths()
	if tok.OutlineVariant.A > 0 && len(widths) > 1 {
		for i, w := range widths[:len(widths)-1] {
			x := tt.columnLeftW(widths, i) + w
			screen.FillRect(image.Rect(x-1, fr.Y, x, fr.Y+fr.H), tok.OutlineVariant)
		}
	}
	for col := range tt.columns {
		if cell := tt.cellFor(tt.draftNode, col); cell != nil {
			cell.Draw(screen)
		}
	}
}

// drawRowReorderChrome paints the row-reorder affordances onto the
// body-clipped target: the hover-revealed drag-handle glyph on the hot row,
// and — during an active drag — the drop indicator (an insertion line for a
// sibling drop, or a wash + outline for a reparent). Only the grip glyphs
// are gated by rowsReorderable: a foreign drop (handled by OnRowDrop) is
// accepted regardless of RowReorder, so the armed gap slot or drop indicator
// paints whenever updateRowDrop set it — those fields are only set after
// validRowDrop accepted, so this cannot cue a refused drop.
func (tt *Tree) drawRowReorderChrome(target canvas.Surface, firstRow, lastRow int) {
	tok := theme.Active().Tokens
	if tt.rowsReorderable() {
		// The grip is hover-revealed by default (only the hot row); a RowDragAlways
		// tree paints it on every draggable row so the whole list reads as draggable.
		// A handle for a drag that cannot be honoured stays hidden: that is the
		// no-dead-controls rule.
		if tt.hot != nil || tt.RowDragAlways {
			for i := firstRow; i < lastRow && i < len(tt.visible); i++ {
				n := tt.visible[i]
				if n == nil || n.IsSeparator || n.IsSubheader || tt.isSourceSentinel(n) {
					continue
				}
				if !tt.RowDragAlways && n != tt.hot {
					continue
				}
				rect := tt.rowHandleRect(i)
				size := tok.Space(theme.IconUnitSm)
				if img := theme.Active().ResolveIcon(theme.IconDragIndicator, size); img != nil && rect.W > 0 {
					// Flush with the gutter's trailing edge: the gutter's slack
					// is all leading margin, so the handle→content gap is exactly
					// the cell inset — the one rule every column-0 leading
					// element follows (see col0LeadOffset). Vertically the glyph
					// centres on the box the row's cell reports, not the whole
					// row, so a labelled field's handle sits on its value box.
					render.DrawIcon(target, img, rect.X+rect.W-size/2, tt.rowHandleGlyphCenterY(i), tok.OnSurfaceVariant)
				}
			}
		}
	}
	if tt.dropGapRow >= 0 {
		tt.drawDropGapSlot(target, tok)
	} else if tt.dropTargetRow >= firstRow && tt.dropTargetRow < lastRow {
		tt.drawRowDropIndicator(target, tok)
	}
}

// drawDropGapSlot paints the inline drop preview: the rows have already
// parted (the gap is built into the rowYs cache), and the opened band gets a
// Primary-tinted rounded slot — with the dragged row's label when known — so
// the destination physically shows the drop, the same pattern the design
// canvas uses for container drops.
// dropGapSlotRect is the visible rect the drop slot paints in: the opened
// gap band, clamped into the tree's body so the affordance never clips away
// — a tree whose bounds hug its rows would otherwise push an end-of-list
// slot entirely outside the clipped body (the live dialog sizes the wizard
// to its natural height, so this is the common case, not the corner).
func (tt *Tree) dropGapSlotRect() (render.Rect, bool) {
	if tt.dropGapRow < 0 {
		return render.Rect{}, false
	}
	b := tt.Bounds()
	inset := theme.Active().Tokens.Space(0.5)
	rect := render.Rect{X: b.X + inset, Y: tt.bodyTop() + tt.rowYOf(tt.dropGapRow) - tt.dropGapH + inset,
		W: b.W - 2*inset, H: tt.dropGapH - 2*inset}
	if bodyBot := b.Y + b.H - tt.bottomChromeH() - inset; rect.Y+rect.H > bodyBot {
		rect.Y = bodyBot - rect.H
	}
	if top := tt.bodyTop() + inset; rect.Y < top {
		rect.Y = top
	}
	if rect.H <= 0 || rect.W <= 0 {
		return render.Rect{}, false
	}
	return rect, true
}

func (tt *Tree) drawDropGapSlot(target canvas.Surface, tok theme.Tokens) {
	rect, ok := tt.dropGapSlotRect()
	if !ok {
		return
	}
	radius := tok.Space(1)
	// Single active signal: the slot is a fill-only preview — the Primary
	// wash plus the dragged row's label. An outline around the wash would
	// mark a second active signal on the same band.
	render.DrawRoundedFilled(target, rect, radius, render.WithOpacity(tok.Primary, render.StateDraggedOpacity))
	if tt.dropPreviewLabel != "" {
		render.DrawUIText(target, tt.dropPreviewLabel, rect.X+tt.cellPad(), rect.Y+rect.H/2+tok.Space(1), tok.OnSurface)
	}
}

// drawRowDropIndicator paints the live row-drop feedback: an anti-aliased
// insertion line at the row boundary for a Before/After drop, or a Primary
// dragged-state wash + rounded outline over the target row for an Into
// (reparent) drop. Stroke thickness is derived from the spacing unit.
func (tt *Tree) drawRowDropIndicator(target canvas.Surface, tok theme.Tokens) {
	row := tt.dropTargetRow
	if row < 0 || row >= len(tt.visible) {
		return
	}
	b := tt.Bounds()
	top := tt.bodyTop() + tt.rowYOf(row)
	h := tt.rowHOf(row)
	// Insertion-line / reparent-outline stroke: half a spacing unit (2dp on
	// the default grid), sized off the spacing token, not a bare literal.
	th := tok.Space(0.5)
	if tt.dropZone == RowDropInto {
		rect := render.Rect{X: b.X, Y: top, W: b.W, H: h}
		target.FillRect(image.Rect(rect.X, rect.Y, rect.X+rect.W, rect.Y+rect.H),
			render.WithOpacity(tok.Primary, render.StateDraggedOpacity))
		tt.outlineDropTargetRow(target, rect, th, tok.Primary, row)
		return
	}
	y := top
	if tt.dropZone == RowDropAfter {
		y = top + h
	}
	line := render.Rect{X: b.X, Y: y - th/2, W: b.W, H: th}
	render.DrawRoundedFilled(target, line, th/2, tok.Primary)
}

// outlineDropTargetRow strokes the reparent-drop outline around the target
// row's wash — unless that row is selected. A selected row already carries
// its selection fill, so the drop outline would stack a second active signal
// on the same rect; the wash alone marks a selected target
// (single-active-signal). An unselected target keeps wash + outline. Lives in
// its own function so the wash painter above never co-locates a state-layer
// fill with an outline call.
func (tt *Tree) outlineDropTargetRow(target canvas.Surface, rect render.Rect, stroke int, ink color.RGBA, row int) {
	if row >= 0 && row < len(tt.visible) && tt.selected[tt.visible[row]] {
		return
	}
	render.DrawRoundedOutline(target, rect, 0, stroke, ink)
}

// drawColumnReorderIndicator paints an in-progress column-reorder drag: a
// faint Primary wash over the whole grabbed column and a vertical bar marking
// the drop boundary. Only called while a reorder drag is active.
func (tt *Tree) drawColumnReorderIndicator(screen canvas.Surface) {
	tok := theme.Active().Tokens
	b := tt.coreBounds() // column wash spans header→bottom, not the filter band
	widths := tt.columnWidths()
	from := tt.reorderCol
	if from < 0 || from >= len(widths) {
		return
	}
	left := func(col int) int {
		return tt.columnLeftW(widths, col)
	}
	// Wash the whole grabbed column (header + rows) with the Material 3 dragged
	// state layer so it reads as the element being dragged even amid hover /
	// sort / filter highlights. Single active signal: the wash alone marks
	// the column — an outline around it would stack a second signal on the
	// same rect. The drop-boundary bar below is untouched: it marks the
	// boundary edge, a different rect.
	fx := left(from)
	colRect := render.Rect{X: fx, Y: b.Y, W: widths[from], H: b.H}
	screen.FillRect(image.Rect(colRect.X, colRect.Y, colRect.X+colRect.W, colRect.Y+colRect.H),
		render.WithOpacity(tok.Primary, render.StateDraggedOpacity))

	// Vertical bar at the drop boundary — the far edge of the target
	// column in the drag direction.
	to := tt.reorderTargetCol(tt.reorderCurX)
	var bar int
	switch {
	case to > from:
		bar = left(to) + widths[to]
	case to < from:
		bar = left(to)
	default:
		return // dropping back onto itself — nothing moves
	}
	const barW = 2
	screen.FillRect(image.Rect(bar-barW/2, b.Y, bar-barW/2+barW, b.Y+b.H), tok.Primary)
}

// themedStyle resolves the user-set Style override against the Tree's
// theme default: Surface fill, Outline 1px border, OnSurface text.
// Designer overrides (background, text color, border color/width,
// border radius) layer on top so the Style panel actually
// has visible effect — without this Tree was painting hardcoded tokens
// and silently ignoring everything the user set.
//
// The fill is Surface, not the SurfaceDim ground: the ground is what
// the app canvas paints behind content, so a table filled with it has no
// surface of its own and dissolves into the page. The frame is Outline, the
// container-border tone — OutlineVariant is the divider tone the Tree already
// uses for its internal rules, and reusing it outside made the frame read
// fainter than an adjacent outlined Container's.
func (tt *Tree) themedStyle() *render.Style {
	tok := theme.Active().Tokens
	key := [3]color.RGBA{tok.Surface, tok.Outline, tok.OnSurface}
	if tt.themedDef == nil || tt.themedDefKey != key {
		bg, border, text := key[0], key[1], key[2]
		tt.themedDef = &render.Style{
			BackgroundColor: &bg,
			BorderColor:     &border,
			BorderWidth:     1,
			TextColor:       &text,
		}
		tt.themedDefKey = key
	}
	return tt.ResolveStyle(tt.themedDef)
}

// treeChromeKey is everything drawBackgroundChrome paints from besides the
// bounds' size. Rects are relative to the bounds' origin.
type treeChromeKey struct {
	bg          render.StylePaintKey
	frame       render.Rect // interior the border encloses
	band        render.Rect // header band; empty when none is painted
	bandRounded bool
	bandRadius  int
	bandColor   color.RGBA
}

// treeFrameKey is the rounded frame ring drawFrameChrome paints last.
type treeFrameKey struct {
	radius, width int
	color         color.RGBA
}

// drawBackgroundChrome paints the Tree's outer background and border, then
// the header band over it, through the chrome cache. The band is clipped to
// the frame interior, as every interior painter is (see Draw). Nothing Draw
// paints between the two used to overlap the band, so painting them together
// keeps the stacking order.
func (tt *Tree) drawBackgroundChrome(s canvas.Surface, st *render.Style, key treeChromeKey) {
	tt.bgChrome.Draw(s, tt.ID()+"/chrome", tt.Bounds(), key, func(dst canvas.Surface, r render.Rect) {
		render.DrawBackgroundBorder(dst, st, r)
		band := key.band
		if band.W <= 0 || band.H <= 0 {
			return
		}
		band.X += r.X
		band.Y += r.Y
		f := key.frame
		inner := dst.SubSurface(image.Rect(r.X+f.X, r.Y+f.Y, r.X+f.X+f.W, r.Y+f.Y+f.H))
		if key.bandRounded {
			render.DrawRoundedFilledCornersAA(inner, band, key.bandRadius, key.bandRadius, 0, 0, key.bandColor)
		} else {
			inner.FillRect(image.Rect(band.X, band.Y, band.Right(), band.Bottom()), key.bandColor)
		}
	})
}

// drawFrameChrome paints the rounded frame ring through its cache.
func (tt *Tree) drawFrameChrome(s canvas.Surface, key treeFrameKey) {
	tt.frameChrome.Draw(s, tt.ID()+"/frame", tt.Bounds(), key, func(dst canvas.Surface, r render.Rect) {
		render.DrawRoundedFrame(dst, r, key.radius, key.width, key.color)
	})
}

func emptyTreeMinNaturalW() int { return theme.Active().Tokens.Space(emptyTreeMinNaturalWMult) }

// headerTitleSpan returns where column i's header title may start and the edge
// it must stop at. The title stops before the funnel / "⋮" affordances so it
// never runs under them — otherwise a long title in a narrow column overdraws
// the icons: right is the affordance edge, or the padded column edge when the
// column hosts no affordances. Column 0 starts past the selection slot when row
// checkboxes show, so the title never paints under the header's select-all box
// (see headerTitleStart). Shared by Draw and PaintedText.
func (tt *Tree) headerTitleSpan(widths []int, i int) (start, right int) {
	x := tt.columnLeftW(widths, i)
	colW := widths[i]
	right = tt.headerAffordanceLeft(i, x+colW)
	if right >= x+colW {
		right = x + colW - tt.cellPad()
	}
	return tt.headerTitleStart(i, x), right
}

// headerTitleBox returns the rect column i's header title is clipped to: the
// column from its left edge to the title's right edge (headerTitleSpan), within
// the header strip. False when the column paints no title in a clip: a folded or
// floating action column, the timeline column, a title edge at or left of the
// column edge, or a clip that comes out empty. Shared by Draw and PaintedText,
// so the report cannot drift from the paint.
func (tt *Tree) headerTitleBox(widths []int, i int) (render.Rect, bool) {
	if i < 0 || i >= len(tt.columns) || i >= len(widths) {
		return render.Rect{}, false
	}
	if tt.cellFolded(i) || tt.actionColumnFloats(i) || tt.timelineActiveFor(i) {
		return render.Rect{}, false
	}
	x := tt.columnLeftW(widths, i)
	_, right := tt.headerTitleSpan(widths, i)
	if right <= x {
		return render.Rect{}, false
	}
	core := tt.coreBounds()
	headerH := tt.headerH()
	// Intersect with the widget's own strip: under ScrollX a scrolled-out
	// column's x sits left of core.X, and an unbounded clip would paint its
	// title outside the Tree.
	clip := image.Rect(x, core.Y, right, core.Y+headerH).
		Intersect(image.Rect(core.X, core.Y, core.X+core.W, core.Y+headerH))
	if slot := tt.addColumnRect(); !slot.IsEmpty() {
		clip.Max.X = min(clip.Max.X, slot.X)
	}
	// Scrollable titles also stop at the frozen block's right edge — the
	// pinned columns paint their own titles over that span.
	if i >= tt.frozenCount() {
		if edge := tt.frozenEdge(widths); clip.Min.X < edge {
			clip.Min.X = edge
		}
	}
	if clip.Empty() {
		return render.Rect{}, false
	}
	return render.Rect{X: clip.Min.X, Y: clip.Min.Y, W: clip.Dx(), H: clip.Dy()}, true
}

// subheaderLabelBox returns the rect a group (subheader) row's heading is laid
// out in: the row inset by the cell padding on both sides. Draw starts the
// heading at its X and fits it to its W; PaintedText reports it. W may be zero
// or negative for a row too narrow to hold any heading.
func (tt *Tree) subheaderLabelBox(row render.Rect) render.Rect {
	pad := tt.cellPad()
	return render.Rect{X: row.X + pad, Y: row.Y, W: row.W - 2*pad, H: row.H}
}
