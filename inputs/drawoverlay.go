package inputs

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// DrawOverlayVariant picks whether the overlay takes pointer input.
type DrawOverlayVariant int

const (
	// DrawOverlayOverlay draws, selects and erases strokes with the pointer.
	DrawOverlayOverlay DrawOverlayVariant = iota
	// DrawOverlayReadOnly paints the same strokes and takes no input at all.
	DrawOverlayReadOnly
)

// OverlayTool is the active pointer tool. The zero value, ToolSelect, draws
// nothing: a press on a stroke selects its mark and anything else belongs to
// the content child.
type OverlayTool int

const (
	ToolSelect OverlayTool = iota // select marks, pass everything else to the content
	ToolPen                       // freehand polyline
	ToolArrow                     // two-point arrow, tail at drag start
	ToolBox                       // rectangle from drag start to drag end
	ToolErase                     // remove the clicked stroke
)

// Point is a position normalised 0…1 against the content rectangle: (0,0) is
// its top-left corner and (1,1) its bottom-right.
type Point struct{ X, Y float64 }

// Stroke is one annotation: a numbered mark drawn with a tool. Points are
// normalised against the content rectangle. A Pen stroke carries a polyline,
// an Arrow its tail then its tip, a Box two opposite corners.
type Stroke struct {
	Mark     int         // 1-based mark number shown in the badge
	Tool     OverlayTool // ToolPen, ToolArrow or ToolBox
	Points   []Point
	Resolved bool // painted muted
}

// Geometry, all multiples of the spacing grid unit.
const (
	overlayStrokeMult    = 0.5  // stroke width
	overlaySelectedMult  = 0.25 // extra width on the selected stroke
	overlayHaloMult      = 1.5  // halo width around the selected stroke
	overlayFrameMult     = 0.25 // frame outline width
	overlayBadgeMult     = 5    // badge diameter
	overlayArrowHeadMult = 3    // arrow head wing length
	overlayHitMult       = 2    // pick tolerance around a stroke
	overlayClickMult     = 2    // drags shorter than this are clicks
	overlaySimplifyMult  = 0.5  // pen simplification tolerance
	overlayMinSizeMult   = 20   // empty / zero-content natural size

	overlayMaxPenPoints = 64   // upper bound on a committed pen polyline
	overlayMaxRawPoints = 2048 // upper bound on in-flight pen samples
)

// DrawOverlay hosts one content child — a live widget tree or an Image — laid
// out Fit-contain inside its bounds, and paints a frame, a stroke layer and
// one numbered mark badge per stroke above it. It knows strokes, marks and a
// content child; what a mark means is the owner's business.
//
// **invariant:** the content child is laid out at ContentRect(), the largest
// rectangle of the child's natural aspect ratio centred horizontally in
// Bounds(); stroke
// points are normalised 0…1 against exactly that rectangle, so they survive a
// resize of the overlay.
// **invariant:** the content's top edge is the overlay's top edge; spare
// height is always below the content.
// **invariant:** Draw paints the content, then the frame, the strokes and one
// badge per stroke, and nothing else; the selected stroke paints last.
// **invariant:** the ReadOnly variant installs no pointer handlers, so every
// press reaches the content (and the widgets beneath) untouched.
// **invariant:** a committed stroke's Mark is the maximum existing mark plus
// one; mark 0 means "no selection" and is never assigned.
// **invariant:** Strokes() returns a copy; mutating it never changes the
// overlay, and SetStrokes copies its argument.
type DrawOverlay struct {
	*core.BaseWidget

	Variant DrawOverlayVariant

	// StrokeColor is the stroke and badge colour, zero for Primary.
	StrokeColor theme.ColorValue
	// FrameColor is the frame outline colour, zero for OutlineVariant.
	FrameColor theme.ColorValue

	content     core.Widget
	contentRect render.Rect
	strokes     []Stroke
	tool        OverlayTool
	selected    int

	// gesture state
	mode     overlayMode
	start    render.Point
	cur      render.Point
	rawPen   []render.Point
	hitMark  int
	captured bool

	committedPub core.Publisher[Stroke]
	selectedPub  core.Publisher[int]
	erasedPub    core.Publisher[Stroke]
}

