package view

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func init() { registerBuilder(diagram.KindMindmap, buildMindmap) }

// mindMinZoom is the least a mindmap shrinks to, as a flowchart's and a sequence
// diagram's does: below it the text stops being legible and the figure pans
// sideways instead.
const mindMinZoom = 0.5

// mindClickSlop is how far, in screen pixels at UI scale 1, a press may travel
// and still be a click rather than a drag of the figure; the scale it travels
// at scales it, as the dispatcher's click radii do.
const mindClickSlop = 4

// Gaps of the layout, as Space multiples: Mermaid's mindmap leaves about 50 px
// between a node and its children, which is twelve grid units.
const (
	mindLevelMult   = 8
	mindRootMult    = 16
	mindSiblingMult = 3
	mindMarginMult  = 4
)

// Mermaid's defaults for the options of a mindmap, in its own pixels.
const (
	mindDefaultPadding  = 10.0
	mindDefaultMaxWidth = 200.0
)

// mindOutlineW is the width of a box's outline near the root; deeper ones have a hairline.
const mindOutlineW = 1.5

// Widths of a branch by the depth of the node it leads to, in pixels, thick at
// the root and thinner with every level, down to a floor.
var mindBranchWidth = []float64{0, 5, 3.5, 2.5, 2}

// buildMindmap turns a mindmap into its figure.
//
// The picture is a two-sided tree (mindmap_layout.go says how it is laid out):
// the root in the middle, its branches curving out to each side, a box at the end
// of each. Each first-level branch has a colour of its own, taken from the
// categorical palette in the order of the text, and so has everything that grows
// from it; with `colorBy: depth` every depth has one instead. The nearer a node
// is to the root the stronger its colour: a first-level node is filled with the
// palette's strong tone, deeper ones with the soft tone and then fainter, and
// the branches get thinner. Text takes the ink that reads on its box, in either
// theme. A node's own style (classes and `style`, when a document built in code
// has them) draws as written, as in the other kinds.
//
// Labels wrap at the maxNodeWidth option, as Mermaid's do, and a markdown label
// shows its bold and italic. A node drawn with no shape is a soft rectangle with
// no outline; the other shapes are as the flowchart draws them, a bang and a
// cloud included. `::icon()` names are kept in the model and not drawn, and a
// class name, which Mermaid leaves to the page's own style sheet, draws nothing.
//
// **Requires:** d.Kind is KindMindmap; d.Graph may be nil (an empty figure).
// **Ensures:** the figure measures to the picture at the zoom that fits the width
// offered, never above 1 and never below mindMinZoom, and paints on a CPU
// surface; the same document gives the same figure. Raw statements are not drawn.
func buildMindmap(d *diagram.Doc, host Host) core.Widget {
	return newMindFigure("diagram.mindmap", d, Summary(d))
}

// mindNode is a node of the figure.
type mindNode struct {
	model *diagram.Node
	box   *shapeNode
	// shape is what the box draws: the model's, with a node that has none drawn
	// as a soft rectangle.
	plain bool
	style diagram.Style
}

// mindFigure is the widget of a mindmap.
//
// The picture is painted at its natural size into a layer and the layer is
// composited at the figure's zoom, as a sequence figure's is: the shapes are scaled
// with it and the texts drawn at the zoom, so they stay sharp.
//
// **invariant:** the figure has no children; every position it draws or measures
// comes from lay, computed once and never changed.
// **invariant:** zoom is min(1, width / lay.Size.W), floored at mindMinZoom, and
// panX is within [0, lay.Size.W - width/zoom] whenever the figure is wider than the
// room it has, and zero otherwise.
// **invariant:** the figure takes no click, hover or key; it takes a drag only to
// pan, and only when the picture is wider than it.
type mindFigure struct {
	*core.BaseWidget
	doc     *diagram.Doc
	nodes   []*mindNode
	lay     *mindLayout
	summary string
	colorBy string

	zoom float64
	panX float64
	// origin is where the layer's top left corner lands on the screen.
	origin render.Point

	// layer holds the shapes (and, at zoom 1, the texts); textLayer the texts at
	// the zoom, when it is not 1. Both are kept until the theme, the zoom or the
	// surface's backend changes.
	layer, textLayer canvas.Surface
	layerFor         *theme.Theme
	textZoom         float64
	baked            bool
	painter          *mindPainter

	pressed   bool
	press     render.Point
	panOrigin float64
	moved     bool
}

