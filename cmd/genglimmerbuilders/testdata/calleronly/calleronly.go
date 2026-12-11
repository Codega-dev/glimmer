// Package calleronly is the generator's test input for a package that calls
// GlimmerFileBuilders but whose glimmer files hold no opaque calls.
package calleronly

import "github.com/ricochet2200/glimmer/core"

type Host struct{ *core.BaseWidget }
