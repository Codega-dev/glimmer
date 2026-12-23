package glimmer_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/icons/material"
)

// iconFieldSites are the selector and composite-literal key names that take
// an icon name. Adding a widget field that takes an icon name means adding
// it here — a one-line change.
var iconFieldSites = []string{
	"IconName",
	"EndIconName",
	"StartIconName",
	"Icon",
	"EndIcon",
	"StartIcon",
	"LeadingIcon",
	"TrailingIcon",
}

// iconMethodSites are the method names that take an icon name as a
// string-literal argument. Adding a setter that takes an icon name means
// adding it here — a one-line change.
var iconMethodSites = []string{
	"SetIconName",
	"SetStartIcon",
	"SetEndIcon",
	"SetLeadingIcon",
	"SetTrailingIcon",
	"SetTabIcon",
	"SetTabIconByName",
	"SetStepIcon",
}

// TestIconNameConformance enforces the bundled-icon rule: every icon name
// named in shipped Go source must resolve in the bundled Material Symbols
// set. IconProvider.Get returns nil, never a placeholder, for an unknown
// name, and the Label and Button icon paths skip a nil image — so an unknown
// name draws nothing and nothing tells you. Reference-page builders lost
// icons this way without noticing, and the library never logs, so a runtime
// warning is not the idiom here; this build-time gate is.
//
// This gate checks the bundled set (material.Names()), not a custom
// provider: a host that registers its own glyphs under new names still sees
// those names flagged here, which is the point — glimmer's own sources must
// resolve with no host help.
//
// Two rules, both membership in the name set:
//
//   - Rule A, semantic constants: every package-level const whose name begins
//     with Icon and whose value is a string literal, in theme/.
//   - Rule B, literals at icon sites: a non-empty string literal that is (1)
//     the right-hand side of an assignment whose left side is a selector
//     named in iconFieldSites, (2) the value of a composite-literal key named
//     in iconFieldSites, or (3) a string-literal argument of a call to a
//     method named in iconMethodSites.
//
// Exemptions live in the shrink-only iconBacklog below, keyed path:name with
// a reason; a stale entry — one that no longer fires — fails the test, so
// the list cannot outlive the work. Never add; burn down.
func TestIconNameConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	names := map[string]bool{}
	for _, n := range material.Names() {
		names[n] = true
	}
	hits := iconNameHitsTracked(names, trackedGoFiles(t), iconSkipDirs)
	live := map[string]bool{}
	for _, h := range hits {
		key := iconKey(h)
		if _, ok := iconBacklog[key]; ok {
			live[key] = true
			continue
		}
		t.Errorf("%s:%d: icon %q (%s) is not in the bundled icon set; use an existing glyph (material.Names()) or add the glyph", h.path, h.line, h.name, h.site)
	}
	for entry, reason := range iconBacklog {
		if !live[entry] {
			t.Errorf("stale iconBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// iconSkipDirs are the slash-relative directories the icon scan does not
// walk: docs holds prose, testdata holds fixtures, and icons/ is the
// registry itself. Hidden directories are skipped in the walk itself.
var iconSkipDirs = []string{"docs", "testdata", "icons"}

var iconFieldSet = sliceSet(iconFieldSites)
var iconMethodSet = sliceSet(iconMethodSites)

func sliceSet(ss []string) map[string]bool {
	out := make(map[string]bool, len(ss))
	for _, s := range ss {
		out[s] = true
	}
	return out
}

// iconBacklog exempts the icon names that legitimately name no glyph in the
// bundled set. It is shrink-only: burn entries down by authoring the glyph
// or picking an existing one, never add. An entry that stops firing fails
// the test (see above), so the list cannot outlive the work.
var iconBacklog = map[string]string{}

// TestIconNameScanFlagsUnknownNames unit-tests the scan itself against a
// temp directory only: an IconName assignment, a composite-literal Icon key
// and a SetStartIcon call with unknown names are flagged (with the right
// line, name and site), while a SetStartIcon call with a constant reference
// and an IconName assignment holding a known name are clean; a second case
// proves a skipped directory is not scanned at all.
func TestIconNameScanFlagsUnknownNames(t *testing.T) {
	dir := t.TempDir()
	const fixture = `package tmp

type FakeButton struct{}

func (b *FakeButton) SetStartIcon(name string) {}

func wire(b *FakeButton) {
	b.IconName = "no_such_icon_xyz"
	x := Foo{Icon: "also_missing"}
	_ = x
	b.SetStartIcon("missing_three")
	b.SetStartIcon(theme.IconAdd)
	b.IconName = "add"
}
`
	if err := os.WriteFile(filepath.Join(dir, "fixture.go"), []byte(fixture), 0o644); err != nil {
		t.Fatalf("write fixture.go: %v", err)
	}
	names := map[string]bool{}
	for _, n := range material.Names() {
		names[n] = true
	}
	hits, err := iconNameHits(names, dir, nil)
	if err != nil {
		t.Fatalf("scan icon hits: %v", err)
	}
	want := []iconHit{
		{path: "fixture.go", line: 8, name: "no_such_icon_xyz", site: "IconName"},
		{path: "fixture.go", line: 9, name: "also_missing", site: "Icon"},
		{path: "fixture.go", line: 11, name: "missing_three", site: "SetStartIcon"},
	}
	if len(hits) != len(want) {
		t.Fatalf("got %d hits, want exactly %d: %v", len(hits), len(want), hits)
	}
	for i, w := range want {
		if hits[i] != w {
			t.Errorf("hit %d = %+v, want %+v", i, hits[i], w)
		}
	}

	skipped := t.TempDir()
	docsDir := filepath.Join(skipped, "docs")
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "doc.go"), []byte("package docs\n\nvar x = 1\n"), 0o644); err != nil {
		t.Fatalf("write docs/doc.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "icons.go"), []byte("package docs\n\nfunc f(b *B) { b.IconName = \"no_such_icon_xyz\" }\n"), 0o644); err != nil {
		t.Fatalf("write docs/icons.go: %v", err)
	}
	hits, err = iconNameHits(names, skipped, []string{"docs"})
	if err != nil {
		t.Fatalf("scan icon hits: %v", err)
	}
	if len(hits) != 0 {
		t.Errorf("skipped directory was scanned: %v", hits)
	}
}

// iconKey is the iconBacklog key for a hit: slash-relative path plus name.
func iconKey(h iconHit) string {
	return fmt.Sprintf("%s:%s", h.path, h.name)
}

// iconHit is one icon name in shipped Go source that the bundled icon set
// does not contain. path is slash-relative to the scan root, site is the
// field, key or method name that took the literal.
type iconHit struct {
	path string
	line int
	name string
	site string
}

// iconNameHits scans root for non-test .go files (including .glimmer.go)
// naming an icon the bundled set does not contain: every package-level const
// in theme/ whose name begins with Icon and whose value is a string literal
// (Rule A), and every non-empty string literal at an icon site — an
// IconName-style assignment, a composite-literal icon key, or a string
// argument to an icon setter (Rule B). Directories named in skipDirs
// (slash-relative, e.g. "docs") are not walked, and neither are hidden
// directories. Results sort by path, line, name.
func iconNameHits(names map[string]bool, root string, skipDirs []string) ([]iconHit, error) {
	skip := map[string]bool{}
	for _, d := range skipDirs {
		skip[filepath.ToSlash(d)] = true
	}
	var out []iconHit
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if relSlash != "." && (skip[relSlash] || skip[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		hits, err := iconFileHits(names, path, relSlash)
		if err != nil {
			return err
		}
		out = append(out, hits...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].path != out[j].path {
			return out[i].path < out[j].path
		}
		if out[i].line != out[j].line {
			return out[i].line < out[j].line
		}
		return out[i].name < out[j].name
	})
	return out, nil
}

// iconNameHitsTracked applies the icon-name scan to the shared tracked tree:
// every non-test file whose directory path or base name is not in skipDirs.
func iconNameHitsTracked(names map[string]bool, files []trackedGoFile, skipDirs []string) []iconHit {
	skip := map[string]bool{}
	for _, d := range skipDirs {
		skip[filepath.ToSlash(d)] = true
	}
	var out []iconHit
	for _, tf := range files {
		if tf.IsTest {
			continue
		}
		skipped := false
		for _, dir := range slashAncestors(tf.Path) {
			if skip[dir] || skip[trackedBaseDir(dir)] {
				skipped = true
				break
			}
		}
		if skipped {
			continue
		}
		out = append(out, iconFileHitsAST(names, tf.Fset, tf.AST, tf.Path)...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].path != out[j].path {
			return out[i].path < out[j].path
		}
		if out[i].line != out[j].line {
			return out[i].line < out[j].line
		}
		return out[i].name < out[j].name
	})
	return out
}

// iconFileHits parses one file and reports every icon name it holds that the
// bundled set does not contain.
func iconFileHits(names map[string]bool, path, relSlash string) ([]iconHit, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	return iconFileHitsAST(names, fset, f, relSlash), nil
}

// iconFileHitsAST reports every icon name f holds that the bundled set does
// not contain, with relSlash as its slash-relative path.
func iconFileHitsAST(names map[string]bool, fset *token.FileSet, f *ast.File, relSlash string) []iconHit {
	var out []iconHit
	add := func(line int, name, site string) {
		if !names[name] {
			out = append(out, iconHit{path: relSlash, line: line, name: name, site: site})
		}
	}
	if filepath.Dir(relSlash) == "theme" {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range vs.Names {
					if !strings.HasPrefix(name.Name, "Icon") {
						continue
					}
					var v ast.Expr
					switch {
					case len(vs.Values) == len(vs.Names):
						v = vs.Values[i]
					case len(vs.Values) == 1:
						v = vs.Values[0]
					default:
						continue
					}
					lit, ok := v.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					s, err := strconv.Unquote(lit.Value)
					if err != nil {
						continue
					}
					add(fset.Position(lit.Pos()).Line, s, name.Name)
				}
			}
		}
	}
	ast.Inspect(f, func(x ast.Node) bool {
		switch n := x.(type) {
		case *ast.AssignStmt:
			if len(n.Lhs) == len(n.Rhs) {
				for i := range n.Lhs {
					site, ok := iconFieldSite(n.Lhs[i])
					if !ok {
						continue
					}
					if s, ok := iconStringValue(n.Rhs[i]); ok {
						add(fset.Position(n.Rhs[i].Pos()).Line, s, site)
					}
				}
			} else {
				for _, lhs := range n.Lhs {
					site, ok := iconFieldSite(lhs)
					if !ok {
						continue
					}
					for _, rhs := range n.Rhs {
						if s, ok := iconStringValue(rhs); ok {
							add(fset.Position(rhs.Pos()).Line, s, site)
						}
					}
				}
			}
		case *ast.CompositeLit:
			for _, elt := range n.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				id, ok := kv.Key.(*ast.Ident)
				if !ok || !iconFieldSet[id.Name] {
					continue
				}
				if s, ok := iconStringValue(kv.Value); ok {
					add(fset.Position(kv.Value.Pos()).Line, s, id.Name)
				}
			}
		case *ast.CallExpr:
			sel, ok := n.Fun.(*ast.SelectorExpr)
			if !ok || !iconMethodSet[sel.Sel.Name] {
				return true
			}
			for _, arg := range n.Args {
				if s, ok := iconStringValue(arg); ok {
					add(fset.Position(arg.Pos()).Line, s, sel.Sel.Name)
				}
			}
		}
		return true
	})
	return out
}

// iconFieldSite reports whether e is a selector naming an icon field, and
// the field name for the hit's site.
func iconFieldSite(e ast.Expr) (string, bool) {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || !iconFieldSet[sel.Sel.Name] {
		return "", false
	}
	return sel.Sel.Name, true
}

// iconStringValue unquotes e when it is a non-empty string literal.
func iconStringValue(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil || s == "" {
		return "", false
	}
	return s, true
}
