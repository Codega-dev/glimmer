package themes

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

func TestBuildThemeHasIconProvider(t *testing.T) {
	tok := theme.Tokens{
		Primary:    color.RGBA{R: 0x65, G: 0x50, B: 0xf0, A: 0xff},
		OnPrimary:  color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SurfaceDim: color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		OnSurface:  color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff},
	}
	th := Build(tok)
	if th.Icons == nil {
		t.Fatal("Build returned a theme with nil Icons — expected material set")
	}
}

func TestBuildThemeIconsResolveSemanticNames(t *testing.T) {
	tok := theme.Tokens{
		Primary:    color.RGBA{R: 0x65, G: 0x50, B: 0xf0, A: 0xff},
		OnPrimary:  color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SurfaceDim: color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		OnSurface:  color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff},
	}
	th := Build(tok)
	icons := th.Icons
	for _, name := range []string{
		theme.IconSave, theme.IconEdit, theme.IconDelete, theme.IconSearch,
		theme.IconSettings, theme.IconFolder, theme.IconFolderOpen,
		theme.IconAdd, theme.IconClose, theme.IconRefresh,
	} {
		if icons.Get(name, 24) == nil {
			t.Errorf("semantic icon %q resolved nil from theme Icons", name)
		}
	}
}
