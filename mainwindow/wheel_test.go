package mainwindow

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// What a browser asks for is what a scrolling widget moves, in one event or in
// a trackpad's small steps.
func TestBrowserPixelsScrollAsFarAsAsked(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	text := ""
	for range 200 {
		text += "line\n"
	}
	bounds := render.Rect{W: 300, H: 200}
	for _, tc := range []struct {
		name  string
		steps []float64
		want  int
	}{
		{"one small step", []float64{12}, 12},
		{"a mouse notch", []float64{100}, 100},
		{"a trackpad", []float64{0.5, 0.5, 1, 1.5, 2.5, 4, 2}, 12},
		{"there and back", []float64{40, -28}, 12},
	} {
		ed := editors.NewEditorFromSource("e", text, editors.PlainTextFlavor{})
		t.Cleanup(ed.Close)
		ed.Layout(bounds)

		box := inputs.NewContainer("box")
		box.OverflowY = inputs.OverflowAuto
		box.SetLayout(layout.NewVerticalLayout(4))
		for i := range 100 {
			box.AddChild(inputs.NewLabel(fmt.Sprint("line", i), "line"))
		}
		box.Layout(bounds)

		for name, w := range map[string]core.Widget{"editor": ed, "container": box} {
			in := dispatch.NewScriptInput()
			old := dispatch.SetInputSource(in)
			in.MoveTo(50, 50)
			for _, px := range tc.steps {
				in.WheelY = -notchesFor(px)
				dispatch.ActiveDispatcher().DispatchFrame(w)
				in.WheelY = 0
				in.NextFrame()
			}
			dispatch.SetInputSource(old)
			got := scrolled(w)
			if got != tc.want {
				t.Errorf("%s, %s: moved %d px, want %d", name, tc.name, got, tc.want)
			}
		}
	}
}

func scrolled(w core.Widget) int {
	if e, ok := w.(*editors.Editor); ok {
		return e.ScrollOffset()
	}
	_, y := w.(*inputs.Container).ScrollOffset()
	return y
}
