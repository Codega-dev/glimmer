//go:build !js

package mainwindow

// installBrowserKeys does nothing off the web: there is no browser to pass a
// shortcut to, so every key stays with glimmer.
func installBrowserKeys() {}

// Off the web the browser's event flags never exist, so the tracker stays
// unknown and ebitenInput keeps reading Ebiten's own key state.
