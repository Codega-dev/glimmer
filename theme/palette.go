package theme

import (
	"image/color"
	"sync"
)

// Swatch is one named color in a [Palette]. Name is a human label ("Primary",
// "Surface Dim") a picker can surface as a tooltip; Color is the resolved
// value. Group is an optional heading ("Brand", "Status") that lets a picker
// break a long palette into labelled runs; swatches sharing a Group must be
// adjacent, since a picker starts a new section every time the value changes.
// Leave it empty for a flat palette.
//
// Token carries the swatch's provenance for a token-derived palette: the
// [ColorToken] whose value this swatch shows ("SurfaceDim" for the
// "Surface Dim" swatch). It is the Go-identifier spelling of the same
// color, which is why [ResolveColorRef] accepts either spelling. A palette built
// from fixed colors rather than tokens leaves it empty — such a swatch is
// addressed by (palette, name) alone.
type Swatch struct {
	Name  string
	Color color.RGBA
	Group string
	Token ColorToken
}

// Palette is a named, ordered group of swatches shown together — one labeled
// section in a color picker. Build it from tokens for a theme-following palette
// (see [RolePalette]) or from fixed colors for a bespoke one (e.g. a chart
// series palette).
type Palette struct {
	Name     string
	Swatches []Swatch
}

// PaletteBuilder produces a Palette on demand. It is invoked every time the
// registry is read, so a builder that consults Active().Tokens re-resolves
// against whatever theme is active — there is no cache to invalidate on a theme
// swap. A builder over fixed colors simply returns the same Palette each call.
type PaletteBuilder func() Palette

// ── Palette registry ─────────────────────────────────────────────────────────
//
// Global and theme-independent (builders resolve on demand), mirroring the
// custom-variant registry. glimmer exposes register / list / resolve only; it
// knows nothing about how a consumer (the host) persists palettes. The built-in
// "Theme" palette is always present and generated from the active tokens, so the
// role colors are never hand-duplicated. Register additional palettes (a chart
// series set, brand colors, …) to have them appear alongside it.

// ThemePaletteName is the registry key of the built-in, token-derived palette.
const ThemePaletteName = "Theme"

var (
	paletteMu     sync.RWMutex
	paletteOrder  []string // registration order; ThemePaletteName is seeded first
	paletteByName = map[string]PaletteBuilder{}
)

func init() {
	// Order matters: the token-derived Theme palette leads every picker, so
	// it is seeded before any fixed-colour palette (see dataviz.go).
	RegisterPalette(ThemePaletteName, RolePalette)
	RegisterPalette(ChartSeriesPaletteName, ChartSeriesPalette)
}

// RegisterPalette adds or replaces a named palette builder. Registration order
// is preserved for first-seen names so [Palettes] is stable; re-registering a
// name swaps its builder in place. A nil builder or empty name is ignored.
func RegisterPalette(name string, build PaletteBuilder) {
	if name == "" || build == nil {
		return
	}
	paletteMu.Lock()
	defer paletteMu.Unlock()
	if _, ok := paletteByName[name]; !ok {
		paletteOrder = append(paletteOrder, name)
	}
	paletteByName[name] = build
}

// UnregisterPalette removes a custom palette (no-op if absent). The built-in
// Theme palette cannot be removed.
func UnregisterPalette(name string) {
	if name == ThemePaletteName {
		return
	}
	paletteMu.Lock()
	defer paletteMu.Unlock()
	if _, ok := paletteByName[name]; !ok {
		return
	}
	delete(paletteByName, name)
	for i, n := range paletteOrder {
		if n == name {
			paletteOrder = append(paletteOrder[:i], paletteOrder[i+1:]...)
			break
		}
	}
}

// Palettes resolves every registered palette, in registration order (Theme
// first). Builders run now, so theme-following palettes reflect the active
// theme. Use this to populate a color picker's swatch sections.
func Palettes() []Palette {
	paletteMu.RLock()
	defer paletteMu.RUnlock()
	out := make([]Palette, 0, len(paletteOrder))
	for _, n := range paletteOrder {
		out = append(out, paletteByName[n]())
	}
	return out
}

