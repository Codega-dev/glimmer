package inputs

import (
	"github.com/ricochet2200/glimmer/clock"
	"image"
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
)

// GanttBar is the per-row timeline cell: one dated bar, milestone
// diamond, or summary bracket positioned against a shared GanttTimescale.
// It is a leaf — it keeps no children — so a Tree hosts one per
// (node, timeline-col) through GanttCellFor and the Tree's own cell cache
// owns its lifetime.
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
type GanttBar struct {
	*core.BaseWidget
	Scale     *GanttTimescale
	Start     time.Time
	End       time.Time
	Scheduled bool
	Progress  int
	Kind      GanttBarKind
	LabelText string
	Blocked   bool
	Critical  bool
	Late      bool

	// Style slots: zero means "derive from tokens at draw time".
	Fill           theme.ColorValue
	ProgressFill   theme.ColorValue
	MilestoneFill  theme.ColorValue
	SummaryFill    theme.ColorValue
	TextColor      theme.ColorValue
	BarHeightUnits float64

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

const (
	GanttBarEdgeNone GanttBarEdge = iota
	GanttBarEdgeLeft
	GanttBarEdgeRight
	GanttBarEdgeProgress
	GanttBarEdgeBody
)

// NewGanttBar builds a bar reading scale. The constructor floors the
// intrinsic minimum (a milestone diamond + label pad) so a shrinking
// parent layout never crushes the cell below a legible size; BarHeightUnits
// defaults to 5 grid units (20dp at base 4) with 1 unit of vertical pad.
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
	if r.W <= 0 || r.H <= 0 || b.Scale == nil || !b.Scheduled {
		return
	}
	tk := theme.Active().Tokens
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

func (b *GanttBar) drawTask(s canvas.Surface, tk theme.Tokens, r render.Rect, start, end time.Time, cy, barH, prog int) {
	x0 := b.Scale.XFor(start)
	x1 := b.Scale.XFor(end)
	if x1 <= x0 {
		x1 = x0 + 1
	}
	y := cy - barH/2
	bar := render.Rect{X: x0, Y: y, W: x1 - x0, H: barH}.Intersect(r)
	if bar.IsEmpty() {
		return
	}
	radius := theme.ShapeRadius(b.Shape(), bar.W, bar.H)
	track := b.Fill.Or(tk.SurfaceHighest)
	render.DrawRoundedFilled(s, bar, radius, track)
	if prog > 0 {
		pw := bar.W * prog / 100
		if pw > 0 {
			fill := b.ProgressFill.Or(tk.Primary)
			if b.Critical {
				fill = theme.TokenColor(theme.ColorError).Resolve(tk)
			}
			frect := render.Rect{X: bar.X, Y: bar.Y, W: pw, H: bar.H}
			render.DrawRoundedFilled(s, frect, radius, fill)
		}
	}
	if b.Blocked || b.Late {
		edge := theme.TokenColor(theme.ColorError).Resolve(tk)
		s.FillRect(image.Rect(bar.X, bar.Y, bar.X+2, bar.Y+bar.H), edge)
	}
	b.drawLabel(s, tk, r, bar)
}

func (b *GanttBar) drawLabel(s canvas.Surface, tk theme.Tokens, cell, bar render.Rect) {
	if b.LabelText == "" {
		return
	}
	tw := render.MeasureUITextWidth(b.LabelText)
	ty := bar.Y + (bar.H-render.UITextHeight)/2
	inside := b.TextColor.Or(tk.OnPrimary)
	outside := b.TextColor.Or(tk.OnSurface)
	if tw+6 <= bar.W {
		tx := bar.X + (bar.W-tw)/2
		render.DrawUIText(s, b.LabelText, tx, ty, inside)
		return
	}
	tx := bar.X + bar.W + tk.Space(1)
	if tx+tw > cell.X+cell.W {
		return
	}
	render.DrawUIText(s, b.LabelText, tx, ty, outside)
}

func (b *GanttBar) drawMilestone(s canvas.Surface, tk theme.Tokens, r render.Rect, cy, barH int) {
	x := b.Scale.XFor(b.Start)
	h := barH / 2
	if h < 5 {
		h = 5
	}
	c := float64(x)
	y := float64(cy)
	diamond := [][2]float64{{c, y - float64(h)}, {c + float64(h), y}, {c, y + float64(h)}, {c - float64(h), y}}
	fill := b.MilestoneFill.Or(tk.Primary)
	render.DrawAAFilledQuad(s,
		[2]float64{diamond[0][0], diamond[0][1]},
		[2]float64{diamond[1][0], diamond[1][1]},
		[2]float64{diamond[2][0], diamond[2][1]},
		[2]float64{diamond[3][0], diamond[3][1]},
		fill)
	if b.LabelText != "" {
		tx := x + h + tk.Space(1)
		tw := render.MeasureUITextWidth(b.LabelText)
		if tw > 0 && tx+tw <= r.X+r.W {
			render.DrawUIText(s, b.LabelText, tx, cy-render.UITextHeight/2, b.TextColor.Or(tk.OnSurface))
		}
	}
}

func (b *GanttBar) drawSummary(s canvas.Surface, tk theme.Tokens, r render.Rect, start, end time.Time, cy, barH int) {
	x0 := b.Scale.XFor(start)
	x1 := b.Scale.XFor(end)
	if x1 <= x0 {
		x1 = x0 + 1
	}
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
			render.DrawUIText(s, b.LabelText, x0, ty, b.TextColor.Or(tk.OnSurface))
		}
	}
}

