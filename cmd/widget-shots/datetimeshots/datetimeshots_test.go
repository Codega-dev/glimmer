package datetimeshots_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/cmd/widget-shots/datetimeshots"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestStaticPickerShotsFitTheirCanvas renders the static composite pickers
// whose canvas was raised for six-week months and requires the subject to
// stay off every canvas edge. These pickers highlight "today" and open on
// the current month, so the calendar grid can gain a sixth week row
// depending on the date; the assertion is about edges only so it holds on
// any date.
func TestStaticPickerShotsFitTheirCanvas(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	bg := theme.Active().Tokens.SurfaceDim

	shots := map[string]datetimeshots.Shot{}
	for _, s := range datetimeshots.All() {
		shots[s.Name] = s
	}
	for _, name := range []string{
		"datetimepicker-static",
		"daterange-static-2cals",
		"daterange-static-1cal",
	} {
		s, ok := shots[name]
		if !ok {
			t.Fatalf("shot %q not found", name)
		}
		img := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: s.Make})
		if got := scenes.TouchedEdges(img, bg); got != "" {
			t.Errorf("%s: TouchedEdges = %q, want %q (canvas %dx%d crops the subject)", name, got, "", s.W, s.H)
		}
	}
}
