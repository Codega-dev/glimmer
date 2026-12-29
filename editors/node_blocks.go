package editors

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// CodeBlockNode is a fenced/indented code block: preformatted, monospace
// text rendered on a rounded surface, with an optional info string
// (language tag — "go", "math", "sql", …; note "graph"/"mermaid" no
// longer land here in-process — they parse to graph fence embeds). The
// code text — including its internal newlines — lives in a single child TextRunNode so the
// caret model, selection, and editing ops reach it through the normal
// leaf traversal (LeavesInOrder) with no code-block-specific machinery.
//
// **invariant:** a CodeBlockNode has exactly one child, a TextRunNode
// holding the literal code (newlines included); the info string is the
// canonical durable state, stored in Attrs()["info"].
type CodeBlockNode struct {
	BaseNode
}

// NewCodeBlockNode builds a code block holding code (which may contain
// '\n') with the given info string (language tag; "" for a bare fence).
func NewCodeBlockNode(code, info string) *CodeBlockNode {
	n := &CodeBlockNode{BaseNode: newBaseNode(true, false)}
	if info != "" {
		n.SetAttr("info", info)
	}
	n.AppendChild(NewTextRunNode(code))
	return n
}

func (n *CodeBlockNode) Type() string { return "code_block" }

// Info returns the code block's language/info string ("" when bare).
func (n *CodeBlockNode) Info() string {
	s, _ := n.Attr("info").(string)
	return s
}

// CodeText returns the literal code (the sole child run's text).
func (n *CodeBlockNode) CodeText() string {
	if len(n.kids) == 0 {
		return ""
	}
	return n.kids[0].Text()
}

// chrome returns the code block's decoration — the reusable ContainerChrome
// that paints its surface, header band, and border. The node keeps ownership of
// the code text (measured / painted per line below); the chrome owns everything
// around it.
func (n *CodeBlockNode) chrome() codeBlockChrome { return codeBlockChrome{lang: n.Info()} }

func (n *CodeBlockNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	ins := n.chrome().Inset()
	lineH, _, attr := codeBlockLine(metricsFor(flavorOf(ctx)))
	lines := strings.Split(n.CodeText(), "\n")
	width := 0
	for _, l := range lines {
		if w := render.MeasureRichText(l, attr); w > width {
			width = w
		}
	}
	h := len(lines) * lineH
	if h == 0 {
		h = lineH
	}
	return render.Size{W: width + ins.Left + ins.Right, H: h + ins.Top + ins.Bottom}
}

// flavorOf is ctx's flavor, nil for a nil ctx.
func flavorOf(ctx *RenderCtx) Flavor {
	if ctx == nil {
		return nil
	}
	return ctx.Flavor
}

func (n *CodeBlockNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	textCol := codeTextColor()
	sz := n.Measure(render.Constraints{}, ctx)
	block := render.Rect{X: origin.X, Y: origin.Y, W: sz.W, H: sz.H}
	// Surface + header + border come from the shared chrome (see codeBlockChrome).
	ch := n.chrome()
	ch.Paint(layer, block)

	ins := ch.Inset()
	lineH, baseline, attr := codeBlockLine(metricsFor(flavorOf(ctx)))
	x := origin.X + ins.Left
	y := origin.Y + ins.Top
	// Syntax highlighting: when the block's leaf carries spans (set by
	// highlightCodeBlocks for a known fence language, e.g. ```go), color each
	// line's runs by kind; otherwise paint the whole line in the base text
	// colour. runeOff tracks each line's start in the full code text so the
	// block-global spans map onto the line.
	spans := n.highlightSpans()
	runeOff := 0
	changes, _ := n.Attr(codeChangesAttr).([]string)
	for i, l := range strings.Split(n.CodeText(), "\n") {
		if i < len(changes) && changes[i] != "" {
			paintChangeWash(layer, render.Rect{X: block.X, Y: y, W: block.W, H: lineH}, changes[i])
		}
		if len(spans) > 0 {
			drawCodeLine(layer, l, runeOff, spans, x, y+baseline, textCol, attr)
		} else {
			render.DrawRichStyledText(layer, l, x, y+baseline, textCol, attr)
		}
		runeOff += len([]rune(l)) + 1 // +1 for the '\n' that Split removed
		y += lineH
	}
}

