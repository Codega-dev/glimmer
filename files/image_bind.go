package files

import (
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
)

// BindImage wires a inputs.Image to read through this FS, so a single Image
// accepts local, http, and custom-scheme paths — whichever backends fs
// routes to. ref
// selects a snapshot ("" = current/default view). After binding, drive the
// widget with img.SetPath; the loader fetches bytes via fs.ReadFile and, for
// async backends, drains deliveries through fs's data.Poller.
//
// This is the seam that keeps the local/http/custom-scheme distinction out of
// glimmer's widget code: the widget knows only "load bytes for a path", the FS owns
// path interpretation.
func BindImage(img *inputs.Image, fs FS, ref Ref) {
	loader := func(path string, done func([]byte, error)) {
		fs.ReadFile(path, ref, done)
	}
	if poller, ok := fs.(data.Poller); ok {
		img.SetLoader(loader, poller)
		return
	}
	img.SetLoader(loader, nil)
}
