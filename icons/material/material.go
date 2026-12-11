package material

import (
	"image"

	"github.com/ricochet2200/glimmer/icons"
)

// Set is the singleton IconSet for Material Symbols. Exported so callers
// who want to drive the IconSet interface generically can take it as
// icons.IconSet.
var Set icons.IconSet = build()

// build constructs the package-level Set by registering every embedded
// SVG plus its pre-rasterized PNG fallback. The SVGs are what the
// icons/svg leaf rasterizes for crisp output when linked; the PNGs
// are what Get scales when it isn't, so built-in icons resolve with no
// encoding/xml in the binary. Lifted out of init so tests can rebuild a
// fresh set if they want to verify Register's behavior in isolation.
func build() *icons.Set {
	s := icons.NewSet("material")
	entries, err := embeddedFS.ReadDir("assets")
	if err != nil {
		return s
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := svgFilename(e.Name())
		if name == "" {
			continue
		}
		data, err := embeddedFS.ReadFile("assets/" + e.Name())
		if err != nil {
			continue
		}
		_ = s.Register(name, data)
		if pngData, err := embeddedFS.ReadFile("assets_png/" + name + ".png"); err == nil {
			_ = s.RegisterPNG(name, pngData)
		}
	}
	return s
}

// svgFilename strips the .svg suffix from a filename and returns the
// icon name. Returns "" if the file isn't a .svg.
func svgFilename(s string) string {
	const ext = ".svg"
	if len(s) <= len(ext) || s[len(s)-len(ext):] != ext {
		return ""
	}
	return s[:len(s)-len(ext)]
}

// Get returns the icon rasterised at the requested pixel size.
// A size of 0 falls through to the Material 3 default of 24px.
func Get(name string, sizePx int) image.Image { return Set.Get(name, sizePx) }

// Register installs a user-supplied SVG under name in the Material set.
// Useful for adding icons that aren't in the curated subset without
// vendoring them into the package. Resolving a custom SVG needs the
// icons/svg leaf linked (blank import); without it Get returns nil
// for SVG-only names (built-ins still resolve through their fallbacks).
func Register(name string, svg []byte) error { return Set.Register(name, svg) }

// Names returns the sorted list of icon names available in this set.
func Names() []string { return Set.Names() }