// highlightSpans returns the syntax-highlight spans stored on the code block's
// leaf (rune-indexed over CodeText), or nil when the block isn't highlighted.
func (n *CodeBlockNode) highlightSpans() []HighlightSpan {
	kids := n.Children()
	if len(kids) == 0 {
		return nil
	}
	sp, _ := kids[0].Attr("spans").([]HighlightSpan)
	return sp
}

func (n *CodeBlockNode) Clone() Node {
	out := &CodeBlockNode{BaseNode: n.cloneBase()}
	out.kids = cloneChildren(n.kids)
	return out
}

func (n *CodeBlockNode) CloneFresh() Node {
	out := &CodeBlockNode{BaseNode: n.cloneBaseFresh()}
	out.kids = cloneChildrenFresh(n.kids)
	return out
}

// ListNode is a list group: an ordered or bullet list whose children are
// ListItemNodes. It owns marker rendering, ordered numbering (Start +
// item index), and the per-level indent — the item itself is a plain
// block container. An ordered list is marked 1, A, i by the number of ordered
// lists around it, on screen and on paper; the source keeps plain numbers. Nested lists arise when a ListItemNode's children
// include another ListNode; the indent compounds naturally because each
// level paints its children offset by one indent step.
//
// **invariant:** every child is a *ListItemNode; the durable list kind
// (Attrs()["ordered"] bool), starting number (Attrs()["start"] int,
// default 1), and tight/loose flag (Attrs()["tight"] bool) live in
// Attrs() so ops/undo/collab round-trip them.
type ListNode struct {
	BaseNode
}

// NewListNode builds an empty list group. ordered selects numbered vs
// bullet; Start defaults to 1 and Tight to true (set via SetAttr to
// override).
func NewListNode(ordered bool) *ListNode {
	n := &ListNode{BaseNode: newBaseNode(true, false)}
	n.SetAttr("ordered", ordered)
	n.SetAttr("start", 1)
	n.SetAttr("tight", true)
	return n
}

func (n *ListNode) Type() string { return "list" }

// Ordered reports whether the list renders numbered markers.
func (n *ListNode) Ordered() bool { v, _ := n.Attr("ordered").(bool); return v }

// Start is the first ordered-marker number (default 1).
func (n *ListNode) Start() int {
	if v, ok := n.Attr("start").(int); ok {
		return v
	}
	return 1
}

// Tight reports whether items stack with minimal spacing (vs loose,
// which adds paragraph-style air between items).
func (n *ListNode) Tight() bool { v, _ := n.Attr("tight").(bool); return v }

// itemGap returns the vertical space inserted between adjacent items.
func (n *ListNode) itemGap(ctx *RenderCtx) int {
	var fl Flavor
	if ctx != nil {
		fl = ctx.Flavor
	}
	bsp := themedBlockSpacing(fl)
	if n.Tight() {
		return bsp.ListItemSpacing
	}
	return bsp.ParagraphMarginBottom
}

func (n *ListNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	indent := n.gutter(ctx)
	childMaxW := c.MaxW - indent
	if childMaxW < 1 {
		childMaxW = 1
	}
	childCtx := n.itemsCtx(ctx, childMaxW)
	gap := n.itemGap(ctx)
	width, height := 0, 0
	for i, ch := range n.kids {
		if i > 0 {
			height += gap
		}
		sz := ch.Measure(render.Constraints{MaxW: childMaxW}, childCtx)
		if sz.W > width {
			width = sz.W
		}
		height += sz.H
	}
	return render.Size{W: width + indent, H: height}
}