func newMindFigure(id string, d *diagram.Doc, summary string) *mindFigure {
	f := &mindFigure{BaseWidget: core.NewBaseWidget(id), doc: d, summary: summary, zoom: 1, lay: &mindLayout{}}
	f.SetSelf(f)
	f.OnMouseDown, f.OnMouseMove, f.OnMouseUp = f.mouseDown, f.mouseMove, f.mouseUp
	if d == nil || d.Graph == nil || len(d.Graph.Nodes) == 0 {
		return f
	}
	tk := theme.Active().Tokens
	set := diagram.MindSettings{}
	if d.Graph.Mind != nil {
		set = *d.Graph.Mind
	}
	f.colorBy = set.ColorBy
	maxW, pad := mindDefaultMaxWidth, mindDefaultPadding
	if set.MaxNodeWidth != nil && *set.MaxNodeWidth > 0 {
		maxW = *set.MaxNodeWidth
	}
	if set.Padding != nil && *set.Padding >= 0 {
		pad = *set.Padding
	}
	wrapW := tk.Space(math.Max(1, math.Round(wrapMult*maxW/mindDefaultMaxWidth)))

	tree := diagram.MindTree(d.Graph)
	byID := map[string]*diagram.Node{}
	for _, n := range d.Graph.Nodes {
		byID[n.ID] = n
	}
	pos := map[string]int{}
	for i, nid := range tree.Order {
		pos[nid] = i
	}
	in := make([]mindIn, len(tree.Order))
	for i, nid := range tree.Order {
		n := byID[nid]
		st := nodeStyle(d, n)
		drawn := *n
		plain := n.Shape == ""
		if plain {
			drawn.Shape = diagram.ShapeRound
		}
		box := newShapeNode(id+"."+nid, &drawn, st, nil, nodeOpts{PadScale: pad / mindDefaultPadding})
		box.label.wrapW = wrapW
		sz := box.Measure(render.Constraints{})
		f.nodes = append(f.nodes, &mindNode{model: n, box: box, plain: plain, style: st})
		in[i] = mindIn{Size: sz, Parent: -1}
		if p, ok := tree.Parent[nid]; ok {
			in[i].Parent = pos[p]
		}
		for _, c := range tree.Children[nid] {
			in[i].Children = append(in[i].Children, pos[c])
		}
	}
	f.lay = layoutMindmap(in, mindOptions{LevelGap: tk.Space(mindLevelMult), RootGap: tk.Space(mindRootMult), SiblingGap: tk.Space(mindSiblingMult), Margin: tk.Space(mindMarginMult)})
	for i, nd := range f.nodes {
		nd.box.Layout(f.lay.Nodes[i].Rect)
	}
	return f
}

// TextSummary is the figure's accessible text: title, accessible title and
// description, then "Mind map, 12 nodes, 11 edges".
func (f *mindFigure) TextSummary() string { return f.summary }

// zoomFor is the zoom at maxW: the picture fits the width, is never scaled up
// and never drops below mindMinZoom. A non-positive maxW means natural size.
func (f *mindFigure) zoomFor(maxW int) float64 {
	w := f.lay.Size.W
	if maxW <= 0 || w <= 0 {
		return 1
	}
	return math.Max(math.Min(1, float64(maxW)/float64(w)), mindMinZoom)
}

// Measure reports the whole picture at the zoom that fits the offered width, at
// full height.
func (f *mindFigure) Measure(c render.Constraints) render.Size {
	sz := f.lay.Size
	if sz.W <= 0 || sz.H <= 0 {
		return f.ClampToHints(render.Size{W: 1, H: 1}, c)
	}
	z := f.zoomFor(c.MaxW)
	w, h := int(math.Ceil(float64(sz.W)*z)), int(math.Ceil(float64(sz.H)*z))
	if c.MaxW > 0 && w > c.MaxW {
		w = c.MaxW
	}
	return f.ClampToHints(render.Size{W: w, H: h}, c)
}