type overlayMode int

const (
	modeIdle  overlayMode = iota
	modeDraw              // a drawing tool is mid-drag
	modeClick             // select / erase candidate, decided on release
)

// accessRead reports whether the overlay's effective access is
// AccessRead, in which case it behaves as the ReadOnly variant.
func (d *DrawOverlay) accessRead() bool {
	return core.EffectiveAccess(d) == core.AccessRead
}

// NewDrawOverlay constructs an empty Overlay-variant widget. At
// AccessRead it behaves as with the ReadOnly variant: no pointer input.
func NewDrawOverlay(id string) *DrawOverlay {
	d := &DrawOverlay{BaseWidget: core.NewBaseWidget(id)}
	d.SetSelf(d)
	d.SetShape(render.Soft)
	d.SetStretch(1, 1)
	d.installInput()
	return d
}

// SetVariant switches between Overlay and ReadOnly, dropping any gesture in
// flight.
func (d *DrawOverlay) SetVariant(v DrawOverlayVariant) {
	if d.Variant == v {
		return
	}
	d.Variant = v
	d.installInput()
	d.Repaint()
}

// installInput wires the pointer handlers for the Overlay variant and removes
// them for ReadOnly, so a read-only overlay has no handlers to answer with.
func (d *DrawOverlay) installInput() {
	d.cancelGesture()
	if d.Variant == DrawOverlayReadOnly {
		d.OnMouseDown, d.OnMouseUp, d.OnMouseMove = nil, nil, nil
		return
	}
	d.OnMouseDown = d.mouseDown
	d.OnMouseUp = d.mouseUp
	d.OnMouseMove = d.mouseMove
}

// SetContent replaces the content child (nil clears it).
func (d *DrawOverlay) SetContent(w core.Widget) {
	if d.content != w {
		if d.content != nil {
			// Replacing the content discards the old child terminally.
			d.RemoveChild(d.content)
		}
		d.content = w
		if w != nil {
			d.AddChild(w)
		}
	}
	d.contentRect = render.Rect{}
	d.Repaint()
}

// Content returns the hosted content child, or nil.
func (d *DrawOverlay) Content() core.Widget { return d.content }

// ContentRect is the laid-out content rectangle in the same coordinate space
// as Bounds, so a consumer can map normalised points onto its own children.
func (d *DrawOverlay) ContentRect() render.Rect { return d.contentRect }

// SetStrokes replaces the strokes with a copy of s. A selection whose mark no
// longer exists is cleared.
func (d *DrawOverlay) SetStrokes(s []Stroke) {
	d.strokes = cloneStrokes(s)
	if d.selected != 0 && d.strokeIndex(d.selected) < 0 {
		d.selected = 0
	}
	d.Repaint()
}

// Strokes returns a copy of the strokes.
func (d *DrawOverlay) Strokes() []Stroke { return cloneStrokes(d.strokes) }

// SetTool sets the active pointer tool.
func (d *DrawOverlay) SetTool(t OverlayTool) {
	if d.tool == t {
		return
	}
	d.cancelGesture()
	d.tool = t
}

// Tool returns the active pointer tool.
func (d *DrawOverlay) Tool() OverlayTool { return d.tool }

// SelectMark selects the stroke with mark n (0 clears the selection). An
// unknown mark clears it. Publishes MarkSelected when the selection changes.
func (d *DrawOverlay) SelectMark(n int) {
	if n != 0 && d.strokeIndex(n) < 0 {
		n = 0
	}
	if d.selected == n {
		return
	}
	d.selected = n
	d.Repaint()
	d.selectedPub.Publish(n)
}

// SelectedMark returns the selected mark, 0 when none.
func (d *DrawOverlay) SelectedMark() int { return d.selected }

// SubscribeStrokeCommitted registers fn for each stroke the user finishes
// drawing; the stroke carries its new mark number, tool and normalised points.
func (d *DrawOverlay) SubscribeStrokeCommitted(fn func(Stroke)) func() {
	return d.committedPub.Subscribe(fn)
}

// SubscribeMarkSelected registers fn for each change of the selected mark
// (0 = cleared), whether from the pointer or SelectMark.
func (d *DrawOverlay) SubscribeMarkSelected(fn func(int)) func() {
	return d.selectedPub.Subscribe(fn)
}

