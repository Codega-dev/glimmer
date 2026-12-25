package inputs

import (
	"image"
	"image/color"
	"strconv"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// GanttBarKind selects which shape a GanttBar paints: a dated bar, a
// zero-duration diamond, a parent summary bracket, or nothing for an
// unscheduled row (the cell stays empty but keeps its height).
type GanttBarKind int

const (
	GanttBarTask GanttBarKind = iota
	GanttBarMilestone
	GanttBarSummary
	GanttBarEmpty
	// GanttBarUnplaced is a row whose task has no dates: no bar, but a visible
	// mark, with the reason on hover.
	GanttBarUnplaced
)

// GanttBar is the per-row timeline cell: one dated bar, milestone
// diamond, or summary bracket positioned against a shared GanttTimescale.
// It keeps no children but its tooltip — so a Tree hosts one per
// (node, timeline-col) through GanttCellFor and the Tree's own cell cache
// owns its lifetime.
//
// The cell is as wide as the timeline column, so a bar sits at its scale
// position from the cell's left edge: when the Tree scrolls the column, the
// cell moves with it and the bar goes along.
//
// A bar or milestone narrower than a pixel stays visible (a short mark
// centred on its time) and can be hit within Space(3) of it, so a task that is
// an instant at this zoom can still be seen and clicked.
//
// Interaction is commit-through-signals: body drags, edge resizes, and
// progress drags mutate the bar live and publish day deltas / percents on
// release via SubscribeMove / SubscribeResize / SubscribeProgress.
// GanttCellFor wires those to the Tree's RowMutator, so server-bound trees
// write through mutations and read-only trees (nil mutator) simply never
// arm them.
//
// **invariant:** Scale is non-nil after construction; XFor positions are
// recomputed every Draw from Start/End, never cached across scale edits.
// **invariant:** a zero-value time or Scheduled == false paints Empty
// regardless of Kind — dateless rows never fabricate a bar.
// **invariant:** a bar with no tooltip text has no children.
type GanttBar struct {
	*core.BaseWidget
	Scale     *GanttTimescale
	Start     time.Time
	End       time.Time
	Scheduled bool
	Progress  int
	Kind      GanttBarKind
	LabelText string
	// LabelOutside keeps the label beside the bar, never on it, where it reads
	// on any fill. False writes it inside the bar when it fits.
	LabelOutside bool
	Blocked      bool
	Critical     bool
	Late         bool
	// Look dresses a task bar or milestone: see GanttLook.
	Look GanttLook

	// Style slots: zero means "derive from tokens at draw time".
	Fill           theme.ColorValue
	ProgressFill   theme.ColorValue
	MilestoneFill  theme.ColorValue
	SummaryFill    theme.ColorValue
	TextColor      theme.ColorValue
	BarHeightUnits float64

	// Tip is the tooltip text; empty shows none. Set it through SetTip.
	tip *ToolTip

	// Editable arms the drag handles. GanttCellFor sets it only when the
	// host Tree carries a RowMutator, so a source-backed tree without a
	// binding stays read-only by construction.
	Editable bool

	// movePub broadcasts a drag-to-move commit in days. ResizePub broadcasts a
	// GanttResizeEvent and progressPub a percent commit. Subscribe via
	// SubscribeMove / SubscribeResize / SubscribeProgress.
	movePub     core.Publisher[int]
	resizePub   core.Publisher[GanttResizeEvent]
	progressPub core.Publisher[int]
	clickPub    core.Publisher[struct{}]

	// pressedOnBar is set by a press inside HitRect, cleared by the release.
	pressedOnBar bool

	dragEdge  GanttBarEdge
	dragging  bool
	dragX0    int
	liveStart time.Time
	liveEnd   time.Time
	liveProg  int
}

// GanttBarEdge selects which affordance a resize commits through.
type GanttBarEdge int

// GanttResizeEvent is what a GanttBar publishes on an edge-resize commit:
// which edge moved and by how many days.
type GanttResizeEvent struct {
	Edge GanttBarEdge
	Days int
}

// SubscribeMove registers fn to fire with the day delta on a drag-to-move
// commit. Returns a handle that unsubscribes fn when called.
func (b *GanttBar) SubscribeMove(fn func(days int)) func() {
	return b.movePub.Subscribe(fn)
}

// SubscribeResize registers fn to fire on an edge-resize commit.
// Returns a handle that unsubscribes fn when called.
func (b *GanttBar) SubscribeResize(fn func(GanttResizeEvent)) func() {
	return b.resizePub.Subscribe(fn)
}

// SubscribeProgress registers fn to fire with the percent on a progress-drag
// commit. Returns a handle that unsubscribes fn when called.
func (b *GanttBar) SubscribeProgress(fn func(percent int)) func() {
	return b.progressPub.Subscribe(fn)
}

// SubscribeClicked registers fn to fire when a press and its release both land
// on the bar (HitRect), however narrow it draws, and the press was not a drag.
// A press elsewhere in the cell does not fire it. Returns a handle that
// unsubscribes fn when called.
func (b *GanttBar) SubscribeClicked(fn func()) func() {
	return b.clickPub.Subscribe(func(struct{}) { fn() })
}

// SetTip sets the tooltip shown while the pointer is over the bar's cell; empty
// text removes it. The tooltip is the bar's only child.
func (b *GanttBar) SetTip(text string) {
	switch {
	case text == "" && b.tip != nil:
		b.RemoveChild(b.tip)
		b.tip = nil
	case text != "" && b.tip == nil:
		b.tip = AttachToolTip(b, text)
		b.AddChild(b.tip)
	case text != "":
		b.tip.Text = text
	}
}

// Tip returns the tooltip text, empty when there is none.
func (b *GanttBar) Tip() string {
	if b.tip == nil {
		return ""
	}
	return b.tip.Text
}

const (
	GanttBarEdgeNone GanttBarEdge = iota
	GanttBarEdgeLeft
	GanttBarEdgeRight
	GanttBarEdgeProgress
	GanttBarEdgeBody
)

// accessRead reports whether the bar's effective access is AccessRead.
func (b *GanttBar) accessRead() bool {
	return core.EffectiveAccess(b) == core.AccessRead
}

// NewGanttBar builds a bar reading scale. The constructor floors the
// intrinsic minimum (a milestone diamond + label pad) so a shrinking
// parent layout never crushes the cell below a legible size; BarHeightUnits
// defaults to 5 grid units (20dp at base 4) with 1 unit of vertical pad.
// At AccessRead the bar starts no drag or resize, whether standalone or
// inside a Tree.
func NewGanttBar(id string, scale *GanttTimescale) *GanttBar {
	b := &GanttBar{BaseWidget: core.NewBaseWidget(id), Scale: scale, BarHeightUnits: 5}
	b.SetShape(render.Soft)
	tk := theme.Active().Tokens
	b.Hints.Min.W = tk.Space(6)
	b.Hints.Min.H = tk.Space(7)
	b.OnMouseDown = b.onMouseDown
	b.OnMouseMove = b.onMouseMove
	b.OnMouseUp = b.onMouseUp
	return b
}

// barHeight resolves the painted bar thickness from the per-widget Space
// multiple; the cell itself is two pad units taller.
func (b *GanttBar) barHeight() int {
	tk := theme.Active().Tokens
	h := tk.Space(b.BarHeightUnits)
	if h < 8 {
		h = 8
	}
	return h
}

func (b *GanttBar) effFill() theme.ColorValue {
	if b.Critical {
		return theme.TokenColor(theme.ColorError)
	}
	return b.Fill
}

// Measure reports the bar's natural footprint: the dated span width (so a
// content-sized timeline column fits its longest bar) and the bar height
// plus vertical pad.
func (b *GanttBar) Measure(c render.Constraints) render.Size {
	tk := theme.Active().Tokens
	h := b.barHeight() + 2*tk.Space(1)
	w := b.Hints.Min.W
	if b.Scheduled && b.Scale != nil {
		if span := b.Scale.WidthFor(b.Start, b.End); span > w {
			w = span
		}
		if b.Kind == GanttBarTask {
			if tw := render.MeasureUITextWidth(b.LabelText); tw > 0 {
				need := b.Scale.WidthFor(b.Start, b.End) + tk.Space(2) + tw
				if need > w {
					w = need
				}
			}
		}
	}
	return b.ClampToHints(render.Size{W: w, H: h}, c)
}

// Layout pins the cell rect.
func (b *GanttBar) Layout(r render.Rect) { b.SetBounds(r) }

// Draw paints the bar against the live scale: rounded track + progress
// fill for tasks, an AA diamond for milestones, a top bracket for
// summaries. Labels paint inside the bar when they fit, else trail it.
// Blocked rows carry an Error-tinted edge; every colour resolves from
// tokens (or the style-field override) — never a literal.
func (b *GanttBar) Draw(s canvas.Surface) {
	r := b.Bounds()
	if r.W <= 0 || r.H <= 0 || b.Scale == nil {
		return
	}
	tk := theme.Active().Tokens
	b.drawExcluded(s, tk, r)
	if b.Kind == GanttBarUnplaced {
		b.drawUnplaced(s, tk, r)
		return
	}
	if !b.Scheduled {
		return
	}
	start, end := b.Start, b.End
	if b.dragging {
		start, end = b.liveStart, b.liveEnd
	}
	prog := b.Progress
	if b.dragging && b.dragEdge == GanttBarEdgeProgress {
		prog = b.liveProg
	}
	barH := b.barHeight()
	cy := r.Y + r.H/2
	switch b.Kind {
	case GanttBarMilestone:
		b.drawMilestone(s, tk, r, cy, barH)
	case GanttBarSummary:
		b.drawSummary(s, tk, r, start, end, cy, barH)
	case GanttBarEmpty:
		return
	default:
		b.drawTask(s, tk, r, start, end, cy, barH, prog)
	}
}

// drawExcluded shades the days the scale excludes behind the bar, across the
// whole cell, so the bands read as one column of the timeline.
func (b *GanttBar) drawExcluded(s canvas.Surface, tk theme.Tokens, r render.Rect) {
	ex := b.Scale.Exclude
	if ex == nil {
		return
	}
	fill := ex.Fill.Or(render.WithOpacity(tk.OnSurface, render.StateHoverOpacity))
	for _, sp := range b.Scale.ExcludedSpans(-r.X, r.W) {
		x0, x1 := r.X+sp.X, r.X+sp.X+sp.W
		if x0 < r.X {
			x0 = r.X
		}
		if x1 > r.X+r.W {
			x1 = r.X + r.W
		}
		if x1 > x0 {
			s.FillRect(image.Rect(x0, r.Y, x1, r.Y+r.H), fill)
		}
	}
}

// span places the bar's [start, end) in x, as a rect-less pair of ends from
// the cell's left edge. A span narrower than a pixel is widened to a short mark
// centred on its time, so it does not vanish or flicker as the zoom moves. A
// summary bracket is never narrower than a milestone's diamond: the bracket of a
// group that is all one instant spans the diamonds below it, where a mark of a
// pixel or two would say nothing.
func (b *GanttBar) span(r render.Rect, start, end time.Time) (x0, x1 int) {
	f0, f1 := b.Scale.XFloat(start), b.Scale.XFloat(end)
	mark := max(theme.Active().Tokens.Space(ganttMinMarkUnits), 2)
	least := 1.0
	if b.Kind == GanttBarSummary {
		mark = b.barHeight()
		least = float64(mark)
	}
	if f1-f0 >= least {
		return r.X + int(f0), r.X + int(f1)
	}
	x0 = r.X + int((f0+f1)/2) - mark/2
	return x0, x0 + mark
}

// ganttMinMarkUnits is the width, in Space units, of the mark a bar narrower
// than a pixel draws, and ganttHitUnits the width of its click target.
const (
	ganttMinMarkUnits = 0.5
	ganttHitUnits     = 3
)

func (b *GanttBar) drawTask(s canvas.Surface, tk theme.Tokens, r render.Rect, start, end time.Time, cy, barH, prog int) {
	x0, x1 := b.span(r, start, end)
	y := cy - barH/2
	bar := render.Rect{X: x0, Y: y, W: x1 - x0, H: barH}.Intersect(r)
	if bar.IsEmpty() {
		return
	}
	radius := theme.ShapeRadius(b.Shape(), bar.W, bar.H)
	track := b.Fill.Or(tk.SurfaceHighest)
	if b.Critical && b.Fill.IsZero() {
		// A critical task shows it before any of it is done.
		track = ganttCriticalTrack(tk)
	}
	render.DrawRoundedFilled(s, bar, radius, track)
	pw := 0
	fill := b.ProgressFill.Or(tk.Primary)
	if b.Critical {
		fill = theme.TokenColor(theme.ColorError).Resolve(tk)
	}
	if b.Look == GanttLookDone && b.ProgressFill.IsZero() {
		fill = ganttLookInk(tk, b.Critical)
	}
	if pw = b.progressWidth(bar, prog); pw > 0 {
		frect := render.Rect{X: bar.X, Y: bar.Y, W: pw, H: bar.H}
		render.DrawRoundedFilled(s, frect, radius, fill)
	}
	if b.Blocked || b.Late {
		edge := theme.TokenColor(theme.ColorError).Resolve(tk)
		s.FillRect(image.Rect(bar.X, bar.Y, bar.X+2, bar.Y+bar.H), edge)
	}
	switch b.Look {
	case GanttLookActive:
		render.DrawRoundedOutline(s, bar, radius, ganttRingWidth, ganttRingInk(tk, b.Critical))
	case GanttLookDone:
		drawCheck(s, bar, render.BestInk(fill, tk.OnSurface, tk.Surface))
	}
	b.drawLabel(s, tk, r, bar, pw, track, fill)
}

// progressWidth is how much of bar the progress fill covers. Done reads as the
// whole bar filled, whatever the progress says.
func (b *GanttBar) progressWidth(bar render.Rect, prog int) int {
	if b.Look == GanttLookDone {
		prog = 100
	}
	return bar.W * max(prog, 0) / 100
}

// ganttLabelSpot is where a bar's label goes: on the track, on the progress
// fill, beside the bar, or nowhere.
type ganttLabelSpot int

const (
	ganttLabelNowhere ganttLabelSpot = iota
	ganttLabelOnTrack
	ganttLabelOnProgress
	ganttLabelBeside
)

// labelSpot places the label: on the bar when all of it lies over one fill, and
// beside the bar when it would straddle the progress edge or does not fit. pw is
// the progress fill's width; box is the text's.
func (b *GanttBar) labelSpot(cell, bar render.Rect, pw int) (box render.Rect, spot ganttLabelSpot) {
	if b.LabelText == "" {
		return render.Rect{}, ganttLabelNowhere
	}
	gap := theme.Active().Tokens.Space(1)
	box = render.Rect{Y: bar.Y + (bar.H-render.UITextHeight)/2, W: render.MeasureUITextWidth(b.LabelText), H: render.UITextHeight}
	if !b.LabelOutside && box.W+6 <= bar.W {
		box.X = bar.X + (bar.W-box.W)/2
		switch {
		case pw == 0 || box.X >= bar.X+pw:
			return box, ganttLabelOnTrack
		case box.Right() <= bar.X+pw:
			return box, ganttLabelOnProgress
		}
	}
	box.X = bar.Right() + gap
	if box.Right() > cell.Right() {
		// No room after the bar: read before it instead.
		box.X = bar.X - gap - box.W
		if !b.LabelOutside || box.X < cell.X {
			return render.Rect{}, ganttLabelNowhere
		}
	}
	return box, ganttLabelBeside
}

// drawLabel writes the label where labelSpot puts it, in the ink that reads on
// what is under it.
func (b *GanttBar) drawLabel(s canvas.Surface, tk theme.Tokens, cell, bar render.Rect, pw int, track, progress color.RGBA) {
	box, spot := b.labelSpot(cell, bar, pw)
	ink := tk.OnSurface
	switch spot {
	case ganttLabelNowhere:
		return
	case ganttLabelOnTrack:
		ink = render.BestInk(track, tk.OnSurface, tk.OnPrimary)
	case ganttLabelOnProgress:
		ink = render.BestInk(progress, tk.OnSurface, tk.OnPrimary)
	}
	render.DrawUIText(s, b.LabelText, box.X, box.Y+render.UITextBaseline, b.TextColor.Or(ink))
}

// inkIn is what the bar draws in cell, for chrome that must keep off it: the box
// of its shape and the box of a label beside it. Either is empty when the bar
// draws none.
func (b *GanttBar) inkIn(cell render.Rect) (shape, label render.Rect) {
	if b.Scale == nil || !b.Scheduled || b.Kind == GanttBarEmpty || b.Kind == GanttBarUnplaced {
		return render.Rect{}, render.Rect{}
	}
	barH := b.barHeight()
	cy := cell.Y + cell.H/2
	if b.Kind == GanttBarMilestone {
		h := milestoneHalf(barH)
		x := cell.X + b.Scale.XFor(b.Start)
		return render.Rect{X: x - h, Y: cy - h, W: 2 * h, H: 2 * h}.Intersect(cell), b.milestoneLabel(cell, x, cy, h)
	}
	x0, x1 := b.span(cell, b.Start, b.End)
	shape = render.Rect{X: x0, Y: cy - barH/2, W: x1 - x0, H: barH}.Intersect(cell)
	if b.Kind == GanttBarTask && !shape.IsEmpty() {
		if box, spot := b.labelSpot(cell, shape, b.progressWidth(shape, b.Progress)); spot == ganttLabelBeside {
			label = box
		}
	}
	return shape, label
}

// milestoneHalf is half the width of a milestone's diamond on a bar barH thick.
func milestoneHalf(barH int) int { return max(barH/2, 5) }

// milestoneLabel is the box of a milestone's label, to the right of its diamond
// at (x, cy) reaching h each way; empty when there is none or no room for it.
func (b *GanttBar) milestoneLabel(cell render.Rect, x, cy, h int) render.Rect {
	if b.LabelText == "" {
		return render.Rect{}
	}
	box := render.Rect{X: x + h + theme.Active().Tokens.Space(1), Y: cy - render.UITextHeight/2, W: render.MeasureUITextWidth(b.LabelText), H: render.UITextHeight}
	if box.W <= 0 || box.Right() > cell.Right() {
		return render.Rect{}
	}
	return box
}

func (b *GanttBar) drawMilestone(s canvas.Surface, tk theme.Tokens, r render.Rect, cy, barH int) {
	x := r.X + b.Scale.XFor(b.Start)
	h := milestoneHalf(barH)
	c := float64(x)
	y := float64(cy)
	diamond := [][2]float64{{c, y - float64(h)}, {c + float64(h), y}, {c, y + float64(h)}, {c - float64(h), y}}
	fill := b.MilestoneFill.Or(tk.Primary)
	if b.Critical && b.MilestoneFill.IsZero() {
		fill = theme.TokenColor(theme.ColorError).Resolve(tk)
	}
	if b.Look == GanttLookDone && b.MilestoneFill.IsZero() {
		fill = ganttLookInk(tk, b.Critical)
	}
	if b.Look == GanttLookActive {
		// Hollow: the outline of the diamond, inside its footprint.
		in := float64(h) - ganttRingWidth/2.0
		render.DrawAAPolyline(s, [][2]float64{
			{c, y - in}, {c + in, y}, {c, y + in}, {c - in, y}, {c, y - in},
		}, ganttRingWidth, fill)
	} else {
		render.DrawAAFilledQuad(s,
			[2]float64{diamond[0][0], diamond[0][1]},
			[2]float64{diamond[1][0], diamond[1][1]},
			[2]float64{diamond[2][0], diamond[2][1]},
			[2]float64{diamond[3][0], diamond[3][1]},
			fill)
	}
	if box := b.milestoneLabel(r, x, cy, h); !box.IsEmpty() {
		render.DrawUIText(s, b.LabelText, box.X, box.Y+render.UITextBaseline, b.TextColor.Or(tk.OnSurface))
	}
}

func (b *GanttBar) drawSummary(s canvas.Surface, tk theme.Tokens, r render.Rect, start, end time.Time, cy, barH int) {
	x0, x1 := b.span(r, start, end)
	fill := b.SummaryFill.Or(tk.OnSurfaceVariant)
	top := barH / 3
	if top < 3 {
		top = 3
	}
	y := cy - barH/2
	s.FillRect(image.Rect(x0, y, x1, y+top), fill)
	s.FillRect(image.Rect(x0, y, x0+2, y+barH), fill)
	s.FillRect(image.Rect(x1-2, y, x1, y+barH), fill)
	if b.LabelText != "" {
		tw := render.MeasureUITextWidth(b.LabelText)
		ty := y + barH + 1
		if ty+render.UITextHeight <= r.Y+r.H && x0+tw <= r.X+r.W {
			render.DrawUIText(s, b.LabelText, x0, ty+render.UITextBaseline, b.TextColor.Or(tk.OnSurface))
		}
	}
}

// --- Editing -----------------------------------------------------------

func (b *GanttBar) barRect() render.Rect {
	r := b.Bounds()
	barH := b.barHeight()
	cy := r.Y + r.H/2
	x0, x1 := b.span(r, b.Start, b.End)
	return render.Rect{X: x0, Y: cy - barH/2, W: x1 - x0, H: barH}
}

// HitRect is where a press counts as on the bar: its drawn rect, widened to
// Space(3) when it is narrower, so an instant at this zoom can still be hit.
// Empty for a bar that draws nothing.
func (b *GanttBar) HitRect() render.Rect {
	if b.Scale == nil || !b.Scheduled || b.Kind == GanttBarEmpty {
		return render.Rect{}
	}
	r := b.Bounds()
	barH := b.barHeight()
	hit := theme.Active().Tokens.Space(ganttHitUnits)
	if b.Kind == GanttBarMilestone {
		x := r.X + b.Scale.XFor(b.Start)
		return render.Rect{X: x - hit/2, Y: r.Y + r.H/2 - barH/2, W: hit, H: barH}
	}
	bar := b.barRect()
	if bar.W < hit {
		bar.X -= (hit - bar.W) / 2
		bar.W = hit
	}
	return bar
}

func (b *GanttBar) onMouseDown(ev *core.MouseEvent) {
	if ev.Button == core.MouseButtonLeft {
		b.pressedOnBar = b.HitRect().ContainsPoint(ev.Pos)
	}
	if !b.Editable || b.accessRead() || b.Scale == nil || !b.Scheduled || b.Kind != GanttBarTask {
		return
	}
	if ev.Button != core.MouseButtonLeft {
		return
	}
	bar := b.barRect()
	edge := GanttBarEdgeBody
	const grip = 6
	if ev.Pos.X < bar.X+grip && ev.Pos.X >= bar.X-2 {
		edge = GanttBarEdgeLeft
	} else if ev.Pos.X > bar.X+bar.W-grip && ev.Pos.X <= bar.X+bar.W+2 {
		edge = GanttBarEdgeRight
	} else if ev.Pos.X < bar.X || ev.Pos.X > bar.X+bar.W {
		return
	}
	if edge == GanttBarEdgeBody && ev.Pos.Y >= bar.Y+bar.H-5 {
		edge = GanttBarEdgeProgress
	}
	b.dragEdge = edge
	b.dragging = true
	b.dragX0 = ev.Pos.X
	b.liveStart = b.Start
	b.liveEnd = b.End
	b.liveProg = b.Progress
	ev.Handled = true
}

func (b *GanttBar) onMouseMove(ev *core.MouseMoveEvent) {
	if b.accessRead() {
		b.dragging = false
		b.dragEdge = GanttBarEdgeNone
		return
	}
	if !b.dragging || b.Scale == nil {
		return
	}
	if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
		b.dragging = false
		b.dragEdge = GanttBarEdgeNone
		return
	}
	dx := ev.Pos.X - b.dragX0
	dayPx := b.Scale.PixelsPerDay
	if dayPx <= 0 {
		return
	}
	switch b.dragEdge {
	case GanttBarEdgeProgress:
		bar := b.barRect()
		rel := ev.Pos.X - bar.X
		pct := 0
		if bar.W > 0 {
			pct = rel * 100 / bar.W
		}
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		b.liveProg = pct
	default:
		days := int(float64(dx) / dayPx)
		switch b.dragEdge {
		case GanttBarEdgeLeft:
			cand := b.Start.AddDate(0, 0, days)
			cand = b.Scale.Snap(cand)
			if cand.After(b.End) {
				cand = b.End
			}
			b.liveStart = cand
			b.liveEnd = b.End
		case GanttBarEdgeRight:
			cand := b.End.AddDate(0, 0, days)
			cand = b.Scale.Snap(cand)
			if cand.Before(b.Start) {
				cand = b.Start
			}
			b.liveStart = b.Start
			b.liveEnd = cand
		default:
			delta := b.Scale.Snap(b.Start.AddDate(0, 0, days)).Sub(b.Start)
			b.liveStart = b.Start.Add(delta)
			b.liveEnd = b.End.Add(delta)
		}
	}
	b.Repaint()
	ev.Handled = true
}

