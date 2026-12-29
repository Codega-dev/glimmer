package editors

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func (e *Editor) Update() {
	e.refreshAccess()
	// Remote work first: collab ops and control messages posted from
	// subscription goroutines run here, on the UI thread, in post order
	// — the doc is never touched off-thread. Remote edits never touch
	// the undo stack (undo stays per-author); the caret clamps into the
	// new tree since a peer may have deleted beneath it.
	if e.drainRemote() {
		e.clampSelectionToDoc()
		e.refreshAfterMutation()
	}
	// Drain validator results regardless of focus so diagnostics keep
	// updating even when the editor isn't the focused widget.
	for {
		select {
		case msg := <-e.validateResults:
			if msg.Gen == e.validateGen {
				e.Diagnostics = msg.Diagnostics
				e.diagnosticsChanged.Publish(msg.Diagnostics)
				e.Repaint()
			}
			// Stale messages are dropped silently.
		default:
			goto debounce
		}
	}
debounce:
	// Debounce-driven validation: kick the worker once the user has been
	// idle for ~debounceFrames frames since their last mutation.
	if e.framesSinceEdit >= 0 {
		e.framesSinceEdit++
		if e.framesSinceEdit == debounceFrames {
			e.kickValidate()
		}
	}

	e.tickInsertionMarks()

	// Hover popup: the cursor has been parked over a doc position
	// long enough — ask the flavor / LSP for hover docs.
	e.maybeFireHover()

	// Caret blink only progresses while focused.
	if !e.focused {
		return
	}
	e.blinkCounter++
	if e.blinkCounter%30 == 0 {
		e.caretVisible = !e.caretVisible
		e.Repaint()
	}
}

