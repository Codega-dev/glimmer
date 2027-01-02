package slideedit

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/slides"
	"github.com/ricochet2200/glimmer/slidescript"
	"github.com/ricochet2200/glimmer/theme"
)

const (
	dragThreshold = 2.0  // canvas units a press may stray and still be a click
	minOverlay    = 16.0 // canvas units a region or callout keeps
	turnSnap      = 15.0 // degrees, with Shift
	nudge         = 0.01 // of the slide, for an arrow key

	// In grid units.
	stageInsetUnits = 4
	handleUnits     = 2.5
	turnArmUnits    = 5
)

// handle is a part of the selection's frame that can be dragged.
type handle int

const (
	noHandle handle = iota
	moveHandle
	resizeHandle
	turnHandle
	cropHandle
)

// gesture is one press on the stage until its release.
type gesture struct {
	handle  handle
	x, y    float64 // where it began, in canvas units
	source  string  // the deck when it began
	over    slides.Overlay
	crop    slidescript.Rect // the kept part of the picture when it began
	dx, dy  int              // the side of the crop held: -1, 0 or 1
	snap    bool
	moved   bool
	pressed Selection
}

// stage is the slide being edited, with the frame of what is selected on it.
//
// **invariant:** while something is dragged the deck shows the change, and the
// change is reported once, when it is let go; a cancelled press puts the deck
// back.
type stage struct {
	*core.BaseWidget
	ed    *DeckEditor
	slide *slides.Slide
	// whole shows the picture uncropped while its crop is set.
	whole     *slides.Slide
	wholeShow *slides.Show

	drag    *gesture
	hovered slides.Overlay
	hovers  bool
}

func newStage(id string, ed *DeckEditor) *stage {
	s := &stage{BaseWidget: core.NewBaseWidget(id), ed: ed, wholeShow: slides.NewShow(ed.flavor)}
	s.SetSelf(s)
	s.Focusable = true
	s.SetMinSize(160, stageMinH)
	s.slide = slides.NewSlide(id+"-slide", ed.Show())
	s.whole = slides.NewSlide(id+"-whole", s.wholeShow)
	for _, sl := range []*slides.Slide{s.slide, s.whole} {
		sl.Inert = true
		s.AddChild(sl)
	}
	s.OnMouseDown = s.press
	s.OnMouseMove = s.move
	s.OnMouseUp = s.release
	s.OnHover = func(e *core.HoverEvent) {
		if !e.Entered {
			s.hovers = false
			s.Repaint()
		}
	}
	s.OnKeyDown = s.key
	s.OnFocus = func(*core.FocusEvent) { s.Repaint() }
	s.AddUnmountCancel(ed.Show().Subscribe(s.Repaint))
	return s
}

// Measure is all the room there is.
func (s *stage) Measure(c render.Constraints) render.Size {
	return s.ClampToHints(render.Size{W: max(1, c.MaxW), H: max(1, c.MaxW*slides.CanvasH/slides.CanvasW)}, c)
}

func (s *stage) Layout(b render.Rect) {
	s.SetBounds(b)
	pad := theme.Active().Tokens.Space(stageInsetUnits)
	in := render.Rect{X: b.X + pad, Y: b.Y + pad, W: max(1, b.W-2*pad), H: max(1, b.H-2*pad)}
	s.slide.Layout(in)
	s.whole.Layout(in)
}

func (s *stage) scale() float64 { return max(1e-6, float64(s.slide.SlideRect().W)/slides.CanvasW) }

// at is a pixel of the window as a point of the canvas, and pixel the reverse.
func (s *stage) at(p render.Point) (x, y float64) {
	r, k := s.slide.SlideRect(), s.scale()
	return float64(p.X-r.X) / k, float64(p.Y-r.Y) / k
}

func (s *stage) pixel(x, y float64) (float32, float32) {
	r, k := s.slide.SlideRect(), s.scale()
	return float32(float64(r.X) + x*k), float32(float64(r.Y) + y*k)
}