// SubscribeStrokeErased registers fn for each stroke the Erase tool removes.
func (d *DrawOverlay) SubscribeStrokeErased(fn func(Stroke)) func() {
	return d.erasedPub.Subscribe(fn)
}

func cloneStrokes(in []Stroke) []Stroke {
	if in == nil {
		return nil
	}
	out := make([]Stroke, len(in))
	for i, s := range in {
		out[i] = s
		out[i].Points = append([]Point(nil), s.Points...)
	}
	return out
}

func (d *DrawOverlay) strokeIndex(mark int) int {
	for i, s := range d.strokes {
		if s.Mark == mark {
			return i
		}
	}
	return -1
}

func (d *DrawOverlay) nextMark() int {
	m := 0
	for _, s := range d.strokes {
		if s.Mark > m {
			m = s.Mark
		}
	}
	return m + 1
}

// effStrokeColor reports the override, else Primary recovered as a token.
func (d *DrawOverlay) effStrokeColor() theme.ColorValue {
	if !d.StrokeColor.IsZero() {
		return d.StrokeColor
	}
	return theme.ColorValueForColor(theme.Active().Tokens.Primary)
}

// effFrameColor reports the override, else OutlineVariant recovered as a token.
func (d *DrawOverlay) effFrameColor() theme.ColorValue {
	if !d.FrameColor.IsZero() {
		return d.FrameColor
	}
	return theme.ColorValueForColor(theme.Active().Tokens.OutlineVariant)
}

// Measure reports the content's natural size (a placeholder box when empty).
// When the width the overlay may have (c.MaxW, capped by Hints.Max.W when
// that is tighter) is narrower than the content, the height is the content's
// height at that width, so the content never leaves a blank band.
func (d *DrawOverlay) Measure(c render.Constraints) render.Size {
	nat := d.naturalContent()
	w := c.MaxW
	if mx := d.Hints.Max.W; mx > 0 && (w <= 0 || mx < w) {
		w = mx
	}
	if w > 0 && w < nat.W {
		nat = render.Size{W: w, H: int(math.Round(float64(nat.H) * float64(w) / float64(nat.W)))}
	}
	return d.ClampToHints(nat, c)
}

func (d *DrawOverlay) naturalContent() render.Size {
	if d.content != nil {
		if sz := d.content.Measure(render.Constraints{}); sz.W > 0 && sz.H > 0 {
			return sz
		}
	}
	m := theme.Active().Tokens.Space(overlayMinSizeMult)
	return render.Size{W: m, H: m}
}

// Layout fits the content child, at its natural aspect ratio, in r: centred
// horizontally and flush with the top of r, so spare height sits below it.
func (d *DrawOverlay) Layout(r render.Rect) {
	d.SetBounds(r)
	if d.accessRead() {
		d.cancelGesture()
	}
	d.cancelGestureIfIdleBounds()
	cr := containTopRect(d.naturalContent(), r)
	if d.content == nil {
		cr = render.Rect{}
	} else {
		d.content.Layout(cr)
	}
	d.contentRect = cr
}

// containTopRect is the largest rect of nat's aspect ratio in r, centred
// horizontally and aligned to r's top edge.
func containTopRect(nat render.Size, r render.Rect) render.Rect {
	if nat.W <= 0 || nat.H <= 0 || r.W <= 0 || r.H <= 0 {
		return render.Rect{X: r.X, Y: r.Y}
	}
	scale := math.Min(float64(r.W)/float64(nat.W), float64(r.H)/float64(nat.H))
	w := int(math.Round(float64(nat.W) * scale))
	h := int(math.Round(float64(nat.H) * scale))
	return render.Rect{X: r.X + (r.W-w)/2, Y: r.Y, W: w, H: h}
}

func (d *DrawOverlay) cancelGestureIfIdleBounds() {
	if d.Bounds().IsEmpty() {
		d.cancelGesture()
	}
}

// px maps a normalised point to absolute pixels.
func (d *DrawOverlay) px(p Point) (float64, float64) {
	cr := d.contentRect
	return float64(cr.X) + p.X*float64(cr.W), float64(cr.Y) + p.Y*float64(cr.H)
}