func (e *Editor) Draw(s canvas.Surface) {
	e.refreshAccess()
	st := e.themedStyle()
	gw := e.gutterWidth()
	if e.embedBounds == nil {
		e.embedBounds = map[string]render.Rect{}
	}
	if e.taskMarkerBounds == nil {
		e.taskMarkerBounds = map[string]render.Rect{}
	}
	e.DrawCachedSelf(s, func(layer canvas.Surface) {
		// Where the embeds, task markers and links painted is a product of
		// THIS paint, so it is reset here rather than before DrawCachedSelf.
		// A cached frame skips this callback entirely: clearing outside it
		// dropped every embed's bounds on the first frame served from the
		// cache, and Children() — which reads them — then returned nothing.
		// A fence embed's widget IS its content, so it stopped being drawn
		// and stopped being hit-testable the moment the editor settled.
		for k := range e.embedBounds {
			delete(e.embedBounds, k)
		}
		for k := range e.taskMarkerBounds {
			delete(e.taskMarkerBounds, k)
		}
		e.linkRegions = e.linkRegions[:0]
		render.DrawBackgroundBorder(layer, st, render.Rect{X: 0, Y: 0, W: e.Bounds().W, H: e.Bounds().H})
		ctx := e.renderCtx(e.contentWidth())
		ctx.OnPaintEmbed = func(embed *EmbedNode, rect render.Rect) {
			e.embedBounds[embed.NodeID()] = rect
		}
		ctx.OnPaintTaskMarker = func(itemID string, box render.Rect) {
			e.taskMarkerBounds[itemID] = box
		}
		ctx.OnPaintLinkRun = func(href string, rect render.Rect) {
			e.linkRegions = append(e.linkRegions, linkRegion{rect: rect, href: href})
		}

		// Gutter is painted under doc content so line numbers don't overlap
		// stray text from a too-wide line.
		e.paintGutter(layer)

		// Current-line highlight sits between gutter and doc text so the
		// caret's row reads clearly without occluding line numbers.
		e.paintCurrentLine(layer)

		// Bracket-match cell paints under the doc text so the matched
		// glyph reads naturally on top of the highlight tint.
		e.paintBracketMatch(layer)

		// Find-bar matches sit under the doc text for the same reason —
		// the match band is a background tint, not a glyph overlay. The
		// currently-selected match additionally gets the selection band
		// (also painted below text), so the active match reads as the
		// selection on top of the find-match tint.
		e.paintFindMatches(layer)

		// Host mark highlights (comment threads, …) layer with the find
		// matches, under the selection for the same reason.
		e.paintMarkHighlights(layer)

		// Selection highlight is painted BEFORE the doc text so the
		// translucent selection band tints only the background — the
		// glyph color stays exactly what it would render with no
		// selection active. Painting selection on top of text would
		// blend the selection's Primary tint into every selected
		// character, which reads as "the font color changed" even
		// though only the background is meant to be tinted.
		e.paintSelection(layer)

		if e.shouldDrawPlaceholder() {
			e.paintPlaceholder(layer, st)
		} else {
			// Doc.Paint takes coordinates relative to the bounds — the cache
			// image is already translated by drawCachedSelf. OffsetY moves
			// the origin up so scrolled-out lines render above the
			// viewport (and get clipped by the cache image).
			e.Doc.Paint(layer, render.Point{X: st.Padding.Left + gw, Y: st.Padding.Top - e.offsetY}, ctx)
		}

		// Diagnostic underlines overlay everything text-related.
		e.paintDiagnostics(layer)

		// Remote cursors render under the local caret so the user's own
		// position stays visually dominant on top.
		e.paintRemoteAwareness(layer)

		if e.effectiveEditable() && (e.dropping || e.focused && e.caretVisible) {
			e.paintCaret(layer, ctx)
		}
		e.paintInsertionMarks(layer)

		// Edit-mode selected-embed outline. Single 1px ring around the
		// embed's painted bounds — chrome-light analog of CanvasNode's
		// selection ring. Present mode never paints this since selection
		// is an edit-mode concept.
		if e.effectiveEditable() && e.selectedEmbedID != "" {
			if rect, ok := e.embedBounds[e.selectedEmbedID]; ok {
				e.paintEmbedSelection(layer, rect)
			}
		}

		// Completion popup overlays everything text-related.
		e.paintCompletion(layer)

		// Hover popup: drawn above completion so a hover doesn't get
		// painted under an open suggestion list.
		e.paintHoverPopup(layer)

		// Scrollbar pinned to the right edge — painted above text and
		// overlays...
		e.paintScrollbar(layer)

		// ...but the find bar sits above even the scrollbar.
		e.paintFindBar(layer)
	})
	// Embed widgets are positioned in DOCUMENT space, which scrolls: an embed
	// above or below the visible range has bounds outside the editor entirely.
	// Drawing them straight onto s let a scrolled-away embed paint over whatever
	// sits beside the editor. Clipping to our own bounds also culls the ones
	// fully out of view, so a long document with many embeds costs only the
	// visible ones.
	core.DrawChildrenClipped(s, e.Bounds(), e.Children())
}

func (e *Editor) shouldDrawPlaceholder() bool {
	if e.focused {
		return false
	}
	if e.Placeholder == "" {
		return false
	}
	// Empty if every leaf is empty.
	for _, leaf := range LeavesInOrder(e.Doc) {
		if leaf.Text() != "" {
			return false
		}
	}
	return true
}

func (e *Editor) paintPlaceholder(layer canvas.Surface, st *render.Style) {
	col := theme.Active().Editor.Placeholder
	render.DrawBasicText(layer, e.Placeholder, st.Padding.Left+e.gutterWidth(), st.Padding.Top+render.BasicTextBaseline, col)
}

