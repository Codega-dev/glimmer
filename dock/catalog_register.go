package dock

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "DockArea",
		Summary:         "Splitter-based docking area with detachable floating frames.",
		Category:        "containers",
		Constructor:     "NewDockArea",
		Qualifier:       "dock",
		AcceptsChildren: true,
		New:             func(id string) core.Widget { return NewDockArea(id) },
	})
}
