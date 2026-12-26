package editors

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/render"
)

// pointForPosition computes the bounds-local pixel position of a caret at
// Position p. Walks the wrap-line cache so wrapped paragraphs land on the
// correct visual row.
func (e *Editor) pointForPosition(p Position) render.Point {
	pt := e.naturalPointForPosition(p)
	pt.Y -= e.offsetY
	return pt
}

// naturalPointForPosition returns the bounds-local pixel position of a
// caret without applying scroll offset. Used by paint helpers that
// already know they're translating by OffsetY (Doc.Paint), and by
// revealCaret to compute the natural Y of the caret line.
func (e *Editor) naturalPointForPosition(p Position) render.Point {
	st := e.themedStyle()
	if p.IsZero() {
		return render.Point{X: st.Padding.Left, Y: st.Padding.Top}
	}
	leaf := FindNode(e.Doc, p.NodeID)
	if leaf == nil {
		return render.Point{X: st.Padding.Left, Y: st.Padding.Top}
	}
	leafLO, leafOK := e.layoutCache[p.NodeID]
	if !leafOK {
		return render.Point{X: st.Padding.Left, Y: st.Padding.Top}
	}
	// Find the enclosing block to consult its Wraps.
	block := BlockOf(e.Doc, p.NodeID)
	if block == nil {
		return leafLO.Origin
	}
	blockLO, blockOK := e.layoutCache[block.NodeID()]
	// Header blocks render glyphs at a multiplied font size; list blocks
	// paint a bullet prefix ahead of inline content. Both shift the
	// caret's X relative to what the bare leaf origin would suggest, so
	// caret-painting and click-to-caret must consult the same metrics
	// the paint pass used.
	blockScale := e.blockRenderScale(block)
	bulletW := e.blockBulletPrefixWidth(block, blockScale)
	m := metricsFor(e.Flavor)

	// Proportional flavors: index the per-rune offset slice the paint
	// pass was driven from. Variable-width glyphs have no fixed cell, so
	// the caret X is offsets[idx] (relative to the wrap line's start),
	// not a column×advance product.
	if m.proportional && blockOK && len(blockLO.RuneOffsets) > 0 {
		offs := blockLO.RuneOffsets
		idx := blockRuneIndex(block, p.NodeID, p.Offset)
		if idx < 0 {
			idx = 0
		}
		if idx > len(offs)-1 {
			idx = len(offs) - 1
		}
		wraps := blockLO.Wraps
		heights, unspaced := e.paragraphLineGeometry(block, blockScale, wraps)
		lineIdx := -1
		// An index k followed by a hard break belongs to the line it ends:
		// that line's RuneEnd is k, while the next line starts at k+1.
		for i, line := range wraps {
			if idx == line.RuneEnd {
				lineIdx = i
				break
			}
		}
		if lineIdx < 0 {
			for i, line := range wraps {
				if idx >= line.RuneStart && idx <= line.RuneEnd {
					lineIdx = i
					break
				}
			}
		}
		if lineIdx >= 0 {
			line := wraps[lineIdx]
			x := blockLO.Origin.X + offs[idx] - offs[line.RuneStart]
			if lineIdx == 0 {
				x += bulletW
			}
			return render.Point{X: x, Y: blockLO.Origin.Y + lineTextTop(heights, unspaced, lineIdx)}
		}
		// Past the last wrap line: caret at end of last line.
		li := len(wraps) - 1
		if li < 0 {
			return render.Point{X: blockLO.Origin.X + bulletW, Y: blockLO.Origin.Y}
		}
		line := wraps[li]
		x := blockLO.Origin.X + offs[len(offs)-1] - offs[line.RuneStart]
		if li == 0 {
			x += bulletW
		}
		return render.Point{X: x, Y: blockLO.Origin.Y + lineTextTop(heights, unspaced, li)}
	}

	if !blockOK || len(blockLO.Wraps) <= 1 {
		// No wrap or single-line block: caret position is leaf-relative.
		runes := []rune(leaf.Text())
		off := p.Offset
		if off > len(runes) {
			off = len(runes)
		}
		prefixW := render.MeasureTextWidthScaled(string(runes[:off]), blockScale)
		return render.Point{X: leafLO.Origin.X + bulletW + prefixW, Y: leafLO.Origin.Y}
	}
	// Wrapped block: find which wrap line contains p.Offset (plain text
	// only — the leaf's text matches the block's concatenated text).
	scaledAdv := render.MainGlyphAdvanceAtScale(blockScale)
	off := p.Offset
	heightsMono, unspacedMono := e.paragraphLineGeometry(block, blockScale, blockLO.Wraps)
	for i, line := range blockLO.Wraps {
		if off >= line.RuneStart && off <= line.RuneEnd {
			rel := off - line.RuneStart
			lineBullet := 0
			if i == 0 {
				lineBullet = bulletW
			}
			x := blockLO.Origin.X + lineBullet + rel*scaledAdv
			y := blockLO.Origin.Y + lineTextTop(heightsMono, unspacedMono, i)
			return render.Point{X: x, Y: y}
		}
	}
	// Past the last wrap line: caret at end of last line.
	last := blockLO.Wraps[len(blockLO.Wraps)-1]
	rel := last.RuneEnd - last.RuneStart
	lastBullet := 0
	if len(blockLO.Wraps) == 1 {
		lastBullet = bulletW
	}
	return render.Point{
		X: blockLO.Origin.X + lastBullet + rel*scaledAdv,
		Y: blockLO.Origin.Y + lineTextTop(heightsMono, unspacedMono, len(blockLO.Wraps)-1),
	}
}

