package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"unicode"
)

// TestPackageInvariantsDeclared requires every non-main package to have a
// doc.go whose package comment carries an **invariant:** statement that is not
// just "none" (case-insensitive, with or without punctuation). A package that
// states real invariants and also has a "none" line for part of its surface
// (inputs) passes. Pre-existing debt sits in packageInvariantBacklog, an exact
// shrink-only mapping: an unlisted finding and a stale entry both fail.
func TestPackageInvariantsDeclared(t *testing.T) {
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	pkgs := conformancePackages(t, repoRoot)
	if len(pkgs) == 0 {
		t.Fatal("found no packages to check")
	}
	found := map[string]string{}
	for _, pkgRel := range pkgs {
		pkgDir := filepath.Join(repoRoot, filepath.FromSlash(pkgRel))
		problem, err := packageInvariantDirProblem(pkgDir)
		if err != nil {
			t.Fatalf("parse %s: %v", pkgDir, err)
		}
		if problem != "" {
			found[pkgRel] = problem
		}
	}
	unlisted, stale := comparePackageInvariantBacklog(packageInvariantBacklog, found)
	for _, p := range unlisted {
		t.Errorf("%s: %s; state a real package-wide **invariant:** in doc.go or list it in packageInvariantBacklog with a reason", p, found[p])
	}
	for _, p := range stale {
		t.Errorf("stale packageInvariantBacklog entry %q (%s): remove it", p, packageInvariantBacklog[p])
	}
}

// packageInvariantBacklog lists the packages that fail the invariant rule
// today, keyed by repo-relative slash path. It only shrinks: a package that
// gains a real invariant must be removed from the map, never added.
var packageInvariantBacklog = map[string]string{
	"clipboard": "doc.go states only **invariant:** none — add a package-wide invariant",
	"command":   "doc.go states only **invariant:** none — add a package-wide invariant",
	"dialogs":   "doc.go states only **invariant:** none — add a package-wide invariant",
	"dnd":       "doc.go states only **invariant:** none — add a package-wide invariant",
	"files":     "doc.go states only **invariant:** none — add a package-wide invariant",
	"menus":     "doc.go states only **invariant:** none — add a package-wide invariant",
	"overlay":   "doc.go states only **invariant:** none — add a package-wide invariant",
	"popup":     "doc.go states only **invariant:** none — add a package-wide invariant",
	"resize":    "doc.go states only **invariant:** none — add a package-wide invariant",
	"selection": "doc.go states only **invariant:** none — add a package-wide invariant",
	"testutil":  "doc.go states only **invariant:** none — add a package-wide invariant",
}

// comparePackageInvariantBacklog diffs the backlog against the findings:
// unlisted findings are new debt, stale entries are packages that now pass or
// vanished. Both are sorted; pure so the gate and its fixture test share it.
func comparePackageInvariantBacklog(backlog, found map[string]string) (unlisted, stale []string) {
	for p := range found {
		if _, ok := backlog[p]; !ok {
			unlisted = append(unlisted, p)
		}
	}
	for p := range backlog {
		if _, ok := found[p]; !ok {
			stale = append(stale, p)
		}
	}
	sort.Strings(unlisted)
	sort.Strings(stale)
	return unlisted, stale
}

// packageInvariantDirProblem parses the non-test Go files of pkgDir and
// returns the invariant-rule problem of its non-main package(s), or "".
func packageInvariantDirProblem(pkgDir string) (string, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, pkgDir, func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, parser.ParseComments)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(pkgs))
	for name := range pkgs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if strings.HasSuffix(name, "_test") {
			continue
		}
		pkg := pkgs[name]
		files := map[string]*ast.File{}
		for path, f := range pkg.Files {
			files[filepath.Base(path)] = f
		}
		if problem := packageInvariantProblem(name, files); problem != "" {
			return problem, nil
		}
	}
	return "", nil
}

