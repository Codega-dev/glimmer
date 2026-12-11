package themes

// Blank imports pull every widget package into the build so their init()
// catalog registrations fire before themes.Build / themes.Light / themes.Dark
// walk catalog.All(). The widget packages themselves remain self-describing —
// this file only fixes import order, it does not perform any registration.

import (
	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/uml"
)