// blockHeaderScale returns the glyph-size multiplier a heading paragraph
// uses (H1=1.6, H2=1.35, H3+ =1.15, non-heading=1.0). Hit-test and
// caret-painting paths use this so the math matches what the paint pass
// drew at the scaled font size.
func blockHeaderScale(block Node) float64 {
	if p, ok := block.(*ParagraphNode); ok {
		return p.paragraphHeaderScale()
	}
	return 1.0
}

// blockRenderScale is the effective scale a block is painted/measured at:
// its header scale times the editor's document scale (proportional prose
// renders larger than UI chrome; monospace code stays at the base grid).
// Caret geometry and hit-testing call this so they match the paint pass,
// which applies the same docScale in node.go.
func (e *Editor) blockRenderScale(block Node) float64 {
	return blockHeaderScale(block) * metricsFor(e.Flavor).docScale()
}

// wrapLineAtY maps a Y offset inside a block (0 = block top) to a wrap
// line index using the pitch heights. A Y in the half-leading above or
// below a line's glyphs still belongs to that line's pitch, and anything
// past the ends clamps — so the vertical centre of a line's glyphs
// (lineTextTop + unspaced/2) always resolves to that line.
func wrapLineAtY(heights []int, relY int) int {
	if len(heights) == 0 {
		return 0
	}
	if relY < 0 {
		return 0
	}
	top := 0
	for i, h := range heights {
		if relY < top+h {
			return i
		}
		top += h
	}
	return len(heights) - 1
}

// paragraphLineGeometry returns the pitch heights and the unspaced glyph
// band height for block's wrap lines, using the same
// paragraphLineHeights / paragraphUnspacedHeight source ParagraphNode.Paint
// draws from. Caret, hit testing, selection and scroll-to-caret all read
// this (and then lineTextTop) so their Y can never disagree with paint.
//
// For non-paragraph blocks it synthesizes a uniform pitch from the face
// line height so callers can still route through lineTextTop.
func (e *Editor) paragraphLineGeometry(block Node, scale float64, wraps []render.WrapLine) ([]int, int) {
	m := metricsFor(e.Flavor)
	unspaced := paragraphUnspacedHeight(scale, m)
	if para, ok := block.(*ParagraphNode); ok {
		heights := paragraphLineHeights(wraps, para.paragraphSpans(), scale, m, para.lineSpacingFactor())
		return heights, unspaced
	}
	heights := make([]int, len(wraps))
	lh := m.lineHeight(scale)
	if lh < 1 {
		lh = unspaced
	}
	for i := range heights {
		heights[i] = lh
	}
	return heights, unspaced
}

