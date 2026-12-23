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

// TestIconsResolveThroughTheSeam enforces the icon seam: widgets draw icons
// through theme.Active().ResolveIcon (an unknown name draws the missing-icon
// glyph in the same slot) or ask KnownIcon, and never call IconProvider.Get
// to draw — Get returns nil for an unknown name, which silently drops the
// icon and shifts the text left.
//
// The scan walks every non-test .go file outside theme/, themes/, icons/,
// cmd/, docs/, testdata/ and hidden directories. Inside each function body
// it collects the identifiers bound (:=, =, or an if/switch init) to an
// expression whose final selector is .Icons, then flags every two-argument
// X.Get call where X is such an identifier or is itself a selector ending
// in .Icons.
//
// Exemptions live in the shrink-only iconSeamBacklog below, keyed by file
// path with a reason; a stale entry — one whose file no longer fires —
// fails the test, so the list cannot outlive the adoption work.
func TestIconsResolveThroughTheSeam(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	hits := iconSeamHitsTracked(trackedGoFiles(t), iconSeamSkipDirs)
	live := map[string]bool{}
	for _, h := range hits {
		live[h.path] = true
		if _, ok := iconSeamBacklog[h.path]; !ok {
			t.Errorf("%s:%d: icon resolved with IconProvider.Get; call theme.Active().ResolveIcon (draws the missing-icon glyph) or KnownIcon (a yes/no check)", h.path, h.line)
		}
	}
	for entry, reason := range iconSeamBacklog {
		if !live[entry] {
			t.Errorf("stale iconSeamBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// iconSeamSkipDirs are the slash-relative directories the icon-seam scan
// does not walk: theme/ and themes/ own the seam, icons/ is the registry,
// cmd/ holds the shot builders, docs/ holds prose, and testdata/ holds
// fixtures. Hidden directories are skipped in the walk itself.
var iconSeamSkipDirs = []string{"theme", "themes", "icons", "cmd", "docs", "testdata"}

// iconSeamBacklog exempts the icon-resolution sites that still call
// IconProvider.Get directly. It is shrink-only: burn entries down by
// adopting the file to the ResolveIcon/KnownIcon seam, never add. An entry
// whose file stops firing fails the test (see above), so the list cannot
// outlive the work.
var iconSeamBacklog = map[string]string{}

// TestIconSeamScanFlagsProviderGet unit-tests the scan itself against a temp
// directory only: a provider-bound identifier's two-argument Get and a direct
// theme.Active().Icons.Get call are flagged (with the right line), while a
// ResolveIcon call, a one-argument Get and a file under a skipped directory
// are clean.
func TestIconSeamScanFlagsProviderGet(t *testing.T) {
	dir := t.TempDir()
	const fixture = `package tmp

import "github.com/ricochet2200/glimmer/theme"

func f(n string, m map[string]int, k string) {
	p := theme.Active().Icons
	img := p.Get(n, 24)
	_ = img
	j := theme.Active().Icons.Get(n, 24)
	_ = j
	r := theme.Active().ResolveIcon(n, 24)
	_ = r
	x := m[k]
	_ = x
	y := theme.Active()
	_ = y
}
`
	if err := os.WriteFile(filepath.Join(dir, "fixture.go"), []byte(fixture), 0o644); err != nil {
		t.Fatalf("write fixture.go: %v", err)
	}
	// A one-argument Get is never the provider's two-argument resolve, even
	// on an unrelated receiver.
	const oneArg = `package tmp

func g(m holder, k string) string {
	return m.Get(k)
}

type holder struct{}

func (holder) Get(k string) string { return k }
`
	if err := os.WriteFile(filepath.Join(dir, "onearg.go"), []byte(oneArg), 0o644); err != nil {
		t.Fatalf("write onearg.go: %v", err)
	}
	hits, err := iconSeamHits(dir, nil)
	if err != nil {
		t.Fatalf("scan icon seam hits: %v", err)
	}
	want := []iconSeamHit{
		{path: "fixture.go", line: 7},
		{path: "fixture.go", line: 9},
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
	skipDir := filepath.Join(skipped, "skipme")
	if err := os.MkdirAll(skipDir, 0o755); err != nil {
		t.Fatalf("mkdir skipme: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skipDir, "skipped.go"), []byte("package tmp\n\nimport \"github.com/ricochet2200/glimmer/theme\"\n\nfunc h(n string) {\n\tp := theme.Active().Icons\n\timg := p.Get(n, 24)\n\t_ = img\n}\n"), 0o644); err != nil {
		t.Fatalf("write skipped.go: %v", err)
	}
	hits, err = iconSeamHits(skipped, []string{"skipme"})
	if err != nil {
		t.Fatalf("scan icon seam hits: %v", err)
	}
	if len(hits) != 0 {
		t.Errorf("skipped directory was scanned: %v", hits)
	}
}

// TestIconSeamBacklogEntriesAreLive pins the backlog to files that still
// resolve through the provider: every entry must fire at least one hit, so
// an adopted file's entry is removed instead of lingering.
func TestIconSeamBacklogEntriesAreLive(t *testing.T) {
	hits := iconSeamHitsTracked(trackedGoFiles(t), iconSeamSkipDirs)
	live := map[string]bool{}
	for _, h := range hits {
		live[h.path] = true
	}
	for entry, reason := range iconSeamBacklog {
		if !live[entry] {
			t.Errorf("iconSeamBacklog entry %q (%s) has no hit: adopt it or remove it", entry, reason)
		}
	}
}

// iconSeamHit is one IconProvider.Get resolution site. path is
// slash-relative to the scan root.
type iconSeamHit struct {
	path string
	line int
}

// iconSeamHits scans root for non-test .go files resolving an icon through
// IconProvider.Get: inside each function body, every two-argument X.Get
// call where X is an identifier bound (:=, =, or an if/switch init) to an
// expression whose final selector is .Icons, or X is itself a selector
// ending in .Icons. Directories named in skipDirs (slash-relative, e.g.
// "theme") are not walked, and neither are hidden directories. Results sort
// by path, line.
func iconSeamHits(root string, skipDirs []string) ([]iconSeamHit, error) {
	skip := map[string]bool{}
	for _, d := range skipDirs {
		skip[filepath.ToSlash(d)] = true
	}
	var out []iconSeamHit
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
		hits, err := iconSeamFileHits(path, relSlash)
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
		return out[i].line < out[j].line
	})
	return out, nil
}

// iconSeamHitsTracked applies the icon-seam scan to the shared tracked tree:
// every non-test file whose directory path or base name is not in skipDirs.
func iconSeamHitsTracked(files []trackedGoFile, skipDirs []string) []iconSeamHit {
	skip := map[string]bool{}
	for _, d := range skipDirs {
		skip[filepath.ToSlash(d)] = true
	}
	var out []iconSeamHit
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
		out = append(out, iconSeamFileHitsAST(tf.Fset, tf.AST, tf.Path)...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].path != out[j].path {
			return out[i].path < out[j].path
		}
		return out[i].line < out[j].line
	})
	return out
}

// iconSeamFileHits parses one file and reports every IconProvider.Get
// resolution site it holds.
func iconSeamFileHits(path, relSlash string) ([]iconSeamHit, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	return iconSeamFileHitsAST(fset, f, relSlash), nil
}

// iconSeamFileHitsAST reports every IconProvider.Get resolution site f holds.
func iconSeamFileHitsAST(fset *token.FileSet, f *ast.File, relSlash string) []iconSeamHit {
	var out []iconSeamHit
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		bound := map[string]bool{}
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			as, ok := x.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for i, lhs := range as.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok {
					continue
				}
				var rhs ast.Expr
				switch {
				case len(as.Rhs) == len(as.Lhs):
					rhs = as.Rhs[i]
				case len(as.Rhs) == 1:
					rhs = as.Rhs[0]
				default:
					continue
				}
				if iconSeamEndsWithIcons(rhs) {
					bound[id.Name] = true
				}
			}
			return true
		})
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			ce, ok := x.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := ce.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Get" || len(ce.Args) != 2 {
				return true
			}
			switch rx := sel.X.(type) {
			case *ast.Ident:
				if !bound[rx.Name] {
					return true
				}
			case *ast.SelectorExpr:
				if rx.Sel.Name != "Icons" {
					return true
				}
			default:
				return true
			}
			out = append(out, iconSeamHit{path: relSlash, line: fset.Position(ce.Pos()).Line})
			return true
		})
	}
	return out
}

// iconSeamEndsWithIcons reports whether e is an expression whose final
// selector is .Icons (theme.Active().Icons, ds.th.Icons), unwrapping
// parentheses.
func iconSeamEndsWithIcons(e ast.Expr) bool {
	for {
		par, ok := e.(*ast.ParenExpr)
		if !ok {
			break
		}
		e = par.X
	}
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Icons"
}
