package editors

import (
	"cmp"
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TextAlign is where the lines of a drawn document sit in its width.
type TextAlign int

const (
	AlignStart TextAlign = iota
	AlignCenter
	AlignEnd
)

// lineShift is how far a line starts from the left of its paragraph.
func (ctx *RenderCtx) lineShift(line render.WrapLine) int {
	if ctx == nil || ctx.align == AlignStart {
		return 0
	}
	room := max(0, ctx.MaxW-line.Width)
	if ctx.align == AlignCenter {
		return room / 2
	}
	return room
}

// DrawingOptions says how a document is laid out by NewDrawing. Its type, colours and
// the space between its blocks are the active theme's; the zero value draws a document as
// a page does.
type DrawingOptions struct {
	// Align places the lines of paragraphs and headings, and pictures.
	Align TextAlign
	// PictureScale is how large pictures are drawn, over the size their file has or
	// their author gave them; zero is 1. A picture is never wider than the drawing.
	PictureScale float64
	// MaxPictureHeight limits how tall a picture is drawn, in pixels like the
	// drawing's width; zero is no limit.
	MaxPictureHeight int
	// Captions sets a paragraph that is wholly italic and directly under a
	// picture as its caption: smaller, close to it and in the muted ink.
	Captions bool
	// FullWidth stretches tables and quotes to the width of the drawing. Off, they
	// are as wide as what they hold.
	FullWidth bool
	// Quote draws blockquotes. Nil draws them as text around them is.
	Quote *QuoteStyle
}

// QuoteStyle is how a Drawing shows a blockquote.
type QuoteStyle struct {
	// Chrome is the frame and its inset. Nil keeps the flavor's own.
	Chrome ContainerChrome
	// Align places the quote's lines, whatever the drawing's Align is.
	Align TextAlign
	// Italic sets the quote's text in italics, but for code.
	Italic bool
	// LineSpacing is over the face's line height, as in theme.TextStyle; zero is
	// that of the text around it.
	LineSpacing float64
}

// Geometry of a caption: its size over the text's, and the space below over the
// text's em.
const (
	captionScale  = 0.875
	captionBelow  = 0.625
	captionLeadup = 0.93 // line spacing over the text's
)

// Drawing is a document laid out once at a width, to be painted anywhere: the
// text of a slide, a card, a preview. It has no caret, selection, scrolling or
// events. Blocks are the ones paper gets (PrintBlocks), drawn by the same nodes
// as the editor's read-only view, so a table shows formatted cells and a
// picture keeps inside the width.
//
// **invariant:** the document given to NewDrawing is not changed; the drawing
// holds a copy, laid out in the theme and at the UI scale NewDrawing ran in,
// and is painted in them whatever the window's are by then.
type Drawing struct {
	src    *printSource
	ctx    *RenderCtx
	blocks []drawnBlock
	size   render.Size
	below  int
	theme  *theme.Theme
	scale  float64
}

// drawnBlock is one block and the space above it.
type drawnBlock struct {
	node Node
	y    int
}

// NewDrawing lays doc out at width. The height is what the text takes: nothing
// is cut, and the space a block asks for above the first or below the last one
// is left out.
//
// **Requires:** flavor is the one doc was parsed with.
func NewDrawing(doc Node, flavor Flavor, width int, opts DrawingOptions) *Drawing {
	width = max(1, width)
	d := &Drawing{theme: theme.Active(), scale: render.UIScale(),
		src: &printSource{flavor: flavor, doc: doc, sizes: map[*ListItemNode]itemSize{}}}
	d.ctx = d.src.ctx(width)
	d.ctx.align = opts.Align
	kids := make([]Node, 0, len(doc.Children()))
	for _, n := range doc.Children() {
		if spacer(n) {
			continue
		}
		n = n.Clone()
		if opts.Captions {
			if picture, text := splitCaption(n); text != nil {
				kids = append(kids, picture, text)
				continue
			}
		}
		kids = append(kids, n)
	}
	bsp := themedBlockSpacing(flavor)
	em := render.BaseEm() * editorDocScale()
	y, prevCaption := 0, false
	for i, n := range kids {
		caption := opts.Captions && i > 0 && imageEmbedBlock(kids[i-1]) && isCaption(n)
		gap := 0
		switch {
		case i == 0:
		case prevCaption:
			gap = max(int(math.Round(captionBelow*em)), blockGapAbove(n, bsp))
		default:
			gap = interBlockGap(kids[i-1], n, bsp)
		}
		if q, ok := n.(*ContainerNode); ok && opts.Quote != nil && opts.Quote.Chrome != nil {
			q.Chrome = opts.Quote.Chrome
		}
		b := drawnBlock{node: readyForPaper(n, width, flavor, CalloutLabels{}, 0)}
		if q, ok := b.node.(*ContainerNode); ok && opts.Quote != nil {
			b.node = newQuote(q, opts)
		}
		if caption {
			setCaption(b.node.(*ParagraphNode))
		}
		d.dress(b.node, width, opts)
		sz := b.node.Measure(render.Constraints{MaxW: width}, d.ctx)
		b.y = y + gap
		y = b.y + sz.H
		d.size.W = max(d.size.W, sz.W)
		d.blocks = append(d.blocks, b)
		prevCaption = caption
	}
	d.size.H = y
	if len(kids) > 0 {
		last := kids[len(kids)-1]
		if kind, _ := classifyBlock(last); kind != blockKindParagraph && kind != blockKindHeading {
			d.below = blockMarginBottom(last, kind, bsp)
		}
	}
	return d
}

func blockGapAbove(n Node, s theme.EditorBlockSpacing) int {
	kind, _ := classifyBlock(n)
	return blockMarginTop(n, kind, s)
}

// Size is the room the drawing takes; its width is that of its widest block.
func (d *Drawing) Size() render.Size { return d.size }

// Below is the space the last block asks for under it when it is a list, a
// table, a picture or code; text that ends a drawing asks for none.
func (d *Drawing) Below() int { return d.below }

// Paint draws with the top left corner at `at`. Links become annotations on a
// surface that carries them (canvas.Annotator).
func (d *Drawing) Paint(s canvas.Surface, at render.Point) { d.paint(d.ctx.on(s), s, at) }

// Links answers where the links are, in the drawing's own coordinates, by
// painting on a surface nobody sees.
func (d *Drawing) Links() []DrawnLink {
	var out []DrawnLink
	ctx := *d.ctx
	ctx.OnPaintEmbed = nil
	ctx.OnPaintLinkRun = func(href string, r render.Rect) { out = append(out, DrawnLink{Href: href, Rect: r}) }
	d.paint(&ctx, canvas.NewCPUSurface(1, 1), render.Point{})
	return out
}

// DrawnLink is one stretch of a link on one line.
type DrawnLink struct {
	Href string
	Rect render.Rect
}

// DrawnPicture is one picture in the text.
type DrawnPicture struct {
	Src  string
	Rect render.Rect
}

// Pictures answers where the pictures are, in the drawing's own coordinates and
// in the order they are painted.
func (d *Drawing) Pictures() []DrawnPicture {
	var out []DrawnPicture
	ctx := *d.ctx
	ctx.OnPaintLinkRun = nil
	ctx.OnPaintEmbed = func(e *EmbedNode, r render.Rect) {
		if src, _ := e.Attr("url").(string); src != "" {
			out = append(out, DrawnPicture{Src: src, Rect: r})
		}
	}
	d.paint(&ctx, canvas.NewCPUSurface(1, 1), render.Point{})
	return out
}

func (d *Drawing) paint(ctx *RenderCtx, s canvas.Surface, at render.Point) {
	theme.With(d.theme, d.scale, func() {
		for _, b := range d.blocks {
			b.node.Paint(s, render.Point{X: at.X, Y: at.Y + b.y}, ctx)
		}
	})
}

// dress applies the options to a block made ready for paper.
func (d *Drawing) dress(n Node, width int, opts DrawingOptions) {
	switch v := n.(type) {
	case *EmbedNode:
		if img, ok := v.Renderer.(*imageEmbedRenderer); ok {
			px := cmp.Or(opts.PictureScale, 1) * d.scale
			title, _ := v.Attr("title").(string)
			w, h, _ := parseImageSizeTitle(title)
			img.filePx, img.maxH = px, opts.MaxPictureHeight
			img.wantW, img.wantH = int(math.Round(float64(w)*px)), int(math.Round(float64(h)*px))
		}
		return
	case *printTable:
		if have := v.width(); opts.FullWidth && have > 0 && have < width {
			left := width
			for i, w := range v.widths {
				v.widths[i] = w * width / have
				left -= v.widths[i]
			}
			v.widths[len(v.widths)-1] += left
		}
		for c := range v.widths {
			v.eachCell(c, func(cell printCell) {
				for _, line := range cell {
					d.dress(line, width, opts)
				}
			})
		}
	}
	for _, ch := range n.Children() {
		d.dress(ch, width, opts)
	}
}

// ── Captions ────────────────────────────────────────────────────────────────

// isCaption reports whether n is a paragraph set wholly in italics.
func isCaption(n Node) bool {
	p, ok := n.(*ParagraphNode)
	if !ok {
		return false
	}
	if hl, _ := p.Attr("headerLevel").(int); hl > 0 {
		return false
	}
	return allItalic(p.Children())
}

func allItalic(leaves []Node) bool {
	any := false
	for _, leaf := range leaves {
		run, ok := leaf.(*TextRunNode)
		if !ok {
			return false
		}
		if strings.TrimSpace(run.Text()) == "" {
			continue
		}
		if italic, _ := run.Attr("italic").(bool); !italic {
			return false
		}
		any = true
	}
	return any
}

// splitCaption parts a paragraph that is a picture and, on the next line, its
// caption. text is nil for any other paragraph.
func splitCaption(n Node) (picture, text Node) {
	p, ok := n.(*ParagraphNode)
	if !ok || len(p.Children()) < 2 {
		return nil, nil
	}
	eb, ok := p.Children()[0].(*EmbedNode)
	rest := p.Children()[1:]
	if !ok || eb.Kind() != "image" {
		return nil, nil
	}
	if _, ok := rest[0].(*HardBreakNode); ok {
		rest = rest[1:]
	}
	if !allItalic(rest) {
		return nil, nil
	}
	of := func(leaves ...Node) Node {
		out := NewParagraphNode()
		for _, l := range leaves {
			out.AppendChild(l)
		}
		return out
	}
	for len(rest) > 0 && strings.TrimSpace(rest[0].Text()) == "" {
		rest = rest[1:]
	}
	return of(eb), of(rest...)
}

func setCaption(p *ParagraphNode) {
	p.SetAttr(textScaleAttr, captionScale)
	p.SetAttr(lineSpacingAttr, captionLeadup*p.lineSpacingFactor())
	p.SetAttr(inkAttr, theme.Active().Tokens.OnSurfaceVariant)
}

// ── Quotes ──────────────────────────────────────────────────────────────────

// quoteNode is a blockquote in a QuoteStyle.
//
// **invariant:** Chrome is the style's, or the flavor's where that has none.
type quoteNode struct {
	ContainerNode
	align TextAlign
	wide  bool
}

func newQuote(q *ContainerNode, opts DrawingOptions) Node {
	look := opts.Quote
	out := &quoteNode{ContainerNode: ContainerNode{BaseNode: q.cloneBase(), Chrome: q.Chrome},
		align: look.Align, wide: opts.FullWidth}
	out.kids = cloneChildren(q.kids)
	var set func(Node)
	set = func(n Node) {
		switch v := n.(type) {
		case *ParagraphNode:
			if look.LineSpacing > 0 {
				v.SetAttr(lineSpacingAttr, look.LineSpacing)
			}
		case *TextRunNode:
			if look.Italic && !isCodeRun(v) {
				v.SetAttr("italic", true)
			}
		}
		for _, ch := range n.Children() {
			set(ch)
		}
	}
	set(out)
	return out
}

func (n *quoteNode) Type() string { return "drawn_quote" }

func (n *quoteNode) aligned(ctx *RenderCtx) *RenderCtx {
	c := *ctx
	c.align = n.align
	return &c
}

func (n *quoteNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	sz := n.ContainerNode.Measure(c, n.aligned(ctx))
	if n.wide && c.MaxW > 0 {
		sz.W = c.MaxW
	}
	return sz
}

func (n *quoteNode) Paint(s canvas.Surface, at render.Point, ctx *RenderCtx) {
	in := *n
	if n.wide {
		sz := n.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx)
		n.Chrome.Paint(s, render.Rect{X: at.X, Y: at.Y, W: sz.W, H: sz.H})
		in.Chrome = bareChrome{n.Chrome}
	}
	in.ContainerNode.Paint(s, at, n.aligned(ctx))
}

func (n *quoteNode) Clone() Node {
	out := *n
	out.BaseNode, out.kids = n.cloneBase(), cloneChildren(n.kids)
	return &out
}

func (n *quoteNode) CloneFresh() Node { return n.Clone() }

// bareChrome keeps a chrome's inset and draws nothing.
type bareChrome struct{ ContainerChrome }

func (bareChrome) Paint(canvas.Surface, render.Rect) {}
