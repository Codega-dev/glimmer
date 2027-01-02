package editors

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"image/color"
	"strings"
	"sync/atomic"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// processAuthorID is a 4-byte hex prefix shared by all NodeIDs minted by this
// process. Two clients editing the same document must mint disjoint NodeIDs
// without coordinating, and a per-process random prefix gets us there cheaply
// while keeping IDs short and readable in logs ("a3f7-00427").
var processAuthorID = mintAuthorID()

func mintAuthorID() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Fall back to a fixed value rather than panic at init; collisions are
		// then possible but only matter under collab with an unreliable source.
		return "0000"
	}
	return hex.EncodeToString(b[:])
}

var nodeIDCounter uint64

// nextNodeID mints a fresh NodeID. IDs are stable across Clone (which copies
// the existing ID) but fresh across CloneFresh (which calls this).
func nextNodeID() string {
	n := atomic.AddUint64(&nodeIDCounter, 1)
	return fmt.Sprintf("%s-%05d", processAuthorID, n)
}

// RenumberDeterministic reassigns every node's ID in pre-order walk order
// (p-00001, p-00002, …), so two parses of identical content yield
// identical IDs. File-based collab opens the same snapshot on every
// replica only when IDs agree, and the merge log addresses everything by
// ID — hence every flavor Parse ends with it (see finishParse).
// Edit-time minting keeps the process-unique shape, which never collides
// with the p-NNNNN parse namespace (processAuthorID is hex).
//
// It returns the old→new map so readers that recorded IDs mid-parse
// (docx comment-range leaves) can translate their records onto the final
// tree.
func RenumberDeterministic(doc Node) map[string]string {
	remap := map[string]string{}
	n := 0
	walkNodes(doc, func(x Node) bool {
		n++
		if bn := baseOf(x); bn != nil {
			newID := fmt.Sprintf("p-%05d", n)
			remap[bn.id] = newID
			bn.id = newID
		}
		return true
	})
	return remap
}

// walkNodes visits root and its descendants in pre-order, calling visit on
// each node; visit returns whether to descend into that node's children
// (false prunes the subtree). A nil root visits nothing.
//
// **invariant:** every node reachable from root is visited at most once, and
// a parent is visited before any of its children.
func walkNodes(root Node, visit func(Node) bool) {
	if root == nil || !visit(root) {
		return
	}
	for _, ch := range root.Children() {
		walkNodes(ch, visit)
	}
}

// finishParse renumbers a freshly parsed tree and returns it. Flavors call
// it on every Parse return path (including empty-doc shortcuts) so all
// replicas share IDs for identical content.
func finishParse(doc Node) Node {
	RenumberDeterministic(doc)
	return doc
}

// Node is the document-tree element interface. Concrete node types
// (DocNode, ParagraphNode, TextRunNode, …) embed BaseNode for defaults and
// override Measure / Paint / Type / Clone as needed.
//
// The Measure / Paint pair mirrors Widget's contract but operates without a
// dedicated cache image: the Editor composites everything into its own
// drawCachedSelf surface, so nodes paint directly onto a layer at a given
// origin.
//
// **invariant:** NodeID() is stable for the node's lifetime; Clone()
// preserves the ID while CloneFresh() mints a new one; Paint must not
// mutate the node tree.
type Node interface {
	NodeID() string
	Type() string

	Children() []Node
	SetChildren([]Node)
	AppendChild(Node)
	ReplaceChild(idx int, with Node)
	RemoveChildAt(idx int)
	InsertChildAt(idx int, n Node)

	IsBlock() bool
	IsLeaf() bool

	Text() string
	SetText(string)
	RuneCount() int

	Attrs() map[string]any
	SetAttr(key string, val any)
	Attr(key string) any

	Measure(c render.Constraints, ctx *RenderCtx) render.Size
	Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx)

	// Clone produces a deep copy that preserves every NodeID. Used for
	// async-validation snapshots and for Op.Inverse capture (where we need
	// to restore by-ID after a destructive op).
	Clone() Node
	// CloneFresh produces a deep copy with fresh NodeIDs, suitable for
	// "duplicate this subtree" semantics where the result must coexist with
	// the original in the same tree.
	CloneFresh() Node
}

// BaseNode supplies storage and default behavior for the common Node
// methods. Concrete types embed it as a value (not a pointer) so the parent
// type's address acts as the node identity.
//
// **invariant:** id is set at construction and never changes; attrs is nil
// until the first SetAttr call, then allocated on demand.
type BaseNode struct {
	id    string
	kids  []Node
	text  string
	attrs map[string]any
	block bool
	leaf  bool
}

func newBaseNode(block, leaf bool) BaseNode {
	return BaseNode{id: nextNodeID(), block: block, leaf: leaf}
}

func (b *BaseNode) NodeID() string        { return b.id }
func (b *BaseNode) Children() []Node      { return b.kids }
func (b *BaseNode) SetChildren(c []Node)  { b.kids = c }
func (b *BaseNode) AppendChild(c Node)    { b.kids = append(b.kids, c) }
func (b *BaseNode) IsBlock() bool         { return b.block }
func (b *BaseNode) IsLeaf() bool          { return b.leaf }
func (b *BaseNode) Text() string          { return b.text }
func (b *BaseNode) SetText(s string)      { b.text = s }
func (b *BaseNode) RuneCount() int        { return len([]rune(b.text)) }
func (b *BaseNode) Attrs() map[string]any { return b.attrs }

func (b *BaseNode) SetAttr(key string, val any) {
	if b.attrs == nil {
		b.attrs = map[string]any{}
	}
	b.attrs[key] = val
}

func (b *BaseNode) Attr(key string) any {
	if b.attrs == nil {
		return nil
	}
	return b.attrs[key]
}

func (b *BaseNode) ReplaceChild(idx int, with Node) {
	if idx < 0 || idx >= len(b.kids) {
		return
	}
	b.kids[idx] = with
}

func (b *BaseNode) RemoveChildAt(idx int) {
	if idx < 0 || idx >= len(b.kids) {
		return
	}
	b.kids = append(b.kids[:idx], b.kids[idx+1:]...)
}

func (b *BaseNode) InsertChildAt(idx int, n Node) {
	if idx < 0 {
		idx = 0
	}
	if idx > len(b.kids) {
		idx = len(b.kids)
	}
	b.kids = append(b.kids, nil)
	copy(b.kids[idx+1:], b.kids[idx:])
	b.kids[idx] = n
}