func (b *GanttBar) onMouseUp(ev *core.MouseEvent) {
	clicked := b.pressedOnBar && b.HitRect().ContainsPoint(ev.Pos)
	b.pressedOnBar = false
	if b.dragging {
		b.dragging = false
		if b.commitDrag() {
			clicked = false
		}
		b.dragEdge = GanttBarEdgeNone
		ev.Handled = true
	}
	if clicked {
		b.clickPub.Publish(struct{}{})
	}
}

// commitDrag publishes what the drag changed and reports whether it changed
// anything, so a press and release in place still counts as a click.
func (b *GanttBar) commitDrag() bool {
	if b.accessRead() {
		return false
	}
	switch b.dragEdge {
	case GanttBarEdgeProgress:
		b.progressPub.Publish(b.liveProg)
		return b.liveProg != b.Progress
	case GanttBarEdgeLeft:
		if days := int(b.liveStart.Sub(b.Start).Hours() / 24); days != 0 {
			b.resizePub.Publish(GanttResizeEvent{Edge: GanttBarEdgeLeft, Days: days})
			return true
		}
	case GanttBarEdgeRight:
		if days := int(b.liveEnd.Sub(b.End).Hours() / 24); days != 0 {
			b.resizePub.Publish(GanttResizeEvent{Edge: GanttBarEdgeRight, Days: days})
			return true
		}
	case GanttBarEdgeBody:
		if days := int(b.liveStart.Sub(b.Start).Hours() / 24); days != 0 {
			b.movePub.Publish(days)
			return true
		}
	}
	return false
}

