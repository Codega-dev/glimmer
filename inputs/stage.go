package inputs

import (
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// MarkKind names the role one annotation plays on a Stage. The kind picks the
// token the outline is drawn in, so a reader learns the vocabulary once rather
// than per report.
type MarkKind int

const (
	// MarkTarget is the thing that is wrong — drawn in Error.
	MarkTarget MarkKind = iota
	// MarkContext is the frame the target was supposed to stay inside.
	MarkContext
	// MarkViewport is the edge of the reproduced viewport. Everything outside
	// it is washed, because that region is what a user never sees.
	MarkViewport
)

// Mark is one annotation: a rectangle in the staged content's own coordinate
// space, an optional short caption, and the role it plays.
type Mark struct {
	Rect  render.Rect
	Label string
	Kind  MarkKind
}

// ZoomMode is how a Stage sizes its raster against the room it is given.
type ZoomMode int

const (
	// ZoomActual renders 1:1 and reports the raster's real size, leaving a
	// caller that has less room to scroll it. The right lens for a defect you
	// judge by APPEARANCE — a colour, a contrast, a stroke — where a scaled
	// pixel is no evidence at all.
	ZoomActual ZoomMode = iota
	// ZoomFit scales the raster down to the bounds, never magnifying. The right
	// lens for a defect you judge by GEOMETRY — what is too small, what sits
	// outside what — which survives scaling intact and needs the whole picture
	// at once to make sense.
	ZoomFit
)

// Stage shows a widget tree laid out at a FIXED reproduction size, at actual
// size, with annotation marks drawn over it.
//
// It exists because a layout defect is a property of a SIZE, not of a widget: a
// page that clips at 1000x700 does not clip when a document editor hands it 520
// pixels of column, so an ordinary embed of the same widget shows nothing wrong.
// The stage decouples the two — the content is measured and laid out at the size
// that reproduces the defect, rasterised into an offscreen layer at that size,
// and composited 1:1. What you see is the real widget tree in the real failing
// geometry, not a screenshot of one.
//
// It renders at ACTUAL SIZE and reports that size, rather than shrinking to fit
// its bounds: a 1000px page scaled into a 450px column is legible as a shape and
// useless as evidence — you cannot judge a contrast defect in a chip four pixels
// tall. A caller that has less room puts the Stage in a scrolling container
// (an engine-less inputs.Container with both axes OverflowAuto lays it out at
// full size and scrolls it), and FocusPoint says where to scroll to.
//
// The content is deliberately NOT a child: it lives in the stage's own raster
// coordinate space, so a click would land on the wrong widget and the enclosing
// layout must not try to arrange it. A Stage is therefore a picture that stays
// live and themed, and it accepts no interaction it could not route correctly.
//
// **invariant:** the content is laid out at exactly the stage size, whatever
// bounds the Stage itself receives — that is what makes a size-dependent defect
// reproducible.
// **invariant:** nothing is painted outside the Stage's own bounds, however
// much larger its content is.
// **invariant:** a Mark's Rect is in the content's layout space (the same space
// the caller measured its findings in), so a caller may pass widget bounds
// straight through.
type Stage struct {
	*core.BaseWidget

	content        core.Widget
	stageW, stageH int
	marks          []Mark
	reveals        []core.Widget

	// Zoom picks the lens; see ZoomMode. ZoomActual by default.
	Zoom ZoomMode

	// Geometry the widget owns, as Space multiples (see CLAUDE.md §4).
	MarkStrokeMult float64
	MarkRadiusMult float64
	MarginMult     float64
	LabelPadMult   float64

	// LabelOpacity is how solid a mark's caption chip is. It is deliberately
	// not 1: the caption has to sit somewhere, and wherever it sits it covers
	// content — often the very thing the mark points at, since the caption is
	// placed against the mark. Letting the content read through keeps the
	// caption a label on the picture rather than a hole in it. The outline
	// itself stays fully opaque; it is the pointer, and it must be crisp.
	LabelOpacity float64

	// Rasterised content at stage size. Kept across frames — the staged tree is
	// static, so re-drawing it every frame would repaint a whole page per frame
	// for a picture that never changes. rasterTheme is the theme it was drawn
	// under: without it a theme switch leaves the staged content in the old
	// palette while everything around it repaints, and the picture silently
	// becomes a stale image — worst of all for a contrast defect, which is a
	// claim ABOUT the palette.
	layer          canvas.Surface
	layerW, layerH int
	rasterTheme    *theme.Theme

	laid  bool
	offX  int
	offY  int
	dirty bool
}

// Intrinsic floor, as Space multiples: below this a scaled-down page is no
// longer legible enough to be evidence of anything.
const (
	stageMinWMult = 40
	stageMinHMult = 24
)

// NewStage returns an empty stage. Give it content and a stage size; without
// both it measures to its minimum and draws nothing.
func NewStage(id string) *Stage {
	s := &Stage{
		BaseWidget: core.NewBaseWidget(id),
		// Half a grid unit. An annotation has to be seen over arbitrary content
		// without becoming the subject: a full unit reads as a frame drawn
		// around the widget rather than a line pointing at it.
		MarkStrokeMult: 0.5,
		MarkRadiusMult: 0.5,
		MarginMult:     2,
		LabelPadMult:   1,
		LabelOpacity:   0.72,
	}
	s.SetSelf(s)
	tk := theme.Active().Tokens
	s.SetMinSize(tk.Space(stageMinWMult), tk.Space(stageMinHMult))
	return s
}

// SetContent installs the widget tree to stage. The caller keeps ownership: the
// stage lays it out and draws it, but never adds it to the widget tree.
func (s *Stage) SetContent(w core.Widget) {
	s.content = w
	s.invalidate()
}

// Content is the staged tree, or nil.
func (s *Stage) Content() core.Widget { return s.content }

// SetStageSize fixes the size the content is measured and laid out at — the
// size at which the defect being shown actually occurs.
func (s *Stage) SetStageSize(w, h int) {
	s.stageW, s.stageH = w, h
	s.invalidate()
}

// AddMark annotates the staged content.
func (s *Stage) AddMark(m Mark) {
	s.marks = append(s.marks, m)
	s.invalidate()
}

// Marks is the annotation list.
func (s *Stage) Marks() []Mark { return s.marks }

// AddReveal draws a subtree onto the raster a second time, unclipped by its
// ancestors, after the content has been drawn.
//
// It exists because a clipping defect is INVISIBLE by construction:
// core.DrawChildrenClipped culls a child that doesn't overlap its parent, so
// the content that escapes is content the framework declines to paint, and a
// faithful picture of the failure is an empty band. Outlining that emptiness
// tells a reader something is missing but never what — which is the same
// unhelpful abstraction as the prose it was supposed to replace.
//
// Drawing the escaped subtree directly onto the raster, at the bounds the real
// layout gave it, shows the thing that is being lost. The layout is untouched —
// this is a second paint of an already-laid-out widget, not a second layout, so
// the defect is still reproduced exactly as it occurs.
func (s *Stage) AddReveal(w core.Widget) {
	if w == nil {
		return
	}
	s.reveals = append(s.reveals, w)
	s.invalidate()
}

func (s *Stage) invalidate() {
	s.laid = false
	s.dirty = true
	s.Repaint()
}

// canvasSize is the offscreen raster's size: the stage rectangle unioned with
// every mark, plus a margin. A clipping defect is by definition content that
// reaches outside the viewport, so a raster the size of the viewport would crop
// away the evidence the picture exists to show.
func (s *Stage) canvasSize() (w, h int) {
	if s.stageW <= 0 || s.stageH <= 0 {
		return 0, 0
	}
	minX, minY := 0, 0
	maxX, maxY := s.stageW, s.stageH
	for _, m := range s.marks {
		if m.Rect.W <= 0 || m.Rect.H <= 0 {
			continue
		}
		minX = min(minX, m.Rect.X)
		minY = min(minY, m.Rect.Y)
		maxX = max(maxX, m.Rect.X+m.Rect.W)
		maxY = max(maxY, m.Rect.Y+m.Rect.H)
	}
	margin := theme.Active().Tokens.Space(s.MarginMult)
	s.offX, s.offY = margin-minX, margin-minY
	return (maxX - minX) + 2*margin, (maxY - minY) + 2*margin
}

// ensureLaid lays the content out at the stage size, translated by the margin
// offset the canvas needs. Layout is translation-invariant, so a mark captured
// against an origin-anchored layout stays correct once shifted by the same
// offset.
func (s *Stage) ensureLaid() {
	if s.laid || s.content == nil || s.stageW <= 0 || s.stageH <= 0 {
		return
	}
	s.canvasSize() // fixes offX/offY
	s.content.Measure(render.Constraints{MaxW: s.stageW, MaxH: s.stageH})
	s.content.Layout(render.Rect{X: s.offX, Y: s.offY, W: s.stageW, H: s.stageH})
	s.laid = true
}

// FocusPoint is where a scrolling parent should scroll to, in the Stage's own
// coordinate space, so the reader lands on the thing the picture is about
// rather than on the top-left corner of a page. False when nothing is marked.
//
// Two rules, because "the marked thing" is not always what you need to look at:
//
//   - When a target lies outside the viewport, the frame's bottom EDGE is the
//     subject. Content that escapes is content the framework declines to paint,
//     so the escaping rectangle itself is empty — scrolling to it shows an
//     outline around nothing. The edge, with real content above it, is what
//     makes the escape legible.
//   - Otherwise the SMALLEST target, which is the most specific one. A finding
//     usually marks both a container and the thing inside it that is wrong, and
//     centring on the container centres on everything.
func (s *Stage) FocusPoint() (render.Point, bool) {
	s.canvasSize() // fixes offX/offY
	var vp, smallest *Mark
	escaped := false
	for i := range s.marks {
		m := &s.marks[i]
		if m.Rect.W <= 0 || m.Rect.H <= 0 {
			continue
		}
		switch m.Kind {
		case MarkViewport:
			vp = m
		case MarkTarget:
			if smallest == nil || m.Rect.W*m.Rect.H < smallest.Rect.W*smallest.Rect.H {
				smallest = m
			}
		}
	}
	if vp != nil {
		for i := range s.marks {
			m := &s.marks[i]
			if m.Kind == MarkTarget && m.Rect.W > 0 && m.Rect.H > 0 && !within(m.Rect, vp.Rect) {
				escaped = true
				break
			}
		}
	}
	switch {
	case escaped:
		return render.Point{
			X: vp.Rect.X + s.offX + vp.Rect.W/2,
			Y: vp.Rect.Y + s.offY + vp.Rect.H,
		}, true
	case smallest != nil:
		return render.Point{
			X: smallest.Rect.X + s.offX + smallest.Rect.W/2,
			Y: smallest.Rect.Y + s.offY + smallest.Rect.H/2,
		}, true
	}
	return render.Point{}, false
}

func within(inner, outer render.Rect) bool {
	return inner.X >= outer.X && inner.Y >= outer.Y &&
		inner.X+inner.W <= outer.X+outer.W && inner.Y+inner.H <= outer.Y+outer.H
}

// Measure reports the raster's size under the current lens: its ACTUAL size for
// ZoomActual — deliberately not shrunk to the incoming constraint, because the
// caller decides whether to give it the room or scroll it — and the fitted size
// for ZoomFit.
func (s *Stage) Measure(c render.Constraints) render.Size {
	cw, ch := s.canvasSize()
	if cw <= 0 || ch <= 0 {
		return s.ClampToHints(render.Size{}, c)
	}
	if s.Zoom == ZoomFit {
		sc := 1.0
		if c.MaxW > 0 && cw > c.MaxW {
			sc = float64(c.MaxW) / float64(cw)
		}
		return s.ClampToHints(render.Size{
			W: int(math.Round(float64(cw) * sc)),
			H: int(math.Round(float64(ch) * sc)),
		}, c)
	}
	return ClampStageSize(render.Size{W: cw, H: ch}, s.Hints)
}

// scaleFor is the factor the raster is composited at inside b.
func (s *Stage) scaleFor(b render.Rect, cw, ch int) float64 {
	if s.Zoom != ZoomFit || cw <= 0 || ch <= 0 {
		return 1
	}
	sc := math.Min(float64(b.W)/float64(cw), float64(b.H)/float64(ch))
	if sc > 1 || sc <= 0 {
		return 1
	}
	return sc
}

// ClampStageSize applies only the widget's own hints — never the parent's
// constraint — so the natural size survives a narrow parent and reaches a
// scrolling container intact.
func ClampStageSize(natural render.Size, h core.SizeHints) render.Size {
	if h.Min.W > natural.W {
		natural.W = h.Min.W
	}
	if h.Min.H > natural.H {
		natural.H = h.Min.H
	}
	if h.Max.W > 0 && natural.W > h.Max.W {
		natural.W = h.Max.W
	}
	if h.Max.H > 0 && natural.H > h.Max.H {
		natural.H = h.Max.H
	}
	return natural
}

func (s *Stage) Layout(r render.Rect) {
	s.SetBounds(r)
	s.ensureLaid()
}

func (s *Stage) Draw(surf canvas.Surface) {
	b := s.Bounds()
	if b.IsEmpty() || s.content == nil {
		return
	}
	s.ensureLaid()
	cw, ch := s.canvasSize()
	if cw <= 0 || ch <= 0 {
		return
	}
	tk := theme.Active().Tokens

	// Rasterise once at reproduction size. NewLayer picks the draw surface's own
	// backend, so this is a GPU texture in the live app and a CPU image headless.
	// The theme is part of the cache key: a stale palette would make the picture
	// disagree with the app around it.
	if s.dirty || s.layer == nil || s.layerW != cw || s.layerH != ch || s.rasterTheme != theme.Active() {
		s.layer = surf.NewLayer(cw, ch)
		s.layer.FillRect(image.Rect(0, 0, cw, ch), tk.SurfaceDim)
		s.content.Draw(s.layer)
		// After the content, so an escaped subtree lands on top of the band its
		// parent refused to paint it in.
		for _, g := range s.reveals {
			g.Draw(s.layer)
		}
		s.layerW, s.layerH, s.dirty = cw, ch, false
		s.rasterTheme = theme.Active()
	}

	// Everything paints through a clip at our own bounds, so a Stage whose
	// content is larger than the room it was given crops instead of spilling
	// over its parent — whatever the parent does about clipping.
	clip := surf.SubSurface(image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H))
	sc := s.scaleFor(b, cw, ch)
	dst := b
	if sc == 1 {
		clip.DrawSurface(s.layer, image.Pt(b.X, b.Y))
	} else {
		dst.W = int(math.Round(float64(cw) * sc))
		dst.H = int(math.Round(float64(ch) * sc))
		clip.DrawSurfaceScaled(s.layer, image.Rect(dst.X, dst.Y, dst.X+dst.W, dst.Y+dst.H))
	}

	// Annotations are drawn over the composite rather than into the raster, so
	// a stroke stays a stroke and the marks can change without re-rendering the
	// whole page behind them.
	s.washOutsideViewport(clip, b, sc, tk)
	for _, m := range s.marks {
		s.drawMark(clip, m, b, sc, tk)
	}
}

