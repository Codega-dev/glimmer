package charts

import (
	"math"
	"slices"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const (
	// clickSlopPx is how far a press may wander and still be a click.
	clickSlopPx = 4
	// snapPx and touchSnapPx are how far from a point a pointer still means
	// it: a point is a few pixels wide, a fingertip many.
	snapPx      = 14
	touchSnapPx = 22
	// turnPerPx is a drag's turn: half a turn over some 300 pixels.
	turnPerPx = 0.6 * math.Pi / 180
	// scatterWheelStep is the zoom of one wheel notch.
	scatterWheelStep = 1.1
	// The steps of the keyboard's gestures.
	keyTurn = 10 * math.Pi / 180
	keyPan  = 40.0
	keyZoom = 1.25
)

// press3 is a press in the plot and the drag it became.
type press3 struct {
	on    bool
	moved bool
	mode  ScatterDrag
	mods  core.Modifiers
	left  bool
	from  render.Point
	at    render.Point
}

// boxing reports whether a selection box is being drawn.
func (p press3) boxing() bool { return p.on && p.moved && p.mode == ScatterSelect }

// box is the rectangle between the press and the pointer.
func (p press3) box() render.Rect {
	x0, x1 := min(p.from.X, p.at.X), max(p.from.X, p.at.X)
	y0, y1 := min(p.from.Y, p.at.Y), max(p.from.Y, p.at.Y)
	return render.Rect{X: x0, Y: y0, W: x1 - x0 + 1, H: y1 - y0 + 1}
}

func (s *Scatter3D) local(p render.Point) render.Point {
	b := s.Bounds()
	return render.Point{X: p.X - b.X, Y: p.Y - b.Y}
}

// live returns the layout, and whether there are points to act on.
func (s *Scatter3D) live() (geom3, bool) {
	s.ensure()
	g := s.geometry()
	return g, s.pts.drawn > 0 && rectValid(g.plot)
}

func (s *Scatter3D) installInteraction() {
	s.OnMouseDown = s.handleDown
	s.OnMouseMove = s.handleMove
	s.OnMouseUp = s.handleUp
	s.OnClick = func(ev *core.MouseEvent) {
		if g, ok := s.live(); ok {
			if i := s.legendHit(g, s.local(ev.Pos)); i >= 0 {
				s.toggleGroup(i)
			}
		}
	}
	s.OnDoubleClick = s.handleDoubleClick
	s.OnHover = func(ev *core.HoverEvent) {
		// A finger that lifts leaves the read-out its tap pinned.
		if !ev.Entered && core.HoverAvailable() {
			s.setHover(-1)
			s.setLegendHot(-1)
		}
	}
	s.OnWheel = func(ev *core.WheelEvent) {
		if g, ok := s.live(); ok && ev.DY != 0 && localIn(g.plot, s.local(ev.Pos)) {
			s.zoomAt(math.Pow(scatterWheelStep, ev.DY), s.local(ev.Pos), g)
			ev.Handled = true
		}
	}
	s.OnPinch = func(ev *core.PinchEvent) {
		g, ok := s.live()
		if !ok {
			return
		}
		if ev.Scale > 0 {
			s.zoomAt(ev.Scale, s.local(ev.Center), g)
		}
		s.move(s.cam.pan(float64(ev.Pan.X), float64(ev.Pan.Y), g.view.focal))
		ev.Handled = true
	}
	s.OnKeyDown = s.handleKey
}

// zoomAt zooms about a local point.
func (s *Scatter3D) zoomAt(factor float64, at render.Point, g geom3) {
	s.move(s.cam.zoom(factor, float64(at.X)-g.view.cx, float64(at.Y)-g.view.cy, g.view.focal, s.pts.radius()))
}

func (s *Scatter3D) handleDown(ev *core.MouseEvent) {
	g, ok := s.live()
	p := s.local(ev.Pos)
	if !ok || s.press.on || !localIn(g.plot, p) {
		return
	}
	mode := s.Drag
	switch {
	case ev.Button == core.MouseButtonMiddle:
		mode = ScatterPan
	case ev.Button != core.MouseButtonLeft:
		return
	case ev.Modifiers.Has(core.ModAlt):
		mode = ScatterSelect
	case ev.Modifiers.Has(core.ModShift) && mode != ScatterSelect:
		mode = ScatterPan
	}
	s.press = press3{on: true, mode: mode, mods: ev.Modifiers, left: ev.Button == core.MouseButtonLeft, from: p, at: p}
	dispatch.CaptureMouse(s)
}

func (s *Scatter3D) handleMove(ev *core.MouseMoveEvent) {
	p := s.local(ev.Pos)
	g, ok := s.live()
	if !ok {
		return
	}
	if !s.press.on {
		s.setLegendHot(s.legendHit(g, p))
		s.setHover(s.pick(g, p, snapPx))
		return
	}
	last := s.press.at
	if !s.press.moved {
		if absInt(p.X-s.press.from.X) <= clickSlopPx && absInt(p.Y-s.press.from.Y) <= clickSlopPx {
			return
		}
		s.press.moved = true
		s.hover = -1
	}
	s.press.at = p
	dx, dy := float64(p.X-last.X), float64(p.Y-last.Y)
	switch s.press.mode {
	case ScatterSelect:
		s.repaintOver()
	case ScatterPan:
		s.move(s.cam.pan(dx, dy, g.view.focal))
	default:
		c := s.cam
		c.yaw -= dx * turnPerPx
		c.pitch += dy * turnPerPx
		s.move(c)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (s *Scatter3D) handleUp(ev *core.MouseEvent) {
	if !s.press.on {
		return
	}
	pr := s.press
	s.press = press3{}
	dispatch.ReleaseMouse()
	s.repaintOver()
	g, ok := s.live()
	if ev.Canceled || !ok {
		return
	}
	if pr.moved {
		if pr.mode == ScatterSelect {
			pr.at = s.local(ev.Pos)
			s.combine(s.rowsInBox(g, pr.box()), pr.mods, false)
		}
		return
	}
	if pr.left {
		s.click(g, s.local(ev.Pos), pr.mods)
	}
}

// click selects the point under the pointer, or nothing where there is none.
func (s *Scatter3D) click(g geom3, at render.Point, mods core.Modifiers) {
	snap := float64(snapPx)
	touch := !core.HoverAvailable()
	if touch {
		snap = touchSnapPx
	}
	i := s.pick(g, at, snap)
	if touch {
		s.setHover(i)
	}
	if i < 0 {
		if !extends(mods) {
			s.ClearSelection()
		}
		return
	}
	pt, ok := s.Point(i)
	s.combine([]int{i}, mods, true)
	if ok {
		s.pointClicked.Publish(pt)
	}
}

// extends reports whether the modifiers keep the selection there is.
func extends(m core.Modifiers) bool { return m.Has(core.ModShift) || m.Primary() }

// combine brings rows into the selection. Plain, they replace it; with Shift
// they join it and with Cmd or Ctrl leave it, except that a click without Alt
// toggles its one point, as in any list.
func (s *Scatter3D) combine(rows []int, mods core.Modifiers, click bool) {
	if !extends(mods) {
		s.Select(rows)
		return
	}
	remove := mods.Primary()
	if click && !mods.Has(core.ModAlt) {
		_, remove = slices.BinarySearch(s.selected, rows[0])
	}
	if !remove {
		s.Select(append(s.Selected(), rows...))
		return
	}
	gone := make(map[int]bool, len(rows))
	for _, i := range rows {
		gone[i] = true
	}
	s.Select(slices.DeleteFunc(s.Selected(), func(i int) bool { return gone[i] }))
}

// pick returns the point a pointer at p means: the frontmost one it is on,
// else the nearest within snap pixels, else -1.
func (s *Scatter3D) pick(g geom3, p render.Point, snap float64) int {
	if !localIn(g.plot, p) {
		return -1
	}
	pr := s.project(g)
	base := s.baseRadius(theme.Active().Tokens)
	near, best := -1, snap*snap
	for k := len(pr.order) - 1; k >= 0; k-- {
		i := int(pr.order[k])
		dx, dy := float64(pr.x[i])-float64(p.X), float64(pr.y[i])-float64(p.Y)
		d := dx*dx + dy*dy
		if d < best {
			near, best = i, d
		}
		// A large point is meant wherever the pointer is on it.
		if r := float64(s.pointRadius(i, base, g.view)); d <= r*r {
			return i
		}
	}
	return near
}

// rowsInBox lists the visible points inside a local rectangle.
func (s *Scatter3D) rowsInBox(g geom3, box render.Rect) []int {
	pr := s.project(g)
	box = box.Intersect(g.plot)
	var out []int
	for _, i := range pr.order {
		if localIn(box, render.Point{X: int(math.Floor(float64(pr.x[i]))), Y: int(math.Floor(float64(pr.y[i])))}) {
			out = append(out, int(i))
		}
	}
	return out
}

func (s *Scatter3D) setHover(i int) {
	if i != s.hover {
		s.hover = i
		s.repaintOver()
	}
}

func (s *Scatter3D) setLegendHot(i int) {
	if i != s.legHot {
		s.legHot = i
		s.repaintOver()
	}
}

func (s *Scatter3D) handleDoubleClick(ev *core.MouseEvent) {
	g, ok := s.live()
	if !ok || ev.Button != core.MouseButtonLeft {
		return
	}
	p := s.local(ev.Pos)
	if i := s.legendHit(g, p); i >= 0 {
		s.isolateGroup(i)
		return
	}
	if !localIn(g.plot, p) {
		return
	}
	if i := s.pick(g, p, snapPx); i >= 0 {
		x, y, z := s.pts.raw(i)
		s.FocusOn(x, y, z, 0)
		return
	}
	s.ResetView()
}

func (s *Scatter3D) handleKey(ev *core.KeyEvent) {
	g, ok := s.live()
	if !ok || ev.Modifiers.Primary() || ev.Modifiers.Has(core.ModAlt) {
		return
	}
	c := s.cam
	shift := ev.Modifiers.Has(core.ModShift)
	arrow := func(dx, dy float64) camera3 {
		if shift {
			// The view moves the arrow's way, so the points move against it.
			return c.pan(-dx*keyPan, -dy*keyPan, g.view.focal)
		}
		c.yaw += dx * keyTurn
		c.pitch -= dy * keyTurn
		return c
	}
	switch ev.Key {
	case core.KeyArrowLeft:
		s.move(arrow(-1, 0))
	case core.KeyArrowRight:
		s.move(arrow(1, 0))
	case core.KeyArrowUp:
		s.move(arrow(0, -1))
	case core.KeyArrowDown:
		s.move(arrow(0, 1))
	case core.KeyEqual, core.KeyKPAdd:
		s.move(c.zoom(keyZoom, 0, 0, g.view.focal, s.pts.radius()))
	case core.KeyMinus, core.KeyKPSubtract:
		s.move(c.zoom(1/keyZoom, 0, 0, g.view.focal, s.pts.radius()))
	case core.KeyHome:
		s.ResetView()
	case core.KeyEscape:
		if len(s.selected) == 0 {
			return
		}
		s.ClearSelection()
	default:
		return
	}
	ev.Handled = true
}

// ── Groups ──────────────────────────────────────────────────────────────────

func (s *Scatter3D) toggleGroup(i int) {
	name := s.pts.groups[i].name
	s.SetGroupHidden(name, !s.hidden[name])
}

// SetGroupHidden hides or shows a group, as a click on its legend entry does.
// Hidden points cannot be hovered or picked; those selected stay selected.
func (s *Scatter3D) SetGroupHidden(name string, hidden bool) {
	if s.hidden[name] == hidden {
		return
	}
	if hidden {
		s.hidden[name] = true
	} else {
		delete(s.hidden, name)
	}
	s.hover = -1
	s.RepaintSelf()
}

// GroupHidden reports whether a group is hidden.
func (s *Scatter3D) GroupHidden(name string) bool { return s.hidden[name] }

// isolateGroup shows one group alone, or all when it already is.
func (s *Scatter3D) isolateGroup(i int) {
	alone := !s.hidden[s.pts.groups[i].name]
	for k, g := range s.pts.groups {
		if k != i && !s.hidden[g.name] {
			alone = false
		}
	}
	clear(s.hidden)
	if !alone {
		for k, g := range s.pts.groups {
			if k != i {
				s.hidden[g.name] = true
			}
		}
	}
	s.hover = -1
	s.RepaintSelf()
}
