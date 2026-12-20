package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestLabelLargeTextTracksUIScale measures a label in a large size at three UI
// scales: FontSize is logical, so the box must grow with the scale, on one
// line, wrapped, and beside an icon alike.
func TestLabelLargeTextTracksUIScale(t *testing.T) {
	applyDefaultTheme(t)
	t.Cleanup(func() { render.SetUIScale(1) })
	measure := func(scale float64) (line, wrapped render.Size, beside int) {
		render.SetUIScale(scale)
		l := NewLabel("l", "Large text that wraps")
		l.TextAttr = &render.TextAttr{FontSize: 28, Proportional: true}
		line = l.Measure(render.Constraints{})
		beside, _ = l.inlineTextMetrics()
		l.Wrap = true
		return line, l.Measure(render.Constraints{MaxW: int(120 * scale)}), beside
	}
	line1, wrapped1, beside1 := measure(1)
	for _, scale := range []float64{2, 3} {
		line, wrapped, beside := measure(scale)
		for _, c := range []struct {
			what      string
			got, base int
		}{{"a line", line.H, line1.H}, {"wrapped text", wrapped.H, wrapped1.H}, {"text beside an icon", beside, beside1}} {
			if want := float64(c.base) * scale; float64(c.got) < want*0.95 || float64(c.got) > want*1.05 {
				t.Errorf("at scale %v %s is %d tall, want about %.0f", scale, c.what, c.got, want)
			}
		}
	}
}
