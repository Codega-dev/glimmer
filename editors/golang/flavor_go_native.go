//go:build !js

package golang

import "golang.org/x/tools/go/analysis"
import "github.com/ricochet2200/glimmer/editors"

// GoFlavor highlights Go source via go/scanner and surfaces parser
// diagnostics via go/parser. Source-byte → editor.Position translation
// happens through token-byte-offset attrs stored on each token leaf.
//
// Analyzers, when set, are wrapped via AnalyzerToValidator and registered
// against the editor in RegisterValidators (called by NewGoEditor).
// AnalyzerCfg controls whether type information is computed; see
// DefaultGoAnalyzerCfg for the standard setup. The browser build leaves
// the analyzer machinery out — there is no `go` command and no local
// file system in a browser, so vet passes and the `go list -export`
// importer cannot run there — and ships scanner + parser diagnostics
// only (see flavor_go_js.go).
//
// **invariant:** Analyzers, once passed to RegisterValidators, must not
// be mutated; OnBuild, when nil, hides the Build toolbar button per the
// "no dead controls" rule.
type GoFlavor struct {
	editors.BaseFlavor
	Analyzers   []*analysis.Analyzer
	AnalyzerCfg AnalyzerConfig

	// OnBuild, when non-nil, makes a "Build" command appear in
	// GoFlavor.Commands() (and therefore the editor's toolbar). Glimmer
	// stops there — the host application owns *what* "build" means:
	// typically exec'ing `go build` against the file's package and
	// feeding parsed errors back through Editor.AddValidator or
	// Editor.Diagnostics. Left nil, the Build button is hidden entirely
	// (per the "no dead controls" rule).
	OnBuild func(*editors.Editor)
}

// RegisterValidators wires this flavor's analyzers as Validators on e
// AND subscribes a rehighlight pass that runs after every mutation —
// without it, paste / typing introduces text the original Parse-time
// scanGo never saw, so the new runes render unstyled. Safe to call on
// a flavor without analyzers (the rehighlight subscription still
// fires). Flavor.Validate (the go/parser pass) runs automatically and
// is not registered here.
func (f GoFlavor) RegisterValidators(e *editors.Editor) {
	for _, a := range f.Analyzers {
		e.AddValidator(AnalyzerToValidator(a, f.AnalyzerCfg))
	}
	e.SubscribeChanged(func(string) { f.Rehighlight(e.Doc) })
}

// defaultGoFlavor returns the flavor the catalog factory and NewGoEditor
// hand out on the native side: the default vet passes with the default
// analyzer config, and no host closure.
func defaultGoFlavor() GoFlavor {
	return GoFlavor{
		Analyzers:   DefaultGoAnalyzers(),
		AnalyzerCfg: DefaultGoAnalyzerCfg(),
	}
}

// NewGoEditor returns a Go-flavored Editor with default analyzers
// registered. The analyzer set comes from DefaultGoAnalyzers; type
// information is computed against the default build context. Callers
// who want a different setup should construct an Editor directly with
// a custom GoFlavor. Under core.AccessRead the editor is read-only,
// exactly as SetEditable(false).
func NewGoEditor(id string) *editors.Editor {
	flavor := defaultGoFlavor()
	e := editors.NewEditor(id, flavor)
	flavor.RegisterValidators(e)
	return e
}
