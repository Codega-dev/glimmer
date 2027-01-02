package dialogs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// quietGrower changes its height without telling anybody.
type quietGrower struct {
	*core.BaseWidget
	h int
}

func (g *quietGrower) Measure(render.Constraints) render.Size {
	return render.Size{W: 400, H: g.h}
}

// Growth nothing announced makes an open dialog taller inside containers too, though
// these remember what they measured until something is marked.
func TestDialog_ContentGrowthInsideContainersIsNoticed(t *testing.T) {
	grows := &quietGrower{BaseWidget: core.NewBaseWidget("grows"), h: 100}
	grows.SetSelf(grows)
	var body core.Widget = grows
	for _, id := range []string{"inner", "outer"} {
		c := inputs.NewContainer(id)
		c.SetLayout(layout.NewVerticalLayout(0))
		c.AddChild(body)
		body = c
	}
	d := dialogs.NewDialog("d")
	d.SetContent(body)
	d.Show(800, 600)
	t.Cleanup(d.Close)
	d.Update()

	before := d.Bounds().H
	grows.h += 200
	d.Update()
	if got := d.Bounds().H; got != before+200 {
		t.Errorf("the dialog is %d tall after its content grew by 200, want %d", got, before+200)
	}
}