// norm maps an absolute pixel position to a normalised point clamped to 0…1.
func (d *DrawOverlay) norm(p render.Point) Point {
	cr := d.contentRect
	if cr.W <= 0 || cr.H <= 0 {
		return Point{}
	}
	return Point{
		X: clamp01(float64(p.X-cr.X) / float64(cr.W)),
		Y: clamp01(float64(p.Y-cr.Y) / float64(cr.H)),
	}
}

// ---- pointer handling ---------------------------------------------------

func (d *DrawOverlay) tk() theme.Tokens { return theme.Active().Tokens }

func (d *DrawOverlay) mouseDown(ev *core.MouseEvent) {
	if d.accessRead() {
		return
	}
	if ev.Button != core.MouseButtonLeft || d.contentRect.W <= 0 || d.contentRect.H <= 0 {
		return
	}
	if !d.contentRect.ContainsPoint(ev.Pos) {
		return
	}
	d.start, d.cur = ev.Pos, ev.Pos
	d.hitMark = d.hitStroke(ev.Pos)
	switch d.tool {
	case ToolPen, ToolArrow, ToolBox:
		d.mode = modeDraw
		d.rawPen = append(d.rawPen[:0], ev.Pos)
	case ToolErase, ToolSelect:
		if d.hitMark == 0 {
			// Empty content: leave the press to the content child.
			return
		}
		d.mode = modeClick
	}
	d.capture()
	ev.Handled = true
	d.Repaint()
}

func (d *DrawOverlay) mouseMove(ev *core.MouseMoveEvent) {
	if d.accessRead() {
		d.cancelGesture()
		return
	}
	if d.mode == modeIdle {
		return
	}
	if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
		// The release frame reports its final move with no button down just
		// before the mouse-up; the up finishes the gesture, so leave it be.
		return
	}
	d.cur = ev.Pos
	if d.mode == modeDraw && d.tool == ToolPen && len(d.rawPen) < overlayMaxRawPoints {
		if last := d.rawPen[len(d.rawPen)-1]; dist(last, ev.Pos) >= float64(d.tk().Space(overlaySimplifyMult)) {
			d.rawPen = append(d.rawPen, ev.Pos)
		}
	}
	ev.Handled = true
	d.Repaint()
}

func (d *DrawOverlay) mouseUp(ev *core.MouseEvent) {
	if d.accessRead() {
		d.cancelGesture()
		return
	}
	if ev.Button != core.MouseButtonLeft || d.mode == modeIdle {
		return
	}
	mode, tool, hit := d.mode, d.tool, d.hitMark
	d.cur = ev.Pos
	travel := dist(d.start, ev.Pos)
	isClick := travel < float64(d.tk().Space(overlayClickMult))
	if mode == modeDraw && tool == ToolPen && !isClick {
		d.rawPen = append(d.rawPen, ev.Pos)
	}
	var st Stroke
	commit := mode == modeDraw && !isClick
	if commit {
		st = d.buildStroke()
	}
	d.cancelGesture()
	ev.Handled = true
	switch {
	case commit:
		d.strokes = append(d.strokes, st)
		d.committedPub.Publish(cloneStrokes([]Stroke{st})[0])
	case isClick && hit != 0 && tool == ToolErase:
		d.eraseMark(hit)
	case isClick && hit != 0:
		d.SelectMark(hit)
	}
	d.Repaint()
}

func (d *DrawOverlay) eraseMark(mark int) {
	i := d.strokeIndex(mark)
	if i < 0 {
		return
	}
	gone := d.strokes[i]
	d.strokes = append(d.strokes[:i:i], d.strokes[i+1:]...)
	if d.selected == mark {
		d.selected = 0
		d.selectedPub.Publish(0)
	}
	d.erasedPub.Publish(cloneStrokes([]Stroke{gone})[0])
}

func (d *DrawOverlay) capture() {
	if !d.captured {
		dispatch.CaptureMouse(d)
		d.captured = true
	}
}

