package theme

import (
	"image/color"
	"testing"
)

// withSeededTheme installs a theme carrying just enough tokens for RolePalette
// to take its live branch, restoring the previous theme afterwards.
func withSeededTheme(t *testing.T) {
	t.Helper()
	prev := Active()
	t.Cleanup(func() { SetTheme(prev) })
	SetTheme(&Theme{Tokens: Tokens{
		Primary:    color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
		SurfaceDim: color.RGBA{R: 0xfe, G: 0xf7, B: 0xff, A: 0xff},
	}})
}

// TestRolePalette_EverySwatchIsGrouped guards the picker's Themes tab: an
// ungrouped role swatch would fall into whichever section preceded it.
func TestRolePalette_EverySwatchIsGrouped(t *testing.T) {
	withSeededTheme(t)
	for _, sw := range RolePalette().Swatches {
		if sw.Group == "" {
			t.Errorf("swatch %q has no Group", sw.Name)
		}
		if sw.Name == "" {
			t.Error("every role swatch needs a Name — it is the token ref")
		}
	}
}

// TestRolePalette_GroupsAreContiguous pins the ordering contract Swatch.Group
// documents: a picker starts a new section whenever the value changes, so a
// group that reappears later would render as two sections with one name.
func TestRolePalette_GroupsAreContiguous(t *testing.T) {
	withSeededTheme(t)
	var order []string
	seen := map[string]bool{}
	cur := ""
	for _, sw := range RolePalette().Swatches {
		if sw.Group == cur {
			continue
		}
		if seen[sw.Group] {
			t.Errorf("group %q reappears after %q — groups must be contiguous", sw.Group, cur)
		}
		seen[sw.Group] = true
		cur = sw.Group
		order = append(order, sw.Group)
	}
	want := []string{"Brand", "Status", "Surface", "Outline"}
	if len(order) != len(want) {
		t.Fatalf("group order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Errorf("group order = %v, want %v", order, want)
			break
		}
	}
}

// TestRolePalette_RefsResolve confirms every swatch the Themes tab shows can be
// bound and read back — the picker refuses refs that do not resolve.
func TestRolePalette_RefsResolve(t *testing.T) {
	withSeededTheme(t)
	pal := RolePalette()
	for _, sw := range pal.Swatches {
		ref := EncodeColorRef(pal.Name, sw.Name)
		got, ok := ResolveColorRef(ref)
		if !ok {
			t.Errorf("ref %q does not resolve", ref)
			continue
		}
		if got != sw.Color {
			t.Errorf("ref %q resolved to %v, want %v", ref, got, sw.Color)
		}
	}
}
