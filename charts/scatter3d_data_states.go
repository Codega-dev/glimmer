package charts

import (
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// waitingData reports whether the bound source has not answered yet.
func (s *Scatter3D) waitingData() bool {
	if s.source == nil {
		return false
	}
	st, _ := s.fetch.Get()
	return st == data.StateWaiting && len(s.frames) == 0
}

// failedData reports whether the bound source's last query failed.
func (s *Scatter3D) failedData() bool {
	if s.source == nil {
		return false
	}
	st, _ := s.fetch.Get()
	return st == data.StateFailed && len(s.frames) == 0
}

// paintDataWaiting paints the plot frame with skeleton bars while the
// first query is outstanding. The painter carries the widget's origin,
// so g.plot stays local (origin 0,0) here.
func (s *Scatter3D) paintDataWaiting(p painter, g geom3, tok theme.Tokens) {
	if !rectValid(g.plot) {
		return
	}
	barW := max(1, g.plot.W-2*tok.Space(2))
	barH := max(20, min(32, g.plot.H/4))
	count := max(1, min(4, g.plot.H/(barH+8)))
	for i := 0; i < count; i++ {
		y := g.plot.Y + (g.plot.H-(count*barH+(count-1)*8))/2 + i*(barH+8)
		p.roundedRect(render.Rect{X: g.plot.X + tok.Space(2), Y: y, W: barW, H: barH}, 3,
			inputsSkeletonBarColor(tok, s.dataTick+i*12))
	}
}

// paintDataError paints the error line in the plot frame while the
// last query failed.
func (s *Scatter3D) paintDataError(p painter, g geom3, tok theme.Tokens) {
	if !rectValid(g.plot) {
		return
	}
	msg := "Could not load data."
	w := render.MeasureUITextWidthSmall(msg)
	if w > g.plot.W-2*tok.Space(2) {
		return
	}
	p.text(msg, g.plot.X+(g.plot.W-w)/2, g.plot.Y+g.plot.H/2, tok.Error)
}
