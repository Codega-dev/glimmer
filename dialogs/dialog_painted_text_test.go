package dialogs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestDialogReportsTitle(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	d := dialogs.NewDialog("d")
	d.Title = "Delete"
	d.DesignMode = true
	d.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})
	runs := d.PaintedText()
	if len(runs) != 1 || runs[0].Text != "Delete" {
		t.Fatalf("runs = %+v, want one run \"Delete\"", runs)
	}
	b, box := d.Bounds(), runs[0].Box
	if box.X < b.X || box.Y < b.Y || box.Right() > b.Right() || box.Y+box.H > b.Y+b.H {
		t.Fatalf("box %+v outside bounds %+v", box, b)
	}
	testutil.AssertRunsInked(t, d)

	closed := dialogs.NewDialog("c")
	closed.Title = "Delete"
	closed.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})
	if runs := closed.PaintedText(); runs != nil {
		t.Fatalf("closed dialog reported %+v", runs)
	}
}
