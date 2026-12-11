package treeshots

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestFilterPopupChipsStaysOffCanvasEdge(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	defer theme.SetTheme(prev)

	var found *Shot
	for _, s := range All() {
		s := s
		if s.Name == "tree-filter-popup-chips" {
			found = &s
			break
		}
	}
	if found == nil {
		t.Fatal(`shot "tree-filter-popup-chips" not found`)
	}
	s := found
	scene := scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: func() core.Widget { return savedOverlayTree{s.Make()} }}
	img := scenes.Render(scene)
	bg := theme.Active().Tokens.SurfaceDim
	if bg.A == 0 {
		bg = color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff}
	}
	if e := scenes.TouchedEdges(img, bg); e != "" {
		t.Fatalf("tree-filter-popup-chips touches the canvas edge (%s)", e)
	}
}
