package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// waitingData reports whether the bound source has not answered yet.
func (s *Stepper) waitingData() bool {
	return s.stepSource != nil && len(s.nodes) == 0 && fetchWaiting(&s.fetch)
}

// failedData reports whether the bound source's last fetch failed.
func (s *Stepper) failedData() bool {
	return s.stepSource != nil && len(s.nodes) == 0 && fetchFailed(&s.fetch)
}

// dataErrorFor builds or refreshes the owned failed-fetch widget. The
// compact icon form is used: a rail has no room for a line.
func (s *Stepper) dataErrorFor() *DataError {
	if s.dataErr == nil {
		s.dataErr = NewDataError(s.ID() + "-data-error")
		s.dataErr.SetParent(s)
		s.dataErr.SubscribeRetry(func() { s.fetchSteps(s.stepSource) })
		s.dataErr.SetIconTooltip(DataErrorText)
	}
	_, err := s.fetch.Get()
	s.dataErr.SetError(err)
	return s.dataErr
}

// layoutDataError lays the failed icon out in the rail, before the
// first draw.
func (s *Stepper) layoutDataError() {
	if !s.failedData() {
		return
	}
	d := s.dataErrorFor()
	b := s.Bounds()
	sz := max(16, min(24, b.H-4))
	d.LayoutIcon(render.Rect{X: b.X + (b.W-sz)/2, Y: b.Y + (b.H-sz)/2, W: sz, H: sz})
}

// drawDataWaiting paints skeleton step segments across the rail while
// the first answer is outstanding.
func (s *Stepper) drawDataWaiting(surf canvas.Surface) {
	b := s.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	if s.Orientation == StepperVertical {
		DrawDataSkeletonRows(surf, render.Rect{X: b.X, Y: b.Y, W: b.W, H: b.H}, max(1, b.H/5), min(24, max(1, b.W-8)), 5, s.dataTick)
		return
	}
	segW := max(24, (b.W-16)/5)
	for i := 0; i < 5; i++ {
		x := b.X + i*(segW+4)
		if x+segW > b.X+b.W {
			break
		}
		DrawDataSkeletonBar(surf, render.Rect{X: x, Y: b.Y + 2, W: segW, H: b.H - 4}, s.dataTick+i*12)
	}
}

// drawDataError paints the failed icon.
func (s *Stepper) drawDataError(surf canvas.Surface) {
	s.layoutDataError()
	if s.dataErr != nil {
		s.dataErr.DrawIcon(surf)
	}
}
