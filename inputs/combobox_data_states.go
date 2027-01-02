package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// waitingData reports whether the bound source has not answered yet.
// A seeded option list (FontPicker's bundled families) does not count
// as an answer: the fetch state decides.
func (c *ComboBox) waitingData() bool {
	return c.source != nil && fetchWaiting(&c.fetch)
}

// failedData reports whether the bound source's last fetch failed.
func (c *ComboBox) failedData() bool {
	return c.source != nil && fetchFailed(&c.fetch)
}

// dataErrorFor builds or refreshes the owned failed-fetch widget. The
// compact icon form is used: a closed ComboBox has no room for a line.
func (c *ComboBox) dataErrorFor() *DataError {
	if c.dataErr == nil {
		c.dataErr = NewDataError(c.ID() + "-data-error")
		c.dataErr.SetParent(c)
		c.dataErr.SubscribeRetry(func() { c.refetchFromSource() })
		c.dataErr.SetIconTooltip(DataErrorText)
	}
	_, err := c.fetch.Get()
	c.dataErr.SetError(err)
	return c.dataErr
}

// layoutDataState lays the waiting progress ring or the failed icon out
// at the right end of the trigger, before the first draw.
func (c *ComboBox) layoutDataState() {
	b := c.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	if c.failedData() {
		d := c.dataErrorFor()
		sz := max(16, min(24, b.H-8))
		d.LayoutIcon(render.Rect{X: b.X + b.W - sz - 8, Y: b.Y + (b.H-sz)/2, W: sz, H: sz})
		return
	}
	if c.dataErr != nil {
		c.dataErr.HideIcon()
	}
	if !c.waitingData() {
		return
	}
	if c.progress == nil {
		c.progress = NewCircularProgress(c.ID() + "-progress")
		c.progress.Indeterminate = true
		c.progress.SetParent(c)
		c.progress.Color = theme.Active().Tokens.Primary
	}
	sz := max(16, min(24, b.H-8))
	c.progress.Size = sz
	c.progress.Thickness = 3
	c.progress.Layout(render.Rect{X: b.X + b.W - sz - 8, Y: b.Y + (b.H-sz)/2, W: sz, H: sz})
}

// drawDataState paints the waiting progress ring and skeleton bar or
// the failed icon.
func (c *ComboBox) drawDataState(s canvas.Surface) {
	if c.failedData() {
		c.layoutDataState()
		if c.dataErr != nil {
			c.dataErr.DrawIcon(s)
		}
		return
	}
	if c.waitingData() {
		c.layoutDataState()
		b := c.Bounds()
		if b.W > 0 && b.H > 0 {
			barH := max(10, b.H-12)
			DrawDataSkeletonBar(s, render.Rect{X: b.X + 12, Y: b.Y + (b.H-barH)/2, W: min(300, max(1, b.W-48)), H: barH}, c.dataTick)
		}
		if c.progress != nil {
			c.progress.Draw(s)
		}
	}
}

// AllChildren returns the input plus the owned failed widget and
// progress ring once built, whether or not they show now.
func (c *ComboBox) AllChildren() []core.Widget {
	out := []core.Widget{c.input}
	if c.dataErr != nil {
		out = append(out, core.Widget(c.dataErr))
	}
	if c.progress != nil {
		out = append(out, core.Widget(c.progress))
	}
	return out
}
