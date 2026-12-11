// Package golang provides the Go source flavor for the glimmer editor:
// scanner highlighting, parser diagnostics, go/analysis vet passes,
// autoclose, tab indent, gofmt, and offline AST completions, definitions,
// and references.
//
// It is a leaf package: importing it registers the FlavorKindGo default
// flavor (via editors.RegisterFlavorKind), the GoEditor catalog widget,
// and the Editor "Go File" variant, and pulls golang.org/x/tools into
// the binary. Consumers that want no x/tools in their binary (minimal
// CLIs) simply do not import it: the base editors package degrades
// FlavorKindGo to plain text. The browser build is standard Go for
// js/wasm and compiles flavor_go_js.go instead of the native files: it
// ships scanner highlighting and parser diagnostics with no vet passes,
// since there is no `go` command and no local file system in a browser
// for the tooling to run against.
//
// **invariant:** the flavor factories registered here take no host
// closures: on the native side the default GoFlavor carries the analyzers
// and in the browser it carries none, and neither side carries a build
// hook, filesystem, or network access. Hosts attach OnBuild in code after
// selecting the kind, never through the catalog.
package golang
