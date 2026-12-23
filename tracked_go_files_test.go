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
