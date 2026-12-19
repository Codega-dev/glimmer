package view

import (
	"image"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func init() { registerBuilder(diagram.KindSequence, buildSequence) }

// seqMinZoom is the least a sequence figure shrinks to, as a flowchart's does:
// below it the text stops being legible and the figure pans sideways instead.
const seqMinZoom = 0.5

// seqClickSlop is how far, in screen pixels at UI scale 1, a press may travel and still be a
// click on a participant rather than a drag of the figure.
const seqClickSlop = 4

// buildSequence turns a sequence diagram into its figure.
//
// The figure paints the geometry layoutSequence gives, directly, and is not a
// graphs.Graph. A graph lays out and routes its own edges, and every position
// of a sequence diagram is already decided: lifelines break behind texts,
// heads stand on bars, a message's row and its text are fixed together. Putting
// that into a graph would mean sizing the nodes to the geometry and then
// fighting the router and the label placer to return the same lines. What the
// graph adds that a figure needs (fit to the width, pan, clicks, the CPU
// surface) is a page of code here.
//
// **Requires:** d.Kind is KindSequence; d.Sequence may be nil (an empty figure).
// **Ensures:** the figure measures to the diagram at the zoom that fits the
// width, never above 1 and never below seqMinZoom, and paints on a CPU surface;
// the same document gives the same figure. A participant with links follows the
// only one on a click, or offers a menu of them. Raw statements are not drawn.
func buildSequence(d *diagram.Doc, host Host) core.Widget {
	return newSeqFigure("diagram.sequence", d.Sequence, host, Summary(d))
}

// seqLayoutOptions is the layout's options for s under the theme in force: the
// diagram's own settings, over the defaults Mermaid has.
func seqLayoutOptions(s *diagram.Sequence) seqOptions {
	o := seqOptions{Space: newSeqSpace(theme.Active().Tokens), Measure: seqLabelMeasurer{}}
	if s == nil {
		return o
	}
	st := s.Settings
	o.Wrap = st.Wrap.Or(false)
	o.NoFooter = !st.MirrorActors.Or(true)
	o.NumberAll = st.ShowSequenceNumbers.Or(false)
	o.HideUnused = st.HideUnusedParticipants.Or(false)
	return o
}

// seqFigure is the widget of a sequence diagram.
//
// The diagram is painted at its natural size into a layer and the layer is
// composited at the figure's zoom, as a graph's node frames are, so a click, a
// pan and the paint all read one mapping, local = (screen - origin) / zoom. At a
// zoom of 1 the layer goes to the screen pixel for pixel.
//
// **invariant:** the figure has no children; every position it draws, hit-tests
// or measures comes from lay, which is computed once and never changed.
// **invariant:** zoom is min(1, width / lay.Size.W), floored at seqMinZoom, and
// panX is within [0, lay.Size.W - width/zoom] whenever the figure is wider than
// the room it has, and zero otherwise.
// **invariant:** host.FollowLink is called only from the release of a press on
// a participant's head that did not travel, never while building, measuring or
// drawing.
type seqFigure struct {
	*core.BaseWidget
	seq     *diagram.Sequence
	lay     *seqLayout
	host    Host
	summary string
	hits    []seqHit
	painter *seqPainter

	zoom float64
	panX float64
	// origin is where the layer's top left corner lands on the screen.
	origin render.Point

	// layer is the diagram at its own size, shapes and (at zoom 1) texts;
	// textLayer holds the texts at the zoom, when it is not 1. Both are kept
	// until the theme, the zoom or the surface's backend changes.
	layer, textLayer canvas.Surface
	layerFor         *theme.Theme
	textZoom         float64
	baked            bool // layer holds the texts too

	pressed   bool
	press     render.Point
	panOrigin float64
	moved     bool
	hover     bool
}

// seqHit is a participant's head or footer that follows links.
type seqHit struct {
	rect  render.Rect
	links []diagram.SeqLink
}

func newSeqFigure(id string, s *diagram.Sequence, host Host, summary string) *seqFigure {
	f := &seqFigure{BaseWidget: core.NewBaseWidget(id), seq: s, host: host, summary: summary, zoom: 1}
	f.SetSelf(f)
	f.lay = layoutSequence(s, seqLayoutOptions(s))
	for _, c := range f.lay.Participants {
		if c.Participant == nil || len(linkedTargets(c.Participant.Links)) == 0 {
			continue
		}
		for _, h := range []struct {
			ok bool
			r  render.Rect
		}{{c.Header.Box.W > 0, c.Header.Box}, {c.HasFooter, c.Footer.Box}} {
			if h.ok {
				f.hits = append(f.hits, seqHit{rect: h.r, links: c.Participant.Links})
			}
		}
	}
	f.OnMouseDown = f.mouseDown
	f.OnMouseMove = f.mouseMove
	f.OnMouseUp = f.mouseUp
	f.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered {
			f.setHover(false)
		}
	}
	return f
}

