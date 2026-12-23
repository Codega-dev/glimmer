// Package theme defines glimmer's design-token system: per-widget Style
// tables, the Tokens primitives they reference, theme variants, and the
// active-theme registry. theme depends only on render (for Style) and is
// safe to import from core, catalog, and every widget subpackage. Icons
// resolve through the Theme.ResolveIcon seam (an unknown name draws the
// missing-icon glyph); see icon.go.
//
// **invariant:** the active theme is read-only to widgets — only SetTheme replaces
// it, and a Style handed out by a theme is never mutated in place.
package theme