// --- Tree binding ---------------------------------------------------------

// timelineActiveFor reports whether column i paints the timeline
// treatment: a designated column plus a live scale.
func (tt *Tree) timelineActiveFor(i int) bool {
	return tt.TimelineScale != nil && i == tt.TimelineCol && i >= 0 && i < len(tt.columns)
}

// SetupGantt turns a Tree into a Gantt: it appends the wide timeline
// column, pins the grid columns frozen, installs the shared scale, and
// builds bars from each row's Record. Width spans the dated range of
// rows (plus padDays each side); pass rows dated in the source's range.
// It returns the timeline column index.
func (tt *Tree) SetupGantt(scale *GanttTimescale, rows []Row, padDays int, width int) int {
	cols := append(append([]TreeColumn(nil), tt.Columns()...), TreeColumn{
		Title:    "Timeline",
		Sizing:   ColumnFixed,
		Width:    GanttSpanWidth(scale, rows, padDays, width),
		MinWidth: GanttSpanWidth(scale, rows, padDays, width),
	})
	gridCols := len(tt.Columns())
	tt.SetColumns(cols)
	tt.TimelineScale = scale
	tt.TimelineCol = gridCols
	tt.SetFrozenCols(gridCols)
	tt.CellFor = func(node *TreeNode, col int) core.Widget {
		if col == tt.TimelineCol {
			return GanttCellFor(tt, node)
		}
		return tt.defaultCellFor(node, col)
	}
	return gridCols
}