// blockBulletPrefixWidth returns the pixel width of the "• " / "N. "
// prefix the paint pass writes ahead of a list paragraph's inline
// content, or 0 when the block isn't a list. Mirrors the prefix
// strings used by ParagraphNode.Paint, measured through the flavor's
// metrics so the value matches what Paint advanced by.
func (e *Editor) blockBulletPrefixWidth(block Node, scale float64) int {
	p, ok := block.(*ParagraphNode)
	if !ok {
		return 0
	}
	m := metricsFor(e.Flavor)
	lt, _ := p.Attr("listType").(string)
	switch lt {
	case "bullet":
		return m.runWidth("• ", scale)
	case "ordered":
		// For ordered lists, find the list item index to calculate correct width.
		// Count preceding ordered-list items in the Doc.
		idx := 1
		if e.Doc != nil {
			count := 0
			for _, ch := range e.Doc.Children() {
				if pp, ok := ch.(*ParagraphNode); ok {
					if plt, _ := pp.Attr("listType").(string); plt == "ordered" {
						count++
						if pp.NodeID() == p.NodeID() {
							idx = count
							break
						}
					}
				}
			}
		}
		return m.runWidth(fmt.Sprintf("%d. ", idx), scale)
	}
	return 0
}

// blockRuneIndex returns the paragraph-stream rune index of the caret
// position (leafID, leafOffset) within block — the index into the
// block's RuneOffsets slice. Returns -1 when leafID is not a leaf child
// of block.
func blockRuneIndex(block Node, leafID string, leafOffset int) int {
	cum := 0
	for _, ch := range block.Children() {
		if !ch.IsLeaf() {
			continue
		}
		if ch.NodeID() == leafID {
			return cum + leafOffset
		}
		cum += ch.RuneCount()
	}
	return -1
}

// positionAtBlockRune is the inverse of blockRuneIndex: it maps a
// paragraph-stream rune index back to a Position (leaf + intra-leaf
// offset). A boundary index resolves to the end of the earlier leaf.
// A HardBreakNode never names a position: index k (the break's slot)
// resolves to (run before, len), and k+1 to (run after, 0).
// Clamps past-end indices to the block's last leaf.
func positionAtBlockRune(block Node, idx int) Position {
	if idx < 0 {
		idx = 0
	}
	cum := 0
	var lastLeaf Node
	for _, ch := range block.Children() {
		if !ch.IsLeaf() {
			continue
		}
		if isHardBreak(ch) {
			if idx <= cum && lastLeaf != nil {
				return Position{NodeID: lastLeaf.NodeID(), Offset: lastLeaf.RuneCount()}
			}
			cum++
			continue
		}
		rc := ch.RuneCount()
		lastLeaf = ch
		if idx <= cum+rc {
			off := idx - cum
			if off < 0 {
				off = 0
			}
			return Position{NodeID: ch.NodeID(), Offset: off}
		}
		cum += rc
	}
	if lastLeaf != nil {
		return Position{NodeID: lastLeaf.NodeID(), Offset: lastLeaf.RuneCount()}
	}
	return Position{}
}

// nearestRuneByOffset returns the rune index in [lineStart, lineEnd]
// whose RuneOffsets band targetX (an absolute value in offsets space)
// falls nearest — a click before a rune's midpoint snaps to its left
// edge, past it to the right. The proportional analogue of
// visualOffsetToRune.
func nearestRuneByOffset(offsets []int, lineStart, lineEnd, targetX int) int {
	if lineStart < 0 {
		lineStart = 0
	}
	if lineEnd > len(offsets)-1 {
		lineEnd = len(offsets) - 1
	}
	for i := lineStart; i < lineEnd; i++ {
		mid := (offsets[i] + offsets[i+1]) / 2
		if targetX < mid {
			return i
		}
	}
	return lineEnd
}

// hitBlockAt finds the block a click at document-Y y lands in, descending into
// blocks that hold other blocks rather than inline text — a ListNode's items, a
// ContainerNode's children, a blockquote's paragraphs. The caller needs a block
// that owns a leaf, because that is what carries the wrap lines and rune
// offsets the hit test measures against.
//
// Without the descent, every click inside a list or a blockquote found the
// ListNode (which has no leaf child), fell through to LastPosition, and parked
// the caret at the end of the document — clicking into a bullet was impossible.
//
// Each block claims the gap above it, matching the flat scan this replaced: a
// click in the air between two blocks snaps to the one below.
func (e *Editor) hitBlockAt(blocks []Node, y int) (Node, nodeLayout, bool) {
	for _, ch := range blocks {
		lo, ok := e.layoutCache[ch.NodeID()]
		if !ok {
			continue
		}
		if y >= lo.Origin.Y+lo.Size.H {
			continue
		}
		if blockHasLeafChild(ch) {
			return ch, lo, true
		}
		if inner, innerLO, ok := e.hitBlockAt(ch.Children(), y); ok {
			return inner, innerLO, true
		}
		return ch, lo, true
	}
	return nil, nodeLayout{}, false
}