// Layout fixes the zoom for r and places the layer: centred when it fits, else at
// the left of the part panned to, and at the top.
func (f *mindFigure) Layout(r render.Rect) {
	f.SetBounds(r)
	sz := f.lay.Size
	if sz.W <= 0 || sz.H <= 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	if z := f.zoomFor(r.W); z != f.zoom {
		f.zoom, f.panX = z, 0
	}
	f.clampPan()
	w, h := float64(sz.W)*f.zoom, float64(sz.H)*f.zoom
	x := float64(r.X) - f.panX*f.zoom
	if w <= float64(r.W) {
		x = float64(r.X) + (float64(r.W)-w)/2
	}
	y := float64(r.Y)
	if h <= float64(r.H) {
		y = float64(r.Y) + (float64(r.H)-h)/2
	}
	f.origin = render.Point{X: int(math.Round(x)), Y: int(math.Round(y))}
}

// maxPan is how far the layer can be panned, in layer pixels.
func (f *mindFigure) maxPan() float64 {
	return math.Max(0, float64(f.lay.Size.W)-float64(f.Bounds().W)/f.zoom)
}

func (f *mindFigure) clampPan() { f.panX = math.Max(0, math.Min(f.panX, f.maxPan())) }

// canPan reports whether the picture is wider than the figure.
func (f *mindFigure) canPan() bool { return f.maxPan() > 0.5 }

// ScrollBy pans sideways when the picture overflows, and passes everything else
// to the page.
func (f *mindFigure) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 || !f.canPan() {
		return dx, dy
	}
	before := f.panX
	f.panX += float64(dx) / math.Max(f.zoom, 1e-9)
	f.clampPan()
	f.relayout()
	moved := int(math.Round((f.panX - before) * f.zoom))
	return dx - moved, dy
}

// CanScroll implements core.Scroller: only sideways, only when it overflows.
func (f *mindFigure) CanScroll(_ render.Point, dx, dy int) bool { return dx != 0 && f.canPan() }

// ScrollsX reports that the figure pans its content sideways.
func (f *mindFigure) ScrollsX() bool { return true }

// ScrollsY: it never scrolls vertically; the page does.
func (f *mindFigure) ScrollsY() bool { return false }

func (f *mindFigure) relayout() {
	f.Layout(f.Bounds())
	f.Repaint()
}

func (f *mindFigure) mouseDown(ev *core.MouseEvent) {
	if (ev.Button != core.MouseButtonLeft && ev.Button != core.MouseButtonMiddle) || !f.canPan() {
		return // leave the press to the page
	}
	f.pressed, f.moved = true, false
	f.press, f.panOrigin = ev.Pos, f.panX
	dispatch.CaptureMouse(f)
	ev.Handled = true
}

func (f *mindFigure) mouseMove(ev *core.MouseMoveEvent) {
	if !f.pressed {
		return
	}
	dx := ev.Pos.X - f.press.X
	if !f.moved && render.AbsInt(dx) <= uiInt(mindClickSlop) && render.AbsInt(ev.Pos.Y-f.press.Y) <= uiInt(mindClickSlop) {
		return
	}
	f.moved = true
	f.panX = f.panOrigin - float64(dx)/math.Max(f.zoom, 1e-9)
	f.clampPan()
	f.relayout()
}

func (f *mindFigure) mouseUp(*core.MouseEvent) {
	if !f.pressed {
		return
	}
	f.pressed = false
	dispatch.ReleaseMouse()
}

// Draw paints the picture: the page ground, then the layer at the zoom.
func (f *mindFigure) Draw(s canvas.Surface) {
	b := f.Bounds()
	sz := f.lay.Size
	if b.W <= 0 || b.H <= 0 {
		return
	}
	tk := theme.Active().Tokens
	clip := s.SubSurface(image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H))
	clip.FillRect(image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H), tk.SurfaceDim)
	if sz.W <= 0 || sz.H <= 0 {
		return
	}
	f.ensureLayers(s, tk)
	o := f.origin
	if f.zoom == 1 {
		clip.DrawSurface(f.layer, image.Pt(o.X, o.Y))
		return
	}
	dw, dh := int(math.Round(float64(sz.W)*f.zoom)), int(math.Round(float64(sz.H)*f.zoom))
	clip.DrawSurfaceScaled(f.layer, image.Rect(o.X, o.Y, o.X+dw, o.Y+dh))
	clip.DrawSurface(f.textLayer, image.Pt(o.X, o.Y))
}