func (d *DrawOverlay) cancelGesture() {
	if d.captured {
		if dp := dispatch.ActiveDispatcher(); dp != nil && dp.Captured() == core.Widget(d) {
			dispatch.ReleaseMouse()
		}
		d.captured = false
	}
	if d.mode != modeIdle {
		d.mode = modeIdle
		d.rawPen = d.rawPen[:0]
		d.Repaint()
	}
	d.hitMark = 0
}

// buildStroke turns the gesture in flight into a normalised stroke.
func (d *DrawOverlay) buildStroke() Stroke {
	st := Stroke{Mark: d.nextMark(), Tool: d.tool}
	switch d.tool {
	case ToolPen:
		for _, p := range simplifyPen(d.rawPen, float64(d.tk().Space(overlaySimplifyMult)), overlayMaxPenPoints) {
			st.Points = append(st.Points, d.norm(p))
		}
	default: // arrow, box: start and end
		st.Points = []Point{d.norm(d.start), d.norm(d.cur)}
	}
	return st
}

// simplifyPen reduces pts with Ramer–Douglas–Peucker at tolerance eps, then
// thins evenly to at most max points, always keeping both ends.
func simplifyPen(pts []render.Point, eps float64, max int) []render.Point {
	if len(pts) <= 2 {
		return append([]render.Point(nil), pts...)
	}
	keep := make([]bool, len(pts))
	keep[0], keep[len(pts)-1] = true, true
	var rec func(lo, hi int)
	rec = func(lo, hi int) {
		worst, at := 0.0, -1
		for i := lo + 1; i < hi; i++ {
			if dd := segDist(pts[i], pts[lo], pts[hi]); dd > worst {
				worst, at = dd, i
			}
		}
		if at >= 0 && worst > eps {
			keep[at] = true
			rec(lo, at)
			rec(at, hi)
		}
	}
	rec(0, len(pts)-1)
	var out []render.Point
	for i, k := range keep {
		if k {
			out = append(out, pts[i])
		}
	}
	if max >= 2 && len(out) > max {
		thin := make([]render.Point, 0, max)
		for i := 0; i < max; i++ {
			thin = append(thin, out[i*(len(out)-1)/(max-1)])
		}
		out = thin
	}
	return out
}

func dist(a, b render.Point) float64 {
	return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))
}

// segDist is the distance from p to the segment ab.
func segDist(p, a, b render.Point) float64 {
	return segDistF(float64(p.X), float64(p.Y), float64(a.X), float64(a.Y), float64(b.X), float64(b.Y))
}