// blockHasLeafChild reports whether n holds inline content directly.
func blockHasLeafChild(n Node) bool {
	for _, ch := range n.Children() {
		if ch.IsLeaf() {
			return true
		}
	}
	return false
}

// caretFromPoint maps a bounds-local pixel position to a caret Position.
// Wrap-aware: finds the block by Y, then the wrap line by Y-within-block,
// then the offset by X-within-line. The result is normalized so it never
// names a HardBreakNode, and snapped to a visible-character boundary
// (snapPosition) so a click or drag never parks the caret inside a
// grapheme cluster.
func (e *Editor) caretFromPoint(local render.Point) Position {
	return snapPosition(e.Doc, normalizePosition(e.Doc, e.caretFromPointUnnormalized(local)))
}

func (e *Editor) caretFromPointUnnormalized(local render.Point) Position {
	// Translate viewport-local Y back into natural-document Y. Mouse
	// coords are viewport-relative; layoutCache origins are natural.
	local.Y += e.offsetY
	// Find the block whose Y range contains local.Y. Each block also
	// claims the inter-block gap above it: a click in the air between
	// two paragraphs snaps to the start of the block below — that way
	// the new block-spacing margins don't create dead zones that drop
	// the caret onto LastPosition.
	hitBlock, hitLO, found := e.hitBlockAt(e.Doc.Children(), local.Y)
	if !found {
		return LastPosition(e.Doc)
	}
	// Locate the leaf — for plain text it's the only inline child.
	var leaf Node
	for _, ch := range hitBlock.Children() {
		if ch.IsLeaf() {
			leaf = ch
			break
		}
	}
	if leaf == nil {
		return LastPosition(e.Doc)
	}
	// Code blocks are preformatted monospace with their own padding and
	// hard line breaks (one visual line per "\n"), not soft-wrapped prose.
	// They carry no Wraps/RuneOffsets in the layout cache, so the generic
	// paths below would treat the whole block as one line and map a click
	// by X alone — landing on the right column of the wrong line. Resolve
	// them against the same geometry CodeBlockNode.Paint uses.
	if cb, ok := hitBlock.(*CodeBlockNode); ok {
		return e.codeBlockCaretFromPoint(cb, leaf, local, hitLO)
	}
	// Header blocks scale glyph width and line height; list blocks paint
	// a bullet prefix ahead of inline content. Both shift the painted X
	// of the actual text — the hit-test must subtract the bullet width
	// and consult the face's true advance / line height so a click on
	// row N of an H1 (or column N of a list item) lands on the painted
	// glyph, not what a 1× monospace grid predicts.
	scale := e.blockRenderScale(hitBlock)
	scaledLineH := render.MainLineHeightAtScale(scale)
	if scaledLineH < 1 {
		scaledLineH = render.BasicTextHeight
	}
	bulletW := e.blockBulletPrefixWidth(hitBlock, scale)
	m := metricsFor(e.Flavor)

	// Proportional flavors: pick the wrap line by Y, then the rune by
	// nearest cumulative offset — the variable-width inverse of the
	// offsets the paint pass and naturalPointForPosition both index.
	// The line is chosen by pitch (cumulative paragraphLineHeights), and
	// the glyph band inside it is lineTextTop — the same split Paint uses,
	// so the vertical centre of a line's glyphs always hits that line.
	if m.proportional && len(hitLO.RuneOffsets) > 0 {
		offs := hitLO.RuneOffsets
		wraps := hitLO.Wraps
		heights, unspaced := e.paragraphLineGeometry(hitBlock, scale, wraps)
		lineIdx := 0
		if len(wraps) > 0 {
			relY := local.Y - hitLO.Origin.Y
			lineIdx = wrapLineAtY(heights, relY)
			// Keep the glyph-band helper in the hit path so paint and
			// hit testing can never disagree on where a line's text sits.
			_ = lineTextTop(heights, unspaced, lineIdx)
		}
		if len(wraps) == 0 {
			return Position{NodeID: leaf.NodeID(), Offset: 0}
		}
		line := wraps[lineIdx]
		base := hitLO.Origin.X
		if lineIdx == 0 {
			base += bulletW
		}
		lineStartOff := 0
		if line.RuneStart < len(offs) {
			lineStartOff = offs[line.RuneStart]
		}
		targetX := local.X - base + lineStartOff
		idx := nearestRuneByOffset(offs, line.RuneStart, line.RuneEnd, targetX)
		return positionAtBlockRune(hitBlock, idx)
	}

	// Find the wrap line whose vertical band contains local.Y. Pitches
	// come from paragraphLineHeights (spaced for paragraphs), so a click
	// in the half-leading above or below the glyphs still lands on that
	// line; lineTextTop names the glyph band inside it.
	if len(hitLO.Wraps) > 1 {
		heightsMono, unspacedMono := e.paragraphLineGeometry(hitBlock, scale, hitLO.Wraps)
		_ = scaledLineH
		lineIdx := wrapLineAtY(heightsMono, local.Y-hitLO.Origin.Y)
		_ = lineTextTop(heightsMono, unspacedMono, lineIdx)
		line := hitLO.Wraps[lineIdx]
		rel := local.X - hitLO.Origin.X
		if lineIdx == 0 {
			rel -= bulletW
		}
		scaledAdv := render.MainGlyphAdvanceAtScale(scale)
		if scaledAdv < 1 {
			scaledAdv = 1
		}
		off := rel / scaledAdv
		if off < 0 {
			off = 0
		}
		spanLen := line.RuneEnd - line.RuneStart
		if off > spanLen {
			off = spanLen
		}
		return Position{NodeID: leaf.NodeID(), Offset: line.RuneStart + off}
	}
	// Single-line block. Walk runes accumulating visual width so tabs
	// (rendered as TabVisualWidth cells) map clicks to the right rune.
	runes := []rune(leaf.Text())
	rel := local.X - hitLO.Origin.X - bulletW
	if rel < 0 {
		rel = 0
	}
	off := visualOffsetToRune(runes, rel, scale)
	return Position{NodeID: leaf.NodeID(), Offset: off}
}