// ensureLayers paints what is out of date: the shapes when the theme changed (or
// s cannot take the layer), the texts when the theme or the zoom did.
func (f *mindFigure) ensureLayers(s canvas.Surface, tk theme.Tokens) {
	sz := f.lay.Size
	// A layer that has its texts in it serves zoom 1 only.
	fresh := f.layer == nil || f.layerFor != theme.Active() || !ownsLayer(s, f.layer) || f.baked != (f.zoom == 1)
	if fresh {
		f.layer = s.NewLayer(sz.W, sz.H)
		f.layerFor, f.baked = theme.Active(), f.zoom == 1
		f.painter = newMindPainter(f, tk)
		f.painter.paint(f.layer)
		f.textLayer, f.textZoom = nil, 0
	}
	if f.zoom == 1 {
		if fresh {
			f.painter.drawTexts(f.layer, 1)
		}
		return
	}
	if f.textLayer == nil || f.textZoom != f.zoom {
		w, h := int(math.Ceil(float64(sz.W)*f.zoom)), int(math.Ceil(float64(sz.H)*f.zoom))
		f.textLayer, f.textZoom = s.NewLayer(w, h), f.zoom
		f.painter.drawTexts(f.textLayer, f.zoom)
	}
}

// --- painting -----------------------------------------------------------------------

// mindPainter paints a figure under one theme.
//
// **invariant:** painting reads the layout and the model and changes neither;
// a colour comes from the theme's tokens and categorical palette, from a style the
// document wrote, or from inkOn of one of them; there is no other literal.
type mindPainter struct {
	f     *mindFigure
	tk    theme.Tokens
	looks []look
}

func newMindPainter(f *mindFigure, tk theme.Tokens) *mindPainter {
	p := &mindPainter{f: f, tk: tk, looks: make([]look, len(f.nodes))}
	for i := range f.nodes {
		p.looks[i] = p.lookOf(i)
	}
	return p
}

// slot is the palette slot of the node at i: by first-level branch, or by depth.
func (p *mindPainter) slot(i int) int {
	pl := p.f.lay.Nodes[i]
	section := pl.Trunk
	if p.f.colorBy == diagram.MindColorByDepth {
		section = pl.Depth - 1
	}
	return section % theme.CategoricalCount
}

// tone is the palette tone of the node at i.
func (p *mindPainter) tone(i int) theme.CategoricalTone {
	return theme.Active().CategoricalTone(p.slot(i))
}

// lookOf is what the node at i paints with: the root in the theme's primary
// colour; a first-level node in the strong tone of its branch's colour; deeper
// ones in the soft tone and then fainter, each with the ink that reads on it.
// Whatever the node's own style sets replaces the part it names.
func (p *mindPainter) lookOf(i int) look {
	tk := p.tk
	nd := p.f.nodes[i]
	depth := p.f.lay.Nodes[i].Depth
	lk := look{strokeW: ui(mindOutlineW), solid: tk.OnSurface}
	switch {
	case depth == 0:
		lk.fill, lk.stroke, lk.text = tk.Primary, tk.Primary, tk.OnPrimary
	default:
		tone := p.tone(i)
		lk.stroke = tone.Strong
		switch depth {
		case 1:
			lk.fill = tone.Strong
			lk.text = inkOn(lk.fill, tk)
		default:
			// Fainter with each level, down to half of the soft tone.
			fade := math.Min(0.5, 0.15*float64(depth-2))
			lk.fill = render.Opaque(render.MixRGB(tone.Soft, render.Opaque(tk.SurfaceDim), fade))
			lk.text = tone.Ink
			if render.ContrastRatio(lk.text, lk.fill) < render.TextContrastMin {
				lk.text = inkOn(lk.fill, tk)
			}
		}
		if depth >= 3 {
			lk.strokeW = ui(defaultStrokeW) // a hairline
		}
	}
	if nd.plain {
		lk.strokeW = 0
	}
	// What the document's own style sets, as the other kinds read it.
	st := nd.style
	if st.Fill != nil {
		lk.fill = st.Fill.Resolve(tk)
		lk.text = inkOn(lk.fill, tk)
	}
	if st.Stroke != nil {
		lk.stroke = st.Stroke.Resolve(tk)
		if lk.strokeW == 0 {
			lk.strokeW = ui(defaultStrokeW)
		}
	}
	if st.StrokeWidth != nil && *st.StrokeWidth >= 0 {
		lk.strokeW = ui(*st.StrokeWidth)
	}
	if st.Color != nil {
		lk.text = st.Color.Resolve(tk)
	}
	lk.dash = uiDash(st.Dash)
	return lk
}

