package scenes_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestFontPickerFooterActionSceneRendersOpen(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	s, ok := scenes.Lookup("fontpicker-footer-action")
	if !ok {
		t.Fatal("fontpicker-footer-action scene is not registered")
	}
	fp, ok := scenes.Place(s).(*inputs.FontPicker)
	if !ok {
		t.Fatalf("scene subject is %T, want *inputs.FontPicker", scenes.Place(s))
	}
	if !fp.Expanded() {
		t.Error("scene's FontPicker should be open")
	}
	if fp.FooterAction() == "" {
		t.Error("scene's FontPicker should have a footer action")
	}

	img := scenes.Render(s)
	bg := theme.Active().Tokens.SurfaceDim
	if got := scenes.TouchedEdges(img, bg); got != "" {
		t.Errorf("TouchedEdges=%q, want empty (scene content reached the canvas edge)", got)
	}
}
