package editorshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// shotEditor unwraps a list shot's widget to the underlying Editor.
func shotEditor(t *testing.T, s Shot) *editors.Editor {
	t.Helper()
	w := s.Make()
	switch e := w.(type) {
	case *editors.Editor:
		return e
	case *editorScene:
		return e.Editor
	default:
		t.Fatalf("%s: factory returned %T, want *editors.Editor", s.Name, w)
		return nil
	}
}

// TestViewOnlyVsEditStaysInTheCanvas requires the side-by-side shot to keep
// both editors inside the 8px inset: nothing may touch the canvas edge.
func TestViewOnlyVsEditStaysInTheCanvas(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	bg := theme.Active().Tokens.SurfaceDim

	for _, s := range All() {
		if s.Name != "editor-view-only-vs-edit" {
			continue
		}
		img := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: s.Make})
		if got := scenes.TouchedEdges(img, bg); got != "" {
			t.Errorf("%s: touches canvas edge(s) %q, want both editors inside the inset", s.Name, got)
		}
		// Both editors must start at the inset, not at the canvas origin.
		w := s.Make()
		ts, ok := w.(*twoEditorScene)
		if !ok {
			t.Fatalf("%s: factory returned %T, want *twoEditorScene", s.Name, w)
		}
		for _, e := range []*editors.Editor{ts.left, ts.right} {
			if b := e.Bounds(); b.X < shotInset || b.Y < shotInset {
				t.Errorf("%s: editor at %v, want origin at least the %dpx inset", s.Name, b, shotInset)
			}
		}
	}
}

// TestListShotsEndWithATrailingParagraph requires every list shot's document
// to end in a paragraph block: the trailing paragraph must be its own block,
// not folded into the last list item.
func TestListShotsEndWithATrailingParagraph(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	for _, s := range All() {
		if !strings.Contains(s.Name, "list") && s.Name != "editor-block-spacing" {
			continue
		}
		e := shotEditor(t, s)
		blocks := e.Doc.Children()
		if len(blocks) == 0 {
			t.Errorf("%s: document has no blocks", s.Name)
			continue
		}
		if last := blocks[len(blocks)-1]; last.Type() != "paragraph" {
			t.Errorf("%s: last block is %q, want %q (trailing paragraph folded into the list)", s.Name, last.Type(), "paragraph")
		}
	}
}

// TestNoSceneNameCollidesWithADarkRender requires no scene name to end in
// -dark: widget-shots -dark writes that name for the dark render of the
// plain scene, so a scene owning the name would be overwritten by whichever
// render ran last.
func TestNoSceneNameCollidesWithADarkRender(t *testing.T) {
	for _, s := range All() {
		if strings.HasSuffix(s.Name, "-dark") {
			t.Errorf("scene %q ends in -dark and collides with the -dark render of %q", s.Name, strings.TrimSuffix(s.Name, "-dark"))
		}
	}
}
