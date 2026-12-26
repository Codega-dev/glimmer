package editors

import (
	"html"
	"image"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// This file puts a document on paper. Every block is drawn by the same node
// Paint the read-only page view calls, at the same widths and gaps; what is
// added here is only where a sheet may end: a block that does not fit is cut
// into two documents' worth of nodes (splitNode), each of which measures and
// paints like any other. There is no second renderer to keep in step.
//
// Tables are the exception. The screen's table is an editing grid that shows a
// cell's plain text, so paper draws printTable instead, whose cells are
// paragraphs like the rest of the page (see print_table.go).

// PrintOptions says how a document takes part in a longer one.
type PrintOptions struct {
	// Name prefixes the places the document declares: the document itself is
	// Name and a heading is Name#slug, with the slug its "#" links use.
	Name string
	// Link resolves a link's address to a web address or to a place some block
	// of the printed document declares; two empty strings leave plain text
	// behind. Nil keeps web and mail addresses, and "#" links inside Name.
	Link func(href string) (url, place string)
	// NewPage starts the document on a fresh sheet.
	NewPage bool
	// OutlineLevel is the outline level of a first-level heading; zero adds
	// no outline entries.
	OutlineLevel int
	// Callouts are the words printed at the top of a callout box: the
	// blockquotes that start with [!NOTE], [!TIP], [!IMPORTANT], [!WARNING] or
	// [!CAUTION], or with one of those words in bold. A label left empty
	// prints the English word.
	Callouts CalloutLabels
}

// PrintBlocks returns doc as blocks for print.RenderSections (or any
// print.Paginate caller), in order: paragraphs split between lines with no
// line left alone, lists between and inside items, code between lines, quotes
// and tables too; a heading stays with what follows it, and an image or a
// diagram taller than a sheet shrinks to it. Nothing runs off a sheet: what
// cannot be cut is drawn smaller. A document with nothing to show has no
// blocks.
//
// A blockquote whose first paragraph starts with [!NOTE], [!TIP], [!IMPORTANT],
// [!WARNING] or [!CAUTION], or with that word in bold (with a colon or without),
// prints as a labelled box in the colour of its meaning (see
// PrintOptions.Callouts); each part of one cut over sheets is a closed box and
// only the first has the label. Any other blockquote keeps its bar.
//
// The place of a heading inside a quote or a list is the start of the
// top-level block it is in.
//
// **Requires:** flavor is the one doc was parsed with.
// **Ensures:** doc is not changed; the blocks hold copies.
func PrintBlocks(doc Node, flavor Flavor, opts PrintOptions) []core.Widget {
	sh := &printSource{flavor: flavor, doc: doc, opts: opts, sizes: map[*ListItemNode]itemSize{}}
	slugs := headingSlugs(doc)
	bsp := themedBlockSpacing(flavor)
	kids := make([]Node, 0, len(doc.Children()))
	for _, n := range doc.Children() {
		if !spacer(n) {
			kids = append(kids, n)
		}
	}
	out := make([]core.Widget, 0, len(kids))
	for i, n := range kids {
		b := &printBlock{BaseWidget: core.NewBaseWidget("print." + n.NodeID()), src: sh, source: n.Clone()}
		if i > 0 {
			b.hint.SpaceBefore = interBlockGap(kids[i-1], n, bsp)
		} else {
			// The gap to whatever document came before: a section's worth.
			b.hint.SpaceBefore, b.hint.BreakBefore = 2*bsp.HeadingMarginTop, opts.NewPage
			if opts.Name != "" {
				b.places = append(b.places, opts.Name)
			}
		}
		walkNodes(n, func(in Node) bool {
			if slug, ok := slugs[in.NodeID()]; ok {
				b.places = append(b.places, opts.Name+"#"+slug)
			}
			return !in.IsLeaf()
		})
		if _, ok := slugs[n.NodeID()]; ok {
			b.hint.KeepWithNext = true
			if opts.OutlineLevel > 0 {
				lvl, _ := n.Attr("headerLevel").(int)
				b.level, b.title = opts.OutlineLevel+lvl-1, printedTitle(n)
			}
		} else if i+1 < len(kids) && leadsNext(n, kids[i+1]) {
			b.hint.KeepWithNext = true
		}
		out = append(out, b)
	}
	return out
}

// OutlineEntry is one heading of a document, for a contents list.
type OutlineEntry struct {
	// Level is the heading's level, 1 to 6.
	Level int
	Title string
	// Place is the name PrintBlocks declares for it.
	Place string
}

// PrintOutline lists doc's top-level headings in order, with the places
// PrintBlocks gives them under the same name. A heading with no text is left
// out.
func PrintOutline(doc Node, name string) []OutlineEntry {
	slugs := headingSlugs(doc)
	var out []OutlineEntry
	for _, n := range doc.Children() {
		if slug, ok := slugs[n.NodeID()]; ok && printedTitle(n) != "" {
			lvl, _ := n.Attr("headerLevel").(int)
			out = append(out, OutlineEntry{Level: lvl, Title: printedTitle(n), Place: name + "#" + slug})
		}
	}
	return out
}

// printedTitle is a heading's text as paper shows it, on one line and without
// the pictures in it.
func printedTitle(n Node) string {
	var b strings.Builder
	for _, leaf := range LeavesInOrder(n) {
		if _, isText := leaf.(*TextRunNode); isText {
			b.WriteString(printedText(leaf))
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// spacer reports whether n is a paragraph with nothing to show, which authors
// leave to push blocks apart. Paper has its own spacing, and an empty block at
// the head of a sheet would lower the whole sheet.
func spacer(n Node) bool {
	p, ok := n.(*ParagraphNode)
	if !ok {
		return false
	}
	for _, leaf := range p.Children() {
		if _, isText := leaf.(*TextRunNode); !isText || strings.TrimSpace(strings.ReplaceAll(printedText(leaf), "\\", "")) != "" {
			return false
		}
	}
	return true
}

// headingSlugs maps each heading's NodeID to the slug findHeadingNode gives
// it, so a printed "#" link and a clicked one reach the same heading.
func headingSlugs(doc Node) map[string]string {
	slugs, counts := map[string]string{}, map[string]int{}
	walkNodes(doc, func(n Node) bool {
		if lvl, _ := n.Attr("headerLevel").(int); lvl > 0 {
			base := slugifyHeading(blockSourceText(n))
			slug := base
			if c := counts[base]; c > 0 {
				slug += "-" + strconv.Itoa(c)
			}
			counts[base]++
			slugs[n.NodeID()] = slug
		}
		return !n.IsLeaf()
	})
	return slugs
}

// leadsNext reports whether n is a short line that introduces next: a
// paragraph set all in bold, which authors use as a heading, or a line before
// a list, a table or code that ends in a colon or does not end at all
// ("Procedure"). Alone at the foot of a sheet it introduces nothing.
func leadsNext(n, next Node) bool {
	p, ok := n.(*ParagraphNode)
	if kind, _ := classifyBlock(n); !ok || kind != blockKindParagraph || fenceEmbedOf(n) != nil {
		return false
	}
	text := strings.TrimSpace(blockSourceText(n))
	const shortRunes = 160
	if text == "" || len([]rune(text)) > shortRunes {
		return false
	}
	switch kind, _ := classifyBlock(next); kind {
	case blockKindList, blockKindTable, blockKindCode:
		if !strings.ContainsAny(text[len(text)-1:], ".!?") {
			return true
		}
	}
	for _, leaf := range p.Children() {
		bold, _ := leaf.Attr("bold").(bool)
		if _, isText := leaf.(*TextRunNode); !isText || (!bold && strings.TrimSpace(leaf.Text()) != "") {
			return false
		}
	}
	return true
}

// printSource is what every block of one printed document shares.
//
// **invariant:** sizes holds nodes that no longer change: a block's nodes are
// made ready for paper before the first Measure, and every later step (a cut,
// a smaller picture) copies the nodes it changes.
type printSource struct {
	flavor Flavor
	doc    Node
	opts   PrintOptions
	sizes  map[*ListItemNode]itemSize
}

// itemSize is a list item's size at one width. Cutting a list measures what is
// left of it on every sheet, so without this a long list costs the square of
// its length, and a nested one doubles with every level.
type itemSize struct {
	width int
	size  render.Size
}

// itemSizeAt answers a measured list item's size at width w.
func (ctx *RenderCtx) itemSizeAt(n *ListItemNode, w int) (render.Size, bool) {
	if ctx == nil || ctx.paper == nil {
		return render.Size{}, false
	}
	got, ok := ctx.paper.sizes[n]
	return got.size, ok && got.width == w
}

// keepItemSize remembers a list item's size for itemSizeAt.
func (ctx *RenderCtx) keepItemSize(n *ListItemNode, w int, sz render.Size) {
	if ctx != nil && ctx.paper != nil {
		ctx.paper.sizes[n] = itemSize{width: w, size: sz}
	}
}

// ctx is the render context a block of width w measures and paints in: the
// read-only page view's, marked as print.
func (s *printSource) ctx(w int) *RenderCtx {
	col := theme.Active().Tokens.OnSurface
	strike := false
	if f, ok := s.flavor.(strikeCompletedTasksFlavor); ok {
		strike = f.strikesCompletedTasks()
	}
	return &RenderCtx{Theme: theme.Active(), TextColor: col, MaxW: w, Flavor: s.flavor, Doc: s.doc,
		StrikeCompletedTasks: strike, Print: true, paper: s}
}

// on is ctx for painting on layer: the widget an embed shows is laid out and
// drawn where its slot lands, as Editor.Draw does, and links become
// annotations on a layer that carries them.
func (ctx *RenderCtx) on(layer canvas.Surface) *RenderCtx {
	c := *ctx
	c.OnPaintEmbed = func(eb *EmbedNode, slot render.Rect) {
		fer, ok := eb.Renderer.(*fenceEmbedRenderer)
		if !ok {
			return
		}
		if w := fer.Widget(); w != nil {
			w.Layout(slot)
			w.Draw(layer)
		}
	}
	if a, ok := layer.(canvas.Annotator); ok && ctx.paper != nil {
		c.OnPaintLinkRun = func(href string, r render.Rect) {
			box := image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H)
			if url, place := ctx.paper.link(href); url != "" {
				a.LinkURL(box, url)
			} else if place != "" {
				a.LinkDest(box, place)
			}
		}
	}
	return &c
}

// link resolves an address for paper; see PrintOptions.Link.
func (s *printSource) link(href string) (url, place string) {
	if s.opts.Link != nil {
		return s.opts.Link(href)
	}
	switch t := core.ClassifyLink(href); t.Kind {
	case core.LinkExternal:
		return href, ""
	case core.LinkAnchor:
		return "", s.opts.Name + "#" + slugifyHeading(anchorFragment(href))
	}
	return "", ""
}

// printBlock is one top-level block of a document on paper.
//
// **invariant:** node is source made ready for paper at width, and always from
// source, since making it ready twice would drop a second layer of escapes. A
// part of a cut block has no source and stays at the width it was cut at.
type printBlock struct {
	*core.BaseWidget
	src    *printSource
	source Node // the block's own copy of the document's node; nil in a part
	node   Node
	width  int // the width node is ready for; 0 before
	size   render.Size
	hint   print.BreakHint
	places []string
	level  int
	title  string
}

var (
	_ print.Provider = (*printBlock)(nil)
	_ print.Splitter = (*printBlock)(nil)
	_ print.Fitter   = (*printBlock)(nil)
	_ print.Anchored = (*printBlock)(nil)
)

// PrintHint implements print.Provider.
func (b *printBlock) PrintHint() print.BreakHint { return b.hint }

// PrintAnchors implements print.Anchored.
func (b *printBlock) PrintAnchors() []string { return b.places }

// Measure is the block's size at the sheet's content width.
func (b *printBlock) Measure(c render.Constraints) render.Size {
	if b.source != nil && (b.node == nil || b.width != c.MaxW) {
		b.width = c.MaxW
		b.node = readyForPaper(b.source.Clone(), c.MaxW, b.src.flavor, b.src.opts.Callouts, 0)
		b.size = b.node.Measure(render.Constraints{MaxW: b.width}, b.src.ctx(b.width))
	}
	return b.size
}

// Draw paints the block's node with the page view's own Paint and records its
// places, links and outline entry on a surface that carries them.
func (b *printBlock) Draw(s canvas.Surface) {
	r := b.Bounds()
	if b.node == nil {
		b.Measure(render.Constraints{MaxW: r.W})
	}
	at := render.Point{X: r.X, Y: r.Y}
	if a, ok := s.(canvas.Annotator); ok {
		p := image.Pt(at.X, at.Y)
		for _, name := range b.places {
			a.Dest(name, p)
		}
		if b.level > 0 {
			a.Bookmark(b.level, b.title, p)
		}
	}
	b.node.Paint(s, at, b.src.ctx(b.width).on(s))
}

// SplitPrint implements print.Splitter.
func (b *printBlock) SplitPrint(availW, availH int) (head, tail core.Widget, ok bool) {
	b.Measure(render.Constraints{MaxW: availW})
	h, t := splitNode(b.node, availH, b.src.ctx(availW))
	if h == nil || t == nil {
		return nil, nil, false
	}
	first, rest := b.with(h), b.with(t)
	first.hint.KeepWithNext = false
	rest.places, rest.level, rest.hint.BreakBefore = nil, 0, false
	return first, rest, true
}

// FitPrint implements print.Fitter.
func (b *printBlock) FitPrint(availW, availH int) core.Widget {
	b.Measure(render.Constraints{MaxW: availW})
	ctx := b.src.ctx(availW)
	n := b.node
	if small := fitNode(n, availH, ctx); small != nil {
		n = small
	}
	if n.Measure(render.Constraints{MaxW: availW}, ctx).H > availH {
		if head, _ := splitNode(n, availH, ctx); head == nil {
			n = squeeze(n, availH, ctx)
		}
	}
	if n == b.node {
		return nil
	}
	return b.with(n)
}

// with is a block like b around n, which is already ready for b's width.
func (b *printBlock) with(n Node) *printBlock {
	out := *b
	out.BaseWidget = core.NewBaseWidget(b.ID())
	out.source, out.node = nil, n
	out.size = n.Measure(render.Constraints{MaxW: b.width}, b.src.ctx(b.width))
	return &out
}

// ── Making a document ready for paper ───────────────────────────────────────

// widthTitle reads the width an author gave an image in its title, in logical
// pixels.
var widthTitle = regexp.MustCompile(`\bwidth=(\d{1,5})\b`)

// readyForPaper changes n, a copy, into what paper shows at width w: tables
// become printTables, images learn the box they have, code lines too long for
// the sheet wrap, blockquotes that are callouts become boxes, and markdown
// escapes are dropped from the text.
func readyForPaper(n Node, w int, fl Flavor, labels CalloutLabels, depth int) Node {
	switch v := n.(type) {
	case *ParagraphNode:
		if t := newPrintTable(v, w, fl); t != nil {
			return t
		}
		if fer := fenceEmbedOf(v); fer != nil {
			readyFence(v.Children()[0].(*EmbedNode), fer, w)
			return v
		}
		for _, leaf := range v.Children() {
			readyLeaf(leaf, w)
		}
	case *CodeBlockNode:
		wrapCodeLines(v, w, fl)
	case *ListNode:
		ctx := &RenderCtx{Flavor: fl, Print: true, listDepth: depth}
		if v.Ordered() {
			depth++
		}
		readyChildren(v, max(1, w-v.gutter(ctx)), fl, labels, depth)
	case *ListItemNode:
		readyChildren(v, w, fl, labels, depth)
	case *ContainerNode, *calloutNode:
		c, _ := containerOf(v)
		if box := newCallout(c, labels); box != nil {
			return readyForPaper(box, w, fl, labels, depth)
		}
		if c.Chrome != nil {
			in := c.Chrome.Inset()
			w = max(1, w-in.Left-in.Right)
		}
		readyChildren(c, w, fl, labels, depth)
	}
	return n
}

// readyFence gives a copied fence embed a renderer of its own at width w. A
// copy shares the document's, whose widget may be on screen: printing must not
// resize or move it.
func readyFence(eb *EmbedNode, shown *fenceEmbedRenderer, w int) {
	r := &fenceEmbedRenderer{fe: shown.fe, host: &fenceHost{}, maxW: w}
	info, _ := eb.Attr(fenceInfoAttr).(string)
	if build := fenceEmbedBuilderFor(info); build != nil {
		r.fe = build(info, shown.fe.Body(), r.host)
	}
	eb.Renderer = r
}

func readyChildren(n Node, w int, fl Flavor, labels CalloutLabels, depth int) {
	for i, ch := range n.Children() {
		n.ReplaceChild(i, readyForPaper(ch, w, fl, labels, depth))
	}
}

// readyLeaf prepares one inline leaf of a paragraph of width w.
func readyLeaf(leaf Node, w int) {
	if eb, ok := leaf.(*EmbedNode); ok {
		if img, ok := eb.Renderer.(*imageEmbedRenderer); ok {
			r := *img
			r.onPaper, r.maxW, r.cards = true, w, cardStack{}
			title, _ := eb.Attr("title").(string)
			if m := widthTitle.FindStringSubmatch(title); m != nil {
				px, _ := strconv.Atoi(m[1])
				r.wantW = int(math.Round(float64(px) * render.UIScale()))
			}
			eb.Renderer = &r
		}
		if raw, ok := eb.Renderer.(*rawEmbedRenderer); ok {
			r := *raw
			r.onPaper, r.maxW, r.frames, r.framesFor = true, w, cardStack{}, ""
			eb.Renderer = &r
		}
		return
	}
	leaf.SetText(printedText(leaf))
}

// printedText is a text run as paper shows it. The screen shows a reference to
// something invisible as its spelling; paper leaves it out.
func printedText(leaf Node) string {
	if isCodeRun(leaf) {
		return leaf.Text()
	}
	text := leaf.Text()
	if s, _ := leaf.Attr(spelledAttr).(string); s != "" && strings.Contains(text, s) {
		text = strings.ReplaceAll(text, s, html.UnescapeString(s))
	}
	return strings.Map(printableRune, text)
}

// printableRune drops the invisible marks pasted text carries (zero-width
// spaces, direction marks) and makes the narrow no-break space an ordinary
// one and a control character (a vertical tab from a word processor) a space:
// the bundled faces have no glyph for any of them and would show a box.
func printableRune(r rune) rune {
	const narrowNoBreakSpace, noBreakSpace = '\u202f', '\u00a0'
	if r == narrowNoBreakSpace {
		return noBreakSpace
	}
	if unicode.Is(unicode.Cf, r) {
		return -1
	}
	if unicode.IsControl(r) && r != '\n' {
		return ' '
	}
	return r
}

// wrapCodeLines breaks the block's lines at w, since paper has no scrollbar:
// at the last space that fits, else mid-word. Tabs become the spaces they are
// drawn as, so a column counts the same here and on the sheet. The highlight
// spans move along.
func wrapCodeLines(n *CodeBlockNode, w int, fl Flavor) {
	ins := n.chrome().Inset()
	_, _, attr := codeBlockLine(metricsFor(fl))
	const sample = 100 // runes, so a fraction of a pixel per rune counts
	cell := float64(render.MeasureRichText(strings.Repeat("0", sample), attr)) / sample
	fit := max(1, int(float64(w-ins.Left-ins.Right)/max(1, cell)))
	src := []rune(n.CodeText())
	var out []rune
	at := make([]int, len(src)+1) // source rune → its place in out
	lineStart, lastSpace := 0, -1
	for i, r := range src {
		at[i] = len(out)
		switch r {
		case '\n':
			out = append(out, r)
			lineStart, lastSpace = len(out), -1
			continue
		case '\t':
			for range render.TabVisualWidth {
				out = append(out, ' ')
			}
		default:
			out = append(out, r)
		}
		if r == ' ' {
			lastSpace = len(out) - 1
		}
		if len(out)-lineStart <= fit {
			continue
		}
		if lastSpace > lineStart {
			out[lastSpace] = '\n' // the break takes the space's place
			lineStart, lastSpace = lastSpace+1, -1
			continue
		}
		cut := len(out) - 1
		out = slices.Insert(out, cut, '\n')
		at[i]++
		lineStart = cut + 1
	}
	at[len(src)] = len(out)
	leaf := n.Children()[0]
	leaf.SetText(string(out))
	if spans := n.highlightSpans(); len(spans) > 0 {
		moved := make([]HighlightSpan, len(spans))
		for i, sp := range spans {
			sp.Start, sp.End = at[min(sp.Start, len(src))], at[min(sp.End, len(src))]
			moved[i] = sp
		}
		leaf.SetAttr("spans", moved)
	}
}

// printGap is the space above child i of a list item or a quote on paper: the
// gap the document puts between the same two blocks, halved, since they read
// as one thing. The screen stacks them with none.
func printGap(kids []Node, i int, ctx *RenderCtx) int {
	if i == 0 || ctx == nil || !ctx.Print {
		return 0
	}
	if _, nested := kids[i].(*ListNode); nested {
		return themedBlockSpacing(ctx.Flavor).ListItemSpacing
	}
	return interBlockGap(kids[i-1], kids[i], themedBlockSpacing(ctx.Flavor)) / 2
}

// ── Shrinking ───────────────────────────────────────────────────────────────

// scaledNode draws a node smaller than it lays itself out: a diagram taller
// than a sheet, or text that has no place to cut.
//
// **invariant:** size keeps natural's proportions and is no larger.
type scaledNode struct {
	BaseNode
	node          Node
	maxW          int // the width node is laid out at
	natural, size render.Size
}

// scaled is n drawn h tall, or n itself when it is no taller.
func scaled(n Node, h int, ctx *RenderCtx) Node {
	sz := n.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx)
	if sz.H <= h || h < 1 {
		return n
	}
	return &scaledNode{BaseNode: newBaseNode(true, false), node: n, maxW: ctx.MaxW, natural: sz,
		size: render.Size{W: max(1, int(float64(sz.W)*float64(h)/float64(sz.H))), H: h}}
}

// Paint draws the node at its natural size on a layer, and that on s.
func (n *scaledNode) Paint(s canvas.Surface, at render.Point, ctx *RenderCtx) {
	layer := s.NewLayer(max(1, n.natural.W), n.natural.H)
	n.node.Paint(layer, render.Point{}, withMaxW(ctx.on(layer), n.maxW))
	s.DrawSurfaceScaled(layer, image.Rect(at.X, at.Y, at.X+n.size.W, at.Y+n.size.H))
}

func (n *scaledNode) Type() string                                       { return "print_scaled" }
func (n *scaledNode) Measure(render.Constraints, *RenderCtx) render.Size { return n.size }
func (n *scaledNode) Clone() Node                                        { out := *n; return &out }
func (n *scaledNode) CloneFresh() Node                                   { return n.Clone() }

// fitNode returns a copy of n whose pictures and diagrams are no taller than
// h, or nil when nothing in it was.
func fitNode(n Node, h int, ctx *RenderCtx) Node {
	if fenceEmbedOf(n) != nil {
		if small := scaled(n, h, ctx); small != n {
			return small
		}
		return nil
	}
	if eb, ok := n.(*EmbedNode); ok {
		img, ok := eb.Renderer.(*imageEmbedRenderer)
		if !ok || img.Measure().H <= h {
			return nil
		}
		out := eb.Clone().(*EmbedNode)
		r := *img
		r.maxH = h
		out.Renderer = &r
		return out
	}
	if t, ok := n.(*printTable); ok {
		return t.fit(h, ctx)
	}
	in, inset := insideOf(n, ctx)
	var kids []Node
	for i, ch := range n.Children() {
		if small := fitNode(ch, h-inset, in); small != nil {
			if kids == nil {
				kids = slices.Clone(n.Children())
			}
			kids[i] = small
		}
	}
	if kids == nil {
		return nil
	}
	return withChildren(n, kids)
}

// insideOf is the context n's children are laid out in, and how much of n's
// height is not theirs.
func insideOf(n Node, ctx *RenderCtx) (in *RenderCtx, inset int) {
	switch v := n.(type) {
	case *ListNode:
		return v.itemsCtx(ctx, max(1, ctx.MaxW-v.gutter(ctx))), 0
	case *ContainerNode, *calloutNode:
		if c, _ := containerOf(v); c.Chrome != nil {
			box := c.Chrome.Inset()
			return withMaxW(ctx, max(1, ctx.MaxW-box.Left-box.Right)), box.Top + box.Bottom
		}
	}
	return ctx, 0
}

// squeeze makes room at the start of n, which is taller than h and has no
// place to cut there: the first thing in n that does not fit is drawn smaller.
// The result fits h or splits there.
func squeeze(n Node, h int, ctx *RenderCtx) Node {
	switch v := n.(type) {
	case *ListNode, *ListItemNode, *ContainerNode, *calloutNode:
		in, inset := insideOf(n, ctx)
		y := inset
		for i, ch := range v.Children() {
			if i > 0 { // only headings come before it, or n would split there
				y += printGap(v.Children(), i, ctx)
			}
			if ht := ch.Measure(render.Constraints{MaxW: in.MaxW}, in).H; y+ht <= h {
				y += ht
				continue
			}
			if h-y < h/2 {
				break
			}
			kids := slices.Clone(v.Children())
			kids[i] = squeeze(ch, h-y, in)
			return withChildren(n, kids)
		}
	case *printTable:
		return v.squeeze(h, ctx)
	}
	return scaled(n, h, ctx)
}

// ── Splitting ───────────────────────────────────────────────────────────────

// continuedAttr marks the rest of a list item whose start is on the sheet
// before: it has no marker of its own.
const continuedAttr = "printContinued"

// minLines is how many lines of a paragraph or of code stay together at the
// foot and at the head of a sheet. A line that holds a picture may stand alone.
const minLines = 2

// headingMaxLines is the longest heading: one that wraps to more is text, and
// splits like it.
const headingMaxLines = 8

// splitNode cuts n so that head is at most h tall and tail is the rest; both
// nil when n has no good place to cut in that height. ctx.MaxW is n's width.
func splitNode(n Node, h int, ctx *RenderCtx) (head, tail Node) {
	switch v := n.(type) {
	case *ParagraphNode:
		return splitParagraph(v, h, ctx)
	case *CodeBlockNode:
		return splitCode(v, h, ctx)
	case *ListNode:
		return splitList(v, h, ctx)
	case *ListItemNode:
		a, b := splitStack(v.Children(), h, ctx, func(i int) int { return printGap(v.Children(), i, ctx) })
		if a == nil {
			return nil, nil
		}
		return withChildren(v, a), withChildren(v, b)
	case *ContainerNode, *calloutNode:
		in, inset := insideOf(v, ctx)
		a, b := splitStack(v.Children(), h-inset, in, func(i int) int { return printGap(v.Children(), i, ctx) })
		if a == nil {
			return nil, nil
		}
		return withChildren(v, a), withChildren(v, b)
	case *printTable:
		return v.split(h, ctx)
	}
	return nil, nil
}

// withChildren is a copy of n holding kids instead of its own children. The
// children are shared, not copied, so a cut costs what it moves.
func withChildren(n Node, kids []Node) Node {
	switch v := n.(type) {
	case *ListNode:
		out := &ListNode{BaseNode: v.cloneBase()}
		out.kids = kids
		return out
	case *ListItemNode:
		out := &ListItemNode{BaseNode: v.cloneBase()}
		out.kids = kids
		return out
	case *ContainerNode:
		out := &ContainerNode{BaseNode: v.cloneBase(), Chrome: v.Chrome}
		out.kids = kids
		return out
	case *calloutNode:
		out := &calloutNode{ContainerNode{BaseNode: v.cloneBase(), Chrome: v.Chrome}}
		out.kids = kids
		return out
	}
	out := n.Clone()
	out.SetChildren(kids)
	return out
}

// holdsNext reports whether prev must not end a sheet when next starts the
// following one: a heading, a callout's label, and the text that introduces a
// list.
func holdsNext(prev, next Node) bool {
	if lvl, _ := prev.Attr("headerLevel").(int); lvl > 0 {
		return true
	}
	if label, _ := prev.Attr(calloutLabelAttr).(bool); label {
		return true
	}
	_, p := prev.(*ParagraphNode)
	_, list := next.(*ListNode)
	return p && list
}

// splitStack cuts a run of blocks stacked with gap(i) above block i. Both nil
// when not even the start of the first block fits. A block that holds the next
// (holdsNext: a heading, a callout's label, the text before a list) never ends
// the head: when the next block has no place to cut, they move together.
func splitStack(kids []Node, h int, ctx *RenderCtx, gap func(int) int) (head, tail []Node) {
	y := 0
	for i, ch := range kids {
		y += gap(i)
		sz := ch.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx)
		if y+sz.H <= h {
			y += sz.H
			continue
		}
		a, b := splitNode(ch, h-y, ctx)
		if a != nil {
			return append(kids[:i:i], a), append([]Node{b}, kids[i+1:]...)
		}
		for i > 0 && holdsNext(kids[i-1], kids[i]) {
			i--
		}
		if i == 0 {
			return nil, nil
		}
		return kids[:i:i], append([]Node(nil), kids[i:]...)
	}
	return nil, nil // it all fits: nothing to cut
}

// splitList cuts a list between items, or inside the item that does not fit.
func splitList(n *ListNode, h int, ctx *RenderCtx) (head, tail Node) {
	inner, _ := insideOf(n, ctx)
	gap := n.itemGap(ctx)
	kids := n.Children()
	a, b := splitStack(kids, h, inner, func(i int) int {
		if i == 0 {
			return 0
		}
		return gap
	})
	if a == nil {
		return nil, nil
	}
	rest := withChildren(n, b)
	from := len(kids) - len(b)
	if len(a)+len(b) > len(kids) { // an item was cut in two
		b[0].SetAttr(continuedAttr, true)
	}
	if n.Ordered() {
		rest.SetAttr("start", n.Start()+from)
	}
	return withChildren(n, a), rest
}

// splitParagraph cuts between two lines with at least minLines, or a picture,
// on each side.
func splitParagraph(n *ParagraphNode, h int, ctx *RenderCtx) (head, tail Node) {
	lines := n.wrappedLines(ctx)
	if _, heading := n.headingVariant(); heading && len(lines) <= headingMaxLines {
		return nil, nil
	}
	m := metricsFor(ctx.Flavor)
	heightsOf := func(spans []paragraphSpan) []int {
		return paragraphLineHeights(lines, spans, n.paragraphHeaderScale()*m.docScale(), m, n.lineSpacingFactor())
	}
	heights, plain := heightsOf(n.paragraphSpans()), heightsOf(nil)
	stands := func(from, to int) bool {
		return to-from >= minLines || (to > from && heights[from] > plain[from])
	}
	k, y := 0, 0
	for k < len(lines) && y+heights[k] <= h {
		y += heights[k]
		k++
	}
	for k > 0 && (!stands(0, k) || !stands(k, len(lines))) {
		k--
	}
	if k == 0 {
		return nil, nil
	}
	return n.runes(0, lines[k-1].RuneEnd), n.runes(lines[k].RuneStart, blockRuneCount(n))
}

// runes is a copy of the paragraph holding only its runes from a to b.
func (n *ParagraphNode) runes(a, b int) Node {
	var kids []Node
	at := 0
	for _, leaf := range n.Children() {
		from, to := at, at+leaf.RuneCount()
		at = to
		lo, hi := max(a, from), min(b, to)
		if lo >= hi {
			continue
		}
		cp := leaf.Clone()
		if lo > from || hi < to {
			cp.SetText(string([]rune(leaf.Text())[lo-from : hi-from]))
		}
		kids = append(kids, cp)
	}
	return withChildren(n, kids)
}

// splitCode cuts a code block between two lines.
func splitCode(n *CodeBlockNode, h int, ctx *RenderCtx) (head, tail Node) {
	ins := n.chrome().Inset()
	lineH, _, _ := codeBlockLine(metricsFor(ctx.Flavor))
	lines := strings.Split(n.CodeText(), "\n")
	k := min((h-ins.Top-ins.Bottom)/max(1, lineH), len(lines)-minLines)
	if k < minLines {
		return nil, nil
	}
	first := strings.Join(lines[:k], "\n")
	cut := len([]rune(first)) + 1
	part := func(text string, from int) Node {
		out := NewCodeBlockNode(text, n.Info())
		var spans []HighlightSpan
		for _, sp := range n.highlightSpans() {
			sp.Start, sp.End = max(sp.Start-from, 0), min(sp.End-from, len([]rune(text)))
			if sp.Start < sp.End {
				spans = append(spans, sp)
			}
		}
		if len(spans) > 0 {
			out.Children()[0].SetAttr("spans", spans)
		}
		return out
	}
	return part(first, 0), part(strings.Join(lines[k:], "\n"), cut)
}