func segDistF(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := math.Max(0, math.Min(1, ((px-ax)*dx+(py-ay)*dy)/l2))
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

// hitStroke returns the mark of the topmost stroke or badge under p, 0 for none.
func (d *DrawOverlay) hitStroke(p render.Point) int {
	tol := float64(d.tk().Space(overlayHitMult))
	for i := len(d.strokes) - 1; i >= 0; i-- {
		s := d.strokes[i]
		if bx, by, badgeR := d.badgeCircle(s); math.Hypot(float64(p.X)-bx, float64(p.Y)-by) <= badgeR {
			return s.Mark
		}
		if d.strokeDistance(s, p) <= tol {
			return s.Mark
		}
	}
	return 0
}

func (d *DrawOverlay) strokeDistance(s Stroke, p render.Point) float64 {
	best := math.Inf(1)
	pts := make([][2]float64, len(s.Points))
	for i, q := range s.Points {
		pts[i][0], pts[i][1] = d.px(q)
	}
	px, py := float64(p.X), float64(p.Y)
	switch {
	case len(pts) == 1:
		best = math.Hypot(px-pts[0][0], py-pts[0][1])
	case s.Tool == ToolBox && len(pts) >= 2:
		x0, y0, x1, y1 := pts[0][0], pts[0][1], pts[1][0], pts[1][1]
		corners := [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
		for i := range corners {
			n := corners[(i+1)%4]
			best = math.Min(best, segDistF(px, py, corners[i][0], corners[i][1], n[0], n[1]))
		}
	default:
		for i := 0; i+1 < len(pts); i++ {
			best = math.Min(best, segDistF(px, py, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1]))
		}
	}
	return best
}

// badgeCentre is the badge position: the stroke's first point, clamped so the
// whole badge stays inside the content rectangle.
func (d *DrawOverlay) badgeCentre(s Stroke) (float64, float64) {
	if len(s.Points) == 0 {
		return float64(d.contentRect.X), float64(d.contentRect.Y)
	}
	x, y := d.px(s.Points[0])
	r := float64(d.tk().Space(overlayBadgeMult)) / 2
	cr := d.contentRect
	x = math.Max(float64(cr.X)+r, math.Min(float64(cr.Right())-r, x))
	y = math.Max(float64(cr.Y)+r, math.Min(float64(cr.Bottom())-r, y))
	return x, y
}

// badgeCircle is the painted badge of s: its centre and radius. Painting,
// hit-testing and MarkRect all go through it.
func (d *DrawOverlay) badgeCircle(s Stroke) (cx, cy, r float64) {
	cx, cy = d.badgeCentre(s)
	return cx, cy, float64(d.tk().Space(overlayBadgeMult)) / 2
}

// MarkRect returns the rectangle of mark n's badge as it is painted, in the
// same coordinates as ContentRect, and false when no stroke carries n.
func (d *DrawOverlay) MarkRect(n int) (render.Rect, bool) {
	if n <= 0 {
		return render.Rect{}, false
	}
	for _, s := range d.strokes {
		if s.Mark != n {
			continue
		}
		cx, cy, r := d.badgeCircle(s)
		return render.Rect{
			X: int(math.Round(cx - r)), Y: int(math.Round(cy - r)),
			W: int(math.Round(2 * r)), H: int(math.Round(2 * r)),
		}, true
	}
	return render.Rect{}, false
}

// ---- painting -----------------------------------------------------------

// Draw paints the content, then the frame, the strokes and the badges.
func (d *DrawOverlay) Draw(s canvas.Surface) {
	b := d.Bounds()
	if b.IsEmpty() {
		return
	}
	core.DrawChildrenClipped(s, b, d.Children())
	sub := s.SubSurface(image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H))
	tk := d.tk()
	render.DrawRoundedOutline(sub, b, theme.ShapeRadius(d.Shape(), b.W, b.H),
		tk.Space(overlayFrameMult), d.effFrameColor().Resolve(tk))

	var sel *Stroke
	for i := range d.strokes {
		if d.strokes[i].Mark == d.selected {
			sel = &d.strokes[i]
			continue
		}
		d.paintStroke(sub, d.strokes[i], false)
	}
	if d.mode == modeDraw {
		d.paintStroke(sub, d.preview(), false)
	}
	for i := range d.strokes {
		if &d.strokes[i] != sel {
			d.paintBadge(sub, d.strokes[i], false)
		}
	}
	if sel != nil {
		d.paintStroke(sub, *sel, true)
		d.paintBadge(sub, *sel, true)
	}
}

// preview is the in-flight stroke, painted until release.
func (d *DrawOverlay) preview() Stroke {
	st := Stroke{Tool: d.tool}
	if d.tool == ToolPen {
		for _, p := range d.rawPen {
			st.Points = append(st.Points, d.norm(p))
		}
		st.Points = append(st.Points, d.norm(d.cur))
	} else {
		st.Points = []Point{d.norm(d.start), d.norm(d.cur)}
	}
	return st
}

func (d *DrawOverlay) strokeColor(s Stroke) color.RGBA {
	tk := d.tk()
	if s.Resolved {
		return render.WithOpacity(tk.OnSurfaceVariant, render.DisabledContentOpacity)
	}
	return d.effStrokeColor().Resolve(tk)
}

func (d *DrawOverlay) paintStroke(s canvas.Surface, st Stroke, selected bool) {
	if len(st.Points) < 2 {
		return
	}
	tk := d.tk()
	col := d.strokeColor(st)
	w := float64(tk.Space(overlayStrokeMult))
	if selected {
		w += float64(tk.Space(overlaySelectedMult))
	}
	pts := make([][2]float64, len(st.Points))
	for i, p := range st.Points {
		pts[i][0], pts[i][1] = d.px(p)
	}
	if selected {
		// Single active signal: the selection wash is the stroke's marking
		// while selected. A selected box keeps the wash only — its crisp
		// outline is suppressed until it is unselected again.
		d.paintSelectedHalo(s, st, pts, w, col)
		if st.Tool == ToolBox {
			return
		}
	}
	d.paintStrokePath(s, st.Tool, pts, w, col)
}

