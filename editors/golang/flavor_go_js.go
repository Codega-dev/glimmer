//go:build js

package golang

import "github.com/ricochet2200/glimmer/editors"

// GoFlavor (browser build) highlights Go source via go/scanner and surfaces
// go/parser diagnostics, exactly as the native build does. It leaves out
// the go/analysis vet passes and the `go list -export` importer: there is
// no `go` command and no local file system in a browser, so vet passes
// cannot run there. The browser editor therefore ships scanner highlighting
// + parser diagnostics, without the analyzer (vet) layer.
//
// The shared flavor logic — Parse, Serialize, Validate, Rehighlight,
// Commands, and the position helpers — lives in flavor_go.go and is
// build-independent, so this build behaves identically apart from the
// missing analyzer diagnostics.
//
// **invariant:** OnBuild, when nil, hides the Build toolbar button per the
// "no dead controls" rule.
type GoFlavor struct {
	editors.BaseFlavor

	// OnBuild mirrors the native field; in the browser it is left nil (no
	// local Go toolchain to exec `go build` against), so the Build button
	// stays hidden.
	OnBuild func(*editors.Editor)
}

// RegisterValidators subscribes the rehighlight pass that re-colours text
// introduced after Parse (paste / typing). The native build also registers
// the analyzer validators here; this build has none.
func (f GoFlavor) RegisterValidators(e *editors.Editor) {
	e.SubscribeChanged(func(string) { f.Rehighlight(e.Doc) })
}

// defaultGoFlavor returns the flavor the catalog factory and NewGoEditor
// hand out in the browser: scanner highlighting and parser diagnostics
// with no analyzers, since vet passes cannot run without a `go` command.
func defaultGoFlavor() GoFlavor {
	return GoFlavor{}
}

// NewGoEditor returns a Go-flavored Editor with scanner highlighting and
// parser diagnostics. Unlike the native build it registers no analyzers.
// Under core.AccessRead the editor is read-only, exactly as
// SetEditable(false).
func NewGoEditor(id string) *editors.Editor {
	flavor := defaultGoFlavor()
	e := editors.NewEditor(id, flavor)
	flavor.RegisterValidators(e)
	return e
}
