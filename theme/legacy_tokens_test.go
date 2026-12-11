package theme_test

import (
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// legacyGroundName is the ground's retired token name, spelled in pieces so
// this file never names it whole and the source guard below stays simple.
const legacyGroundName = "Surface" + "Container"

// Both retired spellings (token and swatch) map to SurfaceDim for persisted-
// data readers, while every live resolver still refuses the old name.
func TestLegacySurfaceContainerMapsToDim(t *testing.T) {
	withLightTheme(t)
	for _, name := range []string{legacyGroundName, "Surface Container"} {
		tok, ok := theme.LegacyColorToken(name)
		if !ok || tok != theme.ColorSurfaceDim {
			t.Errorf("LegacyColorToken(%q) = %q ok=%v, want %q", name, tok, ok, theme.ColorSurfaceDim)
		}
		ref := theme.EncodeColorRef(theme.ThemePaletteName, name)
		if v, ok := theme.ParseColorValue(ref); ok {
			t.Errorf("ParseColorValue(%q) = %+v, want it refused", ref, v)
		}
		if sw, ok := theme.SwatchForRef(ref); ok {
			t.Errorf("SwatchForRef(%q) = %+v, want it refused", ref, sw)
		}
	}
	if _, ok := theme.ColorToken(legacyGroundName).Resolve(theme.Active().Tokens); ok {
		t.Errorf("ColorToken(%q).Resolve reported ok; a legacy name must not resolve", legacyGroundName)
	}
	for _, name := range []string{"SurfaceDim", "Surface", "SurfaceLow", ""} {
		if tok, ok := theme.LegacyColorToken(name); ok {
			t.Errorf("LegacyColorToken(%q) = %q, want not a legacy name", name, tok)
		}
	}
}

// The rename moves no pixel: the built ground keeps the old ground values.
func TestSurfaceDimKeepsValues(t *testing.T) {
	for _, c := range []struct {
		name string
		th   *theme.Theme
		want color.RGBA
	}{
		{"light", themes.Light(), color.RGBA{R: 0xde, G: 0xd8, B: 0xe0, A: 0xff}},
		{"dark", themes.Dark(), color.RGBA{R: 0x14, G: 0x12, B: 0x18, A: 0xff}},
	} {
		if got := c.th.Tokens.SurfaceDim; got != c.want {
			t.Errorf("%s SurfaceDim = %v, want %v", c.name, got, c.want)
		}
	}
}

// retirementNote is the one docs/kb line allowed to name the retired token:
// theme-and-tokens.md records the rename.
const retirementNote = "`SurfaceDim` was `" + legacyGroundName + "` before 2026-11"

// No non-test Go source and no knowledge-base page names the retired token,
// except theme/legacy_tokens.go (the migration table) and the retirement note.
func TestNoLegacyNameInSource(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	kb := filepath.Join(root, "docs", "kb")
	allowed := filepath.Join(root, "theme", "legacy_tokens.go")
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		isGo := strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go")
		isKB := strings.HasSuffix(path, ".md") && strings.HasPrefix(path, kb+string(filepath.Separator))
		if !(isGo || isKB) || path == allowed {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(b), "\n") {
			if strings.Contains(line, legacyGroundName) && !(isKB && strings.Contains(line, retirementNote)) {
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s:%d names the retired token %s (renamed to SurfaceDim)", rel, i+1, legacyGroundName)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
