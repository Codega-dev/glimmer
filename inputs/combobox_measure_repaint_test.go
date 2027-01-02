package inputs_test

import (
	"bytes"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// A value set by the program shows even when the combo is measured before it is drawn and
// keeps its size, which is what a layout pass with a fixed width does.
func TestComboBox_SetValueShowsAfterMeasure(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(themes.Light())
	draw := func(c *inputs.ComboBox) []byte {
		c.Measure(render.Constraints{MaxW: 200, MaxH: 40})
		c.Layout(render.Rect{W: 200, H: 40})
		s := canvas.NewCPUSurface(200, 40)
		c.Draw(s)
		return append([]byte(nil), s.Image().Pix...)
	}
	c := inputs.NewComboBox("c", []string{"Page", "Access requests"})
	c.SetValue("Page")
	was := draw(c)
	c.SetValue("Access requests")
	if bytes.Equal(was, draw(c)) {
		t.Error("the combo still shows the value it had before")
	}
}
