package inputs_test

import (
	"bytes"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// A value set between a layout and the draw after it shows, then and later.
func TestComboBoxShowsAValueSetAfterLayout(t *testing.T) {
	was := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(was) })
	show := func(c *inputs.ComboBox) []byte { return bytes.Clone(drawCPU(c, 200, 60).Pix) }
	layout := func(c *inputs.ComboBox) {
		c.Measure(render.Constraints{MaxW: 200, MaxH: 60})
		c.Layout(render.Rect{W: 200, H: 40})
	}
	c := inputs.NewComboBox("c", []string{"first", "second"})
	c.SetValue("first")
	layout(c)
	first := show(c)
	c.SetValue("second")
	if bytes.Equal(show(c), first) {
		t.Error("the old value is drawn")
	}
	layout(c)
	if bytes.Equal(show(c), first) {
		t.Error("the old value is drawn after the next layout too")
	}
}

// Drawing a settled combo box again asks for no further frame, also after a value
// was set between the layout and the draw.
func TestComboBoxGoesIdleAfterAValueSetAfterLayout(t *testing.T) {
	c := inputs.NewComboBox("c", []string{"first", "second"})
	frame := func() {
		c.Measure(render.Constraints{MaxW: 200, MaxH: 60})
		c.Layout(render.Rect{W: 200, H: 40})
		drawCPU(c, 200, 60)
	}
	frame()
	c.SetValue("second")
	drawCPU(c, 200, 60)
	frame()
	was := core.FrameGeneration()
	for range 3 {
		frame()
	}
	if now := core.FrameGeneration(); now != was {
		t.Errorf("three frames of a settled combo box marked %d more", now-was)
	}
}
