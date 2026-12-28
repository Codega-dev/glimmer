// An external test package: themes imports files.
package files_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/files"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// HideIcons leaves neither the icon nor its slot, and a variant can set it.
func TestHideIcons(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	const name = "test: no icons"
	catalog.RegisterVariant(catalog.Variant{
		Base: "FileExplorer", Name: name,
		FieldOverrides: []catalog.FieldOverride{{Field: "HideIcons", Value: true}},
	})
	t.Cleanup(func() { catalog.UnregisterVariant("FileExplorer", name) })

	fe := files.NewFileExplorer("fe-icons")
	t.Cleanup(fe.Close)
	fe.SetFS(dimFS{files.NewMemFS()})
	fe.SetRoot("/")
	fe.IndentGuides = false
	slot := theme.Active().Tokens.Space(theme.IconUnitSm)
	// inkAt is where the ink of the second file's row starts.
	inkAt := func() int {
		b := render.Rect{W: 200, H: 200}
		fe.Layout(b)
		fe.Repaint()
		s := canvas.NewCPUSurface(b.W, b.H)
		fe.Draw(s)
		img, r := s.Image(), fe.CellRect(2, 0)
		paper := img.At(r.Right()-4, r.Y+r.H/2)
		for x := r.X + 2; x < r.Right()-4; x++ {
			for y := r.Y + 2; y < r.Bottom()-2; y++ {
				if img.At(x, y) != paper {
					return x
				}
			}
		}
		t.Fatal("the row is blank")
		return 0
	}
	fe.IconFor = func(files.FileEntry, bool) image.Image { return nil }
	blank := inkAt() // a slot without an icon
	if err := catalog.ApplyVariant(fe, "FileExplorer", name); err != nil {
		t.Fatal(err)
	}
	for _, own := range []bool{true, false} {
		if !own {
			fe.IconFor = nil
		}
		if got := inkAt(); got > blank-slot {
			t.Errorf("IconFor set is %v: the name starts at %d, want at least the icon's %d before %d", own, got, slot, blank)
		}
	}
}
