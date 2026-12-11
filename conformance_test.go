// Package glimmer_test runs the doc-shape conformance gate. It enforces the
// convention defined in CLAUDE.md across every package under glimmer/.
//
// What it checks (for every package conformancePackages finds):
//
//   - Every package has a doc.go whose package comment contains
//     "**invariant:**" (or the literal "**invariant:** none — see individual
//     exported symbols." phrase).
//   - Every exported interface type has at least one "**invariant:**" line
//     in its doc comment. Exported structs with unexported fields (i.e.
//     stateful types) need a "**invariant:**" line on the type itself OR
//     a package-level invariant in doc.go covering it.
//
// Functions, methods, and constructors are NOT checked — the convention
// applies only to packages and stateful types. Newly added stateful types
// MUST conform; the gate fails CI when an entry is added without an invariant.
//
// This is a textual scan, not a full go/analysis pass. Failures emit
// "<file>:<line>: type <name>: <reason>" so a developer can jump straight
// to the offending declaration.
//
// The widget-convention gates (raw colors, state-layer opacities, magic
// geometry, hand-drawing, catalog drift, …) live downstream in garnish's
// example.com/garnish/conformance package: glimmer must never import a
// consumer, so the shared checks are hosted where they can scan glimmer AND
// garnish source and run in garnish CI. This file keeps only glimmer's
// structural doc/invariant self-gate.
//
// Coverage is the directory walk; conformanceSkip names the exceptions. To run only the
// fast suite, use `go test -short ./...` — this test self-skips under -short.
package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// conformanceSkip lists the top-level directories the gate does not walk:
// "cmd" holds main programs (no invariant convention), "docs" and "web" hold
// no Go packages, "tests" is test-only (no non-test Go files to document),
// "testdata" holds fixtures, not packages, and ".github" holds CI config.
// Hidden directories are skipped in the walk itself.
var conformanceSkip = map[string]bool{
	"cmd":      true,
	"docs":     true,
	"web":      true,
	"tests":    true,
	"testdata": true,
	".github":  true,
}

// conformanceSkipPaths lists directories, by slash path from the repo root,
// that hold a byte-for-byte copy of third-party code: adding invariant lines
// to upstream's types would break the copy's promise to stay diffable with
// upstream. The copy's own doc.go carries its invariant. Today:
// icons/svg/internal/oksvg (Plan 730, upstream github.com/srwiley/oksvg).
var conformanceSkipPaths = map[string]bool{
	"icons/svg/internal/oksvg": true,
}

// conformancePackages returns every directory at the repository root (at any
// depth) holding non-test Go files, minus conformanceSkip, as slash paths
// relative to the repo root. The gate covers the whole tree, so a new package
// is under the invariant convention from its first commit.
func conformancePackages(t *testing.T, repoRoot string) []string {
	t.Helper()
	var pkgs []string
	root := repoRoot
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path != root && (conformanceSkip[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if rel, err := filepath.Rel(repoRoot, path); err == nil && conformanceSkipPaths[filepath.ToSlash(rel)] {
			return filepath.SkipDir
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, e := range entries {
			n := e.Name()
			if !e.IsDir() && strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, "_test.go") {
				rel, err := filepath.Rel(repoRoot, path)
				if err != nil {
					return err
				}
				pkgs = append(pkgs, filepath.ToSlash(rel))
				break
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	if len(pkgs) == 0 {
		t.Fatalf("no packages found under %s", root)
	}
	return pkgs
}

const keywordInvariant = "**invariant:**"

func TestDocConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	for _, pkgRel := range conformancePackages(t, repoRoot) {
		pkgRel := pkgRel
		t.Run(pkgRel, func(t *testing.T) {
			pkgDir := filepath.Join(repoRoot, filepath.FromSlash(pkgRel))
			checkPackage(t, pkgRel, pkgDir)
		})
	}
}

func checkPackage(t *testing.T, pkgRel, pkgDir string) {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, pkgDir, func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", pkgDir, err)
	}
	if len(pkgs) == 0 {
		t.Fatalf("no Go packages found at %s", pkgDir)
	}

	for name, pkg := range pkgs {
		if strings.HasSuffix(name, "_test") {
			continue
		}
		checkPackageInvariant(t, pkg, pkgDir)
		paths := make([]string, 0, len(pkg.Files))
		for p := range pkg.Files {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		for _, path := range paths {
			file := pkg.Files[path]
			checkFile(t, fset, pkgRel, file)
		}
	}
}

func checkPackageInvariant(t *testing.T, pkg *ast.Package, pkgDir string) {
	t.Helper()
	docPath := filepath.Join(pkgDir, "doc.go")
	docFile, ok := pkg.Files[docPath]
	if !ok {
		t.Errorf("%s: missing doc.go (every package under conformance needs a package-level doc file)", pkgDir)
		return
	}
	doc := commentText(docFile.Doc)
	if !strings.Contains(doc, keywordInvariant) {
		t.Errorf("%s: doc.go package comment must contain %q (use \"**invariant:** none — see individual exported symbols.\" if there is no package-wide invariant)",
			docPath, keywordInvariant)
	}
}

func checkFile(t *testing.T, fset *token.FileSet, pkgRel string, file *ast.File) {
	t.Helper()
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		checkGenDecl(t, fset, pkgRel, gd)
	}
}

func checkGenDecl(t *testing.T, fset *token.FileSet, pkgRel string, gd *ast.GenDecl) {
	t.Helper()
	for _, spec := range gd.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok || !ts.Name.IsExported() {
			continue
		}
		if !typeNeedsInvariant(ts) {
			continue
		}
		doc := commentText(ts.Doc)
		if doc == "" && len(gd.Specs) == 1 {
			doc = commentText(gd.Doc)
		}
		if !strings.Contains(doc, keywordInvariant) {
			pos := fset.Position(ts.Pos())
			t.Errorf("%s:%d: type %s: needs %s line in doc comment",
				pos.Filename, pos.Line, ts.Name.Name, keywordInvariant)
		}
	}
}

// typeNeedsInvariant reports whether an exported type requires an invariant
// line. Interfaces always do (they define behavior). Structs with any
// unexported field (or embedded type) are stateful and need one. Pure-data
// structs whose fields are all exported scalars/slices do not.
func typeNeedsInvariant(ts *ast.TypeSpec) bool {
	switch t := ts.Type.(type) {
	case *ast.InterfaceType:
		return true
	case *ast.StructType:
		if t.Fields == nil {
			return false
		}
		for _, f := range t.Fields.List {
			for _, name := range f.Names {
				if !name.IsExported() {
					return true
				}
			}
			if len(f.Names) == 0 {
				return true
			}
		}
		return false
	}
	return false
}

func commentText(cg *ast.CommentGroup) string {
	if cg == nil {
		return ""
	}
	return cg.Text()
}