// branchWidth is the width of the branch to a node at depth.
func branchWidth(depth int) float64 {
	return ui(mindBranchWidth[min(max(depth, 1), len(mindBranchWidth)-1)])
}

// paint draws the branches, then the boxes, onto the layer.
func (p *mindPainter) paint(s canvas.Surface) {
	for _, b := range p.f.lay.Branches {
		path := &canvas.Path{}
		path.MoveTo(float32(b.P0[0]), float32(b.P0[1]))
		path.CubeTo(float32(b.C1[0]), float32(b.C1[1]), float32(b.C2[0]), float32(b.C2[1]), float32(b.P1[0]), float32(b.P1[1]))
		s.Stroke(path, branchWidth(p.f.lay.Nodes[b.To].Depth), p.tone(b.To).Strong)
	}
	for i, nd := range p.f.nodes {
		nd.box.paintShape(s, p.looks[i])
	}
}

// drawTexts draws every label onto s, which is the picture at zoom z: the em of
// each word is z times what the layout used, so the letters are rasterised at the
// size they show. At z of 1 each word is where the layout put it.
//
// Below 1 a line is drawn as whole runs of one style, centred on the middle of the
// label as the layout centres it, and not word by word: a word drawn at a
// fractional em is as wide as the face makes it, which need not be z times the width the
// layout gave its box, and words put at the scaled positions of the layout would
// run into each other.
func (p *mindPainter) drawTexts(s canvas.Surface, z float64) {
	for i, nd := range p.f.nodes {
		if nd.box.label.IsEmpty() {
			continue
		}
		p.drawLabel(s, nd.box.label, p.looks[i].text, z)
	}
}

// mindRun is a stretch of a line in one style.
type mindRun struct {
	text string
	attr render.TextAttr
	link bool
	box  render.Rect // of the run's first word, in the picture's own size
}

// sameFace reports whether two runs are in the same style.
func sameFace(a, b render.TextAttr) bool {
	return a.Bold == b.Bold && a.Italic == b.Italic && a.Underline == b.Underline && a.Weight == b.Weight &&
		a.FontSize == b.FontSize && a.EmPx == b.EmPx && a.Proportional == b.Proportional && a.Family == b.Family && a.FontFamily == b.FontFamily
}

func (p *mindPainter) drawLabel(s canvas.Surface, l *richLabel, col color.RGBA, z float64) {
	b := l.Bounds()
	for _, row := range l.rows {
		simple := z != 1
		for _, pc := range row {
			simple = simple && pc.script == scriptNone
		}
		if !simple {
			for _, pc := range row {
				if pc.label != nil && pc.label.TextAttr != nil {
					c := col
					if pc.label.TextAttr.Underline {
						c = p.tk.Primary
					}
					drawWord(s, pc.label.Text, *pc.label.TextAttr, pc.label.Bounds(), c, z)
				}
			}
			continue
		}
		var runs []mindRun
		for _, pc := range row {
			if pc.label == nil || pc.label.TextAttr == nil {
				if n := len(runs); n > 0 {
					runs[n-1].text += " " // a gap goes with the run before it
				}
				continue
			}
			a := *pc.label.TextAttr
			if n := len(runs); n > 0 && sameFace(runs[n-1].attr, a) {
				runs[n-1].text += pc.label.Text
				continue
			}
			runs = append(runs, mindRun{text: pc.label.Text, attr: a, link: a.Underline, box: pc.label.Bounds()})
		}
		if len(runs) == 0 {
			continue
		}
		runs[len(runs)-1].text = strings.TrimRight(runs[len(runs)-1].text, " ")
		total := 0
		widths := make([]int, len(runs))
		for i := range runs {
			runs[i].attr.EmPx = attrEmPx(runs[i].attr) * z
			widths[i] = render.MeasureRichText(runs[i].text, runs[i].attr)
			total += widths[i]
		}
		x := int(math.Round((float64(b.X)+float64(b.W)/2)*z - float64(total)/2))
		for i, r := range runs {
			h, asc := render.RichTextMetrics(r.attr)
			y := int(math.Round(float64(r.box.Y)*z+(float64(r.box.H)*z-float64(h))/2)) + asc
			c := col
			if r.link {
				c = p.tk.Primary
			}
			render.DrawRichStyledText(s, r.text, x, y, c, r.attr)
			x += widths[i]
		}
	}
}