// GanttSpanWidth resolves the timeline column width: the dated span of
// rows at the scale plus padDays of breathing room each side, floored to
// the fallback width so an empty or dateless source still scrolls.
func GanttSpanWidth(scale *GanttTimescale, rows []Row, padDays int, fallback int) int {
	if scale == nil {
		if fallback > 0 {
			return fallback
		}
		return 800
	}
	var min, max time.Time
	found := false
	for _, r := range rows {
		s, e, ok := GanttDatesOf(r.Record)
		if !ok {
			continue
		}
		if !found || s.Before(min) {
			min = s
		}
		if !found || e.After(max) {
			max = e
		}
		found = true
	}
	if !found {
		if fallback > 0 {
			return fallback
		}
		return 800
	}
	if padDays < 0 {
		padDays = 0
	}
	w := scale.WidthFor(min.AddDate(0, 0, -padDays), max.AddDate(0, 0, padDays))
	if w < fallback {
		return fallback
	}
	return w
}

// GanttCellFor builds the timeline cell for (node): a GanttBar positioned
// from the node's Record dates, with progress derived from state and the
// blocked flag raised from blocked_by. Milestones (start == end) and
// summary rows (node has kids) pick their own shape; unscheduled rows
// return an empty bar that keeps row height. Commits route through the
// Tree's RowMutator as date-cell text ("2006-01-02") so server bindings
// receive ordinary UpdateCell writes — never node surgery.
func GanttCellFor(tt *Tree, node *TreeNode) core.Widget {
	scale := tt.TimelineScale
	if scale == nil {
		return nil
	}
	bar := NewGanttBar(node.Label+".gantt", scale)
	cfg := tt.GanttOverlay
	rec := node.Record
	start, end, scheduled := GanttDatesOf(rec)
	bar.Scheduled = scheduled
	bar.Start, bar.End = start, end
	switch {
	case cfg == nil || cfg.Labels == GanttLabelName:
		bar.LabelText = node.Label
	case cfg.Labels == GanttLabelTimes && scheduled && GanttTaskHasTime(start, end):
		bar.LabelText = ganttTimesLabel(start, end)
		bar.LabelOutside = true
	}
	bar.Look = ganttLookOf(rec)
	bar.Progress = GanttProgressOf(rec)
	bar.Blocked = len(GanttBlockedByOf(rec)) > 0
	bar.Critical = cfg.isCritical(tt.ganttKeyOf(node), rec)
	if tt.ReadOnly && !bar.Critical {
		// A figure has no hover or selection to tint a row, so its bars carry
		// their own: the track a tint of the accent, not the page's white.
		bar.Fill = theme.TokenColor(theme.ColorInversePrimary)
	}
	if cfg == nil || !cfg.HideLate {
		if lateDays, late := GanttLateBy(rec, ganttNow(cfg)); late && lateDays >= 0 {
			bar.Late = true
		}
	}
	if cfg != nil && cfg.Tips && scheduled {
		bar.SetTip(GanttTipText(node.Label, start, end))
	}
	commit := func(t time.Time) string { return ganttCommitText(t, GanttTaskHasTime(start, end)) }
	if why := ganttUnplacedOf(rec); why != "" {
		bar.Kind = GanttBarUnplaced
		bar.LabelText = ""
		bar.SetTip("Not placed: " + why)
		return bar
	}
	switch {
	case !scheduled:
		bar.Kind = GanttBarEmpty
	case node.HasUnloadedChildren || len(node.Children) > 0 || node.hasKids:
		// A parent is a bracket even when its children all fall on one day: a
		// diamond is a task of no length, not a group of them.
		bar.Kind = GanttBarSummary
	case GanttIsMilestone(rec):
		bar.Kind = GanttBarMilestone
	default:
		bar.Kind = GanttBarTask
	}
	if m := tt.activeMutator(); m != nil && bar.Kind == GanttBarTask {
		bar.Editable = true
		startCol, endCol := ganttDateColumns(tt)
		bar.SubscribeMove(func(days int) {
			ns := commit(start.AddDate(0, 0, days))
			ne := commit(end.AddDate(0, 0, days))
			if startCol >= 0 {
				m.UpdateCell(node, startCol, ns)
			}
			if endCol >= 0 {
				m.UpdateCell(node, endCol, ne)
			}
		})
		bar.SubscribeResize(func(ev GanttResizeEvent) {
			edge, days := ev.Edge, ev.Days
			if edge == GanttBarEdgeLeft && startCol >= 0 {
				m.UpdateCell(node, startCol, commit(start.AddDate(0, 0, days)))
			}
			if edge == GanttBarEdgeRight && endCol >= 0 {
				m.UpdateCell(node, endCol, commit(end.AddDate(0, 0, days)))
			}
		})
		bar.SubscribeProgress(func(percent int) {
			if col := ganttProgressColumn(tt); col >= 0 {
				m.UpdateCell(node, col, strconv.Itoa(percent))
			}
		})
	}
	return bar
}