// PaletteByName resolves a single registered palette.
func PaletteByName(name string) (Palette, bool) {
	paletteMu.RLock()
	b, ok := paletteByName[name]
	paletteMu.RUnlock()
	if !ok {
		return Palette{}, false
	}
	return b(), true
}

// RolePalette builds the active theme's role palette from its tokens — brand,
// status, surfaces, and neutrals, each named. Re-resolved on every call so it
// tracks the active theme; falls back to a fixed, legible set when no theme is
// loaded (the zero-value Theme leaves every token at transparent black) so
// pre-init paths and unit tests still see usable colors.
func RolePalette() Palette {
	tok := Active().Tokens
	if tok.Primary.A == 0 {
		return Palette{Name: ThemePaletteName, Swatches: fallbackSwatches()}
	}
	// Token records each swatch's provenance so a picker can report which theme
	// token a color came from, and so a ref may name it in either spelling.
	// TestRolePaletteTokenProvenance asserts every Token here resolves to Color.
	return Palette{Name: ThemePaletteName, Swatches: []Swatch{
		{Name: "Primary", Color: tok.Primary, Group: "Brand", Token: ColorPrimary},
		{Name: "Inverse Primary", Color: tok.InversePrimary, Group: "Brand", Token: ColorInversePrimary},
		{Name: "Error", Color: tok.Error, Group: "Status", Token: ColorError},
		{Name: "Warning", Color: tok.Warning, Group: "Status", Token: ColorWarning},
		{Name: "Success", Color: tok.Success, Group: "Status", Token: ColorSuccess},
		{Name: "Info", Color: tok.Info, Group: "Status", Token: ColorInfo},
		{Name: "Surface Dim", Color: tok.SurfaceDim, Group: "Surface", Token: ColorSurfaceDim},
		{Name: "Surface", Color: tok.Surface, Group: "Surface", Token: ColorSurface},
		{Name: "Surface High", Color: tok.SurfaceHigh, Group: "Surface", Token: ColorSurfaceHigh},
		{Name: "Surface Highest", Color: tok.SurfaceHighest, Group: "Surface", Token: ColorSurfaceHighest},
		{Name: "Surface Variant", Color: tok.SurfaceVariant, Group: "Surface", Token: ColorSurfaceVariant},
		{Name: "Outline", Color: tok.Outline, Group: "Outline", Token: ColorOutline},
		{Name: "Outline Variant", Color: tok.OutlineVariant, Group: "Outline", Token: ColorOutlineVariant},
		{Name: "Inverse Surface", Color: tok.InverseSurface, Group: "Outline", Token: ColorInverseSurface},
	}}
}

// fallbackSwatches is the historic hand-picked set, used only before a theme is
// built. Literal colors are permitted here — the theme package is a definer of
// raw values, like themes/ and render/.
func fallbackSwatches() []Swatch {
	return []Swatch{
		{Name: "Red", Color: color.RGBA{R: 0xd9, G: 0x57, B: 0x57, A: 0xff}},
		{Name: "Orange", Color: color.RGBA{R: 0xd9, G: 0x88, B: 0x4c, A: 0xff}},
		{Name: "Yellow", Color: color.RGBA{R: 0xd9, G: 0xc2, B: 0x57, A: 0xff}},
		{Name: "Green", Color: color.RGBA{R: 0x4c, G: 0xb0, B: 0x68, A: 0xff}},
		{Name: "Blue", Color: color.RGBA{R: 0x4c, G: 0x84, B: 0xd9, A: 0xff}},
		{Name: "Purple", Color: color.RGBA{R: 0x94, G: 0x67, B: 0xd9, A: 0xff}},
		{Name: "Black", Color: color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff}},
		{Name: "Gray", Color: color.RGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}},
		{Name: "White", Color: color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}},
	}
}
