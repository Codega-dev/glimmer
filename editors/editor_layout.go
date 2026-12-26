package editors

import (
	"image/color"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

type nodeLayout struct {
	Origin render.Point
	Size   render.Size
	// Wraps holds the wrap lines for block nodes whose flavor enables
	// soft-wrap. nil for non-wrapping blocks; consumers should
	// fall back to a single synthetic line covering [0, RuneCount].
	Wraps []render.WrapLine
	// RuneOffsets is the prefix-sum of a paragraph block's per-rune pixel
	// widths (len == runeCount+1): element i is the X of rune i measured
	// from the block's text start. Populated for every ParagraphNode
	// block; nil for non-paragraph blocks. For monospace flavors the
	// values equal the historical MeasureTextWidth arithmetic (advance ×
	// column, tabs ×TabVisualWidth) — selection painting indexes it in
	// both modes, while the monospace caret X / hit-test keep their
	// column×advance fast path. For proportional flavors it is the only
	// source of caret geometry, tracking the exact glyph positions
	// ParagraphNode.Paint produced.
	RuneOffsets []int
}

// Children returns the editor's own children plus any interactive embed
// widgets whose embeds are currently laid out on screen. Each embed
// widget's Bounds() is synced (in absolute coordinates) to where the
// last frame painted it, so the dispatcher's HitTest routes mouse events
// into the widget like any other sibling.
//
// Returns the BaseWidget children unchanged when no interactive embeds
// are visible — there's zero overhead for docs without interactive
// content.
func (e *Editor) Children() []core.Widget {
	base := e.BaseWidget.Children()
	if e.Doc == nil || len(e.embedBounds) == 0 && e.find == nil {
		return base
	}
	// In edit mode, hide most interactive embeds so clicks select the embed
	// for deletion/movement. CheckboxEmbedRenderer is an exception: its
	// InteractiveEmbed widget IS the interaction (toggling state), and
	// checkboxes must be clickable in edit mode.
	// Present mode (Editable == false) exposes all interactive embeds.
	if e.effectiveEditable() {
		var extra []core.Widget
		for _, eb := range e.embedLeaves {
			if eb.Renderer == nil {
				continue
			}
			// Edit mode exposes checkboxes (their widget IS the
			// interaction), focusable embeds (tables — the dispatcher
			// routes input into the table widget), and fence embeds
			// (like tables, their widget IS the content: an interactive
			// fence has a no-op Paint, so hiding the widget would render
			// nothing). Other interactive embeds stay hidden so a click
			// selects the embed for deletion/movement instead.
			_, isCheckbox := eb.Renderer.(*CheckboxEmbedRenderer)
			_, isFocusable := eb.Renderer.(FocusableEmbed)
			_, isFence := eb.Renderer.(*fenceEmbedRenderer)
			if !isCheckbox && !isFocusable && !isFence {
				continue
			}
			ie, ok := eb.Renderer.(InteractiveEmbed)
			if !ok {
				continue
			}
			w := ie.Widget()
			if w == nil {
				continue
			}
			localRect, ok := e.embedBounds[eb.NodeID()]
			if !ok || !e.embedVisible(localRect) {
				// Not painted this frame, or painted at a document
				// position the scroll has carried out of view. Skip —
				// the dispatcher must not be able to hit a widget
				// nobody can see.
				continue
			}
			// Sync the widget into the editor's coordinate space at the
			// embed's last-painted bounds.
			e.placeEmbedWidget(w, eb, localRect)
			extra = append(extra, w)
		}
		extra = append(extra, e.findBarChildren()...)
		if len(extra) == 0 {
			return base
		}
		out := make([]core.Widget, 0, len(base)+len(extra))
		out = append(out, base...)
		out = append(out, extra...)
		return out
	}
	// Present mode: expose all interactive embeds
	var extra []core.Widget
	for _, eb := range e.embedLeaves {
		if eb.Renderer == nil {
			continue
		}
		ie, ok := eb.Renderer.(InteractiveEmbed)
		if !ok {
			continue
		}
		w := ie.Widget()
		if w == nil {
			continue
		}
		localRect, ok := e.embedBounds[eb.NodeID()]
		if !ok || !e.embedVisible(localRect) {
			// Not painted this frame, or painted at a document position
			// the scroll has carried out of view. Skip — the dispatcher
			// must not be able to hit a widget nobody can see.
			continue
		}
		// Sync the widget into the editor's coordinate space at the
		// embed's last-painted bounds.
		e.placeEmbedWidget(w, eb, localRect)
		extra = append(extra, w)
	}
	extra = append(extra, e.findBarChildren()...)
	if len(extra) == 0 {
		return base
	}
	out := make([]core.Widget, 0, len(base)+len(extra))
	out = append(out, base...)
	out = append(out, extra...)
	return out
}

func (e *Editor) renderCtx(maxW int) *RenderCtx {
	st := e.themedStyle()
	var col color.Color = theme.Active().Tokens.OnSurface
	if st.TextColor != nil {
		col = *st.TextColor
	}
	strikeTasks := false
	if f, ok := e.Flavor.(strikeCompletedTasksFlavor); ok {
		strikeTasks = f.strikesCompletedTasks()
	}
	return &RenderCtx{
		Theme:                theme.Active(),
		Style:                st,
		TextColor:            col,
		MaxW:                 maxW,
		Flavor:               e.Flavor,
		Doc:                  e.Doc,
		Editable:             e.effectiveEditable(),
		StrikeCompletedTasks: strikeTasks,
	}
}

// strikeCompletedTasksFlavor is the optional Flavor seam a flavor implements
// to opt task-list items into the completed (struck + dimmed) treatment.
// MarkdownFlavor implements it; a flavor that doesn't simply never strikes.
type strikeCompletedTasksFlavor interface {
	strikesCompletedTasks() bool
}

// editorChromeKey is what the derived chrome depends on, so the memo rebuilds
// exactly when one of them moves. The has* flags distinguish "no fill" (the
// Page variant is borderless and transparent) from a zero colour.
type editorChromeKey struct {
	page, focused      bool
	fill, text, border color.RGBA
	hasFill, hasBorder bool
	width              int
}

// editorChrome derives the editor's CHROME — the box around the document, not
// its interior palette. Field is the shared outlined-field shape, resting or
// wearing the focus ring; Page is borderless so the document reads like a web
// page and inherits the surface behind it, with the same padding as the
// editable box so toggling modes doesn't reflow the text.
//
// Editable is deliberately absent: chrome is the Variant's job. A read-only
// Field still paints its box, which is what lets a display-only description sit
// in a form and read as one of the fields.
func editorChrome(t theme.Tokens, variant theme.EditorVariant, focused bool) *render.Style {
	if variant == theme.EditorPage {
		text := t.OnSurface
		return &render.Style{TextColor: &text, Padding: theme.EditorPadding(t)}
	}
	st := theme.OutlinedField(t, t.Outline, 1)
	if focused {
		st = theme.OutlinedField(t, t.Primary, 2)
	}
	st.Padding = theme.EditorPadding(t)
	return st
}

// themedStyle resolves the chrome for the editor's variant and focus state with
// the widget's own style fields overlaid, rebuilt only when something it
// depends on moves: ResolveStyle keys its cache on the pointer it is handed, so
// a freshly built Style every frame would re-resolve every frame.
func (e *Editor) themedStyle() *render.Style {
	t := theme.Active().Tokens
	page := e.variant == theme.EditorPage
	base := editorChrome(t, e.variant, e.focused)

	key := editorChromeKey{page: page, focused: e.focused, width: e.BorderWidth.Or(base.BorderWidth)}
	if base.BackgroundColor != nil {
		key.fill = e.Fill.Or(*base.BackgroundColor)
		key.hasFill = true
	} else if !e.Fill.IsZero() {
		key.fill = e.Fill.Resolve(t)
		key.hasFill = true
	}
	key.text = e.TextColor.Or(*base.TextColor)
	if base.BorderColor != nil {
		key.border = e.BorderColor.Or(*base.BorderColor)
		key.hasBorder = true
	} else if !e.BorderColor.IsZero() {
		key.border = e.BorderColor.Resolve(t)
		key.hasBorder = true
	}

	if e.chromeStyle == nil || e.chromeKey != key {
		st := base
		if key.hasFill {
			f := key.fill
			st.BackgroundColor = &f
		}
		txt := key.text
		st.TextColor = &txt
		if key.hasBorder {
			b := key.border
			st.BorderColor = &b
		}
		st.BorderWidth = key.width
		e.chromeStyle, e.chromeKey = st, key
	}
	return e.ResolveStyle(e.chromeStyle)
}

// effFill / effText / effBorderColor / effBorderWidth report what the property panel
// should show for the editor's current variant and state: the override when
// set, else the derived default recovered to its theme token.
func (e *Editor) effFill() theme.ColorValue {
	if !e.Fill.IsZero() {
		return e.Fill
	}
	base := editorChrome(theme.Active().Tokens, e.variant, e.focused)
	if base.BackgroundColor == nil {
		return theme.ColorValue{}
	}
	return theme.ColorValueForColor(*base.BackgroundColor)
}

func (e *Editor) effText() theme.ColorValue {
	if !e.TextColor.IsZero() {
		return e.TextColor
	}
	return theme.ColorValueForColor(*editorChrome(theme.Active().Tokens, e.variant, e.focused).TextColor)
}

func (e *Editor) effBorderColor() theme.ColorValue {
	if !e.BorderColor.IsZero() {
		return e.BorderColor
	}
	base := editorChrome(theme.Active().Tokens, e.variant, e.focused)
	if base.BorderColor == nil {
		return theme.ColorValue{}
	}
	return theme.ColorValueForColor(*base.BorderColor)
}

func (e *Editor) effBorderWidth() theme.DimValue {
	if !e.BorderWidth.IsZero() {
		return e.BorderWidth
	}
	return theme.DimValue{Literal: editorChrome(theme.Active().Tokens, e.variant, e.focused).BorderWidth}
}

// editorMinWidth is the natural-width floor: the same MUI form-field default
// inputs.TextInput uses, so an editor dropped into a form lines up with the
// fields around it instead of collapsing to the width of its longest line.
const editorMinWidth = 220

// Measure sizes the editor to its content between the row bounds: at least
// MinRows tall, growing with the document, capped at MaxRows (see
// row_bounds.go). The cap is what hands scrolling to the editor's own
// viewport — without it the natural height is always the whole document, the
// widget grows without limit as the user types, and scroll.go never engages.
//
// Width is deliberately NOT content-driven beyond the floor: text wraps to the
// width it is given (see contentWidth), so growing horizontally with the
// longest line would defeat wrapping.
func (e *Editor) Measure(c render.Constraints) render.Size {
	st := e.themedStyle()
	gw := e.gutterWidth()
	innerC := render.Constraints{MaxW: max(0, c.MaxW-st.Padding.Left-st.Padding.Right-gw)}
	ctx := e.renderCtx(innerC.MaxW)
	natural := e.Doc.Measure(innerC, ctx)
	// Fit-then-scroll, the rule the Container's scrolled layout uses: measure
	// at the full width first; while the document overflows the viewport the
	// bar shows and the text loses the scrollbar gutter, so measure once more
	// at the narrowed width. A non-overflowing editor loses nothing.
	if e.maxScrollOffset() > 0 {
		innerC.MaxW = max(0, innerC.MaxW-theme.Active().Tokens.ScrollbarGutter(scrollbarW()))
		ctx = e.renderCtx(innerC.MaxW)
		natural = e.Doc.Measure(innerC, ctx)
	}
	natural.W += gw
	natural = natural.Add(st.Padding)
	if natural.W < editorMinWidth {
		natural.W = editorMinWidth
	}
	minH, maxH := e.rowLimitsPx(st.Padding.Top + st.Padding.Bottom)
	if natural.H < minH {
		natural.H = minH
	}
	if maxH > 0 && natural.H > maxH {
		natural.H = maxH
	}
	// Publish the row policy as size HINTS, not just as this return value:
	// layouts consult Hints, so clamping here alone stops nothing — a parent
	// with slack sails past the cap and a squeezed one crushes the editor below
	// a legible row count (CLAUDE.md size-hints contract). Publishing both ends
	// makes the ceiling as real as the floor; rowLimitsPx has already dropped
	// the ceiling for a stretching editor, which is the "fill the parent" case.
	// Skipped entirely when a caller pinned the height in pixels — rows and
	// pixels are one control, so only one of them writes.
	if !e.heightPinnedByCaller() {
		e.publishRowHints(minH, maxH)
	}
	return e.ClampToHints(natural, c)
}

// insertNewlineInCodeBlock inserts a literal newline when the caret sits inside
// a fenced code block, and reports whether it did. Code blocks hold their whole
// body in one run, so a newline is ordinary text there — the block-splitting
// path that serves paragraphs would produce a second block instead of a second
// line.
func (e *Editor) insertNewlineInCodeBlock() bool {
	if !e.effectiveEditable() {
		return false
	}
	parent, _ := FindParent(e.Doc, e.Selection.Focus.NodeID)
	if _, ok := parent.(*CodeBlockNode); !ok {
		return false
	}
	if !e.Selection.IsCollapsed() {
		e.DeleteRange(e.Selection)
	}
	e.InsertText(e.Selection.Focus, "\n")
	return true
}

func (e *Editor) Layout(r render.Rect) {
	// A new rect re-wraps every block, so it drops the layout cache (and
	// repaints). An unchanged one must not: Layout runs on every frame the
	// window lays out, and an unconditional invalidate repainted the editor
	// and all its ancestors each time, so a page holding an editor never
	// went idle. Content edits invalidate through their own paths.
	moved := e.Bounds() != r
	e.SetBounds(r)
	if moved {
		e.invalidateLayout()
	}
	e.populateLayoutCache()
	// A ScrollToAnchor that landed while the cache was empty (right after a
	// Reload or SetSource) applies here, once — the layout it waits for now
	// exists.
	e.applyPendingAnchor()
	// The scroll offset was valid for the PREVIOUS content height. A document
	// that shrank under it — SetSource to a shorter file, an undo, a deleted
	// selection — would otherwise leave the view parked past the end, showing
	// blank space with no scroll gesture able to bring the text back (wheel-up
	// is the only path that re-clamps, and there is nothing to see on the way).
	e.clampScrollOffset()
}

// contentWidth returns the text-wrap column width: the inner width (bounds
// minus padding and gutter) capped at MaxContentWidth when one is set, less
// the scrollbar's gutter while the document overflows the viewport — the bar
// shows and the text keeps clear of it. Both the layout pass and the paint
// pass route through it so wrapping, caret hit-testing, and rendering all
// agree on the same measure.
func (e *Editor) contentWidth() int {
	w := e.contentWidthFull()
	if e.maxScrollOffset() > 0 {
		w = max(0, w-theme.Active().Tokens.ScrollbarGutter(scrollbarW()))
	}
	return w
}

// contentWidthFull is contentWidth's answer before the scrollbar gutter: the
// full inner width. The layout pass records at it first — the fit — and at
// contentWidth's narrowed answer when the document overflows, the scroll.
func (e *Editor) contentWidthFull() int {
	st := e.themedStyle()
	innerW := max(0, e.Bounds().W-st.Padding.Left-st.Padding.Right-e.gutterWidth())
	if e.MaxContentWidth > 0 && innerW > e.MaxContentWidth {
		return e.MaxContentWidth
	}
	return innerW
}

func (e *Editor) populateLayoutCache() {
	st := e.themedStyle()
	gw := e.gutterWidth()
	bsp := themedBlockSpacing(e.Flavor)
	x := st.Padding.Left + gw
	y := st.Padding.Top
	// Fit-then-scroll, the rule the Container's scrolled layout uses: record
	// at the full width first; while the document overflows the viewport the
	// bar shows and the text loses the scrollbar gutter, so record once more
	// at the narrowed width — every cache entry is overwritten by the second
	// pass. A non-overflowing editor loses nothing.
	full := e.contentWidthFull()
	ctx := e.renderCtx(full)
	e.recordBlocks(e.Doc.Children(), x, y, full, ctx, bsp)
	if e.maxScrollOffset() > 0 {
		narrow := e.contentWidth()
		ctx = e.renderCtx(narrow)
		e.recordBlocks(e.Doc.Children(), x, y, narrow, ctx, bsp)
	}
	e.collectEmbeds()
}

// collectEmbeds refreshes embedLeaves once per layout pass, wires any embed
// this editor has not wired yet, and re-syncs each checkbox renderer's state
// from its durable "checked" attr.
func (e *Editor) collectEmbeds() {
	clear(e.embedLeaves)
	e.embedLeaves = e.embedLeaves[:0]
	walkNodes(e.Doc, func(n Node) bool {
		eb, ok := n.(*EmbedNode)
		if !ok {
			return !n.IsLeaf()
		}
		e.embedLeaves = append(e.embedLeaves, eb)
		if cbr, ok := eb.Renderer.(*CheckboxEmbedRenderer); ok {
			checked, _ := eb.Attr("checked").(bool)
			cbr.syncChecked(checked)
		}
		if eb.Renderer != nil {
			e.wireEmbedCallbacks(eb)
		}
		return false
	})
}

// recordBlocks records layout for a vertical run of sibling blocks
// starting at (x, y) with width w, separated by interBlockGap — the same
// stacking DocNode.Paint performs. Returns the height consumed.
func (e *Editor) recordBlocks(blocks []Node, x, y, w int, ctx *RenderCtx, bsp theme.EditorBlockSpacing) int {
	startY := y
	var prev Node
	for _, ch := range blocks {
		if prev != nil {
			y += interBlockGap(prev, ch, bsp)
		}
		prev = ch
		y += e.recordBlock(ch, x, y, w, ctx, bsp)
	}
	return y - startY
}

// recordBlock records the layout-cache entry for one block at (x, y) and
// recurses into nested containers (ListNode → ListItemNode → blocks,
// blockquote ContainerNodes, code blocks) so every leaf — at any nesting
// depth — has an origin. Without this recursion, caret movement,
// painting, and click hit-testing can't reach text inside list items.
// The per-container offsets mirror each node's Paint method exactly.
func (e *Editor) recordBlock(block Node, x, y, w int, ctx *RenderCtx, bsp theme.EditorBlockSpacing) int {
	switch n := block.(type) {
	case *ListNode:
		indent := n.gutter(ctx)
		childW := max(1, w-indent)
		gap := n.itemGap(ctx)
		itemCtx := n.itemsCtx(ctx, childW)
		sz := n.Measure(render.Constraints{MaxW: w}, ctx)
		e.layoutCache[n.NodeID()] = nodeLayout{Origin: render.Point{X: x, Y: y}, Size: sz}
		iy := y
		for i, it := range n.Children() {
			if i > 0 {
				iy += gap
			}
			iy += e.recordBlock(it, x+indent, iy, childW, itemCtx, bsp)
		}
		return sz.H

	case *ListItemNode:
		sz := n.Measure(render.Constraints{MaxW: w}, ctx)
		e.layoutCache[n.NodeID()] = nodeLayout{Origin: render.Point{X: x, Y: y}, Size: sz}
		cy := y
		for _, c := range n.Children() {
			cy += e.recordBlock(c, x, cy, w, ctx, bsp)
		}
		return sz.H

	case *ContainerNode:
		inset := render.Box{}
		if n.Chrome != nil {
			inset = n.Chrome.Inset()
		}
		sz := n.Measure(render.Constraints{MaxW: w}, ctx)
		e.layoutCache[n.NodeID()] = nodeLayout{Origin: render.Point{X: x, Y: y}, Size: sz}
		e.recordBlocks(n.Children(), x+inset.Left, y+inset.Top,
			max(1, w-inset.Left-inset.Right), ctx, bsp)
		return sz.H

	case *CodeBlockNode:
		pad, _ := themedCodeBlockGeom()
		sz := n.Measure(render.Constraints{MaxW: w}, ctx)
		e.layoutCache[n.NodeID()] = nodeLayout{Origin: render.Point{X: x, Y: y}, Size: sz}
		for _, leaf := range n.Children() {
			lsz := leaf.Measure(render.Constraints{MaxW: w}, ctx)
			e.layoutCache[leaf.NodeID()] = nodeLayout{Origin: render.Point{X: x + pad, Y: y + pad + codeBlockHeaderH(n)}, Size: lsz}
		}
		return sz.H

	default:
		// ParagraphNode (also ThematicBreakNode and any other leaf-bearing
		// block): record the block + its inline leaves at (x, y).
		if ter := tableEmbedOf(block); ter != nil {
			ter.maxW = w
		}
		if fer := fenceEmbedOf(block); fer != nil {
			fer.maxW = w
		}
		sz := block.Measure(render.Constraints{MaxW: w}, ctx)
		var wraps []render.WrapLine
		var runeOffsets []int
		if para, ok := block.(*ParagraphNode); ok {
			wraps = para.wrappedLines(ctx)
			runeOffsets = para.paragraphRuneOffsets(ctx)
		}
		e.layoutCache[block.NodeID()] = nodeLayout{
			Origin:      render.Point{X: x, Y: y},
			Size:        sz,
			Wraps:       wraps,
			RuneOffsets: runeOffsets,
		}
		for _, leaf := range block.Children() {
			lsz := leaf.Measure(render.Constraints{MaxW: w}, ctx)
			e.layoutCache[leaf.NodeID()] = nodeLayout{
				Origin: render.Point{X: x, Y: y},
				Size:   lsz,
			}
		}
		return sz.H
	}
}
