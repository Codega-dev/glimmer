// Package browser provides the Opener seam and the package-level OpenURL
// helper for opening external links outside the glimmer surface, plus the
// History seam for mirroring in-app routes into the browser's history.
// Applications wire a platform adapter (system browser, WASM window.open)
// at startup via SetOpener; with none installed OpenURL reports that fact
// rather than silently dropping the navigation. The wasm build installs a
// location.hash History from init; the desktop build installs none and the
// router falls back to its own Back/Forward stack.
//
// **invariant:** the opener is only ever called with an http, https or mailto
// URL — OpenURL refuses every other scheme with ErrSchemeNotAllowed, and there
// is no way to widen that list.
package browser