// paintSelectedHalo paints the selection wash for a selected stroke: the
// stroke colour at the selected state-layer opacity. It is a fill only — a
// wider translucent pass for pen and arrow, a translucent filled rounded rect
// for a box — and holds no outline call, so a selected stroke carries one
// active signal (single-active-signal). Geometry stays on Space multiples;
// colour comes from the render state-layer constants, never a raw colour.
func (d *DrawOverlay) paintSelectedHalo(s canvas.Surface, st Stroke, pts [][2]float64, w float64, col color.RGBA) {
	tk := d.tk()
	wash := render.WithOpacity(col, render.StateSelectedOpacity)
	haloW := w + float64(tk.Space(overlayHaloMult))
	switch st.Tool {
	case ToolBox:
		r := rectOf(pts[0], pts[1])
		render.DrawRoundedFilled(s, r, theme.ShapeRadius(d.Shape(), r.W, r.H), wash)
	case ToolArrow:
		render.DrawAALine(s, pts[0][0], pts[0][1], pts[1][0], pts[1][1], haloW, wash)
		d.paintArrowHead(s, pts, haloW, wash)
	default:
		render.DrawAAPolyline(s, pts, haloW, wash)
	}
}

// paintStrokePath strokes a stroke's own crisp geometry at full opacity: the
// outline for a box, the shaft and head for an arrow, the polyline for a pen.
// It paints no state-layer fill, so the selected wash above never co-locates
// a fill with an outline call (single-active-signal). Geometry stays on Space
// multiples.
func (d *DrawOverlay) paintStrokePath(s canvas.Surface, tool OverlayTool, pts [][2]float64, w float64, col color.RGBA) {
	switch tool {
	case ToolBox:
		r := rectOf(pts[0], pts[1])
		render.DrawRoundedOutline(s, r, theme.ShapeRadius(d.Shape(), r.W, r.H), int(math.Round(w)), col)
	case ToolArrow:
		render.DrawAALine(s, pts[0][0], pts[0][1], pts[1][0], pts[1][1], w, col)
		d.paintArrowHead(s, pts, w, col)
	default:
		render.DrawAAPolyline(s, pts, w, col)
	}
}

// paintArrowHead strokes the two wings of an arrow tip at width in col.
func (d *DrawOverlay) paintArrowHead(s canvas.Surface, pts [][2]float64, width float64, col color.RGBA) {
	head := float64(d.tk().Space(overlayArrowHeadMult))
	ang := math.Atan2(pts[0][1]-pts[1][1], pts[0][0]-pts[1][0])
	for _, da := range []float64{math.Pi / 6, -math.Pi / 6} {
		render.DrawAALine(s, pts[1][0], pts[1][1],
			pts[1][0]+head*math.Cos(ang+da), pts[1][1]+head*math.Sin(ang+da), width, col)
	}
}

func rectOf(a, b [2]float64) render.Rect {
	x0, x1 := math.Min(a[0], b[0]), math.Max(a[0], b[0])
	y0, y1 := math.Min(a[1], b[1]), math.Max(a[1], b[1])
	return render.Rect{X: int(math.Round(x0)), Y: int(math.Round(y0)), W: int(math.Round(x1 - x0)), H: int(math.Round(y1 - y0))}
}

func (d *DrawOverlay) paintBadge(s canvas.Surface, st Stroke, selected bool) {
	tk := d.tk()
	cx, cy, r := d.badgeCircle(st)
	fill := d.strokeColor(st)
	on := tk.OnPrimary
	if st.Resolved {
		on = tk.Surface
	}
	if selected {
		render.DrawFilledCircle(s, cx, cy, r+float64(tk.Space(overlaySelectedMult)),
			render.WithOpacity(fill, render.StateSelectedOpacity))
	}
	render.DrawFilledCircle(s, cx, cy, r, fill)
	text := strconv.Itoa(st.Mark)
	tx := int(math.Round(cx)) - render.MeasureUITextWidthSmall(text)/2
	ty := int(math.Round(cy)) + render.UICapHeightSmall()/2
	render.DrawUITextSmall(s, text, tx, ty, on)
}
