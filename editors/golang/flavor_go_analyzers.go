//go:build !js

package golang

import (
	"go/build"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/assign"
	"golang.org/x/tools/go/analysis/passes/bools"
	"golang.org/x/tools/go/analysis/passes/composite"
	"golang.org/x/tools/go/analysis/passes/copylock"
	"golang.org/x/tools/go/analysis/passes/nilfunc"
	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/analysis/passes/shift"
	"golang.org/x/tools/go/analysis/passes/structtag"
	"golang.org/x/tools/go/analysis/passes/unreachable"
	"golang.org/x/tools/go/analysis/passes/unusedresult"
)

// DefaultGoAnalyzers returns the analyzer set wired in by NewGoEditor.
// The list intentionally skips slow / noisy passes (shadow, nilness,
// fieldalignment) — apps that want them can append directly to
// GoFlavor.Analyzers.
//
// Most of these need type information to do useful work; DefaultGoAnalyzerCfg
// enables it via build.Default. Single-file type-checking against stdlib
// works out of the box; cross-package identifiers won't resolve, which is
// the documented v1 caveat (an LSP-backed flavor fixes that in v2).
func DefaultGoAnalyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		printf.Analyzer,
		structtag.Analyzer,
		unreachable.Analyzer,
		assign.Analyzer,
		bools.Analyzer,
		composite.Analyzer,
		copylock.Analyzer,
		nilfunc.Analyzer,
		shift.Analyzer,
		unusedresult.Analyzer,
	}
}

// DefaultGoAnalyzerCfg returns the AnalyzerConfig used by NewGoEditor:
// type-checking enabled via the default build context, errors discarded.
func DefaultGoAnalyzerCfg() AnalyzerConfig {
	bc := build.Default
	return AnalyzerConfig{BuildContext: &bc}
}