func (e *Editor) paintCaret(layer canvas.Surface, ctx *RenderCtx) {
	pt := e.pointForPosition(e.Selection.Focus)
	col := theme.Active().Editor.Caret
	if ctx.TextColor != nil {
		if rgba, ok := colorAsRGBA(ctx.TextColor); ok {
			col = rgba
		}
	}
	// Caret height must match the line's scaled font, not the body-text
	// height — otherwise the caret reads as a short stub on H1/H2 lines
	// and the user sees it as "off". Query the block at the caret for the
	// scale, and the flavor's metrics for the matching face line height.
	// pt.Y is already the glyph band top (naturalPointForPosition routes
	// through lineTextTop, the same split Paint uses), so the caret sits
	// on the glyphs inside the spaced pitch rather than at the pitch top.
	fillRect(layer, float64(pt.X), float64(pt.Y), 1, float64(e.caretHeight(e.Selection.Focus)), col)
}

// caretHeight is the height of a caret at p.
func (e *Editor) caretHeight(p Position) int {
	block := BlockOf(e.Doc, p.NodeID)
	if block == nil {
		return render.BasicTextHeight
	}
	return paragraphUnspacedHeight(e.blockRenderScale(block), metricsFor(e.Flavor))
}

// paintEmbedSelection draws a 1px Primary ring around rect (in
// bounds-local coords) to mark the selected embed in edit mode. Four
// edge rects rather than a stroked outline — cheap and consistent with
// the rest of the editor's paint helpers.
func (e *Editor) paintEmbedSelection(layer canvas.Surface, rect render.Rect) {
	col := theme.Active().Tokens.Primary
	x := float64(rect.X)
	y := float64(rect.Y)
	w := float64(rect.W)
	h := float64(rect.H)
	fillRect(layer, x, y, w, 1, col)     // top
	fillRect(layer, x, y+h-1, w, 1, col) // bottom
	fillRect(layer, x, y, 1, h, col)     // left
	fillRect(layer, x+w-1, y, 1, h, col) // right
}

// blockRuneCount returns the total rune count of a block's leaf children
// — the paragraph-stream length, matching len(RuneOffsets)-1.
func blockRuneCount(block Node) int {
	n := 0
	for _, ch := range block.Children() {
		if ch.IsLeaf() {
			n += ch.RuneCount()
		}
	}
	return n
}

// runeXOnLine returns the natural (document-space) X of paragraph rune
// index idx on wrap line i of a block. It indexes the block's
// RuneOffsets — populated for every paragraph and tab-aware in both
// modes — so selection bands align with the painted glyphs.
func runeXOnLine(blockLO nodeLayout, bulletW, i int, line render.WrapLine, idx int) int {
	base := blockLO.Origin.X
	if i == 0 {
		base += bulletW
	}
	offs := blockLO.RuneOffsets
	if len(offs) == 0 {
		return base
	}
	o := offs[len(offs)-1]
	if idx >= 0 && idx < len(offs) {
		o = offs[idx]
	}
	ls := 0
	if line.RuneStart >= 0 && line.RuneStart < len(offs) {
		ls = offs[line.RuneStart]
	}
	return base + o - ls
}

