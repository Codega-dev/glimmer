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
	"sync"
	"testing"
)

// trackedGoFile is one Go source file loaded from the repository tree for the
// root source gates.
type trackedGoFile struct {
	Path   string // repo-relative slash path
	Src    []byte
	AST    *ast.File
	Fset   *token.FileSet
	IsTest bool
}

var (
	trackedGoOnce  sync.Once
	trackedGoCache []trackedGoFile
	trackedGoErr   error
)

// trackedGoFiles loads every Go file in the repository tree once per test
// binary: the walk skips hidden directories, and each file is parsed with
// comments. Reading and parsing are shared by the root source gates.
func trackedGoFiles(t *testing.T) []trackedGoFile {
	t.Helper()
	trackedGoOnce.Do(func() {
		root, err := filepath.Abs(".")
		if err != nil {
			trackedGoErr = err
			return
		}
		fset := token.NewFileSet()
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != root && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".go") {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			trackedGoCache = append(trackedGoCache, trackedGoFile{
				Path:   filepath.ToSlash(rel),
				Src:    src,
				AST:    f,
				Fset:   fset,
				IsTest: strings.HasSuffix(d.Name(), "_test.go"),
			})
			return nil
		})
		if err != nil {
			trackedGoErr = err
			return
		}
		sort.Slice(trackedGoCache, func(i, j int) bool {
			return trackedGoCache[i].Path < trackedGoCache[j].Path
		})
	})
	if trackedGoErr != nil {
		t.Fatalf("loading tracked Go files: %v", trackedGoErr)
	}
	return trackedGoCache
}

// trackedPackageFiles returns the tracked non-test files whose directory is
// pkgRel ("." for the repository root), skipping any test package file. The
// slice is in the shared cache's sorted path order.
func trackedPackageFiles(files []trackedGoFile, pkgRel string) []trackedGoFile {
	var out []trackedGoFile
	for _, tf := range files {
		if tf.IsTest || dirOf(tf.Path) != pkgRel {
			continue
		}
		if tf.AST.Name != nil && strings.HasSuffix(tf.AST.Name.Name, "_test") {
			continue
		}
		out = append(out, tf)
	}
	return out
}

// trackedFileMap converts tracked files to the repo-relative slash path ->
// parsed file map the older gates key on.
func trackedFileMap(files []trackedGoFile) map[string]*ast.File {
	out := make(map[string]*ast.File, len(files))
	for _, tf := range files {
		out[tf.Path] = tf.AST
	}
	return out
}

// slashAncestors returns the slash-relative ancestor directories of p, from
// its immediate parent up to the top-level directory.
func slashAncestors(p string) []string {
	idx := strings.LastIndex(p, "/")
	var out []string
	for idx > 0 {
		out = append(out, p[:idx])
		idx = strings.LastIndex(p[:idx], "/")
	}
	return out
}

// trackedTopDir returns the top-level directory of a repo-relative slash path,
// or "" for a root file.
func trackedTopDir(p string) string {
	dir, _, ok := strings.Cut(p, "/")
	if !ok {
		return ""
	}
	return dir
}

// trackedBaseDir returns the base name of a slash-relative directory path.
func trackedBaseDir(dir string) string {
	if i := strings.LastIndex(dir, "/"); i >= 0 {
		return dir[i+1:]
	}
	return dir
}
