package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// waitingData reports whether the bound source has not answered yet.
func (c *Chat) waitingData() bool {
	return c.source != nil && len(c.messages) == 0 && fetchWaiting(&c.fetch)
}

// failedData reports whether the bound source's last fetch failed.
func (c *Chat) failedData() bool {
	return c.source != nil && len(c.messages) == 0 && fetchFailed(&c.fetch)
}

// dataErrorFor builds or refreshes the owned failed-fetch widget. It is
// a child of the transcript, so BaseWidget.Draw paints it once and
// Children() reports it.
func (c *Chat) dataErrorFor() *DataError {
	if c.dataErr == nil {
		c.dataErr = NewDataError(c.ID() + "-data-error")
		c.dataErr.SetParent(c)
		c.dataErr.SubscribeRetry(func() { c.refetchFromSource() })
		if c.transcript != nil {
			c.transcript.AddChild(c.dataErr)
		}
	}
	_, err := c.fetch.Get()
	c.dataErr.SetError(err)
	return c.dataErr
}

// layoutDataError lays the failed-fetch widget out in the transcript
// slot, before the first draw.
func (c *Chat) layoutDataError() {
	if !c.failedData() {
		return
	}
	d := c.dataErrorFor()
	b := c.transcript.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	h := d.Measure(render.Constraints{MaxW: b.W}).H
	if h < 1 {
		h = 1
	}
	d.Layout(render.Rect{X: b.X, Y: b.Y + max(0, (b.H-h)/2), W: b.W, H: h})
}

// Draw paints the chat, with skeleton message rows while the first
// answer is outstanding. The failed-fetch widget is a child of the
// transcript and paints through BaseWidget.Draw exactly once.
func (c *Chat) Draw(s canvas.Surface) {
	if c.waitingData() {
		c.drawDataWaiting(s)
		return
	}
	c.BaseWidget.Draw(s)
}

// drawDataWaiting paints skeleton message rows in the transcript slot
// while the first answer is outstanding.
func (c *Chat) drawDataWaiting(s canvas.Surface) {
	b := c.transcript.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	rowH := theme.Active().Tokens.Space(8)
	if rowH < 1 {
		rowH = 1
	}
	indent := theme.Active().Tokens.Space(4)
	count := max(1, min(8, b.H/rowH))
	DrawDataSkeletonRows(s, render.Rect{X: b.X + indent, Y: b.Y, W: b.W - indent - 8, H: b.H}, rowH, min(280, max(1, b.W-indent-8)), count, c.dataTick)
}

// Children reports the declared parts plus the failed-fetch widget,
// which is a child of the transcript.
func (c *Chat) Children() []core.Widget {
	return c.BaseWidget.Children()
}

// AllChildren returns the declared parts plus the failed-fetch widget
// once built, whether or not it shows now.
func (c *Chat) AllChildren() []core.Widget {
	out := c.BaseWidget.Children()
	if c.dataErr == nil {
		return out
	}
	for _, w := range out {
		if w == core.Widget(c.dataErr) {
			return out
		}
	}
	return append(append([]core.Widget(nil), out...), core.Widget(c.dataErr))
}