// Default Measure and Paint produce zero size and no rendering. Concrete
// types must override.
func (b *BaseNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size        { return render.Size{} }
func (b *BaseNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {}

// cloneBase returns a copy of b with the same NodeID and a deep-copied
// attrs map. Children must be cloned by the concrete type so the slice's
// element types stay correct.
func (b *BaseNode) cloneBase() BaseNode {
	out := BaseNode{id: b.id, text: b.text, block: b.block, leaf: b.leaf}
	if b.attrs != nil {
		out.attrs = make(map[string]any, len(b.attrs))
		for k, v := range b.attrs {
			out.attrs[k] = v
		}
	}
	return out
}

// cloneBaseFresh is cloneBase with a fresh NodeID. Used by CloneFresh.
func (b *BaseNode) cloneBaseFresh() BaseNode {
	out := b.cloneBase()
	out.id = nextNodeID()
	return out
}

// RenderCtx threads per-frame painting state through the tree. A new ctx is
// constructed by the Editor at the start of each Draw and passed to Doc.Paint.
//
// **invariant:** a ctx is read-only to the node it is passed to; a node that
// needs to alter state for a subtree copies the ctx (see withMaxW) and passes
// the copy down, never mutating the shared parent ctx.
type RenderCtx struct {
	Theme     *theme.Theme
	Style     *render.Style
	TextColor color.Color
	MaxW      int
	Flavor    Flavor
	// Diagnostics + RemoteAwareness are populated by the validation and
	// collab paths; they are zero otherwise, so nodes that read them must nil-check.
	Diagnostics     []Diagnostic
	RemoteAwareness []Awareness

	// OnPaintEmbed, when non-nil, is invoked for each EmbedNode painted
	// with the rect it occupies in the same coordinate space as the
	// origin passed to Paint (bounds-local for the editor). The Editor
	// uses this to keep an interactive-embed widget's Bounds() in sync
	// with where it actually drew, so the dispatcher's HitTest can
	// route mouse events into it.
	OnPaintEmbed func(embed *EmbedNode, rect render.Rect)

	// OnPaintTaskMarker, when non-nil, is invoked for each task-list item's
	// checkbox indicator painted, with the box rect in the same coordinate
	// space as OnPaintEmbed. The Editor records these so a click on the box
	// can toggle the item — the indicator is a painted marker, not a widget.
	OnPaintTaskMarker func(itemID string, box render.Rect)

	// OnPaintLinkRun, when non-nil, is invoked for each inline link run or picture
	// painted, with the address it opens and the rect it occupies (same space
	// as OnPaintEmbed). The Editor records these so a click can follow the
	// link and a hover can show the pointer cursor — inline links are styled
	// text runs, not child widgets. One link may emit several rects (wrapped
	// across lines / split across marks).
	OnPaintLinkRun func(href string, rect render.Rect)

	// Doc, when non-nil, is the document root. Used by nodes to find their
	// index or navigate the tree during rendering.
	Doc Node

	// Editable mirrors Editor.Editable: true in an editing editor, false in
	// a read-only view. Nodes consult it to decide whether to draw editing
	// affordances (e.g. a table's add-row / add-column strips).
	Editable bool

	// StrikeCompletedTasks mirrors the active flavor's completed-task render
	// choice (see MarkdownFlavor.StrikeCompletedTasks). When true, a checked
	// task-list item's text paints struck-through and dimmed. This is a paint
	// treatment only — nodes MUST NOT SetAttr("strike") on task runs, or the
	// strike would round-trip into the serialized markdown and corrupt it.
	StrikeCompletedTasks bool

	// Print is true while the document is laid out on paper (see PrintBlocks).
	// The drawing is the screen's; a printed page only adds the space between
	// the blocks of one list item or quote.
	Print bool

	// pointed is the link under the pointer, for EditorStyles.LinkUnderlineOnHover.
	pointed pointedLink

	// paper is the printed document's shared state, set with Print.
	paper *printSource

	// align is where a line of a paragraph sits in MaxW, set by Drawing.
	align TextAlign

	// inCompletedTask is set transiently by ListNode.Paint while painting the
	// blocks of a checked GFM task item (task=="checked"), so the item's child
	// ParagraphNode knows to apply the struck+dimmed treatment. It never
	// escapes a single Paint descent.
	inCompletedTask bool

	// listDepth counts the ordered lists around the node being measured or
	// drawn; a nested ordered list marks its items 1, A, i by it.
	listDepth int
}

// DocNode is the document root. Children are block nodes (paragraphs,
// headings, code blocks, …). Lays children out vertically.
//
// **invariant:** every child of DocNode is a block node (IsBlock() == true);
// DocNode itself has IsBlock() == true and IsLeaf() == false.
//
// A DocNode may also hold the document's front-matter Meta (nil when the
// document has none). Only a flavor with front-matter reading switched on
// (MarkdownFlavor.FrontMatter) ever sets it.
type DocNode struct {
	BaseNode
	meta *Meta
}

// Meta returns the document's front matter, or nil when it has none. The
// returned Meta is the live one: editing it edits the document.
func (n *DocNode) Meta() *Meta {
	if n == nil {
		return nil
	}
	return n.meta
}

// SetMeta installs m as the document's front matter; nil removes it.
func (n *DocNode) SetMeta(m *Meta) { n.meta = m }

// MetaOf returns the front matter of root when root is a *DocNode, else nil.
func MetaOf(root Node) *Meta {
	if d, ok := root.(*DocNode); ok {
		return d.Meta()
	}
	return nil
}

func NewDocNode() *DocNode {
	return &DocNode{BaseNode: newBaseNode(true, false)}
}

func (n *DocNode) Type() string { return "doc" }

func (n *DocNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	var fl Flavor
	if ctx != nil {
		fl = ctx.Flavor
	}
	bsp := themedBlockSpacing(fl)
	width := 0
	height := 0
	var prev Node
	for _, ch := range n.kids {
		if prev != nil {
			height += interBlockGap(prev, ch, bsp)
		}
		prev = ch
		sz := ch.Measure(c, ctx)
		if sz.W > width {
			width = sz.W
		}
		height += sz.H
	}
	return render.Size{W: width, H: height}
}

func (n *DocNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	var fl Flavor
	if ctx != nil {
		fl = ctx.Flavor
	}
	bsp := themedBlockSpacing(fl)
	y := origin.Y
	var prev Node
	for _, ch := range n.kids {
		if prev != nil {
			y += interBlockGap(prev, ch, bsp)
		}
		prev = ch
		sz := ch.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx)
		ch.Paint(layer, render.Point{X: origin.X, Y: y}, ctx)
		y += sz.H
	}
}

func (n *DocNode) Clone() Node {
	out := &DocNode{BaseNode: n.cloneBase(), meta: n.meta.Clone()}
	out.kids = cloneChildren(n.kids)
	return out
}

func (n *DocNode) CloneFresh() Node {
	out := &DocNode{BaseNode: n.cloneBaseFresh(), meta: n.meta.Clone()}
	out.kids = cloneChildrenFresh(n.kids)
	return out
}

// ParagraphNode is the standard block container for inline content. Children
// are inline (TextRunNode, etc.). Renders as a single line with no soft-wrap
// with no soft-wrap.
//
// **invariant:** ParagraphNode is always a block node (IsBlock() == true);
// all its direct children are inline (leaf) nodes.
// ParagraphNode is a block of inline leaves. A HardBreakNode child forces a
// visual line end; a '\n' inside a TextRunNode is ordinary text and does not
// break the line.
type ParagraphNode struct {
	BaseNode
}

func NewParagraphNode() *ParagraphNode {
	return &ParagraphNode{BaseNode: newBaseNode(true, false)}
}

func (n *ParagraphNode) Type() string { return "paragraph" }

// paragraphText returns the concatenation of every leaf's text in this
// paragraph. Used by wrap-aware Measure / Paint. Embed leaves contribute
// one OBJECT REPLACEMENT CHARACTER each (so they occupy one rune slot in
// the stream — see EmbedNode.Text).
func (n *ParagraphNode) paragraphText() string {
	var out strings.Builder
	for _, ch := range n.kids {
		if ch.IsLeaf() {
			out.WriteString(ch.Text())
		}
	}
	return out.String()
}

// isCodeRun reports whether leaf carries the inline-code mark. Code runs
// stay monospace even inside proportional prose (universal markdown
// convention), so paragraphRuneWidths measures them with the mono face.
func isCodeRun(leaf Node) bool {
	v, _ := leaf.Attr("code").(bool)
	return v
}

// isHardBreak reports whether the leaf is a HardBreakNode.
func isHardBreak(leaf Node) bool {
	_, ok := leaf.(*HardBreakNode)
	return ok
}

// inlineCodeCapHeightEm is the fraction of the em box occupied by a capital
// letter — the height of the inline-code chip fill, so the chip wraps the
// glyph band rather than the full leaded line box.
const inlineCodeCapHeightEm = 0.72

// paragraphRuneWidths walks the paragraph's leaves in order and returns
// the rune slice + matching per-rune pixel widths. Embeds use their
// renderer's measured width. Text runs are measured through the flavor's
// textMetrics seam: monospace flavors get the historical fixed-cell
// widths (BasicGlyphAdvance, tabs ×TabVisualWidth) exactly; proportional
// flavors get kerning-aware per-rune advances. Heading scale and the
// per-run italic / code marks are applied so wrapping, paint x-advance,
// and the caret model all read from this one width source.
func (n *ParagraphNode) paragraphRuneWidths(ctx *RenderCtx) ([]rune, []int) {
	runes := []rune(n.paragraphText())
	widths := make([]int, len(runes))
	var fl Flavor
	if ctx != nil {
		fl = ctx.Flavor
	}
	m := metricsFor(fl)
	headerScale := n.paragraphHeaderScale() * m.docScale()
	// Walk leaves to know which rune indices fall inside an EmbedNode.
	// leafStarts / leafCode record each leaf's first rune index and whether
	// it is an inline-code run, so a post-pass can reserve the code chip's
	// side padding in the flow (see reserveInlineCodeChipPadding).
	var leafStarts []int
	var leafCode []bool
	var breakRunes []int
	idx := 0
	for _, ch := range n.kids {
		if !ch.IsLeaf() {
			continue
		}
		if isHardBreak(ch) {
			// The break's '\n' rune occupies its slot in the stream with
			// width 0; wrappedLines splits segments through paragraphSpans.
			leafStarts = append(leafStarts, idx)
			leafCode = append(leafCode, false)
			breakRunes = append(breakRunes, idx)
			idx++
			continue
		}
		rc := ch.RuneCount()
		leafStarts = append(leafStarts, idx)
		leafCode = append(leafCode, isCodeRun(ch))
		if embed, ok := ch.(*EmbedNode); ok {
			// Atomic single-rune slot.
			w := render.BasicGlyphAdvance
			if embed.Renderer != nil {
				w = embed.Renderer.Measure().W
				if w < 1 {
					w = 1
				}
			}
			if idx < len(widths) {
				widths[idx] = w
			}
		} else {
			// Inline code measures in the Code role's face at the role's size
			// (scaled with the surrounding role), through the same seam the
			// paint pass reads.
			if isCodeRun(ch) {
				rw := m.codeRuneWidths(ch.Text(), n.inlineCodeScale(m))
				for k := 0; k < rc && idx+k < len(widths); k++ {
					if k < len(rw) {
						widths[idx+k] = rw[k]
					}
				}
				idx += rc
				continue
			}
			rm := m
			// Measure in the same family + weight the run paints in (serif
			// heading / sans body, bold bump), so a heavier/serif glyph's
			// width can't drift the caret. Inline code (mono, rm) ignores
			// family/weight.
			ra := textAttrFromNode(ch)
			fam, fontFamily, weight := n.runTextStyle(ra.Bold)
			// A per-run custom family (font picker) paints through the
			// resolver, so it must measure through it too — otherwise
			// the caret and wrapping use bundled advances for glyphs
			// that paint in another typeface.
			if ra.FontFamily != "" {
				fontFamily = ra.FontFamily
			}
			rw := rm.runeWidths(ch.Text(), headerScale, fam, fontFamily, weight, ra.Italic)
			for k := 0; k < rc && idx+k < len(widths); k++ {
				if k < len(rw) {
					widths[idx+k] = rw[k]
				}
			}
		}
		idx += rc
	}
	reserveInlineCodeChipPadding(runes, widths, leafStarts, leafCode)
	// The break is not a glyph: code-chip boundary padding must never give
	// its stream slot a width.
	for _, i := range breakRunes {
		if i >= 0 && i < len(widths) {
			widths[i] = 0
		}
	}
	return runes, widths
}

// inlineCodePadX is the chip's fill inset beyond its glyph cells on each
// side (InlineCodePadX). reserveInlineCodeChipPadding and drawInlineCodeChip
// both read it so the measured reservation and the painted inset never drift.
func inlineCodePadX() int {
	return theme.Active().Tokens.Space(1) // 4dp inline-code chip inset
}

// reserveInlineCodeChipPadding widens the boundary rune on each side of
// an inline-code run by the chip's fill inset (inlineCodePadX). The chip
// (ParagraphNode.Paint) paints its rounded fill padX beyond the glyph cells
// on both sides; without this reservation that fill lands on top of the
// neighbouring glyph and the chip butts directly against it. Widening the
// boundary keeps a breathing gap outside the chip while the chip's inset
// sits in the reserved margin, so the caret model (which reads the same
// widths) stays consistent with the paint. A true space boundary keeps its
// visible space plus the margin; punctuation gains the margin outright.
//
// The margin after a chip is leading space of the next slice: the widened
// rune is the first rune of the following slice, and ParagraphNode.Paint
// honours it by starting that slice padX right of the chip's inner edge
// (see the prev-was-code shift there), so the word after the chip starts one
// space-width right of the chip and later leaf boundaries need no extra gap.
//
// Only an existing boundary rune can be widened: a chip at a
// line/paragraph edge has no neighbour there and keeps butting into the
// padding, where there is nothing to overlap.
func reserveInlineCodeChipPadding(runes []rune, widths, leafStarts []int, leafCode []bool) {
	padX := inlineCodePadX()
	if padX <= 0 {
		return
	}
	hasRune := func(i int) bool { return i >= 0 && i < len(runes) }
	for li := 1; li < len(leafCode); li++ {
		// Boundary between leaf li-1 and leaf li at rune index leafStarts[li].
		if leafCode[li-1] == leafCode[li] {
			continue
		}
		b := leafStarts[li]
		if leafCode[li] {
			// Entering a code run: widen the prior run's trailing rune.
			if hasRune(b - 1) {
				widths[b-1] += padX
			}
		} else {
			// Leaving a code run: widen the next run's leading rune.
			if hasRune(b) {
				widths[b] += padX
			}
		}
	}
}

// paragraphRuneOffsets returns the prefix-sum of paragraphRuneWidths:
// element i is the X of rune i measured from the paragraph's text start.
// len == runeCount+1. Paint positions each run slice at these offsets and
// the caret model indexes them, so glyph paint and caret never diverge.
func (n *ParagraphNode) paragraphRuneOffsets(ctx *RenderCtx) []int {
	_, widths := n.paragraphRuneWidths(ctx)
	offs := make([]int, len(widths)+1)
	for i, w := range widths {
		offs[i+1] = offs[i] + w
	}
	return offs
}

// wrappedLines computes wrap lines for this paragraph in the given context.
// Returns a single line containing the full text when SoftWrap is off or
// no flavor is attached. A HardBreakNode ends the current visual line: each
// segment between breaks wraps on its own, and the break's stream index
// belongs to neither neighbouring line (line i ends at k, line i+1 starts
// at k+1).
//
// It also fits the paragraph's pictures to the width, before anything measures
// them.
func (n *ParagraphNode) wrappedLines(ctx *RenderCtx) []render.WrapLine {
	if ctx != nil {
		fitPictures(n.kids, ctx.MaxW)
	}
	runes, widths := n.paragraphRuneWidths(ctx)
	spans := n.paragraphSpans()
	wrap := false
	maxW := 0
	if ctx != nil {
		maxW = ctx.MaxW
		if ctx.Flavor != nil {
			wrap = ctx.Flavor.SoftWrap()
		}
	}
	var breaks []int
	for _, sp := range spans {
		if sp.isHardBreak {
			breaks = append(breaks, sp.start)
		}
	}
	if len(breaks) == 0 {
		if !wrap {
			total := 0
			for _, w := range widths {
				total += w
			}
			return []render.WrapLine{{
				RuneStart: 0,
				RuneEnd:   len(runes),
				Width:     total,
			}}
		}
		return render.WrapTextWidths(runes, widths, maxW)
	}
	var lines []render.WrapLine
	layoutSegment := func(start, end int) {
		if start == end {
			lines = append(lines, render.WrapLine{RuneStart: start, RuneEnd: start})
			return
		}
		if !wrap {
			total := 0
			for _, w := range widths[start:end] {
				total += w
			}
			lines = append(lines, render.WrapLine{RuneStart: start, RuneEnd: end, Width: total})
			return
		}
		for _, wl := range render.WrapTextWidths(runes[start:end], widths[start:end], maxW) {
			wl.RuneStart += start
			wl.RuneEnd += start
			lines = append(lines, wl)
		}
	}
	segStart := 0
	for _, k := range breaks {
		layoutSegment(segStart, k)
		segStart = k + 1
	}
	layoutSegment(segStart, len(runes))
	return lines
}

// paragraphSpan records one leaf's slice of the paragraph's rune stream
// plus, for embed leaves, the renderer's measured size.
type paragraphSpan struct {
	node        Node
	start, end  int // cumulative rune offsets in the paragraph stream
	isEmbed     bool
	isHardBreak bool // true when this span is a HardBreakNode
	embedW      int
	embedH      int
}

// paragraphSpans flattens the paragraph's leaves into a slice with
// cumulative rune offsets. Used by both Measure and Paint so they walk
// the same span list.
func (n *ParagraphNode) paragraphSpans() []paragraphSpan {
	var spans []paragraphSpan
	cum := 0
	for _, ch := range n.kids {
		if !ch.IsLeaf() {
			continue
		}
		if isHardBreak(ch) {
			s := paragraphSpan{node: ch, start: cum, end: cum + 1, isHardBreak: true}
			spans = append(spans, s)
			cum += 1
			continue
		}
		rc := ch.RuneCount()
		s := paragraphSpan{node: ch, start: cum, end: cum + rc}
		if e, ok := ch.(*EmbedNode); ok {
			s.isEmbed = true
			s.embedW = render.BasicGlyphAdvance
			s.embedH = render.BasicTextHeight
			if e.Renderer != nil {
				sz := e.Renderer.Measure()
				if sz.W > 0 {
					s.embedW = sz.W
				}
				if sz.H > 0 {
					s.embedH = sz.H
				}
			}
		}
		spans = append(spans, s)
		cum += rc
	}
	return spans
}

// paragraphUnspacedHeight returns the glyph band height of one text line
// at the given scale (the face's ascent+descent). The leading split
// centres this natural band inside the spaced pitch, so paint and every
// interactive path derive their glyph Y from it through lineTextTop rather
// than re-deriving the face metrics inline. It is deliberately the natural
// face height, not floored to BasicTextHeight: the pitch floor in
// paragraphLineHeights pads the line box, and the half-leading in
// lineTextTop centres the natural glyphs inside that padded pitch (at
// UI scale 2 the chrome Basic dwarfs the 15px document em, and flooring
// here would pin the glyphs to the pitch top).
//
// **invariant:** paragraphLineHeights, ParagraphNode.Paint, and every
// caret / selection / hit-test site read this one function for the
// unspaced height, so the half-leading they add can never disagree.
func paragraphUnspacedHeight(headerScale float64, m textMetrics) int {
	return m.lineHeight(headerScale)
}

// lineTop returns the Y of wrap line i's top edge relative to the block's
// top: the sum of the pitches before it. It is the pitch-side half of the
// leading-split pair; lineTextTop adds the half-leading so glyphs sit
// centred in the pitch.
func lineTop(heights []int, i int) int {
	top := 0
	for j := 0; j < i && j < len(heights); j++ {
		top += heights[j]
	}
	return top
}

// lineTextTop returns the Y of wrap line i's glyph band top relative to
// the block's top: the line's pitch top plus half of that line's leading
// (the difference between the spaced pitch paragraphLineHeights returns
// and the unspaced glyph band). Paint draws the line's glyphs at
// lineTop + half-leading + baseline, and caret, selection, hit testing
// and the IME / scroll-to-caret paths derive the same value through this
// helper so they stay on the glyphs.
//
// **invariant:** every line-y in the editor that addresses glyphs —
// paint, caret, selection, hit testing, IME — routes through here; a new
// consumer must call this rather than i*lineHeight.
func lineTextTop(heights []int, unspaced, i int) int {
	if i < 0 || i >= len(heights) {
		return lineTop(heights, i)
	}
	// Round the odd pixel up so an odd leading (25px at UI scale 2) puts
	// the extra pixel above the glyphs: the descender side already runs
	// one pixel taller on the test face, and rounding down stacks the two.
	half := (heights[i] - unspaced + 1) / 2
	if half < 0 {
		half = 0
	}
	return lineTop(heights, i) + half
}

// paragraphLineHeights returns the visual height of each wrap line.
// Base height is the flavor's scaled line height; a line grows for any
// embed in it taller than the text.
func paragraphLineHeights(lines []render.WrapLine, spans []paragraphSpan, headerScale float64, m textMetrics, lineSpacing float64) []int {
	textH := paragraphUnspacedHeight(headerScale, m)
	if textH < render.BasicTextHeight {
		textH = render.BasicTextHeight
	}
	// Apply the role's line-spacing multiple (the CSS line-height model). The
	// floor above keeps a legible minimum; the multiple expands from there.
	if lineSpacing > 0 && lineSpacing != 1 {
		textH = int(float64(textH)*lineSpacing + 0.5)
	}
	hs := make([]int, len(lines))
	for i, ln := range lines {
		h := textH
		for _, sp := range spans {
			if !sp.isEmbed {
				continue
			}
			// Single-rune embed slot at sp.start; in this line iff
			// sp.start ∈ [line.RuneStart, line.RuneEnd).
			if sp.start >= ln.RuneStart && sp.start < ln.RuneEnd && sp.embedH > h {
				h = sp.embedH
			}
		}
		hs[i] = h
	}
	return hs
}

// paragraphHeaderScale returns the heading glyph multiplier for this
// paragraph (1.0 if not a heading): the role's ratio to Paragraph
// (editorRoleRatio), so a theme that retunes EditorTextStyles H1–H6 moves the
// editor's headings with it — one source of truth, no duplicated heading
// definition. The editor document scale (prose rendered larger than UI
// chrome) is layered on top at the render/measure/caret sites via
// textMetrics.docScale, gated to proportional flavors so monospace code keeps
// its fixed base grid.
func (n *ParagraphNode) paragraphHeaderScale() float64 {
	v, ok := n.headingVariant()
	if !ok {
		return n.textScale()
	}
	return editorRoleRatio(v) * n.textScale()
}

// textScaleAttr is the attr of a paragraph set smaller than the document's
// text: a printed table cell. It is never part of a parsed document.
const textScaleAttr = "textScale"

// lineSpacingAttr and inkAttr are the line spacing and the colour of a paragraph
// a Drawing sets apart from the text: a caption, a quote. Like textScaleAttr
// they are never part of a parsed document.
const (
	lineSpacingAttr = "lineSpacing"
	inkAttr         = "ink"
)

// textScale is the paragraph's own size factor, 1 unless textScaleAttr is set.
func (n *ParagraphNode) textScale() float64 {
	if n.isCellText() {
		return 1 / documentBodyRatio
	}
	if v, ok := n.Attr(textScaleAttr).(float64); ok && v > 0 {
		return v
	}
	return 1
}

// headingVariant maps the paragraph's markdown header level (1–6) to the
// EditorTextStyles heading variant the editor renders it as (H1–H6). ok is
// false for body paragraphs.
func (n *ParagraphNode) headingVariant() (theme.EditorTextStyleVariant, bool) {
	hl, _ := n.Attr("headerLevel").(int)
	if hl <= 0 {
		return 0, false
	}
	if hl > 6 {
		hl = 6
	}
	return theme.EditorTextStyleH1 + theme.EditorTextStyleVariant(hl-1), true
}

// runTextStyle returns the family, custom font family (a Google/host typeface
// name, "" for a bundled family), and weight a proportional run paints and
// measures in — read from the role's EditorTextStyles entry (heading variant or
// Paragraph), bumped to bold for a bold mark. Both the paint pass and
// paragraphRuneWidths call this so the caret never diverges from the glyphs.
// (Code runs are mono and don't go through here.)
func (n *ParagraphNode) runTextStyle(boldMark bool) (render.Family, string, int) {
	tok := theme.Active().Tokens
	if v, ok := n.headingVariant(); ok {
		ts := tok.EditorTextStyles[v]
		wt := ts.Weight
		if wt <= 0 {
			wt = render.WeightBold
		}
		if boldMark && wt < render.WeightBold {
			wt = render.WeightBold
		}
		return ts.Family, ts.FontFamily, wt
	}
	ts := tok.EditorTextStyles[theme.EditorTextStyleParagraph]
	if n.isCellText() {
		if a := inputs.UITextAttr(theme.UITextStyleBody); a != nil {
			ts.Family, ts.FontFamily, ts.Weight = a.Family, a.FontFamily, a.Weight
		}
	}
	wt := ts.Weight
	if wt <= 0 {
		wt = render.WeightRegular
	}
	if boldMark {
		wt = render.WeightBold
	}
	return ts.Family, ts.FontFamily, wt
}

// editorStyleColor returns the theme's text colour for this paragraph's editor
// type-scale role — a heading variant (H1–H6) or Paragraph for body text — and
// true when the theme sets one (Color.A != 0). The per-role colour the Theme
// page edits; mirrors inputs.Label.resolvedTextColor. The theme builder
// defaults it to OnSurface, so an unauthored role still returns a valid colour.
func (n *ParagraphNode) editorStyleColor() (color.RGBA, bool) {
	if n.isCellText() {
		return color.RGBA{}, false // the table's
	}
	if c, ok := n.Attr(inkAttr).(color.RGBA); ok {
		return c, true
	}
	v := theme.EditorTextStyleParagraph
	if hv, ok := n.headingVariant(); ok {
		v = hv
	}
	c := theme.Active().Tokens.EditorTextStyles[v].Color
	return c, c.A != 0
}

// lineSpacingFactor returns this paragraph's role line-spacing multiple from the
// theme (EditorTextStyles for its heading variant, or Paragraph for body text),
// defaulting to 1.0 when the role leaves it unset. The Theme page's font card
// edits the same value.
func (n *ParagraphNode) lineSpacingFactor() float64 {
	if n.isCellText() {
		return 1
	}
	v := theme.EditorTextStyleParagraph
	if hv, ok := n.headingVariant(); ok {
		v = hv
	}
	if ls := theme.Active().Tokens.EditorTextStyles[v].LineSpacing; ls > 0 {
		if own, ok := n.Attr(lineSpacingAttr).(float64); ok {
			ls = own
		}
		return ls
	}
	return 1.0
}

func (n *ParagraphNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	if ctx == nil {
		ctx = &RenderCtx{MaxW: c.MaxW}
	} else if ctx.MaxW == 0 && c.MaxW > 0 {
		ctx2 := *ctx
		ctx2.MaxW = c.MaxW
		ctx = &ctx2
	}
	lines := n.wrappedLines(ctx)
	width := 0
	for _, l := range lines {
		if l.Width > width {
			width = l.Width
		}
	}
	if width == 0 {
		// Empty paragraph still needs a line of height for the caret.
		width = 1
	}
	pm := metricsFor(ctx.Flavor)
	heights := paragraphLineHeights(lines, n.paragraphSpans(), n.paragraphHeaderScale()*pm.docScale(), pm, n.lineSpacingFactor())
	height := 0
	for _, h := range heights {
		height += h
	}
	if height == 0 {
		height = render.BasicTextHeight
	}
	return render.Size{W: width, H: height}
}

// orderedListItemIndex returns which ordered list item (1-based) a paragraph is,
// or 0 if it's not an ordered list item or Doc is nil. Scans from the Doc root
// to count preceding ordered-list items.
func orderedListItemIndex(ctx *RenderCtx, para *ParagraphNode) int {
	if ctx == nil || ctx.Doc == nil {
		return 0
	}
	lt, _ := para.Attr("listType").(string)
	if lt != "ordered" {
		return 0
	}
	count := 0
	for _, ch := range ctx.Doc.Children() {
		if p, ok := ch.(*ParagraphNode); ok {
			if plt, _ := p.Attr("listType").(string); plt == "ordered" {
				count++
				if p.NodeID() == para.NodeID() {
					return count
				}
			}
		}
	}
	return 0
}

// paragraphCheckedCheckbox reports whether para leads with a checked inline
// checkbox embed — the paragraph-embed task-item shape (the editor's "insert
// checkbox" op), the counterpart to a GFM ListItemNode carrying task=="checked".
// classifyBlock uses the same first-leaf predicate to treat it as a list item.
func paragraphCheckedCheckbox(para *ParagraphNode) bool {
	for _, ch := range para.Children() {
		if eb, ok := ch.(*EmbedNode); ok && eb.Kind() == "checkbox" {
			checked, _ := eb.Attr("checked").(bool)
			return checked
		}
		if ch.IsLeaf() {
			break
		}
	}
	return false
}

// paragraphStrikeTask reports whether n paints with the completed-task
// treatment: the flavor opted in (ctx.StrikeCompletedTasks) and n is a checked
// task item — either a checked GFM item's child paragraph (ctx.inCompletedTask,
// set by ListNode.Paint) or a paragraph leading with a checked checkbox embed.
func paragraphStrikeTask(n *ParagraphNode, ctx *RenderCtx) bool {
	return ctx != nil && ctx.StrikeCompletedTasks &&
		(ctx.inCompletedTask || paragraphCheckedCheckbox(n))
}

func (n *ParagraphNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	lines := n.wrappedLines(ctx)
	col := theme.Active().Tokens.OnSurface
	if ctx != nil && ctx.TextColor != nil {
		if rgba, ok := colorAsRGBA(ctx.TextColor); ok {
			col = rgba
		}
	}
	// The theme's per-role text colour (EditorTextStyles for this paragraph's
	// Paragraph / H1–H6 role) wins when set — the colour the Theme page edits.
	// Mirrors inputs.Label.resolvedTextColor; defaults to OnSurface via the
	// theme builder, so unauthored body/headings keep the base colour.
	if c, ok := n.editorStyleColor(); ok {
		col = c
	}
	// Completed-task treatment: a checked task item (a checked GFM item's child
	// paragraph, flagged via ctx.inCompletedTask, or a paragraph leading with a
	// checked inline checkbox embed) paints its runs struck-through in the
	// disabled tone. Paint-only — no SetAttr, so the model still serializes to
	// `- [x] text` with no `~~`.
	strikeTask := paragraphStrikeTask(n, ctx)
	if strikeTask {
		col = inputs.WithOpacity(theme.Active().Tokens.OnSurface, inputs.DisabledContentOpacity)
	}
	var fl Flavor
	if ctx != nil {
		fl = ctx.Flavor
	}
	m := metricsFor(fl)
	headerScale := n.paragraphHeaderScale() * m.docScale()
	// List prefix.
	bulletPrefix := ""
	if lt, _ := n.Attr("listType").(string); lt != "" {
		switch lt {
		case "bullet":
			bulletPrefix = "• "
		case "ordered":
			idx := orderedListItemIndex(ctx, n)
			if idx > 0 {
				bulletPrefix = fmt.Sprintf("%d. ", idx)
			} else {
				bulletPrefix = "1. "
			}
		}
	}

	spans := n.paragraphSpans()
	heights := paragraphLineHeights(lines, spans, headerScale, m, n.lineSpacingFactor())
	// offsets are the cumulative per-rune X of the paragraph's text. Every
	// run slice is positioned by indexing this slice rather than by
	// accumulating draw widths — the caret model indexes the same source,
	// so glyph paint and caret stay pixel-exact (no kerning drift across
	// run / wrap-line boundaries).
	offsets := n.paragraphRuneOffsets(ctx)
	bulletW := m.runWidth(bulletPrefix, headerScale)
	// text.Draw treats its y argument as the baseline; the scaled face's
	// actual baseline keeps heading glyphs inside the paragraph rect.
	scaledBaseline := m.baseline(headerScale)
	// runeX maps a paragraph rune index to its layer X on wrap line i.
	runeX := func(i, r int, lineStart int) int {
		o, ls := 0, 0
		if r >= 0 && r < len(offsets) {
			o = offsets[r]
		}
		if lineStart >= 0 && lineStart < len(offsets) {
			ls = offsets[lineStart]
		}
		x := origin.X + o - ls + ctx.lineShift(lines[i])
		if i == 0 {
			x += bulletW
		}
		return x
	}
	unspacedH := paragraphUnspacedHeight(headerScale, m)
	hoverUnderline := ctx != nil && !ctx.Print && theme.Active().Editor.LinkUnderlineOnHover
	pointed := ""
	if hoverUnderline {
		pointed = ctx.pointed.between(origin.Y, origin.Y+lineTop(heights, len(heights)))
	}
	y := origin.Y
	for i, line := range lines {
		lineH := render.BasicTextHeight
		if i < len(heights) {
			lineH = heights[i]
		}
		// Split the line-spacing leading half above and half below the
		// glyphs: the glyph band top sits half the leading below the
		// pitch top, so the first line's ink and the last line's ink sit
		// equidistant from the block edges. Every interactive path reads
		// the same value through lineTextTop.
		textY := origin.Y + lineTextTop(heights, unspacedH, i)
		baseY := textY + scaledBaseline
		if i == 0 && bulletPrefix != "" {
			// Bullet sits at the line's scaled baseline so it lines up
			// with the first character; text starts bulletW further right.
			bulletAttr := render.TextAttr{
				EmPx:         render.BaseEm() * headerScale,
				Proportional: m.proportional,
			}
			render.DrawRichStyledText(layer, bulletPrefix, origin.X, baseY, col, bulletAttr)
		}
		for si, sp := range spans {
			sliceStart := line.RuneStart
			if sp.start > sliceStart {
				sliceStart = sp.start
			}
			sliceEnd := line.RuneEnd
			if sp.end < sliceEnd {
				sliceEnd = sp.end
			}
			if sliceStart >= sliceEnd {
				continue
			}
			x := runeX(i, sliceStart, line.RuneStart)
			// The margin after a chip is leading space of the next slice:
			// reserveInlineCodeChipPadding widens the first rune after a
			// code run, but the painter draws each slice from its left
			// edge with natural advances, so without this the widened
			// rune's padX would be spent before the chip's inner edge and
			// the next word would touch the chip while the following leaf
			// showed a double gap. Starting a non-code slice that begins
			// its span right after a code run padX right honours the
			// measured leading margin; wrapped continuations (sliceStart
			// != sp.start) keep their measured x.
			if !sp.isEmbed && !isCodeRun(sp.node) && si > 0 && sliceStart == sp.start {
				if prev := spans[si-1]; !prev.isEmbed && isCodeRun(prev.node) {
					x += inlineCodePadX()
				}
			}
			if sp.isEmbed {
				// Atomic single-rune slot, vertically centred in the pitch
				// so a small embed (checkbox, badge) sits centred with the
				// glyph band it shares the line with. A taller-than-text
				// embed fills the pitch, so centring collapses to the pitch
				// top and Measure stays exact.
				embedY := y
				if lineH > sp.embedH {
					embedY = y + (lineH-sp.embedH)/2
				}
				if eb, ok := sp.node.(*EmbedNode); ok {
					eb.Paint(layer, render.Point{X: x, Y: embedY}, ctx)
					if kind := changeKind(eb); kind != "" {
						paintChangedEmbed(layer, render.Rect{X: x, Y: embedY, W: sp.embedW, H: sp.embedH}, kind)
					}
					if ctx != nil && ctx.OnPaintLinkRun != nil {
						if url, _ := eb.Attr("linkURL").(string); url != "" {
							ctx.OnPaintLinkRun(linkAddress(url), render.Rect{X: x, Y: embedY, W: sp.embedW, H: sp.embedH})
						} else if c, ok := eb.Renderer.(interface{ card() *cardStack }); ok {
							if cards := c.card(); cards != nil {
								for _, l := range cards.links(render.Point{X: x, Y: embedY}) {
									ctx.OnPaintLinkRun(l.href, l.rect)
								}
							}
						}
					}
					if ctx != nil && ctx.OnPaintEmbed != nil {
						ctx.OnPaintEmbed(eb, render.Rect{
							X: x, Y: embedY, W: sp.embedW, H: sp.embedH,
						})
					}
				}
				continue
			}
			runText := []rune(sp.node.Text())
			startInRun := sliceStart - sp.start
			endInRun := sliceEnd - sp.start
			if startInRun < 0 {
				startInRun = 0
			}
			if endInRun > len(runText) {
				endInRun = len(runText)
			}

			baseAttr := textAttrFromNode(sp.node)
			if strikeTask {
				baseAttr.Strikethrough = true
			}
			isCode := isCodeRun(sp.node)
			baseAttr.Proportional = m.proportional && !isCode
			if baseAttr.Proportional {
				// Family + weight from the run's role: serif heading family /
				// weight for headings, sans body weight otherwise, bumped to
				// bold for a bold mark. Replaces the old "headings force
				// Bold overstrike" with a real variable-font weight.
				baseAttr.Family, baseAttr.FontFamily, baseAttr.Weight = n.runTextStyle(baseAttr.Bold)
			}
			// Paint at the exact em the measurement used (baseEm × headerScale,
			// which folds in the editor document scale). EmPx avoids the
			// FontSize int-rounding that would otherwise drift inline runs at
			// the fractional 15/12 document scale.
			baseAttr.EmPx = render.BaseEm() * headerScale
			if isCode {
				// Code runs paint in the Code role's face and size (family,
				// weight, custom family from EditorTextStyles[Code]).
				ca := codeAttr(render.BaseEm() * n.inlineCodeScale(m))
				baseAttr.Proportional, baseAttr.Family = m.proportional, ca.Family
				baseAttr.FontFamily, baseAttr.Weight, baseAttr.EmPx = ca.FontFamily, ca.Weight, ca.EmPx
				baseAttr.Bold, baseAttr.Italic = false, ca.Italic
			}

			// Inline code and links draw in theme-derived colours
			// (replacing the old fixed "green"/"blue" colour keys) so they
			// adapt to the active theme. Code additionally gets a chip
			// background; links take the link colour. An explicit user
			// colorKey (richtext) still wins via resolveColorKey.
			runCol := col
			linkURL, _ := sp.node.Attr("linkURL").(string)
			if isCodeRun(sp.node) {
				runCol = codeTextColor()
				// The chip is a rounded token painted behind the run before its
				// glyphs (not a per-glyph baseAttr.Bg rect, which would butt
				// adjacent chips into one full-height gray bar). Drawn through the
				// shared helper so the theme font card's code preview — a real
				// editor rendered through this same path — never drifts from it.
				drawInlineCodeChip(layer, x, runeX(i, sliceEnd, line.RuneStart),
					baseY, baseAttr.EmPx)
			} else if linkURL != "" {
				runCol = themedLinkText()
			}
			if linkURL != "" && hoverUnderline {
				baseAttr.Underline = linkAddress(linkURL) == pointed
			}
			// A completed task dims uniformly — the disabled tone wins over the
			// per-role code / link colours so the whole line reads as "done".
			if strikeTask {
				runCol = col
			} else if baseAttr.Strikethrough {
				runCol = themedStrikethroughText(runCol)
			}
			// A pending suggestion shows by shape as well as colour: an insertion
			// is underlined, a deletion struck through, each on a wash of its
			// colour. A struck and an underlined link stay apart too, since only
			// the suggestion has the wash.
			if kind := changeKind(sp.node); kind != "" {
				mark := &baseAttr.Underline
				if kind == suggestDel {
					mark = &baseAttr.Strikethrough
				}
				*mark = true
				paintChangeWash(layer, render.Rect{X: x, Y: textY, W: runeX(i, sliceEnd, line.RuneStart) - x, H: unspacedH}, kind)
			}
			// Record the link's painted rect so the editor can hit-test a
			// click / hover on it. endX is the slice's right edge in the same
			// layout the glyphs use, so the region tracks the text exactly.
			if linkURL != "" && ctx != nil && ctx.OnPaintLinkRun != nil {
				endX := runeX(i, sliceEnd, line.RuneStart)
				ctx.OnPaintLinkRun(linkAddress(linkURL), render.Rect{X: x, Y: y, W: endX - x, H: lineH})
			}

			// Regex-highlighter path: leaves with a "spans" attr render
			// each highlight span in its kind's theme color, falling
			// back to the leaf's base color elsewhere.
			if highlights, ok := sp.node.Attr("spans").([]HighlightSpan); ok && len(highlights) > 0 {
				paintHighlightedSlice(layer, runText, startInRun, endInRun,
					highlights, x, baseY, runCol, baseAttr)
				continue
			}
			txt := string(runText[startInRun:endInRun])
			render.DrawRichStyledText(layer, txt, x, baseY, runCol, baseAttr)
		}
		y += lineH
	}
}

// paintHighlightedSlice paints runText[start:end], breaking on highlight
// span boundaries to apply syntax colors. Returns the new X cursor.
func paintHighlightedSlice(
	layer canvas.Surface,
	runText []rune,
	start, end int,
	spans []HighlightSpan,
	x, y int,
	baseColor color.Color,
	baseAttr render.TextAttr,
) int {
	cursor := start
	for cursor < end {
		// Find the span (if any) that starts at or before cursor.
		var hit *HighlightSpan
		for i := range spans {
			s := &spans[i]
			if s.Start <= cursor && cursor < s.End {
				hit = s
				break
			}
		}
		if hit != nil {
			to := hit.End
			if to > end {
				to = end
			}
			attr := baseAttr
			if rgba, ok := SyntaxColor(hit.Kind); ok {
				attr.ColorKey = ""
				col := color.RGBA{R: rgba[0], G: rgba[1], B: rgba[2], A: rgba[3]}
				x += render.DrawRichStyledText(layer, string(runText[cursor:to]), x, y, col, attr)
			} else {
				x += render.DrawRichStyledText(layer, string(runText[cursor:to]), x, y, baseColor, attr)
			}
			cursor = to
			continue
		}
		// Walk forward to the next span or end.
		next := end
		for i := range spans {
			s := &spans[i]
			if s.Start > cursor && s.Start < next {
				next = s.Start
			}
		}
		x += render.DrawRichStyledText(layer, string(runText[cursor:next]), x, y, baseColor, baseAttr)
		cursor = next
	}
	return x
}

func (n *ParagraphNode) Clone() Node {
	out := &ParagraphNode{BaseNode: n.cloneBase()}
	out.kids = cloneChildren(n.kids)
	return out
}

func (n *ParagraphNode) CloneFresh() Node {
	out := &ParagraphNode{BaseNode: n.cloneBaseFresh()}
	out.kids = cloneChildrenFresh(n.kids)
	return out
}

// TextRunNode is the standard text-bearing inline leaf. In rich-text flavors
// its Attrs carry bold/italic/etc. The plain-text flavor leaves attrs
// empty. A line end inside a paragraph is a HardBreakNode, never a '\n' in a
// TextRunNode (a CodeBlockNode's run still holds its newlines).
//
// **invariant:** TextRunNode has no children (IsLeaf() == true); its text
// is the sole string content for the rune range it occupies in the paragraph.
type TextRunNode struct {
	BaseNode
}

func NewTextRunNode(text string) *TextRunNode {
	t := &TextRunNode{BaseNode: newBaseNode(false, true)}
	t.text = text
	return t
}

func (n *TextRunNode) Type() string { return "text" }

func (n *TextRunNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	w := render.MeasureTextWidth(n.text)
	return render.Size{W: w, H: render.BasicTextHeight}
}

func (n *TextRunNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	if n.text == "" {
		return
	}
	col := ctx.TextColor
	if col == nil {
		col = theme.Active().Tokens.OnSurface
	}
	render.DrawBasicText(layer, n.text, origin.X, origin.Y+render.BasicTextBaseline, col)
}

func (n *TextRunNode) Clone() Node {
	out := &TextRunNode{BaseNode: n.cloneBase()}
	return out
}

func (n *TextRunNode) CloneFresh() Node {
	out := &TextRunNode{BaseNode: n.cloneBaseFresh()}
	return out
}

func cloneChildren(in []Node) []Node {
	if len(in) == 0 {
		return nil
	}
	out := make([]Node, len(in))
	for i, ch := range in {
		out[i] = ch.Clone()
	}
	return out
}

func cloneChildrenFresh(in []Node) []Node {
	if len(in) == 0 {
		return nil
	}
	out := make([]Node, len(in))
	for i, ch := range in {
		out[i] = ch.CloneFresh()
	}
	return out
}