// --- Editing -----------------------------------------------------------

func (b *GanttBar) barRect() render.Rect {
	r := b.Bounds()
	barH := b.barHeight()
	cy := r.Y + r.H/2
	x0 := b.Scale.XFor(b.Start)
	x1 := b.Scale.XFor(b.End)
	if x1 <= x0 {
		x1 = x0 + 1
	}
	return render.Rect{X: x0, Y: cy - barH/2, W: x1 - x0, H: barH}
}

func (b *GanttBar) onMouseDown(ev *core.MouseEvent) {
	if !b.Editable || b.Scale == nil || !b.Scheduled || b.Kind != GanttBarTask {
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
	if !b.dragging {
		return
	}
	b.dragging = false
	dayPx := b.Scale.PixelsPerDay
	switch b.dragEdge {
	case GanttBarEdgeProgress:
		b.progressPub.Publish(b.liveProg)
	case GanttBarEdgeLeft, GanttBarEdgeRight, GanttBarEdgeBody:
		if dayPx > 0 {
			switch b.dragEdge {
			case GanttBarEdgeLeft:
				days := int(b.liveStart.Sub(b.Start).Hours() / 24)
				if days != 0 {
					b.resizePub.Publish(GanttResizeEvent{Edge: GanttBarEdgeLeft, Days: days})
				}
			case GanttBarEdgeRight:
				days := int(b.liveEnd.Sub(b.End).Hours() / 24)
				if days != 0 {
					b.resizePub.Publish(GanttResizeEvent{Edge: GanttBarEdgeRight, Days: days})
				}
			default:
				days := int(b.liveStart.Sub(b.Start).Hours() / 24)
				if days != 0 {
					b.movePub.Publish(days)
				}
			}
		}
	}
	b.dragEdge = GanttBarEdgeNone
	ev.Handled = true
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
		return nil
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
	bar.LabelText = node.Label
	rec := node.Record
	start, end, scheduled := GanttDatesOf(rec)
	bar.Scheduled = scheduled
	bar.Start, bar.End = start, end
	bar.Progress = GanttProgressOf(rec)
	bar.Blocked = len(GanttBlockedByOf(rec)) > 0
	if lateDays, late := GanttLateBy(rec, clock.Now()); late && lateDays >= 0 {
		bar.Late = true
	}
	switch {
	case !scheduled:
		bar.Kind = GanttBarEmpty
	case GanttIsMilestone(rec):
		bar.Kind = GanttBarMilestone
	case node.HasUnloadedChildren || len(node.Children) > 0 || node.hasKids:
		bar.Kind = GanttBarSummary
	default:
		bar.Kind = GanttBarTask
	}
	if m := tt.activeMutator(); m != nil && bar.Kind == GanttBarTask {
		bar.Editable = true
		startCol, endCol := ganttDateColumns(tt)
		bar.SubscribeMove(func(days int) {
			ns := start.AddDate(0, 0, days).Format("2006-01-02")
			ne := end.AddDate(0, 0, days).Format("2006-01-02")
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
				m.UpdateCell(node, startCol, start.AddDate(0, 0, days).Format("2006-01-02"))
			}
			if edge == GanttBarEdgeRight && endCol >= 0 {
				m.UpdateCell(node, endCol, end.AddDate(0, 0, days).Format("2006-01-02"))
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
	upperH := headerH / 2
	lowerH := headerH - upperH
	upperY := core.Y
	lowerY := core.Y + upperH
	upperFill := tok.SurfaceDim
	if upperFill.A == 0 {
		upperFill = tok.Surface
	}
	sub.FillRect(image.Rect(clip.Min.X, upperY, clip.Max.X, upperY+upperH), upperFill)
	for _, t := range upper {
		tx := x + t.X + 4
		if t.W > 8 && tx < clip.Max.X {
			render.DrawUITextSmall(sub, t.Label, tx, upperY+(upperH-render.UITextHeight)/2, tok.OnSurfaceVariant)
		}
	}
	grid := tok.OutlineVariant
	for _, t := range lower {
		lx := x + t.X
		if grid.A > 0 {
			sub.FillRect(image.Rect(lx, lowerY, lx+1, lowerY+lowerH), grid)
		}
		if t.W > 24 && lx+t.W > clip.Min.X && lx < clip.Max.X {
			render.DrawUITextSmall(sub, t.Label, lx+4, lowerY+(lowerH-render.UITextHeight)/2, tok.OnSurface)
		}
		if t.Major && grid.A > 0 {
			sub.FillRect(image.Rect(lx, core.Y, lx+1, core.Y+headerH), grid)
		}
	}
}
