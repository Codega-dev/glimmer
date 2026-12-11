//go:build !js

// Adapter strategy: serialize the editor's doc to source text, run a
// stdlib parse + (optionally) type-check, then drive analysis.Pass with
// the resulting AST. Each analysis.Diagnostic is mapped back to an
// editor.Diagnostic by translating fset.Position offsets through
// goPositionFromOffset (which reads the byteOffset attr each line leaf
// carries). SuggestedFix.TextEdits become Fix.Apply callbacks that
// issue DeleteRange + InsertText ops in right-to-left order so byte
// offsets don't shift mid-application.
//
// Caveat: single-file analysis only (no whole-package type info) unless
// cfg.BuildContext is non-nil; whole-program analyzers like `unused`
// need that context.
package golang

import (
	"context"
	"fmt"
	"github.com/ricochet2200/glimmer/editors"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"sort"

	"golang.org/x/tools/go/analysis"
)

// AnalyzerConfig customizes how AnalyzerToValidator runs an Analyzer.
type AnalyzerConfig struct {
	// BuildContext, if non-nil, enables type-checking (fills Pass.TypesInfo)
	// so analyzers that need types like nilness or unused can run. Imports
	// resolve through analyzerImporter, which asks the go command.
	BuildContext *build.Context
	// OnError is invoked on internal errors (parser failure, analyzer
	// panic). Optional; nil discards.
	OnError func(error)
}

// AnalyzerToValidator wraps a single analysis.Analyzer as an editor.Validator.
// Each Validator call serializes the doc, parses it, runs the analyzer,
// and translates diagnostics + suggested fixes into the editor's types.
//
// ctx is checked at safe points so a stale run aborts cleanly when the
// user keeps typing.
func AnalyzerToValidator(a *analysis.Analyzer, cfg AnalyzerConfig) editors.Validator {
	return func(ctx context.Context, root editors.Node) []editors.Diagnostic {
		defer func() {
			if r := recover(); r != nil && cfg.OnError != nil {
				cfg.OnError(fmt.Errorf("analyzer %q panicked: %v", a.Name, r))
			}
		}()
		if ctx.Err() != nil {
			return nil
		}
		src := GoFlavor{}.Serialize(root)
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "editor.go", src, parser.ParseComments|parser.AllErrors)
		if err != nil {
			if cfg.OnError != nil {
				cfg.OnError(err)
			}
			return nil
		}
		if ctx.Err() != nil {
			return nil
		}
		var info *types.Info
		var pkg *types.Package
		if cfg.BuildContext != nil {
			info = &types.Info{
				Types:      map[ast.Expr]types.TypeAndValue{},
				Defs:       map[*ast.Ident]types.Object{},
				Uses:       map[*ast.Ident]types.Object{},
				Implicits:  map[ast.Node]types.Object{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
				Scopes:     map[ast.Node]*types.Scope{},
			}
			conf := &types.Config{
				Error:    func(error) {},
				Importer: analyzerImporter(fset),
			}
			pkg, _ = conf.Check("editor", fset, []*ast.File{f}, info)
		}
		if ctx.Err() != nil {
			return nil
		}
		// Run all transitive Required analyzers first so their results
		// land in the Pass.ResultOf map. Required analyzers' diagnostics
		// are dropped — only the user-supplied analyzer's diagnostics
		// surface to the editor.
		results := map[*analysis.Analyzer]interface{}{}
		discard := func(analysis.Diagnostic) {}
		for _, req := range a.Requires {
			if err := runAnalyzerRecursive(ctx, req, fset, f, pkg, info, results, discard); err != nil {
				if cfg.OnError != nil {
					cfg.OnError(err)
				}
				return nil
			}
		}
		var collected []analysis.Diagnostic
		pass := &analysis.Pass{
			Analyzer:  a,
			Fset:      fset,
			Files:     []*ast.File{f},
			Pkg:       pkg,
			TypesInfo: info,
			Report:    func(d analysis.Diagnostic) { collected = append(collected, d) },
			ResultOf:  results,
		}
		if _, err := a.Run(pass); err != nil {
			if cfg.OnError != nil {
				cfg.OnError(err)
			}
			return nil
		}
		out := make([]editors.Diagnostic, 0, len(collected))
		for _, d := range collected {
			out = append(out, translateAnalysisDiagnostic(root, fset, a.Name, d))
		}
		return out
	}
}

// runAnalyzerRecursive populates results with every transitive
// dependency of a, including a itself. report receives any diagnostics
// the analyzer emits (used to discard intermediate-pass diagnostics).
// Idempotent: a previously-run analyzer's result is reused.
func runAnalyzerRecursive(
	ctx context.Context,
	a *analysis.Analyzer,
	fset *token.FileSet,
	f *ast.File,
	pkg *types.Package,
	info *types.Info,
	results map[*analysis.Analyzer]interface{},
	report func(analysis.Diagnostic),
) error {
	if _, done := results[a]; done {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	for _, req := range a.Requires {
		if err := runAnalyzerRecursive(ctx, req, fset, f, pkg, info, results, report); err != nil {
			return err
		}
	}
	pass := &analysis.Pass{
		Analyzer:  a,
		Fset:      fset,
		Files:     []*ast.File{f},
		Pkg:       pkg,
		TypesInfo: info,
		Report:    report,
		ResultOf:  results,
	}
	res, err := a.Run(pass)
	if err != nil {
		return err
	}
	results[a] = res
	return nil
}

func translateAnalysisDiagnostic(root editors.Node, fset *token.FileSet, source string, d analysis.Diagnostic) editors.Diagnostic {
	startOff := fset.Position(d.Pos).Offset
	endOff := startOff
	if d.End.IsValid() {
		endOff = fset.Position(d.End).Offset
	}
	start := goPositionFromOffset(root, startOff)
	end := goPositionFromOffset(root, endOff)
	severity := editors.SeverityWarning
	switch d.Category {
	case "error":
		severity = editors.SeverityError
	case "info":
		severity = editors.SeverityInfo
	case "hint":
		severity = editors.SeverityHint
	}
	out := editors.Diagnostic{
		Range:    editors.Range{Anchor: start, Focus: end},
		Severity: severity,
		Message:  d.Message,
		Source:   source,
	}
	for _, sf := range d.SuggestedFixes {
		// Capture each TextEdit set so the closure binds its own data.
		edits := append([]analysis.TextEdit(nil), sf.TextEdits...)
		// Sort descending by Pos so right-to-left application doesn't
		// shift offsets — same trick gopls uses internally.
		sort.Slice(edits, func(i, j int) bool { return edits[i].Pos > edits[j].Pos })
		label := sf.Message
		if label == "" {
			label = fmt.Sprintf("apply %s fix", source)
		}
		out.Fixes = append(out.Fixes, editors.Fix{
			Label: label,
			Apply: func(e *editors.Editor) {
				for _, ed := range edits {
					sp := goPositionFromOffset(e.Doc, fset.Position(ed.Pos).Offset)
					ep := goPositionFromOffset(e.Doc, fset.Position(ed.End).Offset)
					if sp.NodeID == ep.NodeID && sp.Offset != ep.Offset {
						e.DeleteRange(editors.Range{Anchor: sp, Focus: ep})
					}
					if len(ed.NewText) > 0 {
						e.InsertText(sp, string(ed.NewText))
					}
				}
				e.ValidateNow()
			},
		})
	}
	return out
}