// units is a length in grid units as one of the canvas.
func (s *stage) units(n float64) float64 { return float64(theme.Active().Tokens.Space(n)) / s.scale() }

func (s *stage) drawn() *slides.Drawn { return s.ed.Show().Slide(s.ed.index) }

// overlays are the ones the step shown lets see, the topmost first.
func (s *stage) overlays() []slides.Overlay {
	d := s.drawn()
	if d == nil {
		return nil
	}
	all := d.Overlays()
	nodes := s.ed.Show().Deck().Slides[s.ed.index].Nodes
	var out []slides.Overlay
	for i := len(all) - 1; i >= 0; i-- {
		if o := all[i]; o.Kind != slidescript.KindNode || nodes[o.Index].Step <= s.slide.Step() {
			out = append(out, o)
		}
	}
	return out
}

// selected is the frame of the selected overlay.
func (s *stage) selected() (slides.Overlay, bool) {
	sel := s.ed.sel
	if sel.Kind == SelectOverlay && s.drawn() != nil {
		for _, o := range s.drawn().Overlays() {
			if o.Kind == sel.Overlay && o.Index == sel.Index {
				return o, true
			}
		}
	}
	return slides.Overlay{}, false
}

// pick is what a click at (x, y) selects.
func (s *stage) pick(x, y float64) Selection {
	for _, o := range s.overlays() {
		// A spotlight dims all the slide, but only its hole is its own.
		if o.Within(x, y, 0) {
			return Selection{Kind: SelectOverlay, Overlay: o.Kind, Index: o.Index}
		}
	}
	d := s.drawn()
	if d == nil {
		return Selection{}
	}
	inside := func(b slidescript.Rect) bool { return x >= b.X && y >= b.Y && x < b.X+b.W && y < b.Y+b.H }
	for _, p := range d.Pictures(s.ed.layout()) {
		if inside(p.Box) {
			return Selection{Kind: SelectPicture, Index: p.Index}
		}
	}
	for _, t := range d.Texts() {
		if inside(t.Box) {
			return Selection{Kind: SelectText, Text: t.Region, Index: t.Index}
		}
	}
	return Selection{}
}

// ── Handles ─────────────────────────────────────────────────────────────────

func (s *stage) resizePoint(o slides.Overlay) (x, y float64) {
	return o.Turned(o.Box.X+o.Box.W, o.Box.Y+o.Box.H)
}

// turnPoint is on an arm above the frame, or below it where the slide's edge is
// too near.
func (s *stage) turnPoint(o slides.Overlay) (x, y float64) {
	arm := s.units(turnArmUnits)
	x, y = o.Turned(o.Box.X+o.Box.W/2, o.Box.Y-arm)
	if y < 0 {
		x, y = o.Turned(o.Box.X+o.Box.W/2, o.Box.Y+o.Box.H+arm)
	}
	return x, y
}

func (s *stage) near(x, y, hx, hy float64) bool {
	return math.Hypot(x-hx, y-hy) <= s.units(handleUnits)
}

// handleAt is the handle of the selected overlay under (x, y).
func (s *stage) handleAt(x, y float64) (handle, slides.Overlay) {
	o, ok := s.selected()
	if !ok {
		return noHandle, o
	}
	if hx, hy := s.resizePoint(o); s.near(x, y, hx, hy) {
		return resizeHandle, o
	}
	if hx, hy := s.turnPoint(o); s.near(x, y, hx, hy) {
		return turnHandle, o
	}
	if o.Within(x, y, 0) {
		return moveHandle, o
	}
	return noHandle, o
}

// kept is the part of the background the crop leaves, on the uncropped slide.
func (s *stage) kept() slidescript.Rect {
	r := s.ed.crop().Rect()
	return slidescript.Rect{X: r.X * slides.CanvasW, Y: r.Y * slides.CanvasH, W: r.W * slides.CanvasW, H: r.H * slides.CanvasH}
}

