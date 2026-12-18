package inputs

import (
	"image"

	"github.com/ricochet2200/glimmer/render"
)

// axisFooterH is the height of the band that repeats the timeline's date
// header under the rows: one header tall for a read-only figure whose overlay
// asks for it (GanttOverlayConfig.BottomAxis), else 0. It is exclusive of the
// other bottom bands, which a figure never has.
func (tt *Tree) axisFooterH() int {
	if !tt.ReadOnly || tt.GanttOverlay == nil || !tt.GanttOverlay.BottomAxis ||
		tt.TimelineScale == nil || tt.TimelineCol < 0 || tt.TimelineCol >= len(tt.columns) {
		return 0
	}
	return tt.headerH()
}

// axisFooterRect is the band at the very bottom of the Tree, or the zero rect
// when there is none.
func (tt *Tree) axisFooterRect() render.Rect {
	h := tt.axisFooterH()
	if h == 0 {
		return render.Rect{}
	}
	b := tt.Bounds()
	return render.Rect{X: b.X, Y: b.Bottom() - h, W: b.W, H: h}
}

// drawAxisFooter paints the band: the header's fill under the grid columns, the
// date header under the timeline, a rule above it.
func (tt *Tree) drawAxisFooter(ds treeDrawState) {
	band := tt.axisFooterRect()
	if band.W <= 0 || band.H <= 0 {
		return
	}
	fill := ds.tok.SurfaceHigh
	ds.inner.FillRect(image.Rect(band.X, band.Y, band.Right(), band.Bottom()), fill)
	if ds.tok.Outline.A > 0 {
		ds.inner.FillRect(image.Rect(band.X, band.Y, band.Right(), band.Y+1), ds.tok.Outline)
	}
	widths := ds.widths
	if tt.TimelineCol >= len(widths) {
		return
	}
	core := ds.core
	core.Y = band.Y
	tt.paintTimelineHeader(ds.inner, core, band.H, tt.columnLeftW(widths, tt.TimelineCol), widths[tt.TimelineCol])
}
