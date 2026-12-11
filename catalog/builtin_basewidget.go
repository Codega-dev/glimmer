package catalog

import "github.com/ricochet2200/glimmer/core"

// BaseWidget is registered here (in the catalog package itself) rather than
// in core because core's package can't form a closure typed
// func(id string) core.Widget without redeclaring its own interface. The
// entry is registered with an empty Category so host palettes skip it;
// it exists so codegen and round-trip tooling can address core.BaseWidget
// as a parent type for document roots.

func init() {
	Register(Widget{
		Name:            "BaseWidget",
		Summary:         "Generic structural slot with optional layout. Used as a parent type for document roots; not a designer-addressable widget.",
		Category:        "",
		Constructor:     "NewBaseWidget",
		Qualifier:       "core",
		AcceptsChildren: true,
		New:             func(id string) core.Widget { return core.NewBaseWidget(id) },
	})
}
