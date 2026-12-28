package editors_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// The toolbar is twice as high at twice the UI scale, on a phone as on a desktop,
// and also when the scale changes after it was made.
func TestToolbarFollowsTheUIScale(t *testing.T) {
	light := func() *theme.Theme { return themes.Build(themes.LightTokens()) }
	size := func(tb *editors.EditorToolbar) (bar, button int) {
		f := int(render.UIScale())
		tb.Layout(render.Rect{W: 390 * f, H: tb.Measure(render.Constraints{MaxW: 390 * f}).H})
		rail := tb.Bar().AuthoredChildren()[0].(*inputs.ButtonGroup)
		return tb.Bounds().H, rail.Children()[0].Base().Bounds().H
	}
	made := func() *editors.EditorToolbar {
		return editors.NewEditorToolbar(editors.NewEditorFromSource("e", "text", editors.MarkdownFlavor{}))
	}
	installDocTheme(t, 1, light)
	old := made()
	bar, button := size(old)
	render.SetUIScale(2)
	theme.SetTheme(light())
	for name, tb := range map[string]*editors.EditorToolbar{"new": made(), "old": old} {
		if b, h := size(tb); b != 2*bar || h != 2*button {
			t.Errorf("%s: at scale 2 the bar is %d high and its buttons %d, want %d and %d", name, b, h, 2*bar, 2*button)
		}
	}
}