// linkedTargets is the links of a participant that have somewhere to go.
func linkedTargets(links []diagram.SeqLink) []diagram.SeqLink {
	var out []diagram.SeqLink
	for _, l := range links {
		if normaliseHref(l.URL) != "" {
			out = append(out, l)
		}
	}
	return out
}

// TextSummary is the figure's accessible text: title, accessible title and
// description, then "Sequence diagram, 3 participants, 7 messages".
func (f *seqFigure) TextSummary() string { return f.summary }

// zoomFor is the zoom at maxW: the diagram fits the width, is never scaled up
// and never drops below seqMinZoom. A non-positive maxW means natural size.
func (f *seqFigure) zoomFor(maxW int) float64 {
	w := f.lay.Size.W
	if maxW <= 0 || w <= 0 {
		return 1
	}
	return math.Max(math.Min(1, float64(maxW)/float64(w)), seqMinZoom)
}

// Measure reports the whole diagram at the zoom that fits the offered width, at
// full height.
func (f *seqFigure) Measure(c render.Constraints) render.Size {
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

// Layout fixes the zoom for r and places the layer: centred when it fits, else
// at the left of the part panned to, and at the top.
func (f *seqFigure) Layout(r render.Rect) {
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
func (f *seqFigure) maxPan() float64 {
	return math.Max(0, float64(f.lay.Size.W)-float64(f.Bounds().W)/f.zoom)
}

func (f *seqFigure) clampPan() { f.panX = math.Max(0, math.Min(f.panX, f.maxPan())) }

// canPan reports whether the diagram is wider than the figure.
func (f *seqFigure) canPan() bool { return f.maxPan() > 0.5 }

// ScrollBy pans sideways when the diagram overflows, and passes everything else
// to the page.
func (f *seqFigure) ScrollBy(dx, dy int) (restX, restY int) {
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
func (f *seqFigure) CanScroll(_ render.Point, dx, dy int) bool { return dx != 0 && f.canPan() }

// ScrollsX reports that the figure pans its content sideways.
func (f *seqFigure) ScrollsX() bool { return true }

// ScrollsY: it never scrolls vertically; the page does.
func (f *seqFigure) ScrollsY() bool { return false }

func (f *seqFigure) relayout() {
	f.Layout(f.Bounds())
	f.Repaint()
}

// toLocal maps a screen point to the layer's space.
func (f *seqFigure) toLocal(p render.Point) render.Point {
	z := math.Max(f.zoom, 1e-9)
	return render.Point{X: int(math.Floor(float64(p.X-f.origin.X) / z)), Y: int(math.Floor(float64(p.Y-f.origin.Y) / z))}
}

// hitAt is the participant head under a screen point, or nil.
func (f *seqFigure) hitAt(p render.Point) *seqHit {
	lp := f.toLocal(p)
	for i := range f.hits {
		if f.hits[i].rect.ContainsPoint(lp) {
			return &f.hits[i]
		}
	}
	return nil
}

func (f *seqFigure) setHover(over bool) {
	if over == f.hover {
		return
	}
	f.hover = over
	if over {
		core.SetCursorShape(core.CursorShapePointer)
	} else {
		core.SetCursorShape(core.CursorShapeDefault)
	}
}

func (f *seqFigure) mouseDown(ev *core.MouseEvent) {
	if ev.Button != core.MouseButtonLeft && ev.Button != core.MouseButtonMiddle {
		return
	}
	if ev.Button == core.MouseButtonLeft && !f.canPan() && f.hitAt(ev.Pos) == nil {
		return // leave the press to the page
	}
	f.pressed, f.moved = true, false
	f.press, f.panOrigin = ev.Pos, f.panX
	dispatch.CaptureMouse(f)
	ev.Handled = true
}

func (f *seqFigure) mouseMove(ev *core.MouseMoveEvent) {
	if !f.pressed {
		f.setHover(f.hitAt(ev.Pos) != nil)
		return
	}
	dx := ev.Pos.X - f.press.X
	if !f.moved && render.AbsInt(dx) <= uiInt(seqClickSlop) && render.AbsInt(ev.Pos.Y-f.press.Y) <= uiInt(seqClickSlop) {
		return
	}
	f.moved = true
	if f.canPan() {
		f.panX = f.panOrigin - float64(dx)/math.Max(f.zoom, 1e-9)
		f.clampPan()
		f.relayout()
	}
}

func (f *seqFigure) mouseUp(ev *core.MouseEvent) {
	if !f.pressed {
		return
	}
	f.pressed = false
	dispatch.ReleaseMouse()
	if f.moved || ev.Button != core.MouseButtonLeft || f.host == nil {
		return
	}
	if h := f.hitAt(ev.Pos); h != nil {
		f.follow(h.links, ev.ScreenPos)
	}
}

// follow goes to the only link, or offers the links in a menu at at.
func (f *seqFigure) follow(links []diagram.SeqLink, at render.Point) {
	items := seqLinkItems(links, f.host)
	switch len(items) {
	case 0:
	case 1:
		items[0].OnClick()
	default:
		inputs.NewMenu(f.ID()+".links", items).Show(at)
	}
}

// seqLinkItems is a menu row for each of links that has somewhere to go, which
// follows it through host: its label, or the address when it has none.
func seqLinkItems(links []diagram.SeqLink, host Host) []menus.MenuItem {
	var items []menus.MenuItem
	for _, l := range linkedTargets(links) {
		href, label := normaliseHref(l.URL), l.Label
		if label == "" {
			label = href
		}
		items = append(items, menus.MenuItem{Label: label, OnClick: func() { host.FollowLink(href) }})
	}
	return items
}

// Draw paints the diagram: the page ground, then the layer at the zoom.
func (f *seqFigure) Draw(s canvas.Surface) {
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

// ensureLayers paints what is out of date: the shapes when the theme changed
// (or s cannot take the layer), the texts when the theme or the zoom did.
//
// The shapes are scaled with the layer, which is exact for lines and fills to
// within the filter; the texts are drawn at the zoom, not scaled, because a
// letter scaled down is soft, and one drawn at its size is not.
func (f *seqFigure) ensureLayers(s canvas.Surface, tk theme.Tokens) {
	sz := f.lay.Size
	// A layer that has its texts in it serves zoom 1 only.
	fresh := f.layer == nil || f.layerFor != theme.Active() || !ownsLayer(s, f.layer) || f.baked != (f.zoom == 1)
	if fresh {
		f.layer = s.NewLayer(sz.W, sz.H)
		f.layerFor, f.baked = theme.Active(), f.zoom == 1
		f.painter = newSeqPainter(f.lay, f.seq, tk)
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

// ownsLayer reports whether layer can be composited onto s: it is the right
// size, and s's backend made it. The same widget may be drawn on the live
// surface and later on a CPU one (a document export), and a layer is a no-op
// on a backend that did not make it.
func ownsLayer(s, layer canvas.Surface) bool {
	if lo, ok := s.(canvas.LayerOwner); ok && !lo.OwnsLayer(layer) {
		return false
	}
	return true
}
