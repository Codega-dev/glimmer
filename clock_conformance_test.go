package glimmer_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// clockPackages are the ten widget packages the clock gate scans. It keeps
// its original surface and does not widen with the composition gate's list.
var clockPackages = []string{
	"charts",
	"datetime",
	"dialogs",
	"dock",
	"editors",
	"files",
	"graphs",
	"inputs",
	"menus",
	"uml",
}

// TestWidgetCodeReadsTheClock enforces the clock rule: widget code reads
// glimmer's one wall-clock seam, clock.Now, never the time package's clock
// directly. It walks every non-test .go file under the ten clockPackages
// directories recursively (skipping testdata) and fails
// one line per finding. A finding is any selector expression X.Now, X.Since
// or X.Until (called or not: f := time.Now counts) where X is the file's
// local name for the "time" import, resolved through a rename the way the
// GPU texture gate resolves its ebiten import. dispatch, dnd and data are
// out of scope (input event stamps and cache ages, not widget code), so
// they are not walked. The scan has no backlog and no ignore directive:
// after the migration there is nothing to grandfather, and
// wallClockReads is unit-tested on in-memory sources by
// TestWallClockReadsFlags.
func TestWidgetCodeReadsTheClock(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	var hits []string
	for _, pkgRel := range clockPackages {
		pkgDir := filepath.Join(repoRoot, filepath.FromSlash(pkgRel))
		fset := token.NewFileSet()
		err := filepath.WalkDir(pkgDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != pkgDir && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
					return filepath.SkipDir
				}
				return nil
			}
			name := d.Name()
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(repoRoot, path)
			if err != nil {
				rel = path
			}
			for _, h := range wallClockReads(fset, f) {
				hits = append(hits, rel+":"+h)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", pkgRel, err)
		}
	}
	sort.Strings(hits)
	for _, h := range hits {
		t.Errorf("%s", h)
	}
}

// wallClockReads returns one finding per wall-clock read in f: a selector
// X.Now, X.Since or X.Until where X is f's local name for the "time"
// import. Findings are "<file>:<line>: wall-clock read time.<Name>; read
// clock.Now() (github.com/ricochet2200/glimmer/clock)" using the position
// recorded in fset.
func wallClockReads(fset *token.FileSet, f *ast.File) []string {
	local := timeLocalName(f)
	if local == "" {
		return nil
	}
	var out []string
	ast.Inspect(f, func(x ast.Node) bool {
		sel, ok := x.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != local {
			return true
		}
		switch sel.Sel.Name {
		case "Now", "Since", "Until":
			pos := fset.Position(sel.Pos())
			out = append(out, fmt.Sprintf("%d: wall-clock read time.%s; read clock.Now() (github.com/ricochet2200/glimmer/clock)", pos.Line, sel.Sel.Name))
		}
		return true
	})
	return out
}

// timeLocalName resolves f's own import of "time" to its local package
// name: the explicit rename if present, else "time". It returns "" when f
// does not import time at all, so the rule keys on the file's own import
// and never on the literal identifier.
func timeLocalName(f *ast.File) string {
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != "time" {
			continue
		}
		if imp.Name != nil {
			if imp.Name.Name == "_" || imp.Name.Name == "." {
				return ""
			}
			return imp.Name.Name
		}
		return "time"
	}
	return ""
}

// TestWallClockReadsFlags is the in-memory unit test for wallClockReads:
// every flagged and not-flagged case of the clock rule.
func TestWallClockReadsFlags(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"now call", "package p\n\nimport \"time\"\n\nfunc f() { _ = time.Now() }\n", 1},
		{"now func value", "package p\n\nimport \"time\"\n\nfunc f() { g := time.Now; _ = g }\n", 1},
		{"since", "package p\n\nimport \"time\"\n\nfunc f(t time.Time) { _ = time.Since(t) }\n", 1},
		{"until", "package p\n\nimport \"time\"\n\nfunc f(t time.Time) { _ = time.Until(t) }\n", 1},
		{"renamed import", "package p\n\nimport stdtime \"time\"\n\nfunc f() { _ = stdtime.Now() }\n", 1},
		{"clock now", "package p\n\nimport \"github.com/ricochet2200/glimmer/clock\"\n\nfunc f() { _ = clock.Now() }\n", 0},
		{"time date", "package p\n\nimport \"time\"\n\nfunc f() { _ = time.Date(2026, 5, 28, 12, 0, 0, 0, time.UTC) }\n", 0},
		{"time duration", "package p\n\nimport \"time\"\n\nfunc f() { _ = time.Duration(5) }\n", 0},
		{"struct field", "package p\n\nimport \"time\"\n\ntype s struct{ Now int }\n\nfunc f(x s) int { _ = time.UTC; return x.Now }\n", 0},
		{"no time import", "package p\n\nfunc f() { _ = time.Now() }\n", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "x.go", tc.src, 0)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			hits := wallClockReads(fset, f)
			if len(hits) != tc.want {
				t.Fatalf("wallClockReads = %v, want %d hits", hits, tc.want)
			}
		})
	}
}
