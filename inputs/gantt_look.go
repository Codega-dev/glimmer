package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// GanttLook is how a bar is dressed beyond its dates and its place on the
// critical path. Each look differs from the plain bar in its shape, not only in
// its colour, so a printout in one ink still tells them apart.
type GanttLook int

const (
	// GanttLookPlain is the bar as the chart draws it by default.
	GanttLookPlain GanttLook = iota
	// GanttLookActive outlines the bar (and a milestone is a hollow diamond):
	// under way, and not a share of it done.
	GanttLookActive
	// GanttLookDone fills the whole bar in a quiet ink with a check mark at its
	// start; a milestone is a solid diamond in that ink.
	GanttLookDone
)

// ganttRingWidth is the stroke of an active bar's outline and of a hollow
// diamond, in pixels.
const ganttRingWidth = 2

// ganttLookOf reads the look a record carries.
func ganttLookOf(record map[string]any) GanttLook {
	l, _ := record[GanttRecordLook].(GanttLook)
	return l
}

// ganttUnplacedOf reads why a record has no dates, "" for a record that has
// them or simply none.
func ganttUnplacedOf(record map[string]any) string {
	s, _ := record[GanttRecordUnplaced].(string)
	return s
}

// ganttLookInk is the colour a done bar or diamond is filled with: the
// boundary tone, a mid grey in both themes, so it recedes behind the work still
// to do.
func ganttLookInk(tk theme.Tokens, critical bool) color.RGBA {
	if critical {
		return theme.TokenColor(theme.ColorError).Resolve(tk)
	}
	return tk.Outline
}

// ganttRingInk is the colour of an active bar's outline.
func ganttRingInk(tk theme.Tokens, critical bool) color.RGBA {
	if critical {
		return theme.TokenColor(theme.ColorError).Resolve(tk)
	}
	return tk.Primary
}

// ganttCriticalTrack is the fill of a critical bar not yet done. On a light page
// it is the error container, a pale red. A dark page's container is nearly the
// page's own grey, so there the track is the error hue itself, deepened until
// the text ink reads on it: as strong as the accent track beside it, and still
// far from the pale red a done or outlined critical bar draws in.
func ganttCriticalTrack(tk theme.Tokens) color.RGBA {
	if !theme.IsDarkGround(tk) {
		return tk.ErrorContainer
	}
	return render.EnsureContrast(theme.TokenColor(theme.ColorError).Resolve(tk), tk.OnSurface, render.TextContrastMin)
}

// drawCheck strokes a check mark inside bar, at its start, in ink. It draws
// nothing when the bar is too short to hold the mark beside a label.
func drawCheck(s canvas.Surface, bar render.Rect, ink color.RGBA) {
	size := bar.H * 3 / 5
	if size < 4 || bar.W < 2*bar.H {
		return
	}
	x := float64(bar.X+bar.H/2) - float64(size)/2
	y := float64(bar.Y+bar.H/2) - float64(size)/2
	sz := float64(size)
	render.DrawAAPolyline(s, [][2]float64{
		{x, y + sz*0.55}, {x + sz*0.38, y + sz*0.9}, {x + sz, y + sz*0.1},
	}, 1.6, ink)
}

// drawUnplaced paints the mark of a row that has no dates: a small warning
// triangle and the words "not placed", at the left of the cell.
func (b *GanttBar) drawUnplaced(s canvas.Surface, tk theme.Tokens, r render.Rect) {
	ink := tk.OnSurfaceVariant
	warn := theme.TokenColor(theme.ColorWarning).Resolve(tk)
	h := b.barHeight()
	cy := float64(r.Y + r.H/2)
	x := float64(r.X + tk.Space(1))
	half := float64(h) / 2
	if half < 5 {
		half = 5
	}
	render.DrawAAFilledTriangle(s, [2]float64{x + half, cy - half}, [2]float64{x + 2*half, cy + half*0.8}, [2]float64{x, cy + half*0.8}, warn)
	mark := render.BestInk(warn, tk.OnSurface, tk.Surface)
	render.DrawAAPolyline(s, [][2]float64{{x + half, cy - half*0.35}, {x + half, cy + half*0.15}}, 1.5, mark)
	render.DrawAAPolyline(s, [][2]float64{{x + half, cy + half*0.45}, {x + half, cy + half*0.45}}, 1.8, mark)
	tx := int(x+2*half) + tk.Space(1)
	if tx+render.MeasureUITextWidthSmall(ganttUnplacedText) <= r.X+r.W {
		render.DrawUITextSmall(s, ganttUnplacedText, tx, r.Y+(r.H-render.UITextHeightSmall)/2+render.UITextBaselineSmall, ink)
	}
}

// ganttUnplacedText is the word beside the mark of a row with no dates.
const ganttUnplacedText = "not placed"