// paintSelection draws the translucent highlight behind the selection.
// Walks every block from the selection's start block to its end block,
// and every wrap line within each, painting one band per line. Band
// geometry is read from each block's RuneOffsets so it tracks the
// painted glyphs in both monospace and proportional flavors.
func (e *Editor) paintSelection(layer canvas.Surface) {
	if e.Selection.IsCollapsed() {
		return
	}
	start := e.Selection.Start(e.Doc)
	end := e.Selection.End(e.Doc)
	if start.IsZero() || end.IsZero() {
		return
	}
	col := theme.Active().Editor.Selection
	startBlock := BlockOf(e.Doc, start.NodeID)
	endBlock := BlockOf(e.Doc, end.NodeID)
	if startBlock == nil || endBlock == nil {
		return
	}
	m := metricsFor(e.Flavor)
	inSelection := false
	for _, block := range e.Doc.Children() {
		if block == startBlock {
			inSelection = true
		}
		if !inSelection {
			continue
		}
		blo, ok := e.layoutCache[block.NodeID()]
		if !ok {
			if block == endBlock {
				return
			}
			continue
		}
		scale := e.blockRenderScale(block)
		bulletW := e.blockBulletPrefixWidth(block, scale)
		lineH := m.lineHeight(scale)
		rc := blockRuneCount(block)
		// Selection sub-range within this block, in paragraph-rune space.
		selStart := 0
		if block == startBlock {
			if i := blockRuneIndex(block, start.NodeID, start.Offset); i >= 0 {
				selStart = i
			}
		}
		selEnd := rc
		if block == endBlock {
			if i := blockRuneIndex(block, end.NodeID, end.Offset); i >= 0 {
				selEnd = i
			}
		}
		wraps := blo.Wraps
		if len(wraps) == 0 {
			wraps = []render.WrapLine{{RuneStart: 0, RuneEnd: rc}}
		}
		// Per-line heights the way ParagraphNode.Paint paints them
		// (paragraphLineHeights at the paragraph pitch); non-paragraph
		// blocks keep the single lineH. Consecutive selection bands then
		// tile without gaps, covering the whole line pitch — which always
		// contains the centred glyph band at lineTextTop.
		heights := make([]int, len(wraps))
		for i := range heights {
			heights[i] = lineH
		}
		if para, ok := block.(*ParagraphNode); ok {
			heights = paragraphLineHeights(wraps, para.paragraphSpans(), scale, m, para.lineSpacingFactor())
		}
		unspaced := paragraphUnspacedHeight(scale, m)
		lineTop := blo.Origin.Y
		eolPad := m.runWidth(" ", scale)
		for i, line := range wraps {
			a := selStart
			if a < line.RuneStart {
				a = line.RuneStart
			}
			b := selEnd
			if b > line.RuneEnd {
				b = line.RuneEnd
			}
			if b < a {
				lineTop += heights[i]
				continue // line entirely outside the selection
			}
			x0 := runeXOnLine(blo, bulletW, i, line, a)
			x1 := runeXOnLine(blo, bulletW, i, line, b)
			// Extend past EOL when the selection continues onto a later
			// line / block so the wrap reads as one continuous highlight.
			if b == line.RuneEnd && (i < len(wraps)-1 || block != endBlock) {
				x1 += eolPad
			}
			if x1 <= x0 {
				lineTop += heights[i]
				continue
			}
			// The glyph band sits at lineTextTop inside the pitch; the
			// band covers the pitch so it always contains that glyph band.
			_ = lineTextTop(heights, unspaced, i)
			y := lineTop - e.offsetY
			fillRect(layer, float64(x0), float64(y),
				float64(x1-x0), float64(heights[i]), col)
			lineTop += heights[i]
		}
		if block == endBlock {
			return
		}
	}
}

// diagnosticSeg is one underline segment in bounds-local coordinates: the
// horizontal run [x0, x1) painted on row y.
type diagnosticSeg struct {
	x0, x1, y int
}

// paintDiagnostics overlays a per-severity squiggle / dotted underline for
// every diagnostic whose range falls inside a known leaf. Intra-leaf only;
// cross-leaf ranges need rich-text + soft-wrap.
//
// A read-only editor paints nothing: a lint mark is an edit affordance on
// content the reader cannot fix. Diagnostics stays computed and readable
// by code either way.
//
// The underline geometry mirrors paintSelection: x comes from the block's
// RuneOffsets, y from the wrap line's position and the line's scaled
// baseline, one segment per wrapped line the range covers — so the mark
// sits under the painted glyphs in proportional faces and follows soft
// wraps instead of collapsing onto the paragraph's first line.
func (e *Editor) paintDiagnostics(layer canvas.Surface) {
	if !e.effectiveEditable() {
		return
	}
	for _, d := range e.Diagnostics {
		if !d.InBody() || d.Range.Anchor.NodeID != d.Range.Focus.NodeID {
			continue
		}
		leaf := FindNode(e.Doc, d.Range.Anchor.NodeID)
		if leaf == nil {
			continue
		}
		a, b := d.Range.Anchor.Offset, d.Range.Focus.Offset
		if a > b {
			a, b = b, a
		}
		runes := []rune(leaf.Text())
		if a < 0 {
			a = 0
		}
		if b > len(runes) {
			b = len(runes)
		}
		if a > len(runes) {
			a = len(runes)
		}
		if a > b {
			a = b
		}
		if a == b {
			continue
		}
		col := diagnosticColor(d.Severity)
		for _, seg := range e.diagnosticSegments(leaf, a, b) {
			switch d.Severity {
			case SeverityError, SeverityWarning:
				render.DrawSquiggle(layer, seg.x0, seg.y, seg.x1, col)
			default:
				render.DrawDottedUnderline(layer, seg.x0, seg.y, seg.x1, col)
			}
		}
	}
}

