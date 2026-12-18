package inputs

import (
	"github.com/ricochet2200/glimmer/clock"
	"image"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// GanttOverlayConfig drives the cross-row timeline chrome Tree paints
// after its rows: dependency arrows, the today line, and the project
// boundary lines. Per-cell widgets clip to their column and cannot span
// rows, so this pass owns everything that crosses a row edge.
//
// Edges are blocks-only: ticket links carry no type or lag, so every
// arrow is a finish-to-start elbow from the predecessor's bar end to the
// successor's bar start. Critical holds the RowKeys on the longest
// dependency chain (GanttCriticalPath) and CriticalTasks the rows the caller
// marks critical whatever their dependencies; a row whose Record carries
// GanttRecordCritical is one too. Those bars, and the arrows between two of
// them, paint in the critical tone. ShowToday / ShowBoundary toggle the
// reference lines. Today is the date of the today line and the "now" a row is
// late against; zero reads the clock, so a caller that wants the same picture
// every time gives it.
//
// The zero value of every field added after ShowBoundary keeps what the
// overlay always drew.
//
// **invariant:** From/To name RowKeys present in the same visible list
// the overlay draws over; dangling endpoints are skipped, never drawn
// half-attached.
// **invariant:** nothing here reads the clock unless Today is zero and a
// today line or a lateness mark needs it.
type GanttOverlayConfig struct {
	Edges     []GanttEdge
	Critical  map[RowKey]bool
	ShowToday bool
	Today     time.Time
	// TodayColor, TodayWidth and TodaySolid dress the today line; the zero
	// values keep it a dashed one-pixel line in the warning tone.
	TodayColor theme.ColorValue
	TodayWidth float64
	TodaySolid bool
	// BottomAxis repeats the timeline's date header as a band under the rows of
	// a read-only figure, so a long chart can be read off its foot.
	BottomAxis   bool
	ShowBoundary bool
	ArrowColor   theme.ColorValue

	// CriticalTasks marks rows critical beside the computed Critical path.
	CriticalTasks map[RowKey]bool

	// Markers are vertical lines at a date, each with an optional label.
	Markers []GanttMarker

	// HideLate drops the lateness edge on bars. A figure of a document is not
	// "late" against a clock; a live plan is.
	HideLate bool

	// Labels picks what a bar says about itself; the zero value is its name.
	Labels GanttBarLabels

	// Tips gives every bar a tooltip with its name and dates, the time of day
	// only for a task that has one.
	Tips bool
}

// GanttMarker is a vertical line across the timeline at At, with Label beside
// its top. A time of day places it exactly on a chart that has one; on a
// whole-day chart the line sits at the start of its day.
type GanttMarker struct {
	At    time.Time
	Label string
	Color theme.ColorValue
}

// GanttBarLabels selects the text a bar carries.
type GanttBarLabels int

const (
	// GanttLabelName writes the task's name on or beside its bar.
	GanttLabelName GanttBarLabels = iota
	// GanttLabelTimes writes the task's start and finish times, for a task that
	// has them and nothing for one that does not. For a chart whose names are
	// already in a grid beside the timeline.
	GanttLabelTimes
	// GanttLabelNone writes nothing on the bars.
	GanttLabelNone
)

// ganttKeyOf is the row's key as the overlay names it: the source's stable key,
// else the Record's "id" for a hand-built tree. Empty when it has neither.
func (tt *Tree) ganttKeyOf(n *TreeNode) RowKey {
	if n == nil {
		return ""
	}
	if ref, ok := tt.srcNodeKey[n]; ok {
		return ref.key
	}
	if id, ok := n.Record["id"].(string); ok {
		return RowKey(id)
	}
	return ""
}

// isCritical reports whether row key is critical by any of the three routes.
func (c *GanttOverlayConfig) isCritical(key RowKey, record map[string]any) bool {
	if c != nil && (c.Critical[key] || c.CriticalTasks[key]) {
		return true
	}
	return GanttIsCritical(record)
}

// GanttEdge is one blocks arrow from predecessor to successor.
type GanttEdge struct {
	From RowKey
	To   RowKey
}

// GanttCriticalPath returns the RowKeys on the longest dependency chain
// through edges (by hop count). Ties resolve to the first-discovered
// chain; an empty edge set yields an empty set. The draw pass highlights
// these bars and arrows in the critical tone — the "what drives the
// finish date" answer.
func GanttCriticalPath(edges []GanttEdge) map[RowKey]bool {
	succ := map[RowKey][]RowKey{}
	indeg := map[RowKey]int{}
	nodes := map[RowKey]bool{}
	for _, e := range edges {
		succ[e.From] = append(succ[e.From], e.To)
		indeg[e.To]++
		nodes[e.From] = true
		nodes[e.To] = true
	}
	best := map[RowKey]int{}
	prev := map[RowKey]RowKey{}
	var order []RowKey
	queue := []RowKey{}
	for n := range nodes {
		if indeg[n] == 0 {
			queue = append(queue, n)
		}
	}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		order = append(order, n)
		for _, m := range succ[n] {
			if best[n]+1 > best[m] {
				best[m] = best[n] + 1
				prev[m] = n
			}
			indeg[m]--
			if indeg[m] == 0 {
				queue = append(queue, m)
			}
		}
	}
	var tip RowKey
	top := -1
	for _, n := range order {
		if best[n] > top {
			top, tip = best[n], n
		}
	}
	out := map[RowKey]bool{}
	if top <= 0 {
		return out
	}
	for cur := tip; ; {
		out[cur] = true
		p, ok := prev[cur]
		if !ok {
			break
		}
		cur = p
	}
	return out
}