var cropSides = [...][2]int{{-1, -1}, {0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}}

func cropPoint(r slidescript.Rect, side [2]int) (x, y float64) {
	return r.X + r.W*float64(side[0]+1)/2, r.Y + r.H*float64(side[1]+1)/2
}

// ── The pointer ─────────────────────────────────────────────────────────────

func (s *stage) press(e *core.MouseEvent) {
	if e.Button != core.MouseButtonLeft || s.drawn() == nil || !s.ed.canEdit() {
		return
	}
	e.Handled = true
	dispatch.SetFocus(s)
	x, y := s.at(e.Pos)
	g := &gesture{x: x, y: y, source: s.ed.source, snap: e.Modifiers&core.ModShift != 0}
	if s.ed.cropping {
		g.crop = s.kept()
		for _, side := range cropSides {
			if hx, hy := cropPoint(g.crop, side); s.near(x, y, hx, hy) {
				g.handle, g.dx, g.dy = cropHandle, side[0], side[1]
				break
			}
		}
		if k := g.crop; g.handle == noHandle && x >= k.X && y >= k.Y && x < k.X+k.W && y < k.Y+k.H {
			g.handle = cropHandle
		}
	} else {
		g.handle, g.over = s.handleAt(x, y)
		if g.handle == noHandle {
			g.pressed = s.pick(x, y)
			s.ed.Select(g.pressed)
			if g.pressed.Kind == SelectOverlay {
				g.handle, g.over = moveHandle, first(s.selected())
			}
		} else {
			g.pressed = s.ed.sel
		}
	}
	s.drag = g
	dispatch.CaptureMouse(s)
	s.Repaint()
}

func first(o slides.Overlay, _ bool) slides.Overlay { return o }

func (s *stage) move(e *core.MouseMoveEvent) {
	x, y := s.at(e.Pos)
	g := s.drag
	if g == nil {
		s.hover(x, y)
		return
	}
	e.Handled = true
	if g.handle == noHandle || !g.moved && math.Hypot(x-g.x, y-g.y) < dragThreshold/min(1, s.scale()) {
		return
	}
	g.moved = true
	s.point(g.handle, g.dx, g.dy)
	s.ed.preview(s.dragged(g, x, y))
}

func (s *stage) release(e *core.MouseEvent) {
	g := s.drag
	if g == nil || e.Button != core.MouseButtonLeft {
		return
	}
	e.Handled = true
	s.drag = nil
	dispatch.ReleaseMouse()
	switch {
	case e.Canceled:
		s.ed.preview(g.source)
	case g.moved:
		x, y := s.at(e.Pos)
		s.ed.commit(s.dragged(g, x, y))
	case !s.ed.cropping && (g.pressed.callout() || g.pressed.Kind == SelectText):
		s.ed.editText()
	}
	s.Repaint()
}

// hover shows what a press would take hold of.
func (s *stage) hover(x, y float64) {
	if !s.ed.canEdit() {
		return
	}
	if s.ed.cropping {
		k := s.kept()
		for _, side := range cropSides {
			if hx, hy := cropPoint(k, side); s.near(x, y, hx, hy) {
				s.point(cropHandle, side[0], side[1])
				return
			}
		}
		if x >= k.X && y >= k.Y && x < k.X+k.W && y < k.Y+k.H {
			s.point(moveHandle, 0, 0)
		}
		return
	}
	if h, _ := s.handleAt(x, y); h != noHandle {
		s.point(h, 0, 0)
		return
	}
	had, was := s.hovers, s.hovered
	s.hovers = false
	for _, o := range s.overlays() {
		if o.Within(x, y, 0) {
			s.hovers, s.hovered = true, o
			core.SetCursorShape(core.CursorShapeMove)
			break
		}
	}
	if !s.hovers && s.pick(x, y).Kind != SelectSlide {
		core.SetCursorShape(core.CursorShapePointer)
	}
	if had != s.hovers || was != s.hovered {
		s.Repaint()
	}
}

