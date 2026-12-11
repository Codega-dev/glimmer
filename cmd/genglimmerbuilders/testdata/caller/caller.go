// Package caller is the generator's test input for a package whose other
// files already call GlimmerFileBuilders before the table has been generated.
package caller

import "github.com/ricochet2200/glimmer/core"

type Box struct{ *core.BaseWidget }

type Host struct{ *core.BaseWidget }

func newBox(id string) *Box { return &Box{core.NewBaseWidget(id)} }
