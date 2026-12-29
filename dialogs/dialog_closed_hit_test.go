package dialogs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestDialog_ClosedTakesNoClicks: a page that keeps its dialog as a child is reached again
// where the dialog stood.
func TestDialog_ClosedTakesNoClicks(t *testing.T) {
	page := inputs.NewContainer("page")
	field := inputs.NewTextInput("field")
	d := dialogs.NewDialog("ask")
	d.AddChild(inputs.NewLabel("text", "Sure?"))
	page.AddChild(field)
	page.AddChild(d)
	screen := render.Rect{W: 800, H: 600}
	page.SetBounds(screen)
	field.SetBounds(screen)
	middle := render.Point{X: 400, Y: 300}
	for range 2 {
		d.OpenIn(page)
		if !d.Bounds().ContainsPoint(middle) {
			t.Fatalf("the open dialog is at %+v", d.Bounds())
		}
		d.Close()
		if got := dispatch.HitTest(page, middle); got != core.Widget(field) {
			t.Fatalf("a click where the dialog was goes to %T %s", got, got.ID())
		}
	}
}