func (s *stage) point(h handle, dx, dy int) {
	shape := core.CursorShapeMove
	switch {
	case h == resizeHandle && s.ed.sel.callout(), h == cropHandle && dy == 0 && dx != 0:
		shape = core.CursorShapeEWResize
	case h == cropHandle && dx == 0 && dy != 0:
		shape = core.CursorShapeNSResize
	case h == turnHandle:
		shape = core.CursorShapePointer
	}
	core.SetCursorShape(shape)
}

// dragged is the deck with what g holds dragged to (x, y).
func (s *stage) dragged(g *gesture, x, y float64) string {
	dx, dy := x-g.x, y-g.y
	i, o := s.ed.index, g.over
	set := func(patches ...slidescript.AttrPatch) string {
		return slidescript.SetElementAttrs(g.source, i, o.Kind, o.Index, patches...)
	}
	switch g.handle {
	case moveHandle:
		b := o.Box
		b.X = clamp(b.X+dx, 0, slides.CanvasW-b.W)
		b.Y = clamp(b.Y+dy, 0, slides.CanvasH-b.H)
		w := s.drawn().Written(o.Kind, b)
		return set(slidescript.AttrPatch{Key: "x", Value: percent(w.X)}, slidescript.AttrPatch{Key: "y", Value: percent(w.Y)})
	case resizeHandle:
		// The pointer moves the corner along the overlay's own sides.
		sin, cos := math.Sincos(-o.Angle)
		dx, dy = dx*cos-dy*sin, dx*sin+dy*cos
		b := o.Box
		b.W = clamp(b.W+dx, minOverlay, slides.CanvasW-b.X)
		b.H = clamp(b.H+dy, minOverlay, slides.CanvasH-b.Y)
		w := s.drawn().Written(o.Kind, b)
		if o.Kind == slidescript.KindNode {
			return set(slidescript.AttrPatch{Key: "width", Value: percent(w.W)}) // as high as its text
		}
		return set(slidescript.AttrPatch{Key: "w", Value: percent(w.W)}, slidescript.AttrPatch{Key: "h", Value: percent(w.H)})
	case turnHandle:
		cx, cy := o.Box.X+o.Box.W/2, o.Box.Y+o.Box.H/2
		turn := math.Atan2(y-cy, x-cx) - math.Atan2(g.y-cy, g.x-cx)
		deg := (o.Angle + turn) * 180 / math.Pi
		if g.snap {
			deg = math.Round(deg/turnSnap) * turnSnap
		}
		return set(slidescript.AttrPatch{Key: "rotate", Value: degrees(deg)})
	case cropHandle:
		return slidescript.SetSlideCrop(g.source, i, cropDragged(g, dx/slides.CanvasW, dy/slides.CanvasH))
	}
	return g.source
}

// cropDragged is the crop with the side g holds moved, or all of it when it
// holds the middle.
func cropDragged(g *gesture, dx, dy float64) *slidescript.Crop {
	l, t := g.crop.X/slides.CanvasW, g.crop.Y/slides.CanvasH
	r, b := 1-l-g.crop.W/slides.CanvasW, 1-t-g.crop.H/slides.CanvasH
	if g.dx == 0 && g.dy == 0 {
		dx, dy = clamp(dx, -l, r), clamp(dy, -t, b)
		l, r, t, b = l+dx, r-dx, t+dy, b-dy
	}
	switch g.dx {
	case -1:
		l += dx
	case 1:
		r -= dx
	}
	switch g.dy {
	case -1:
		t += dy
	case 1:
		b -= dy
	}
	return cropOf(t, r, b, l)
}

