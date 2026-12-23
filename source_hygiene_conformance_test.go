package glimmer_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestGofmtClean requires every tracked Go file, tests and generated output
// included, to equal go/format.Source of itself.
func TestGofmtClean(t *testing.T) {
	files := trackedGoFiles(t)
	if len(files) == 0 {
		t.Fatal("loaded no Go files from the repository tree")
	}
	if bad := gofmtOffenders(files); len(bad) > 0 {
		t.Errorf("%d Go files are not formatted with gofmt:\n  %s\nrun: gofmt -w %s", len(bad), strings.Join(bad, "\n  "), strings.Join(bad, " "))
	}
}

// gofmtOffenders returns the files whose source does not equal gofmt's output.
func gofmtOffenders(files []trackedGoFile) []string {
	var bad []string
	for _, f := range files {
		formatted, err := format.Source(f.Src)
		if err != nil {
			bad = append(bad, fmt.Sprintf("%s (format error: %v)", f.Path, err))
			continue
		}
		if !bytes.Equal(formatted, f.Src) {
			bad = append(bad, f.Path)
		}
	}
	return bad
}

// TestNoMakeConstructors requires exported top-level constructors to be New*:
// Make* is reserved for uncommitted review mutants.
func TestNoMakeConstructors(t *testing.T) {
	files := trackedGoFiles(t)
	if len(files) == 0 {
		t.Fatal("loaded no Go files from the repository tree")
	}
	if bad := makeConstructorOffenders(files); len(bad) > 0 {
		t.Errorf("%d exported Make* constructors found; name constructors New* (Make* is reserved for review mutants):\n  %s", len(bad), strings.Join(bad, "\n  "))
	}
}

// isReviewMutantPath reports whether p is a review mutant under inputs/
// (inputs/<widget>_mut_<op>.go or inputs/<widget>_mut.go).
func isReviewMutantPath(p string) bool {
	if !strings.HasPrefix(p, "inputs/") || !strings.HasSuffix(p, ".go") {
		return false
	}
	stem := strings.TrimSuffix(path.Base(p), ".go")
	return strings.HasSuffix(stem, "_mut") || strings.Contains(stem, "_mut_")
}

// makeConstructorOffenders returns exported top-level Make* functions in
// non-test files outside the review-mutant location.
func makeConstructorOffenders(files []trackedGoFile) []string {
	var bad []string
	for _, f := range files {
		if f.IsTest || isReviewMutantPath(f.Path) {
			continue
		}
		for _, decl := range f.AST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil {
				continue
			}
			name := fn.Name.Name
			if len(name) > 4 && strings.HasPrefix(name, "Make") && name[4] >= 'A' && name[4] <= 'Z' {
				line := f.Fset.Position(fn.Pos()).Line
				bad = append(bad, fmt.Sprintf("%s:%d: func %s", f.Path, line, name))
			}
		}
	}
	return bad
}

// TestNoMakeConstructorsFixtures feeds makeConstructorOffenders in-memory
// sources: clean constructors, tests, methods and review mutants pass; an
// exported top-level Make* function is reported.
func TestNoMakeConstructorsFixtures(t *testing.T) {
	files := []trackedGoFile{
		fixtureGoFile(t, "widgets/clean.go", `package widgets

type Widget struct{}

func NewWidget() *Widget { return &Widget{} }
func makeWidget() *Widget { return nil }
func Makewidget() *Widget { return nil }
func Make() {}
func (w *Widget) MakeClone() *Widget { return nil }
`),
		fixtureGoFile(t, "widgets/clean_test.go", `package widgets

func MakeTestHelper() {}
`),
		fixtureGoFile(t, "inputs/button_mut_bad.go", `package inputs

func MakeButtonMutBad() {}
`),
		fixtureGoFile(t, "widgets/bad.go", `package widgets

func MakeBad() {}
func MakeAlsoBad() {}
`),
	}
	got := makeConstructorOffenders(files)
	want := []string{
		"widgets/bad.go:3: func MakeBad",
		"widgets/bad.go:4: func MakeAlsoBad",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("reported %v, want %v", got, want)
	}
}

// reflectAllowEntry records why a package directory may import reflect.
// RequireImport makes the entry exact: a required entry whose directory no
// longer imports reflect fails until removed. Vendored snapshots are allowed
// to stay listed because a vendor refresh can add or drop the import.
type reflectAllowEntry struct {
	Reason        string
	RequireImport bool
}

// reflectAllowlist names the non-test package directories that may import
// reflect, with the reason.
var reflectAllowlist = map[string]reflectAllowEntry{
	"cmd/genfieldcodec": {
		Reason:        "build-time generator that writes reflection-free field codecs; it introspects struct types at generation time",
		RequireImport: true,
	},
	"icons/svg/internal/oksvg": {
		Reason: "vendored upstream SVG reader; vendored third-party code is outside the framework discipline",
	},
}

// TestNoReflectInFramework forbids non-test framework files from importing
// reflect, except the exact allow-list.
func TestNoReflectInFramework(t *testing.T) {
	files := trackedGoFiles(t)
	if len(files) == 0 {
		t.Fatal("loaded no Go files from the repository tree")
	}
	if bad := reflectOffenders(files, reflectAllowlist); len(bad) > 0 {
		t.Errorf("framework non-test files must not import reflect:\n  %s", strings.Join(bad, "\n  "))
	}
}