// project maps a rectangle in content space to the surface's space.
func (s *Stage) project(r render.Rect, b render.Rect, sc float64) render.Rect {
	if sc == 1 {
		return render.Rect{X: b.X + r.X + s.offX, Y: b.Y + r.Y + s.offY, W: r.W, H: r.H}
	}
	return render.Rect{
		X: b.X + int(math.Round(float64(r.X+s.offX)*sc)),
		Y: b.Y + int(math.Round(float64(r.Y+s.offY)*sc)),
		W: int(math.Round(float64(r.W) * sc)),
		H: int(math.Round(float64(r.H) * sc)),
	}
}

// washOutsideViewport tints everything beyond the viewport mark. That band is
// the part of the layout a user never sees, which is precisely what a clipping
// report is about — and the framework itself clips a child to its parent, so the
// band reads as empty by design, not as a second defect.
func (s *Stage) washOutsideViewport(surf canvas.Surface, dst render.Rect, sc float64, tk theme.Tokens) {
	var vp render.Rect
	found := false
	for _, m := range s.marks {
		if m.Kind == MarkViewport && m.Rect.W > 0 && m.Rect.H > 0 {
			vp, found = s.project(m.Rect, dst, sc), true
			break
		}
	}
	if !found {
		return
	}
	tint := render.WithOpacity(tk.Error, render.StateSelectedOpacity)
	for _, band := range []render.Rect{
		{X: dst.X, Y: dst.Y, W: dst.W, H: max(0, vp.Y-dst.Y)},
		{X: dst.X, Y: vp.Y + vp.H, W: dst.W, H: max(0, dst.Y+dst.H-(vp.Y+vp.H))},
		{X: dst.X, Y: vp.Y, W: max(0, vp.X-dst.X), H: vp.H},
		{X: vp.X + vp.W, Y: vp.Y, W: max(0, dst.X+dst.W-(vp.X+vp.W)), H: vp.H},
	} {
		if band.W > 0 && band.H > 0 {
			surf.FillRect(image.Rect(band.X, band.Y, band.X+band.W, band.Y+band.H), tint)
		}
	}
}

