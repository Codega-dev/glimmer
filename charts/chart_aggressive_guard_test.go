package charts

// Guards over the stress sweep in chart_aggressive_test.go: the sweep must
// stay parallel (it is the bulk of the package's test time) and its size
// list must keep the shape the short-mode trim relies on.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// leadsWithParallel reports whether body's first statement is t.Parallel().
func leadsWithParallel(body *ast.BlockStmt) bool {
	if body == nil || len(body.List) == 0 {
		return false
	}
	es, ok := body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := es.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Parallel" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "t"
}

// isTestingTParam reports whether the function type takes (t *testing.T).
func isTestingTParam(ft *ast.FuncType) bool {
	if ft == nil || ft.Params == nil || len(ft.Params.List) != 1 {
		return false
	}
	star, ok := ft.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "T" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "testing"
}

// TestStressSweepRunsParallel fails when a TestStress* function, or a t.Run
// literal inside one, does not open with t.Parallel().
func TestStressSweepRunsParallel(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "chart_aggressive_test.go", nil, 0)
	if err != nil {
		t.Fatalf("parse chart_aggressive_test.go: %v", err)
	}
	found := 0
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || len(fn.Name.Name) < 10 || fn.Name.Name[:10] != "TestStress" {
			continue
		}
		if !isTestingTParam(fn.Type) {
			continue
		}
		found++
		if !leadsWithParallel(fn.Body) {
			t.Errorf("%s (line %d) does not start with t.Parallel()", fn.Name.Name, fset.Position(fn.Pos()).Line)
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Run" || len(call.Args) != 2 {
				return true
			}
			lit, ok := call.Args[1].(*ast.FuncLit)
			if !ok || !isTestingTParam(lit.Type) {
				return true
			}
			if !leadsWithParallel(lit.Body) {
				t.Errorf("%s: t.Run literal at line %d does not start with t.Parallel()",
					fn.Name.Name, fset.Position(lit.Pos()).Line)
			}
			return true
		})
	}
	if found == 0 {
		t.Fatal("no TestStress* function found in chart_aggressive_test.go")
	}
}

// TestCrowdedSizesDropOnlyTheOversizeRepeat pins the short-mode trim: it
// drops {1200, 800} and nothing else, and full mode drops nothing.
func TestCrowdedSizesDropOnlyTheOversizeRepeat(t *testing.T) {
	want := [][2]int{{500, 300}, {160, 96}, {40, 30}, {1, 1}, {2000, 60}, {60, 2000}, {1200, 800}}
	if len(stressSizes) != len(want) {
		t.Fatalf("stressSizes has %d sizes, want %d", len(stressSizes), len(want))
	}
	for i := range want {
		if stressSizes[i] != want[i] {
			t.Fatalf("stressSizes[%d] = %v, want %v", i, stressSizes[i], want[i])
		}
	}
	full := crowdedSizes(false)
	if len(full) != len(stressSizes) {
		t.Fatalf("crowdedSizes(false) has %d sizes, want %d", len(full), len(stressSizes))
	}
	for i := range full {
		if full[i] != stressSizes[i] {
			t.Fatalf("crowdedSizes(false)[%d] = %v, want %v", i, full[i], stressSizes[i])
		}
	}
	short := crowdedSizes(true)
	var wantShort [][2]int
	for _, wh := range stressSizes {
		if wh != [2]int{1200, 800} {
			wantShort = append(wantShort, wh)
		}
	}
	if len(short) != len(wantShort) {
		t.Fatalf("crowdedSizes(true) = %v, want %v", short, wantShort)
	}
	has500 := false
	for i := range short {
		if short[i] != wantShort[i] {
			t.Fatalf("crowdedSizes(true)[%d] = %v, want %v", i, short[i], wantShort[i])
		}
		if short[i] == [2]int{500, 300} {
			has500 = true
		}
	}
	if !has500 {
		t.Fatal("crowdedSizes(true) lost {500, 300}")
	}
}
