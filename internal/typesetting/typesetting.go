package typesetting

import (
	"fmt"
	"sort"

	"github.com/ricochet2200/glimmer/canvas"
)

// Module is the module whose release the probe reports.
const Module = "github.com/go-text/typesetting"

// probeText and probeSize are the measurement the probe reads the release
// from: the Body role's size (12 px, the 16 px base at 0.75) and the string
// docs/kb/ebiten-upgrade.md records the theme text styles at.
const (
	probeText = "Hamburgefonstiv"
	probeSize = 12
)

// releases maps the probe's advance, in pixels, to the release that produces
// it. The advance is read, not the module's version, because a test binary
// carries no module list (runtime/debug.ReadBuildInfo has no Deps there), and
// the advance is the very quantity the tests that use Pick pin.
var releases = map[int]string{
	94: "v0.3.0",
	97: "v0.3.5",
}

// Version is the go-text/typesetting release linked into this binary ("v0.3.0"
// or "v0.3.5"), or "" for a measurement no release is known to produce.
func Version() string {
	return releases[canvas.NewUIFace(probeSize).Advance(probeText)]
}

// Pick returns the value registered for the release linked into this binary.
// It panics, naming the release and the releases it has values for, when there
// is none: a test's expected value must be decided for each release, not
// guessed.
func Pick[T any](byVersion map[string]T) T {
	v := Version()
	if want, ok := byVersion[v]; ok {
		return want
	}
	known := make([]string, 0, len(byVersion))
	for k := range byVersion {
		known = append(known, k)
	}
	sort.Strings(known)
	panic(fmt.Sprintf("typesetting.Pick: no expected value for %s %q (probe advance %d; values exist for %v): measure it and add the value",
		Module, v, canvas.NewUIFace(probeSize).Advance(probeText), known))
}
