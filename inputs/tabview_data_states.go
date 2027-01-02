package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// waitingData reports whether the bound source has not answered yet.
func (tv *TabView) waitingData() bool {
	return tv.tabSource != nil && len(tv.tabRows) == 0 && fetchWaiting(&tv.fetch)
}

// failedData reports whether the bound source's last fetch failed.
func (tv *TabView) failedData() bool {
	return tv.tabSource != nil && len(tv.tabRows) == 0 && fetchFailed(&tv.fetch)
}

// dataErrorFor builds or refreshes the owned failed-fetch widget. The
// compact icon form is used: a strip has no room for a line.
func (tv *TabView) dataErrorFor() *DataError {
	if tv.dataErr == nil {
		tv.dataErr = NewDataError(tv.ID() + "-data-error")
		tv.dataErr.SetParent(tv)
		tv.dataErr.SubscribeRetry(func() { tv.fetchTabs(tv.tabSource) })
		tv.dataErr.SetIconTooltip(DataErrorText)
	}
	_, err := tv.fetch.Get()
	tv.dataErr.SetError(err)
	return tv.dataErr
}

// layoutDataError lays the failed icon out in the strip, before the
// first draw.
func (tv *TabView) layoutDataError() {
	if !tv.failedData() {
		return
	}
	d := tv.dataErrorFor()
	b := tv.Bounds()
	h := tv.StripHeight
	if h < 1 {
		h = b.H
	}
	sz := max(16, min(24, h-4))
	d.LayoutIcon(render.Rect{X: b.X + (b.W-sz)/2, Y: b.Y + (h-sz)/2, W: sz, H: sz})
}

// drawDataWaiting paints skeleton tab segments across the strip while
// the first answer is outstanding.
func (tv *TabView) drawDataWaiting(s canvas.Surface) {
	b := tv.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	if tv.Vertical {
		DrawDataSkeletonRows(s, render.Rect{X: b.X, Y: b.Y, W: tv.effectiveRailWidth(), H: b.H}, max(1, b.H/5), min(24, max(1, tv.effectiveRailWidth()-8)), 5, tv.dataTick)
		return
	}
	h := tv.StripHeight
	if h < 1 {
		h = b.H
	}
	segW := min(120, max(24, (b.W-16)/5))
	for i := 0; i < 5; i++ {
		x := b.X + i*(segW+4)
		if x+segW > b.X+b.W {
			break
		}
		DrawDataSkeletonBar(s, render.Rect{X: x, Y: b.Y + 2, W: segW, H: h - 4}, tv.dataTick+i*12)
	}
}

// drawDataError paints the failed icon.
func (tv *TabView) drawDataError(s canvas.Surface) {
	tv.layoutDataError()
	if tv.dataErr != nil {
		tv.dataErr.DrawIcon(s)
	}
}

// dataErrorChildren appends the failed icon while it shows.
func (tv *TabView) dataErrorChildren(out []core.Widget) []core.Widget {
	if tv.failedData() {
		return append(out, tv.dataErrorFor().IconWidget())
	}
	return out
}