// drawGanttOverlay paints the overlay pass: dependency elbows with
// arrowheads, the today line, and the project boundary lines. It runs
// inside Tree.Draw after the rows (so arrows sit above bars) and below
// the scrollbars and frame. No-op unless TimelineScale names a live
// timeline column and a config is installed.
func (tt *Tree) drawGanttOverlay(target canvas.Surface, widths []int) {
	cfg := tt.GanttOverlay
	scale := tt.TimelineScale
	if cfg == nil || scale == nil {
		return
	}
	col := tt.TimelineCol
	if col < 0 || col >= len(widths) {
		return
	}
	tok := theme.Active().Tokens
	if tt.Bounds().H == 0 {
		return
	}
	baseX := tt.columnLeftW(widths, col)
	bodyTop := tt.bodyTop()
	// Key → visible index. Source rows resolve through the adapter's
	// stable keys; static rows (no adapter) resolve through Record["id"]
	// so hand-built trees overlay without a source.
	indexOf := map[RowKey]int{}
	for i, n := range tt.visible {
		if n == nil {
			continue
		}
		if ref, ok := tt.srcNodeKey[n]; ok {
			indexOf[ref.key] = i
			continue
		}
		if id, ok := n.Record["id"].(string); ok && id != "" {
			indexOf[RowKey(id)] = i
		}
	}
	barX := map[RowKey][2]int{}
	for key, i := range indexOf {
		n := tt.visible[i]
		if n == nil || n.Record == nil {
			continue
		}
		s, e, ok := GanttDatesOf(n.Record)
		if !ok {
			continue
		}
		barX[key] = [2]int{baseX + scale.XFor(s), baseX + scale.XFor(e)}
	}
	arrowCol := cfg.ArrowColor.Or(tok.OnSurfaceVariant)
	critCol := theme.TokenColor(theme.ColorError).Resolve(tok)
	ink := tt.ganttInkOf(baseX, widths[col])
	for _, edge := range cfg.Edges {
		from, ok1 := barX[edge.From]
		to, ok2 := barX[edge.To]
		fi, ok3 := indexOf[edge.From]
		ti, ok4 := indexOf[edge.To]
		if !ok1 || !ok2 || !ok3 || !ok4 || fi == ti {
			continue
		}
		y0 := bodyTop + tt.rowYOf(fi) + tt.rowHOf(fi)/2
		y1 := bodyTop + tt.rowYOf(ti) + tt.rowHOf(ti)/2
		x0 := from[1]
		x1 := to[0]
		col := arrowCol
		if cfg.isCritical(edge.From, tt.visible[fi].Record) && cfg.isCritical(edge.To, tt.visible[ti].Record) {
			col = critCol
		}
		path := ink.arrow(fi, render.Point{X: x0, Y: y0}, render.Point{X: x1, Y: y1})
		line := make([][2]float64, len(path))
		for i, p := range path {
			line[i] = [2]float64{float64(p.X), float64(p.Y)}
		}
		ink.paths = append(ink.paths, path)
		render.DrawAAPolyline(target, line, 1.5, col)
		head := 5.0
		render.DrawAAFilledTriangle(target,
			[2]float64{float64(x1), float64(y1)},
			[2]float64{float64(x1) - head, float64(y1) - head/2},
			[2]float64{float64(x1) - head, float64(y1) + head/2},
			col)
	}
	bounds := tt.Bounds()
	top := bodyTop
	bottom := bodyTop + tt.rowYOf(len(tt.visible))
	if bottom < top {
		bottom = top
	}
	if bottom > bounds.Y+bounds.H {
		bottom = bounds.Y + bounds.H
	}
	// Lines run only over the part of the timeline in view: not under the
	// frozen grid, not past the Tree.
	minX := bounds.X
	if tt.frozenCount() > 0 {
		minX = tt.frozenEdge(widths)
	}
	inView := func(x int) bool { return x >= minX && x <= bounds.X+bounds.W }
	if cfg.ShowToday {
		today := ganttNow(cfg)
		if !scale.SubDay {
			today = ganttDay(today)
		}
		if x := baseX + scale.XFor(today); inView(x) {
			col := cfg.TodayColor.Or(theme.TokenColor(theme.ColorWarning).Resolve(tok))
			w := cfg.TodayWidth
			if w <= 0 {
				w = 1
			}
			if cfg.TodaySolid {
				render.DrawAAPolyline(target, [][2]float64{{float64(x), float64(top)}, {float64(x), float64(bottom)}}, w, col)
			} else {
				render.DrawDashedLine(target, float64(x), float64(top), float64(x), float64(bottom), w, 4, 3, col)
			}
		}
	}
	if cfg.ShowBoundary {
		var min, max time.Time
		found := false
		for _, n := range tt.visible {
			if n == nil {
				continue
			}
			s, e, ok := GanttDatesOf(n.Record)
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
		if found {
			boundary := tok.Outline
			for _, d := range []time.Time{min, max} {
				x := baseX + scale.XFor(d)
				target.FillRect(image.Rect(x, top, x+1, bottom), boundary)
			}
		}
	}
	tt.drawGanttMarkers(target, cfg, ink, baseX, top, bottom, inView)
}

// ganttNow is the date the today line and lateness read: the caller's, else
// the clock.
func ganttNow(cfg *GanttOverlayConfig) time.Time {
	if cfg != nil && !cfg.Today.IsZero() {
		return cfg.Today
	}
	return clock.Now()
}

// drawGanttMarkers paints the vertical marker lines and their labels. A label
// sits on a plain chip beside its line, in the first row from the top where it
// covers no bar, bracket, label, arrow or other chip: to the right of the line,
// or to the left when the right side is taken or would leave the Tree. With no
// such row it sits where it covers least.
func (tt *Tree) drawGanttMarkers(target canvas.Surface, cfg *GanttOverlayConfig, ink *ganttInk, baseX, top, bottom int, inView func(int) bool) {
	scale := tt.TimelineScale
	tok := theme.Active().Tokens
	bounds := tt.Bounds()
	for _, m := range cfg.Markers {
		at := m.At
		if !scale.SubDay {
			at = ganttDay(at)
		}
		x := baseX + scale.XFor(at)
		if !inView(x) {
			continue
		}
		col := m.Color.Or(tok.Info)
		target.FillRect(image.Rect(x, top, x+1, bottom), col)
		if m.Label == "" {
			continue
		}
		pad := tok.Space(1)
		tw := render.MeasureUITextWidthSmall(m.Label)
		size := render.Size{W: tw + 2*pad, H: render.UITextHeightSmall + pad}
		chip := ink.chip(x, top, pad/2, size, bounds)
		ink.chips = append(ink.chips, chip)
		render.DrawRoundedFilled(target, chip, theme.ShapeRadius(render.Soft, chip.W, chip.H), col)
		render.DrawUITextSmall(target, m.Label, chip.X+pad, chip.Y+(chip.H-render.UITextHeightSmall)/2+render.UITextBaselineSmall, render.BestInk(col, tok.OnSurface, tok.Surface))
	}
}