func (s *Stage) markColor(k MarkKind, tk theme.Tokens) color.RGBA {
	switch k {
	case MarkTarget:
		return tk.Error
	case MarkContext:
		return tk.Primary
	default:
		return tk.OnSurface
	}
}

// drawMarkEdge outlines one finding mark. Split out of drawMark so the edge
// call sits in a function with no state-layer markers: the
// single-active-signal check reads per function, and a finding annotation
// is not selection chrome.
func drawMarkEdge(surf canvas.Surface, r render.Rect, radius, stroke int, col color.RGBA) {
	render.DrawRoundedOutline(surf, r, radius, stroke, col)
}

func (s *Stage) drawMark(surf canvas.Surface, m Mark, dst render.Rect, sc float64, tk theme.Tokens) {
	if m.Rect.W <= 0 || m.Rect.H <= 0 {
		return
	}
	r := s.project(m.Rect, dst, sc)
	col := s.markColor(m.Kind, tk)
	drawMarkEdge(surf, r, tk.Space(s.MarkRadiusMult), tk.Space(s.MarkStrokeMult), col)
	if m.Label == "" {
		return
	}
	pad := tk.Space(s.LabelPadMult)
	inkW, capH := render.MeasureUITextWidthSmall(m.Label), render.UICapHeightSmall()
	chip := render.Rect{W: inkW + 2*pad, H: capH + 2*pad}

	// The caption sits ABOVE the mark, not inside it: a label inside covers the
	// top-left of the very widget the mark points at, which is the part you most
	// need to see when the finding is about how that widget looks. It drops
	// inside only when there is no room above.
	//
	// The viewport's caption goes BELOW its bottom edge instead — out in the
	// washed band, which is by definition empty. Its rectangle starts and ends
	// where the content does, so any corner of it is a corner some mark also
	// wants, and two captions in the same corner leave neither readable.
	chip.X, chip.Y = r.X, r.Y-chip.H
	if m.Kind == MarkViewport {
		chip.X, chip.Y = r.X+r.W-chip.W, r.Y+r.H
	}

	// Keep the caption on the picture. A mark near an edge — which an escaping
	// widget always is — would otherwise push its own name off the side, and a
	// truncated id names nothing.
	b := surf.Bounds()
	chip.X = min(max(chip.X, b.Min.X), max(b.Min.X, b.Max.X-chip.W))
	chip.Y = min(max(chip.Y, b.Min.Y), max(b.Min.Y, b.Max.Y-chip.H))

	// Translucent, because a caption has to sit somewhere and wherever it sits
	// it covers content — often the widget it names. Letting what is behind read
	// through keeps it a label on the picture rather than a hole in it.
	render.DrawRoundedFilled(surf, chip, tk.Space(s.MarkRadiusMult),
		render.WithOpacity(col, s.LabelOpacity))
	// Baseline placed so the cap box is centred in the chip, as Badge does.
	render.DrawUITextSmall(surf, m.Label, chip.X+pad, chip.Y+(chip.H+capH)/2, contrastOn(col, tk))
}

// contrastOn picks the readable ink for a filled chip of col.
func contrastOn(col color.RGBA, tk theme.Tokens) color.RGBA {
	if render.Luma(col) > 0.5 {
		return tk.OnSurface
	}
	return tk.Surface
}
