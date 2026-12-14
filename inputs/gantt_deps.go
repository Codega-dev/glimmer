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
// dependency chain (GanttCriticalPath); those bars and arrows paint in
// the critical tone. ShowToday / ShowBoundary toggle the reference
// lines; Today defaults to now when zero.
//
// **invariant:** From/To name RowKeys present in the same visible list
// the overlay draws over; dangling endpoints are skipped, never drawn
// half-attached.
type GanttOverlayConfig struct {
	Edges        []GanttEdge
	Critical     []RowKey
	ShowToday    bool
	Today        time.Time
	ShowBoundary bool
	ArrowColor   theme.ColorValue
}

// GanttEdge is one blocks arrow from predecessor to successor.
type GanttEdge struct {
	From RowKey
	To   RowKey
}

// GanttCriticalPath returns the RowKeys on the longest dependency chain
// through edges (by hop count), in chain order from its first task. Ties resolve to the first-discovered
// chain; an empty edge set yields an empty set. The draw pass highlights
// these bars and arrows in the critical tone — the "what drives the
// finish date" answer.
func GanttCriticalPath(edges []GanttEdge) []RowKey {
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
	var out []RowKey
	if top <= 0 {
		return out
	}
	for cur := tip; ; {
		out = append(out, cur)
		p, ok := prev[cur]
		if !ok {
			break
		}
		cur = p
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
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
	critical := make(map[RowKey]bool, len(cfg.Critical))
	for _, k := range cfg.Critical {
		critical[k] = true
	}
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
		midx := (x0 + x1) / 2
		if midx < x0+4 {
			midx = x0 + 4
		}
		col := arrowCol
		if critical[edge.From] && critical[edge.To] {
			col = critCol
		}
		render.DrawAAPolyline(target, [][2]float64{
			{float64(x0), float64(y0)},
			{float64(midx), float64(y0)},
			{float64(midx), float64(y1)},
			{float64(x1), float64(y1)},
		}, 1.5, col)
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
	today := cfg.Today
	if today.IsZero() {
		today = clock.Now()
	}
	if cfg.ShowToday {
		x := baseX + scale.XFor(ganttDay(today))
		if x >= bounds.X && x <= bounds.X+bounds.W {
			render.DrawDashedLine(target, float64(x), float64(top), float64(x), float64(bottom), 1, 4, 3, theme.TokenColor(theme.ColorWarning).Resolve(tok))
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
}