// ganttCommitText is the date cell text an edit writes: the day, plus the time
// of day for a task that has one, so a move never drops its hours.
func ganttCommitText(t time.Time, withTime bool) string {
	if withTime {
		return t.Format("2006-01-02 15:04")
	}
	return t.Format("2006-01-02")
}

// ganttTimesLabel is the bar label of a task with times: "09:00 – 11:30", "09:00"
// for an instant, and the dates too when it crosses midnight.
func ganttTimesLabel(start, end time.Time) string {
	if sameClockMoment(start, end) {
		return start.Format("15:04")
	}
	sy, sm, sd := start.Date()
	if ey, em, ed := end.Date(); sy == ey && sm == em && sd == ed {
		return start.Format("15:04") + " – " + end.Format("15:04")
	}
	return start.Format("Jan 2 15:04") + " – " + end.Format("Jan 2 15:04")
}

func ganttDateColumns(tt *Tree) (startCol, endCol int) {
	startCol, endCol = -1, -1
	for i, c := range tt.Columns() {
		switch c.Field {
		case GanttRecordStart:
			startCol = i
		case GanttRecordEnd:
			endCol = i
		}
	}
	return startCol, endCol
}

func ganttProgressColumn(tt *Tree) int {
	for i, c := range tt.Columns() {
		if c.Field == GanttRecordProgress {
			return i
		}
	}
	return -1
}