// cropOf is the crop trimming each side by that much, nil for none.
func cropOf(top, right, bottom, left float64) *slidescript.Crop {
	var c *slidescript.Crop
	for _, side := range []struct {
		name string
		v    float64
	}{{"top", top}, {"right", right}, {"bottom", bottom}, {"left", left}} {
		if side.v >= 0.0005 {
			if c == nil {
				c = &slidescript.Crop{}
			}
			c = c.With(side.name, side.v)
		}
	}
	return c
}

func clamp(v, low, high float64) float64 { return max(low, min(v, max(low, high))) }

// degrees writes an angle as whole degrees between -180 and 180.
func degrees(deg float64) string {
	deg = math.Round(math.Remainder(deg, 360))
	return strconv.FormatFloat(deg+0, 'f', -1, 64) + "deg"
}

// ── Keys ────────────────────────────────────────────────────────────────────

func (s *stage) key(e *core.KeyEvent) {
	if s.drag != nil && e.Key == core.KeyEscape {
		s.ed.preview(s.drag.source)
		s.drag, e.Handled = nil, true
		dispatch.ReleaseMouse()
		return
	}
	o, ok := s.selected()
	dx, dy := 0.0, 0.0
	switch e.Key {
	case core.KeyEscape:
		if s.ed.cropping {
			s.ed.setCropping(false)
		} else if s.ed.sel.Kind != SelectSlide {
			s.ed.Select(Selection{})
		} else {
			return
		}
		e.Handled = true
		return
	case core.KeyDelete, core.KeyBackspace:
		if s.ed.sel.Kind == SelectOverlay || s.ed.sel.Kind == SelectPicture {
			s.ed.deleteSelected()
			e.Handled = true
		}
		return
	case core.KeyPageUp:
		s.ed.SetIndex(s.ed.index - 1)
		e.Handled = true
		return
	case core.KeyPageDown:
		s.ed.SetIndex(s.ed.index + 1)
		e.Handled = true
		return
	case core.KeyArrowLeft:
		dx = -nudge
	case core.KeyArrowRight:
		dx = nudge
	case core.KeyArrowUp:
		dy = -nudge
	case core.KeyArrowDown:
		dy = nudge
	default:
		return
	}
	if ok && s.ed.canEdit() {
		g := &gesture{handle: moveHandle, source: s.ed.source, over: o}
		s.ed.commit(s.dragged(g, dx*slides.CanvasW, dy*slides.CanvasH))
		e.Handled = true
	}
}

// ── Painting ────────────────────────────────────────────────────────────────

// sync gives the stage what it shows after the editor changed.
func (s *stage) sync() {
	cropping := s.ed.cropping
	s.slide.SetVisible(!cropping)
	s.whole.SetVisible(cropping)
	s.slide.SetIndex(s.ed.index)
	if cropping {
		s.wholeShow.SetSource(slidescript.SetSlideCrop(s.ed.Show().Source(), s.ed.index, nil))
		s.whole.SetIndex(s.ed.index)
	}
	s.Repaint()
}

