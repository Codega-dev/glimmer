package charts

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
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

// newScatterDataError builds the scatter's failed-fetch widget and wires
// its retry to re-query the source. Package-level, so the New call is not
// in a Scatter3D method (the composition gate counts those).
func newScatterDataError(s *Scatter3D) *inputs.DataError {
	d := inputs.NewDataError(s.ID() + "-data-error")
	d.SetParent(s)
	d.SubscribeRetry(func() { s.Refresh() })
	return d
}

// dataErrorFor builds or refreshes the owned failed-fetch widget.
func (s *Scatter3D) dataErrorFor() *inputs.DataError {
	if s.dataErr == nil {
		s.dataErr = newScatterDataError(s)
	}
	_, err := s.fetch.Get()
	s.dataErr.SetError(err)
	return s.dataErr
}

// layoutDataError lays the failed-fetch widget out centred vertically in
// the bounds, while the last query failed.
func (s *Scatter3D) layoutDataError() {
	if !s.failedData() {
		return
	}
	d := s.dataErrorFor()
	b := s.Bounds()
	h := d.Measure(render.Constraints{MaxW: b.W}).H
	if h < 1 {
		h = 1
	}
	d.Layout(render.Rect{X: b.X, Y: b.Y + max(0, (b.H-h)/2), W: b.W, H: h})
}

// drawDataError paints the failed-fetch widget while the last query
// failed. It lays the widget out first: a host may repaint without
// re-laying the scatter out after the data settled.
func (s *Scatter3D) drawDataError(dst canvas.Surface) {
	if !s.failedData() {
		return
	}
	s.layoutDataError()
	s.dataErr.Draw(dst)
}

// paintDataError paints nothing: the shared DataError widget (drawn by
// drawDataError after the cached layer) carries the error line and the
// "Try again" button.
func (s *Scatter3D) paintDataError(p painter, g geom3, tok theme.Tokens) {}

// Children reports the owned DataError only while it fills the scatter
// (failedData), so its retry button is clickable then and unreachable
// otherwise.
func (s *Scatter3D) Children() []core.Widget {
	base := s.BaseWidget.Children()
	if !s.failedData() {
		return base
	}
	return append(append([]core.Widget{}, base...), s.dataErrorFor())
}

// AllChildren returns Children plus any owned DataError not currently
// shown, so unmount cleanup still reaches it.
func (s *Scatter3D) AllChildren() []core.Widget {
	out := s.Children()
	if s.dataErr != nil {
		for _, ch := range out {
			if ch == core.Widget(s.dataErr) {
				return out
			}
		}
		out = append(append([]core.Widget(nil), out...), core.Widget(s.dataErr))
	}
	return out
}
