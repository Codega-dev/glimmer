package main

import (
	"testing"

	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestSavedMenuErrorSceneFitsItsCanvas renders only the saved-filter error
// scene, so it runs under -short: the menu opens beneath a top-pinned subject
// and its whole paper, error line included, stays off the canvas edge.
func TestSavedMenuErrorSceneFitsItsCanvas(t *testing.T) {
	theme.SetTheme(themes.Light())
	s, ok := sceneMap(lightScenes())["tree-saved-menu-error"]
	if !ok {
		t.Fatal("scene tree-saved-menu-error is not registered")
	}
	if s.W != 660 || s.H != 420 || !s.Top {
		t.Errorf("scene = %dx%d Top=%v, want 660x420 Top=true", s.W, s.H, s.Top)
	}
	if edges := scenes.TouchedEdges(renderUnder(themes.Light(), s), sceneBackground()); edges != "" {
		t.Errorf("subject touches the canvas edge (%s)", edges)
	}
}