// packageInvariantProblem applies the invariant rule to one parsed package,
// keyed by base file name. Main packages are exempt; every other package needs
// a doc.go whose package comment has an **invariant:** statement other than
// "none".
func packageInvariantProblem(pkgName string, files map[string]*ast.File) string {
	if pkgName == "main" {
		return ""
	}
	doc, ok := files["doc.go"]
	if !ok {
		return "missing doc.go (every package needs a doc.go whose package comment carries an **invariant:**)"
	}
	if hasRealInvariant(commentText(doc.Doc)) {
		return ""
	}
	return `doc.go package comment has no **invariant:** statement other than "none"`
}

// hasRealInvariant reports whether doc contains an **invariant:** statement
// whose first word is not "none" (case-insensitive, punctuation ignored).
func hasRealInvariant(doc string) bool {
	parts := strings.Split(doc, keywordInvariant)
	for _, part := range parts[1:] {
		part = strings.TrimSpace(part)
		part = strings.TrimLeftFunc(part, unicode.IsPunct)
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		word := strings.TrimFunc(fields[0], func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		if word != "" && !strings.EqualFold(word, "none") {
			return true
		}
	}
	return false
}

// TestPackageInvariantsFixtures feeds the invariant check in-memory sources:
// a real invariant passes, "none" in any case or punctuation fails, a package
// with real invariants plus a none line passes, missing doc.go fails, main is
// exempt, and the backlog comparison reports unlisted and stale entries.
func TestPackageInvariantsFixtures(t *testing.T) {
	check := func(pkgName string, srcs map[string]string) string {
		t.Helper()
		fset := token.NewFileSet()
		files := map[string]*ast.File{}
		for name, src := range srcs {
			f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
			if err != nil {
				t.Fatalf("parse fixture %s: %v", name, err)
			}
			files[name] = f
		}
		return packageInvariantProblem(pkgName, files)
	}
	pass := map[string]string{
		"doc.go":    "// Package widgets does things.\n//\n// **invariant:** a widget never mutates its source.\npackage widgets\n",
		"widget.go": "package widgets\n",
	}
	if got := check("widgets", pass); got != "" {
		t.Errorf("real invariant reported %q, want pass", got)
	}
	for _, bad := range []string{
		"// Package widgets has no promise.\n//\n// **invariant:** none — see individual exported symbols.\npackage widgets\n",
		"// Package widgets has no promise.\n//\n// **invariant:** NONE.\npackage widgets\n",
	} {
		if got := check("widgets", map[string]string{"doc.go": bad}); got == "" {
			t.Errorf("none invariant %q passed, want a finding", bad)
		}
	}
	mixed := map[string]string{
		"doc.go": "// Package widgets.\n//\n// **invariant:** none for the surface.\n// **invariant:** state stays valid.\npackage widgets\n",
	}
	if got := check("widgets", mixed); got != "" {
		t.Errorf("mixed none and real invariant reported %q, want pass", got)
	}
	if got := check("widgets", map[string]string{"widget.go": "package widgets\n"}); got == "" {
		t.Error("missing doc.go passed, want a finding")
	}
	if got := check("main", map[string]string{"main.go": "package main\n"}); got != "" {
		t.Errorf("main package reported %q, want pass", got)
	}
	notPackageDoc := map[string]string{
		"doc.go": "package widgets\n\n// **invariant:** real but not the package comment.\ntype T struct{}\n",
	}
	if got := check("widgets", notPackageDoc); got == "" {
		t.Error("invariant outside the package comment passed, want a finding")
	}

	unlisted, stale := comparePackageInvariantBacklog(
		map[string]string{"listed": "only none"},
		map[string]string{"listed": "only none", "new": "missing doc.go"},
	)
	if strings.Join(unlisted, ",") != "new" || len(stale) != 0 {
		t.Errorf("backlog compare unlisted=%v stale=%v, want [new] []", unlisted, stale)
	}
	unlisted, stale = comparePackageInvariantBacklog(
		map[string]string{"removed": "only none"},
		map[string]string{},
	)
	if len(unlisted) != 0 || strings.Join(stale, ",") != "removed" {
		t.Errorf("backlog compare unlisted=%v stale=%v, want [] [removed]", unlisted, stale)
	}
}