func (s *stage) Draw(dst canvas.Surface) {
	b := s.Bounds()
	tk := theme.Active().Tokens
	render.DrawFilledRects(dst, []render.Rect{b}, tk.SurfaceDim)
	core.DrawChildrenClipped(dst, b, []core.Widget{s.slide, s.whole})
	if s.drawn() == nil || !s.ed.canEdit() {
		return
	}
	dst = dst.SubSurface(image.Rect(b.X, b.Y, b.Right(), b.Bottom()))
	if s.ed.cropping {
		s.drawCrop(dst)
		return
	}
	line := float64(theme.Active().Tokens.Space(0.5))
	if s.hovers && s.drag == nil {
		dst.Stroke(s.frame(s.hovered.Box, s.hovered), line/2, tk.Primary)
	}
	if o, ok := s.selected(); ok {
		dst.Stroke(s.frame(o.Box, o), line, tk.Primary)
		mx, my := o.Turned(o.Box.X+o.Box.W/2, o.Box.Y)
		tx, ty := s.turnPoint(o)
		if _, uy := o.Upright(tx, ty); uy > o.Box.Y {
			mx, my = o.Turned(o.Box.X+o.Box.W/2, o.Box.Y+o.Box.H)
		}
		arm := &canvas.Path{}
		arm.MoveTo(s.pixel(mx, my))
		arm.LineTo(s.pixel(tx, ty))
		dst.Stroke(arm, line/2, tk.Primary)
		s.drawHandle(dst, tx, ty, true)
		rx, ry := s.resizePoint(o)
		s.drawHandle(dst, rx, ry, false)
		return
	}
	switch s.ed.sel.Kind {
	case SelectPicture:
		for _, p := range s.drawn().Pictures(s.ed.layout()) {
			if p.Index == s.ed.sel.Index {
				dst.Stroke(s.frame(p.Box, slides.Overlay{}), line, tk.Primary)
			}
		}
	case SelectText:
		for _, t := range s.drawn().Texts() {
			if t.Region == s.ed.sel.Text && t.Index == s.ed.sel.Index {
				dst.Stroke(s.frame(t.Box, slides.Overlay{}), line/2, tk.Primary)
			}
		}
	}
}

// frame is the outline of a box in pixels, turned as o is.
func (s *stage) frame(b slidescript.Rect, o slides.Overlay) *canvas.Path {
	p := &canvas.Path{}
	for i, c := range [...][2]float64{{b.X, b.Y}, {b.X + b.W, b.Y}, {b.X + b.W, b.Y + b.H}, {b.X, b.Y + b.H}} {
		x, y := s.pixel(o.Turned(c[0], c[1]))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Close()
	return p
}

// drawHandle draws a handle at a point of the canvas: a disc to turn, a square
// to resize.
func (s *stage) drawHandle(dst canvas.Surface, x, y float64, round bool) {
	tk := theme.Active().Tokens
	px, py := s.pixel(x, y)
	size := tk.Space(handleUnits)
	r := render.Rect{X: int(px) - size/2, Y: int(py) - size/2, W: size, H: size}
	radius := 0
	if round {
		radius = size / 2
	}
	render.DrawRoundedFilled(dst, r, radius, tk.Primary)
	render.DrawRoundedOutline(dst, r, radius, max(1, tk.Space(0.5)/2), tk.OnPrimary)
}

// drawCrop darkens what the crop takes away and frames what it keeps.
func (s *stage) drawCrop(dst canvas.Surface) {
	tk := theme.Active().Tokens
	k, all := s.kept(), s.slide.SlideRect()
	shade := &canvas.Path{}
	corner := func(x, y float64) (float32, float32) { return s.pixel(x, y) }
	shade.MoveTo(float32(all.X), float32(all.Y))
	shade.LineTo(float32(all.X), float32(all.Bottom()))
	shade.LineTo(float32(all.Right()), float32(all.Bottom()))
	shade.LineTo(float32(all.Right()), float32(all.Y))
	shade.Close()
	shade.MoveTo(corner(k.X, k.Y))
	shade.LineTo(corner(k.X+k.W, k.Y))
	shade.LineTo(corner(k.X+k.W, k.Y+k.H))
	shade.LineTo(corner(k.X, k.Y+k.H))
	shade.Close()
	var ink color.RGBA = tk.Shadow
	ink.A = 0xff
	dst.Fill(shade, render.WithOpacity(ink, cropShade))
	dst.Stroke(s.frame(k, slides.Overlay{}), float64(tk.Space(0.5)), tk.Primary)
	for _, side := range cropSides {
		x, y := cropPoint(k, side)
		s.drawHandle(dst, x, y, false)
	}
}

// cropShade is how dark the part of a picture is that a crop takes away.
const cropShade = 0.6