// codeBlockCaretFromPoint maps a click inside a code block to a caret
// offset in its single text run. Mirrors CodeBlockNode.Paint: content is
// inset by pad on both axes and drawn one hard line per "\n" at the
// monospace main line height. Y picks the line; X picks the rune within
// it; the run offset sums the preceding lines plus their newline.
func (e *Editor) codeBlockCaretFromPoint(cb *CodeBlockNode, leaf Node, local render.Point, hitLO nodeLayout) Position {
	pad, _ := themedCodeBlockGeom()
	lineH, _, attr := codeBlockLine(metricsFor(e.Flavor))
	if lineH < 1 {
		lineH = render.BasicTextHeight
	}
	lines := strings.Split(cb.CodeText(), "\n")
	lineIdx := (local.Y - hitLO.Origin.Y - pad - codeBlockHeaderH(cb)) / lineH
	if lineIdx < 0 {
		lineIdx = 0
	}
	if lineIdx >= len(lines) {
		lineIdx = len(lines) - 1
	}
	rel := local.X - hitLO.Origin.X - pad
	if rel < 0 {
		rel = 0
	}
	off := codeLineRuneAt(lines[lineIdx], rel, attr)
	abs := 0
	for k := 0; k < lineIdx; k++ {
		abs += len([]rune(lines[k])) + 1 // +1 for the consumed "\n"
	}
	abs += off
	return Position{NodeID: leaf.NodeID(), Offset: abs}
}

// visualOffsetToRune maps a pixel offset (relative to the start of the
// run) to a rune index, accounting for tab expansion and header scale.
// Mirrors what render.MeasureTextWidth + render.ExpandTabs do at paint
// time when the block's glyphs were rendered at the supplied scale
// multiplier (1.0 for body text, >1 for H1/H2/H3).
//
// Each rune occupies a band of w cells (1 normally, TabVisualWidth for
// tabs). A click before the band's midpoint snaps to the rune's left
// edge (caret = i); past the midpoint, to its right (caret = i+1).
func visualOffsetToRune(runes []rune, px int, scale float64) int {
	if px <= 0 {
		return 0
	}
	if scale <= 0 {
		scale = 1
	}
	cellPx := 0
	for i, r := range runes {
		w := 1
		if r == '\t' {
			w = render.TabVisualWidth
		}
		bandPx := w * render.MainGlyphAdvanceAtScale(scale)
		mid := cellPx + bandPx/2
		if px < mid {
			return i
		}
		cellPx += bandPx
	}
	return len(runes)
}