// reflectOffenders returns non-test files outside the allow-list that import
// reflect, plus stale allow-list entries that no longer do.
func reflectOffenders(files []trackedGoFile, allowlist map[string]reflectAllowEntry) []string {
	used := map[string]bool{}
	var bad []string
	for _, f := range files {
		if f.IsTest {
			continue
		}
		dir := path.Dir(f.Path)
		for _, imp := range f.AST.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil || p != "reflect" {
				continue
			}
			if _, ok := allowlist[dir]; ok {
				used[dir] = true
				continue
			}
			line := f.Fset.Position(imp.Pos()).Line
			bad = append(bad, fmt.Sprintf("%s:%d imports reflect", f.Path, line))
		}
	}
	var stale []string
	for dir, entry := range allowlist {
		if entry.RequireImport && !used[dir] {
			stale = append(stale, dir)
		}
	}
	sort.Strings(stale)
	for _, dir := range stale {
		bad = append(bad, fmt.Sprintf("stale reflect allowlist entry %q (%s): it no longer imports reflect, remove it", dir, allowlist[dir].Reason))
	}
	return bad
}

// TestNoReflectInFrameworkFixtures feeds reflectOffenders in-memory sources:
// an import in a framework file is reported, while test files, allow-listed
// generators, string mentions and a used allow-list entry pass. A stale
// allow-list entry is reported.
func TestNoReflectInFrameworkFixtures(t *testing.T) {
	allow := map[string]reflectAllowEntry{"cmd/gen": {Reason: "fixture generator", RequireImport: true}}
	clean := []trackedGoFile{
		fixtureGoFile(t, "widgets/clean.go", "package widgets\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n"),
		fixtureGoFile(t, "widgets/string_only.go", "package widgets\n\nvar kind = \"reflect\"\n"),
		fixtureGoFile(t, "widgets/clean_test.go", "package widgets\n\nimport \"reflect\"\n\nvar _ = reflect.TypeOf\n"),
		fixtureGoFile(t, "cmd/gen/main.go", "package main\n\nimport \"reflect\"\n\nvar _ = reflect.TypeOf\n"),
	}
	if bad := reflectOffenders(clean, allow); len(bad) != 0 {
		t.Fatalf("clean fixtures reported: %v", bad)
	}

	bad := []trackedGoFile{
		fixtureGoFile(t, "weights/bad.go", "package weights\n\nimport \"reflect\"\n\nvar _ = reflect.TypeOf\n"),
		fixtureGoFile(t, "cmd/gen/main.go", "package main\n\nimport \"reflect\"\n\nvar _ = reflect.TypeOf\n"),
	}
	got := reflectOffenders(bad, allow)
	if len(got) != 1 || !strings.Contains(got[0], "weights/bad.go:3 imports reflect") {
		t.Fatalf("bad fixture reported %v, want weights/bad.go:3 imports reflect", got)
	}

	stale := []trackedGoFile{
		fixtureGoFile(t, "cmd/gen/main.go", "package main\n"),
	}
	got = reflectOffenders(stale, allow)
	if len(got) != 1 || !strings.Contains(got[0], "stale reflect allowlist entry \"cmd/gen\"") {
		t.Fatalf("stale allow-list fixture reported %v, want stale cmd/gen", got)
	}
}

// fixtureGoFile parses an in-memory fixture source as a trackedGoFile.
func fixtureGoFile(t *testing.T, path, src string) trackedGoFile {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse fixture %s: %v", path, err)
	}
	return trackedGoFile{
		Path:   path,
		Src:    []byte(src),
		AST:    f,
		Fset:   fset,
		IsTest: strings.HasSuffix(path, "_test.go"),
	}
}

// TestGofmtCleanFixtures feeds gofmtOffenders clean, dirty and generated
// in-memory sources.
func TestGofmtCleanFixtures(t *testing.T) {
	clean := []trackedGoFile{
		fixtureGoFile(t, "p/clean.go", "package p\n\nfunc f() {}\n"),
		fixtureGoFile(t, "p/clean_test.go", "package p\n\nfunc g() {}\n"),
		fixtureGoFile(t, "p/generated_clean.go", "// Code generated by cmd/x; DO NOT EDIT.\n\npackage p\n\nfunc h() {}\n"),
	}
	if bad := gofmtOffenders(clean); len(bad) != 0 {
		t.Fatalf("clean fixtures reported: %v", bad)
	}
	dirty := []trackedGoFile{
		fixtureGoFile(t, "p/dirty.go", "package p\nfunc f() {}\n"),
		fixtureGoFile(t, "p/generated_dirty.go", "// Code generated by cmd/x; DO NOT EDIT.\n\npackage p\nfunc g() {}\n"),
	}
	got := gofmtOffenders(dirty)
	want := []string{"p/dirty.go", "p/generated_dirty.go"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("dirty fixtures reported %v, want %v", got, want)
	}
}
