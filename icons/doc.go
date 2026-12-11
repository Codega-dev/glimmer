// Package icons provides the IconSet abstraction used by glimmer themes.
// Concrete icon families (Material Symbols, etc.) live in subpackages and
// embed their assets at compile time. Built-in icons ship as pre-rasterized
// masks that Get scales on demand, so the base registry carries no
// encoding/xml dependency; the oksvg-backed SVG rasterizer lives in the
// icons/svg leaf, which custom Register(name, svg) art needs to
// resolve (blank-import it).
//
// Generated code does not depend on this package directly — it imports the
// concrete set (e.g. .../icons/material) and calls its package-level Get
// function. The IconSet interface here exists so themes and any app that
// wants to swap sets at runtime can talk to a uniform surface.
//
// **invariant:** an IconSet resolves a name to the same artwork for the life of the
// process unless Register replaces it; callers never see a partially
// rasterised image.
package icons