// lineBoundary maps a Home (toEnd=false) / End (toEnd=true) press to the
// start / end of the visual line the caret sits on. Soft-wrap and hard-break
// aware: a wrapped or broken paragraph's Home/End land on the current visual
// line, not the whole block. Falls back to the leaf's bounds when no layout
// cache is available.
func (e *Editor) lineBoundary(p Position, toEnd bool) Position {
	leaf := FindNode(e.Doc, p.NodeID)
	block := BlockOf(e.Doc, p.NodeID)
	if block == nil || block == e.Doc {
		return p
	}
	lo, ok := e.layoutCache[block.NodeID()]
	if !ok || len(lo.Wraps) == 0 {
		// No wrap data — treat the whole leaf as one line.
		if toEnd && leaf != nil {
			return Position{NodeID: p.NodeID, Offset: leaf.RuneCount()}
		}
		return Position{NodeID: p.NodeID, Offset: 0}
	}
	// A paragraph holds one visual line per run, so the caret's leaf-local
	// offset is not the paragraph-stream index the wrap lines are cut at;
	// blockRuneIndex is the translation.
	idx := blockRuneIndex(block, p.NodeID, p.Offset)
	if idx < 0 {
		return p
	}
	line := lo.Wraps[len(lo.Wraps)-1]
	for i, wl := range lo.Wraps {
		if idx >= wl.RuneStart && idx <= wl.RuneEnd {
			line = wl
			// An index that ends line i and starts line i+1 — the shared
			// boundary of a mid-word soft wrap — belongs to line i+1, where
			// the caret is painted. A hard break's index ends its line but
			// starts nothing (the next line begins after it), so End stops
			// at that line's end instead of jumping to the paragraph's last
			// line.
			if i+1 < len(lo.Wraps) && idx == wl.RuneEnd && lo.Wraps[i+1].RuneStart == idx {
				line = lo.Wraps[i+1]
			}
			break
		}
	}
	// Map the boundary back through the run structure: it is in the run that
	// holds the line's edge, which need not be the one the caret is in.
	at := positionAtBlockRune(block, toEndBoundary(line, toEnd))
	return clampToLeaf(FindNode(e.Doc, at.NodeID), at)
}

// toEndBoundary returns the paragraph-stream index of the boundary End or
// Home moves to on a visual line: RuneEnd for End (the caret stops just
// before a line's end), RuneStart for Home.
func toEndBoundary(line render.WrapLine, toEnd bool) int {
	if toEnd {
		return line.RuneEnd
	}
	return line.RuneStart
}