func (n *ListNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	indent := n.gutter(ctx)
	childMaxW := ctx.MaxW - indent
	if childMaxW < 1 {
		childMaxW = 1
	}
	childCtx := n.itemsCtx(ctx, childMaxW)
	// A list's items own their own task state, so a completed-task flag from an
	// enclosing item must not bleed into this list's (possibly unchecked) items;
	// clear it and let each checked item below re-set it for its own subtree.
	childCtx.inCompletedTask = false
	gap := n.itemGap(ctx)
	m := metricsFor(ctx.Flavor)
	col := ctxTheme(ctx).Tokens.OnSurface
	markerScale := m.docScale()

	y := origin.Y
	for i, ch := range n.kids {
		if i > 0 {
			y += gap
		}
		sz := ch.Measure(render.Constraints{MaxW: childMaxW}, childCtx)
		// Marker in the reserved gutter, aligned to the item's first line.
		// The first text line's glyphs sit half the leading below the item
		// top (lineTextTop, the same split ParagraphNode.Paint uses), so
		// the marker shifts by the same amount to stay on the glyphs.
		shift := firstLineTextShift(ch, childCtx, m)
		if continued, _ := ch.Attr(continuedAttr).(bool); continued {
			// The rest of an item whose marker is on the sheet before.
		} else if li, ok := ch.(*ListItemNode); ok && li.Task() != "" {
			// Task item: a real Material 3 checkbox indicator drawn with vector
			// primitives, vertically centred on the first line. Not a font
			// glyph — the bundled faces don't carry U+2610/U+2611.
			size := checkboxBoxPx()
			boxY := y + shift + (m.lineHeight(markerScale)-size)/2
			box := render.Rect{X: origin.X + 2, Y: boxY, W: size, H: size}
			paintCheckboxIndicator(layer, box, li.Task() == "checked")
			if ctx.OnPaintTaskMarker != nil {
				ctx.OnPaintTaskMarker(li.NodeID(), box)
			}
		} else if marker := n.markerAt(i, ctx.listDepthOf()); marker != "" {
			attr := n.markerAttr(ctx)
			render.DrawRichStyledText(layer, marker,
				origin.X, y+shift+m.baseline(markerScale), col, attr)
		}
		// A checked GFM task item flags its child paragraph to paint struck +
		// dimmed (the completed-task treatment), when the flavor opts in. The
		// flag rides a per-descent ctx copy so it never leaks to sibling items.
		itemCtx := childCtx
		if li, ok := ch.(*ListItemNode); ok && childCtx.StrikeCompletedTasks && li.Task() == "checked" {
			c := *childCtx
			c.inCompletedTask = true
			itemCtx = &c
		}
		ch.Paint(layer, render.Point{X: origin.X + indent, Y: y}, itemCtx)
		y += sz.H
	}
}

// firstLineTextShift returns the half-leading offset of the first text line
// inside item (0 when the item's first block is not a spaced paragraph).
// List markers and task checkboxes align to the first line's glyphs, so
// they add this shift — the same lineTextTop(..., 0) ParagraphNode.Paint
// draws that line's glyphs at — rather than sitting at the pitch top.
func firstLineTextShift(item Node, ctx *RenderCtx, m textMetrics) int {
	var para *ParagraphNode
	if p, ok := item.(*ParagraphNode); ok {
		para = p
	} else if li, ok := item.(*ListItemNode); ok {
		for _, ch := range li.Children() {
			if p, ok := ch.(*ParagraphNode); ok {
				para = p
				break
			}
			// A container first child (blockquote, callout) still stacks
			// its own paragraphs from its top, so the item's first glyph
			// line is the container's first paragraph's first line.
			if c, ok := ch.(*ContainerNode); ok {
				for _, gch := range c.Children() {
					if p, ok := gch.(*ParagraphNode); ok {
						para = p
						break
					}
				}
				if para != nil {
					break
				}
			}
		}
	}
	if para == nil {
		return 0
	}
	scale := para.paragraphHeaderScale() * m.docScale()
	wraps := para.wrappedLines(ctx)
	if len(wraps) == 0 {
		return 0
	}
	unspaced := paragraphUnspacedHeight(scale, m)
	heights := paragraphLineHeights(wraps, para.paragraphSpans(), scale, m, para.lineSpacingFactor())
	return lineTextTop(heights, unspaced, 0)
}

