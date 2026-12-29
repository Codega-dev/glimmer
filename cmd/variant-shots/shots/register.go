package shots

// Link every widget package that registers a catalog entry, so a caller that
// only builds or checks the shot plan (the root conformance test, or
// cmd/variant-shots -check) sees the complete catalog.
import (
	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/editors/docx"
	_ "github.com/ricochet2200/glimmer/editors/golang"
	_ "github.com/ricochet2200/glimmer/editors/lsp"
	_ "github.com/ricochet2200/glimmer/editors/slidetext"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/menus"
	_ "github.com/ricochet2200/glimmer/slides"
	_ "github.com/ricochet2200/glimmer/slides/slideedit"
	_ "github.com/ricochet2200/glimmer/uml"
)
