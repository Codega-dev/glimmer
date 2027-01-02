package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// waitingData reports whether the bound source has not answered yet.
func (bg *ButtonGroup) waitingData() bool {
	return bg.source != nil && len(bg.buttons) == 0 && fetchWaiting(&bg.fetch)
}

// failedData reports whether the bound source's last fetch failed.
func (bg *ButtonGroup) failedData() bool {
	return bg.source != nil && len(bg.buttons) == 0 && fetchFailed(&bg.fetch)
}

// dataErrorFor builds or refreshes the owned failed-fetch widget. The
// compact icon form is used: a rail has no room for a line.
func (bg *ButtonGroup) dataErrorFor() *DataError {
	if bg.dataErr == nil {
		bg.dataErr = NewDataError(bg.ID() + "-data-error")
		bg.dataErr.SetParent(bg)
		bg.dataErr.SubscribeRetry(func() { bg.refetchFromSource() })
		bg.dataErr.SetIconTooltip(DataErrorText)
	}
	_, err := bg.fetch.Get()
	bg.dataErr.SetError(err)
	return bg.dataErr
}

// layoutDataError lays the failed icon out in the rail, before the
// first draw.
func (bg *ButtonGroup) layoutDataError() {
	if !bg.failedData() {
		return
	}
	d := bg.dataErrorFor()
	b := bg.Bounds()
	sz := max(16, min(24, b.H-4))
	d.LayoutIcon(render.Rect{X: b.X + (b.W-sz)/2, Y: b.Y + (b.H-sz)/2, W: sz, H: sz})
}

// drawDataWaiting paints skeleton destination segments across the rail
// while the first answer is outstanding.
func (bg *ButtonGroup) drawDataWaiting(s canvas.Surface) {
	b := bg.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	if bg.Vertical {
		DrawDataSkeletonRows(s, render.Rect{X: b.X, Y: b.Y, W: b.W, H: b.H}, max(1, b.H/5), min(24, max(1, b.W-8)), 5, bg.dataTick)
		return
	}
	// Horizontal rail: several segment bars side by side.
	segW := max(24, (b.W-16)/5)
	for i := 0; i < 5; i++ {
		x := b.X + i*(segW+4)
		if x+segW > b.X+b.W {
			break
		}
		DrawDataSkeletonBar(s, render.Rect{X: x, Y: b.Y + 2, W: segW, H: b.H - 4}, bg.dataTick+i*12)
	}
}

// drawDataError paints the failed icon.
func (bg *ButtonGroup) drawDataError(s canvas.Surface) {
	bg.layoutDataError()
	if bg.dataErr != nil {
		bg.dataErr.DrawIcon(s)
	}
}

// AllChildren returns the rail's members plus the failed widget once
// built, whether or not it shows now.
func (bg *ButtonGroup) AllChildren() []core.Widget {
	out := bg.Children()
	if bg.dataErr == nil {
		return out
	}
	for _, w := range out {
		if w == core.Widget(bg.dataErr) {
			return out
		}
	}
	return append(append([]core.Widget(nil), out...), core.Widget(bg.dataErr))
}