// clampToLeaf keeps an offset inside the leaf it names. Line boundaries come
// from the layout cache, which describes the text as of the last Layout: a
// burst of keystrokes between two frames shrinks the text under it, and an
// offset past the end is not a visible error — it is a caret in limbo, where
// the next typed character is silently dropped because InsertText cannot
// resolve it.
func clampToLeaf(leaf Node, p Position) Position {
	if leaf == nil {
		return p
	}
	if n := leaf.RuneCount(); p.Offset > n {
		p.Offset = n
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
	return p
}

// wordBoundary returns the position of the next (forward=true) or
// previous (forward=false) word boundary relative to p. A "word
// boundary" is the transition between a non-whitespace and a
// whitespace rune — the standard Ctrl+ArrowLeft / Ctrl+ArrowRight
// behavior in every text editor.
//
// Stays inside the current leaf while there's more to traverse; falls
// through to the next/previous leaf at the edge. At the very start /
// end of the document, returns p unchanged.
func (e *Editor) wordBoundary(p Position, forward bool) Position {
	if forward {
		return wordBoundaryForward(e.Doc, p)
	}
	return wordBoundaryBackward(e.Doc, p)
}

func wordBoundaryForward(doc Node, p Position) Position {
	leaves := LeavesInOrder(doc)
	// Find current leaf index.
	idx := -1
	for i, l := range leaves {
		if l.NodeID() == p.NodeID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return p
	}
	off := p.Offset
	// Skip leading whitespace, then non-whitespace. Span leaf boundaries
	// when needed so a click at end-of-leaf still advances past the
	// adjacent space and into the next word.
	state := 0 // 0 = skip whitespace, 1 = consume word, 2 = done
	for idx < len(leaves) && state != 2 {
		leaf := leaves[idx]
		runes := []rune(leaf.Text())
		for off < len(runes) {
			r := runes[off]
			isWS := r == ' ' || r == '\t' || r == '\n'
			switch state {
			case 0:
				if !isWS {
					state = 1
				} else {
					off++
				}
			case 1:
				if isWS {
					state = 2
				} else {
					off++
				}
			}
			if state == 2 {
				break
			}
		}
		if state == 2 {
			return Position{NodeID: leaf.NodeID(), Offset: off}
		}
		// Move to next leaf.
		idx++
		off = 0
	}
	// Past the end — clamp to last leaf's end.
	if last := leaves[len(leaves)-1]; last != nil {
		return Position{NodeID: last.NodeID(), Offset: last.RuneCount()}
	}
	return p
}

func wordBoundaryBackward(doc Node, p Position) Position {
	leaves := LeavesInOrder(doc)
	idx := -1
	for i, l := range leaves {
		if l.NodeID() == p.NodeID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return p
	}
	off := p.Offset
	// Backward: skip whitespace to the LEFT, then consume the word to
	// the LEFT, landing on the start of the word.
	state := 0
	for idx >= 0 && state != 2 {
		leaf := leaves[idx]
		runes := []rune(leaf.Text())
		// Clamp off in case caller passed something past the leaf end.
		if off > len(runes) {
			off = len(runes)
		}
		for off > 0 {
			r := runes[off-1]
			isWS := r == ' ' || r == '\t' || r == '\n'
			switch state {
			case 0:
				if !isWS {
					state = 1
				} else {
					off--
				}
			case 1:
				if isWS {
					state = 2
				} else {
					off--
				}
			}
			if state == 2 {
				break
			}
		}
		if state == 2 {
			return Position{NodeID: leaf.NodeID(), Offset: off}
		}
		// Move to previous leaf, parking at its end.
		idx--
		if idx >= 0 {
			off = leaves[idx].RuneCount()
		}
	}
	// Reached doc start. If we'd consumed something, return offset 0
	// of the leftmost leaf.
	if len(leaves) > 0 {
		return Position{NodeID: leaves[0].NodeID(), Offset: 0}
	}
	return p
}

// movePositionVertical maps an Up/Down arrow press to a new caret position.
// dir = -1 for Up, +1 for Down. Preserves visual X column when possible.
func (e *Editor) movePositionVertical(p Position, dir int) Position {
	cur := e.pointForPosition(p)
	curLO, ok := e.layoutCache[p.NodeID]
	if !ok {
		// No layout yet (e.g. headless tests that never called Layout):
		// fall back to document-order nav across blocks, preserving the
		// column offset as best we can.
		return e.verticalByLeafOrder(p, dir)
	}
	if np, moved := e.verticalByVisualLine(p, dir, cur); moved {
		return np
	}
	curY := curLO.Origin.Y
	// Geometric vertical move: find the nearest leaf whose row sits above
	// (dir<0) or below (dir>0) the caret's row, then re-resolve the caret
	// in that row at the current visual column via caretFromPoint. This is
	// structure-agnostic — it works for plain paragraphs, list items at any
	// nesting depth, and across the blank-line gaps between blocks — unlike
	// a top-level sibling-index walk, which can't see leaves inside list
	// items.
	bestY := 0
	haveBest := false
	for _, leaf := range LeavesInOrder(e.Doc) {
		lo, ok := e.layoutCache[leaf.NodeID()]
		if !ok {
			continue
		}
		ly := lo.Origin.Y
		if dir > 0 && ly > curY {
			if !haveBest || ly < bestY {
				bestY, haveBest = ly, true
			}
		} else if dir < 0 && ly < curY {
			if !haveBest || ly > bestY {
				bestY, haveBest = ly, true
			}
		}
	}
	if !haveBest {
		return p
	}
	// caretFromPoint expects a viewport-local point; cur.X is already
	// viewport-local and bestY is a document Y, so subtract the scroll.
	np := e.caretFromPoint(render.Point{X: cur.X, Y: bestY + 1 - e.offsetY})
	if np.IsZero() {
		return p
	}
	return np
}

// verticalByVisualLine steps the caret between the visual lines of the
// paragraph it sits in, so Up/Down move one painted row at a time inside a
// wrapped paragraph. The geometric search in movePositionVertical compares
// leaf origins, but every line of a paragraph shares one origin: from a
// middle line it jumped to the next block, and a lone wrapped paragraph had
// no block below to jump to, so Down did not move at all.
//
// The target line's rune nearest the caret's current X wins — the same
// nearest-rune mapping caretFromPoint uses — so each press keeps the caret's
// column (there is no remembered goal column: every press measures the
// caret's current X) and, because the keymap routes Shift+Arrow through the
// same function, a selection extends by visual line too.
//
// It reports false when the move would leave the paragraph — Up from the
// first line, Down from the last — or when the block is not a paragraph or
// carries no multi-line wrap geometry, so the caller's geometric search
// stays today's behavior everywhere else.
func (e *Editor) verticalByVisualLine(p Position, dir int, cur render.Point) (Position, bool) {
	para, isPara := BlockOf(e.Doc, p.NodeID).(*ParagraphNode)
	if !isPara {
		return p, false
	}
	blockLO, ok := e.layoutCache[para.NodeID()]
	if !ok || len(blockLO.Wraps) <= 1 {
		return p, false
	}
	idx := blockRuneIndex(para, p.NodeID, p.Offset)
	if idx < 0 {
		return p, false
	}
	wraps := blockLO.Wraps
	lineIdx := -1
	for i, line := range wraps {
		if idx >= line.RuneStart && idx <= line.RuneEnd {
			lineIdx = i
			// An index that ends line i and starts line i+1 — the shared
			// boundary of a mid-word soft wrap — belongs to line i+1,
			// where the caret is painted. A hard break's index ends its
			// line but starts nothing (the next line begins after it),
			// so it stays behind.
			if i+1 < len(wraps) && idx == line.RuneEnd && wraps[i+1].RuneStart == idx {
				lineIdx = i + 1
			}
			break
		}
	}
	target := lineIdx + dir
	if lineIdx < 0 || target < 0 || target >= len(wraps) {
		return p, false
	}
	offs := blockLO.RuneOffsets
	if len(offs) == 0 {
		return p, false
	}
	// cur.X is the caret's painted X; offsets space measures X from the
	// block's text start and is cumulative over the whole paragraph. Peel
	// off what line 0's painting adds ahead of the text (the bullet
	// prefix), then rebase on the target line's start so the distance
	// from the caret's column carries over to the line being moved to.
	targetX := cur.X - blockLO.Origin.X
	if lineIdx == 0 {
		targetX -= e.blockBulletPrefixWidth(para, e.blockRenderScale(para))
	}
	tgt := wraps[target]
	if tgt.RuneStart < len(offs) {
		targetX += offs[tgt.RuneStart]
	}
	np := positionAtBlockRune(para, nearestRuneByOffset(offs, tgt.RuneStart, tgt.RuneEnd, targetX))
	if np.IsZero() {
		return p, false
	}
	return snapPosition(e.Doc, np), true
}

// verticalByLeafOrder is the no-layout fallback for movePositionVertical:
// it walks the document's leaves in order to the nearest leaf in a
// different block (up or down per dir) and returns the caret there at the
// same column offset (clamped). Used when the layout cache is empty
// (headless tests); the geometric path is preferred whenever layout has
// run.
func (e *Editor) verticalByLeafOrder(p Position, dir int) Position {
	leaves := LeavesInOrder(e.Doc)
	ci := -1
	for i, l := range leaves {
		if l.NodeID() == p.NodeID {
			ci = i
			break
		}
	}
	if ci < 0 {
		return p
	}
	curBlock := BlockOf(e.Doc, p.NodeID)
	curID := ""
	if curBlock != nil {
		curID = curBlock.NodeID()
	}
	for i := ci + dir; i >= 0 && i < len(leaves); i += dir {
		tb := BlockOf(e.Doc, leaves[i].NodeID())
		if tb == nil || tb.NodeID() == curID {
			continue
		}
		off := p.Offset
		if n := leaves[i].RuneCount(); off > n {
			off = n
		}
		return snapPosition(e.Doc, Position{NodeID: leaves[i].NodeID(), Offset: off})
	}
	return p
}