// paintTimelineHeader replaces the plain title for the timeline column
// with the dual-tier date header: the upper grouping band over the lower
// cell band, both clipped to the column so scrolled-out ticks never paint
// outside the Tree. Ticks read the same scale the bars do.
func (tt *Tree) paintTimelineHeader(target canvas.Surface, core render.Rect, headerH, x, colW int) {
	scale := tt.TimelineScale
	if scale == nil || colW <= 0 || headerH <= 0 {
		return
	}
	tok := theme.Active().Tokens
	clip := image.Rect(x, core.Y, x+colW, core.Y+headerH).
		Intersect(image.Rect(core.X, core.Y, core.X+core.W, core.Y+headerH))
	// The timeline column scrolls: keep its ticks out from under the
	// frozen block like every other scrollable title.
	if edge := tt.frozenEdge(tt.columnWidths()); clip.Min.X < edge {
		clip.Min.X = edge
	}
	if clip.Empty() {
		return
	}
	sub := target.SubSurface(clip)
	upper, lower := scale.HeaderTiers(0, colW)
	if scale.NoHeader {
		upper, lower = nil, nil
	}
	upperH := headerH / 2
	lowerH := headerH - upperH
	upperY := core.Y
	lowerY := core.Y + upperH
	upperFill := tok.SurfaceDim
	if upperFill.A == 0 {
		upperFill = tok.Surface
	}
	sub.FillRect(image.Rect(clip.Min.X, upperY, clip.Max.X, upperY+upperH), upperFill)
	// A group label stays at the left edge of the visible timeline when its
	// group began scrolled out of it; a cell label belongs to its tick line, so
	// it is drawn only when that line is in view. Either is drawn only if the
	// visible part of its cell holds it: two labels never overlap.
	paint := func(t GanttTick, y int, col color.RGBA, stick bool) {
		x0, x1 := x+t.X, min(x+t.X+t.W, clip.Max.X)
		if x0 < clip.Min.X {
			if !stick {
				return
			}
			x0 = clip.Min.X
		}
		if (GanttTick{W: x1 - x0}).Fits(render.MeasureUITextWidthSmall(t.Label)) {
			render.DrawUITextSmall(sub, t.Label, x0+ganttLabelPad(), y, col)
		}
	}
	upperBase := upperY + (upperH-render.UITextHeightSmall)/2 + render.UITextBaselineSmall
	lowerBase := lowerY + (lowerH-render.UITextHeightSmall)/2 + render.UITextBaselineSmall
	for _, t := range upper {
		paint(t, upperBase, tok.OnSurfaceVariant, true)
	}
	grid := tok.OutlineVariant
	for _, t := range lower {
		lx := x + t.X
		if grid.A > 0 {
			sub.FillRect(image.Rect(lx, lowerY, lx+1, lowerY+lowerH), grid)
		}
		paint(t, lowerBase, tok.OnSurface, false)
		if t.Major && grid.A > 0 {
			sub.FillRect(image.Rect(lx, core.Y, lx+1, core.Y+headerH), grid)
		}
	}
}