// diagnosticSegments maps a leaf-local rune range [a, b) to one underline
// segment per wrap line the range covers.
//
// Paragraph blocks carry the geometry paint and selection share: Wraps for
// the line breaks, RuneOffsets for each rune's X, and the pitch heights and
// glyph band from paragraphLineGeometry — the underline sits one pixel
// below the line's scaled baseline. Blocks without rune offsets (code
// blocks) keep the leaf's own layout origin and the basic text metrics.
func (e *Editor) diagnosticSegments(leaf Node, a, b int) []diagnosticSeg {
	block := BlockOf(e.Doc, leaf.NodeID())
	if block == nil || block == e.Doc {
		return nil
	}
	m := metricsFor(e.Flavor)
	if blo, ok := e.layoutCache[block.NodeID()]; ok && len(blo.RuneOffsets) > 0 {
		base := blockRuneIndex(block, leaf.NodeID(), 0)
		if base < 0 {
			return nil
		}
		sa, sb := base+a, base+b
		wraps := blo.Wraps
		if len(wraps) == 0 {
			wraps = []render.WrapLine{{RuneStart: 0, RuneEnd: blockRuneCount(block)}}
		}
		scale := e.blockRenderScale(block)
		heights, unspaced := e.paragraphLineGeometry(block, scale, wraps)
		bulletW := e.blockBulletPrefixWidth(block, scale)
		// One pixel below the glyph baseline for readability; the glyph
		// band's position inside the pitch is lineTextTop's, the same
		// split paint and the caret model read.
		under := m.baseline(scale) + 1
		var segs []diagnosticSeg
		for i, line := range wraps {
			if i >= len(heights) {
				break
			}
			lo := sa
			if lo < line.RuneStart {
				lo = line.RuneStart
			}
			hi := sb
			if hi > line.RuneEnd {
				hi = line.RuneEnd
			}
			if hi <= lo {
				continue // line entirely outside the range
			}
			x0 := runeXOnLine(blo, bulletW, i, line, lo)
			x1 := runeXOnLine(blo, bulletW, i, line, hi)
			if x1 <= x0 {
				continue
			}
			y := blo.Origin.Y - e.offsetY + lineTextTop(heights, unspaced, i) + under
			segs = append(segs, diagnosticSeg{x0: x0, x1: x1, y: y})
		}
		return segs
	}
	lo, ok := e.layoutCache[leaf.NodeID()]
	if !ok {
		return nil
	}
	runes := []rune(leaf.Text())
	if a > len(runes) {
		a = len(runes)
	}
	if b > len(runes) {
		b = len(runes)
	}
	startX := lo.Origin.X + render.MeasureTextWidth(string(runes[:a]))
	endX := lo.Origin.X + render.MeasureTextWidth(string(runes[:b]))
	y := lo.Origin.Y - e.offsetY + render.BasicTextHeight - 1
	return []diagnosticSeg{{x0: startX, x1: endX, y: y}}
}