// markerFor returns the text marker for item i: ordered lists count from
// Start, bullets show "•". Task items are not handled here — their checkbox
// indicator is painted directly (see ListNode.Paint), not rendered as a glyph.
func (n *ListNode) markerFor(i int, item Node) string { return n.markerAt(i, 0) }

// markerAt is markerFor for a list inside depth ordered lists.
func (n *ListNode) markerAt(i, depth int) string {
	if n.Ordered() {
		return orderedMarker(n.Start()+i, depth)
	}
	return "•" // •
}

// orderedMarker is the text of an ordered item numbered num inside depth
// ordered lists: "1." for none, "A." for one, "i." for two, then the cycle
// starts again. The source keeps writing plain numbers.
func orderedMarker(num, depth int) string {
	switch depth % 3 {
	case 1:
		if num > 0 {
			return alphaNumeral(num) + "."
		}
	case 2:
		if num > 0 && num < 4000 {
			return romanNumeral(num) + "."
		}
	}
	return fmt.Sprintf("%d.", num)
}

// alphaNumeral writes num >= 1 as A..Z, then AA, AB, and so on.
func alphaNumeral(num int) string {
	var out []byte
	for ; num > 0; num = (num - 1) / 26 {
		out = append([]byte{byte('A' + (num-1)%26)}, out...)
	}
	return string(out)
}

// romanNumeral writes 1 <= num < 4000 as lower-case roman digits.
func romanNumeral(num int) string {
	vals := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"m", "cm", "d", "cd", "c", "xc", "l", "xl", "x", "ix", "v", "iv", "i"}
	var b strings.Builder
	for i, v := range vals {
		for ; num >= v; num -= v {
			b.WriteString(syms[i])
		}
	}
	return b.String()
}

// listDepthOf is the number of ordered lists around the node being drawn.
func (c *RenderCtx) listDepthOf() int {
	if c == nil {
		return 0
	}
	return c.listDepth
}

// markerAttr is the text attribute a list marker is drawn and measured with: the
// size of the item's text, whose baseline it shares.
func (n *ListNode) markerAttr(ctx *RenderCtx) render.TextAttr {
	var fl Flavor
	if ctx != nil {
		fl = ctx.Flavor
	}
	m := metricsFor(fl)
	return render.TextAttr{EmPx: render.BaseEm() * m.docScale(), Proportional: m.proportional}
}

// gutter is the width the list reserves left of its items: the theme's list
// indent, widened when the widest marker of this list needs more.
func (n *ListNode) gutter(ctx *RenderCtx) int {
	indent := themedListIndent()
	if !n.Ordered() {
		return indent
	}
	attr := n.markerAttr(ctx)
	depth := ctx.listDepthOf()
	widest := 0
	for i := range n.kids {
		widest = max(widest, render.MeasureRichText(orderedMarker(n.Start()+i, depth), attr))
	}
	return max(indent, widest+indent/4)
}

// itemsCtx is the context the list's items draw in, maxW wide: one ordered
// list deeper when this list is ordered.
func (n *ListNode) itemsCtx(ctx *RenderCtx, maxW int) *RenderCtx {
	c := withMaxW(ctx, maxW)
	if c != nil && n.Ordered() {
		c.listDepth++
	}
	return c
}

func (n *ListNode) Clone() Node {
	out := &ListNode{BaseNode: n.cloneBase()}
	out.kids = cloneChildren(n.kids)
	return out
}

func (n *ListNode) CloneFresh() Node {
	out := &ListNode{BaseNode: n.cloneBaseFresh()}
	out.kids = cloneChildrenFresh(n.kids)
	return out
}

// ListItemNode is one item of a ListNode. Its children are block nodes —
// usually a single ParagraphNode, but a loose item may hold several
// blocks, and a nested list is just a child ListNode. The marker is
// owned and painted by the parent ListNode, so an item only lays its
// block children out vertically (like a chrome-less ContainerNode).
//
// **invariant:** every child is a block node; the GFM task-checkbox
// state, when present, lives in Attrs()["task"] as "checked" /
// "unchecked" (absent for a non-task item).
type ListItemNode struct {
	BaseNode
}

