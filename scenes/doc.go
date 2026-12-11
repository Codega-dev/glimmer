// Package scenes is the registry of named widget scenes: for each shot name
// ("button-filled", "textinput-label-required") a factory that builds that
// widget IN THE STATE the name describes, plus the canvas size it is rendered
// at. Its consumers are the widget-shots renderer and the host's bug
// review, which resolves the scene name a visual finding carries back to the
// configured widget that finding is about.
//
// The registry is filled by registration, not by imports: scenes defines a
// handful of scenes itself and imports nothing under cmd/, and each
// cmd/widget-shots/<x>shots package calls Register from its own init. A binary
// therefore sees exactly the scenes of the shot packages it links. A consumer
// that wants every scene — the bug review, the scene sweeps in tests —
// blank-imports scenes/all:
//
//	import _ "github.com/ricochet2200/glimmer/scenes/all"
//
// Without that import, All and Lookup still work but return only the scenes
// defined here, and Lookup reports a miss for every shot-package name.
//
// A scene whose subject opens a popup downwards sets Top (via RegisterTop)
// to pin the subject to the top inset rather than centring it, so the popup
// has the canvas below it to grow into.
//
// **invariant:** every Scene's Make returns a fresh widget on each call;
// nothing here is shared between callers, because two consumers may render
// the same scene at once.
// **invariant:** the registry is written only during package init (Register)
// and read-only afterwards, so All and Lookup need no locking.
// **invariant:** Name is unique across the registry — it is the key both
// consumers look scenes up by.
// **invariant:** Render is the single draw path for a scene — the shot
// harness and every test render through it, never through a private copy.
package scenes
