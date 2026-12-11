package core

import "github.com/ricochet2200/glimmer/canvas"

// OffscreenSurfaceFactory, when non-nil, creates a standalone offscreen surface
// on the live backend. The app installs it at startup (mainwindow → an ebiten
// layer); headless it stays nil and NewOffscreenSurface returns a pure-Go CPU
// surface. Use it only when there is no destination Surface in scope to call
// NewLayer on — e.g. building a drag ghost from an event handler. Inside Draw,
// prefer dst.NewLayer so the layer always matches the destination's backend.
var OffscreenSurfaceFactory func(w, h int) canvas.Surface

// NewOffscreenSurface returns a transparent w×h surface on the live backend, or
// a pure-Go CPU surface when no backend is installed (headless).
func NewOffscreenSurface(w, h int) canvas.Surface {
	if OffscreenSurfaceFactory != nil {
		return OffscreenSurfaceFactory(w, h)
	}
	return canvas.NewCPUSurface(w, h)
}