// paintRemoteAwareness draws each remote user's selection highlight,
// caret stripe, and username pill. Awareness whose NodeIDs aren't in
// layoutCache is silently skipped — typically the case for in-flight
// ops where the targeted node hasn't been created locally yet.
func (e *Editor) paintRemoteAwareness(layer canvas.Surface) {
	if e.Awareness == nil {
		return
	}
	for _, a := range e.Awareness.Remote() {
		focus := a.Selection.Focus
		if focus.IsZero() {
			continue
		}
		if _, ok := e.layoutCache[focus.NodeID]; !ok {
			continue
		}
		// Selection band (intra-leaf only).
		if !a.Selection.IsCollapsed() && a.Selection.Anchor.NodeID == a.Selection.Focus.NodeID {
			leaf := FindNode(e.Doc, a.Selection.Anchor.NodeID)
			if lo, ok := e.layoutCache[a.Selection.Anchor.NodeID]; ok && leaf != nil {
				ax, bx := a.Selection.Anchor.Offset, a.Selection.Focus.Offset
				if ax > bx {
					ax, bx = bx, ax
				}
				runes := []rune(leaf.Text())
				if ax < 0 {
					ax = 0
				}
				if bx > len(runes) {
					bx = len(runes)
				}
				startX := lo.Origin.X + render.MeasureTextWidth(string(runes[:ax]))
				endX := lo.Origin.X + render.MeasureTextWidth(string(runes[:bx]))
				bandCol := render.WithOpacity(a.Color, render.SelectionWashOpacity)
				fillRect(layer, float64(startX), float64(lo.Origin.Y-e.offsetY),
					float64(endX-startX), float64(render.BasicTextHeight), bandCol)
			}
		}
		// Remote caret stripe + username pill.
		pt := e.pointForPosition(focus)
		fillRect(layer, float64(pt.X), float64(pt.Y),
			1.5, float64(render.BasicTextHeight), a.Color)
		if a.Username != "" {
			label := a.Username
			if len(label) > 12 {
				label = label[:12]
			}
			attr := chromeTextAttr()
			lineH, ascent := chromeTextMetrics()
			pillW := render.MeasureRichText(label, attr) + 6
			pillX := pt.X
			pillY := pt.Y - lineH - 1
			if pillY < 0 {
				pillY = pt.Y + lineH + 1
			}
			es := theme.Active().Editor
			pillBG := es.RemoteUsernameBG
			if pillBG.A == 0 {
				pillBG = a.Color
			}
			fillRect(layer, float64(pillX), float64(pillY),
				float64(pillW), float64(lineH+1), pillBG)
			fg := es.RemoteUsernameFG
			if fg.A == 0 {
				fg = theme.Active().Tokens.OnSurface
			}
			render.DrawRichStyledText(layer, label, pillX+3, pillY+ascent, fg, attr)
		}
	}
}

// diagnosticColor returns the theme color for a severity. Falls back to
// semantic Tokens (Error / Warning / Tertiary / OnSurfaceVariant) when
// EditorStyles has not been populated.
func diagnosticColor(s Severity) color.RGBA {
	es := theme.Active().Editor
	tk := theme.Active().Tokens
	var zero color.RGBA
	switch s {
	case SeverityError:
		if es.DiagError != zero {
			return es.DiagError
		}
		return tk.Error
	case SeverityWarning:
		if es.DiagWarning != zero {
			return es.DiagWarning
		}
		return tk.Warning
	case SeverityInfo:
		if es.DiagInfo != zero {
			return es.DiagInfo
		}
		return tk.Info
	default: // SeverityHint
		if es.DiagHint != zero {
			return es.DiagHint
		}
		return tk.OnSurfaceVariant
	}
}

func colorAsRGBA(c color.Color) (color.RGBA, bool) {
	if rgba, ok := c.(color.RGBA); ok {
		return rgba, true
	}
	r, g, b, a := c.RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}, true
}