// NewListItemNode builds an empty list item.
func NewListItemNode() *ListItemNode {
	return &ListItemNode{BaseNode: newBaseNode(true, false)}
}

func (n *ListItemNode) Type() string { return "list_item" }

// Task returns the GFM task-checkbox state ("checked" / "unchecked"), or
// "" for a plain (non-task) item.
func (n *ListItemNode) Task() string { s, _ := n.Attr("task").(string); return s }

func (n *ListItemNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	if sz, ok := ctx.itemSizeAt(n, c.MaxW); ok {
		return sz
	}
	childCtx := withMaxW(ctx, c.MaxW)
	width, height := 0, 0
	for i, ch := range n.kids {
		sz := ch.Measure(render.Constraints{MaxW: c.MaxW}, childCtx)
		if sz.W > width {
			width = sz.W
		}
		height += printGap(n.kids, i, ctx) + sz.H
	}
	ctx.keepItemSize(n, c.MaxW, render.Size{W: width, H: height})
	return render.Size{W: width, H: height}
}

func (n *ListItemNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	childCtx := withMaxW(ctx, ctx.MaxW)
	y := origin.Y
	for i, ch := range n.kids {
		y += printGap(n.kids, i, ctx)
		sz := ch.Measure(render.Constraints{MaxW: ctx.MaxW}, childCtx)
		ch.Paint(layer, render.Point{X: origin.X, Y: y}, childCtx)
		y += sz.H
	}
}

func (n *ListItemNode) Clone() Node {
	out := &ListItemNode{BaseNode: n.cloneBase()}
	out.kids = cloneChildren(n.kids)
	return out
}

func (n *ListItemNode) CloneFresh() Node {
	out := &ListItemNode{BaseNode: n.cloneBaseFresh()}
	out.kids = cloneChildrenFresh(n.kids)
	return out
}

// ThematicBreakNode is a horizontal rule (markdown `---` / `***` /
// `___`). It holds no text — it's an atomic block the caret skips over,
// like an `<hr>`. Painted as a thin full-width rule in the outline
// colour.
//
// **invariant:** a ThematicBreakNode has no children and no text; it is
// always a block node.
type ThematicBreakNode struct {
	BaseNode
}

// NewThematicBreakNode builds a horizontal-rule block.
func NewThematicBreakNode() *ThematicBreakNode {
	return &ThematicBreakNode{BaseNode: newBaseNode(true, false)}
}

func (n *ThematicBreakNode) Type() string { return "thematic_break" }

func (n *ThematicBreakNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	w := c.MaxW
	if w < 1 {
		w = 1
	}
	return render.Size{W: w, H: render.MainLineHeightAtScale(1.0)}
}

func (n *ThematicBreakNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	col := ctxTheme(ctx).Tokens.OutlineVariant
	w := ctx.MaxW
	if w < 1 {
		w = 1
	}
	y := origin.Y + render.MainLineHeightAtScale(1.0)/2
	render.DrawRoundedFilled(layer, render.Rect{X: origin.X, Y: y, W: w, H: 1}, 0, col)
}

func (n *ThematicBreakNode) Clone() Node {
	return &ThematicBreakNode{BaseNode: n.cloneBase()}
}

func (n *ThematicBreakNode) CloneFresh() Node {
	return &ThematicBreakNode{BaseNode: n.cloneBaseFresh()}
}

// withMaxW returns ctx with MaxW overridden, copying so the caller's ctx
// is untouched. nil ctx yields nil (callers nil-check before use of
// fields other than MaxW, mirroring ContainerNode).
func withMaxW(ctx *RenderCtx, maxW int) *RenderCtx {
	if ctx == nil {
		return nil
	}
	c := *ctx
	c.MaxW = maxW
	return &c
}

// ctxTheme returns ctx.Theme when set, else the active theme — so node
// Paint code reads tokens through one accessor.
func ctxTheme(ctx *RenderCtx) *theme.Theme {
	if ctx != nil && ctx.Theme != nil {
		return ctx.Theme
	}
	return theme.Active()
}
