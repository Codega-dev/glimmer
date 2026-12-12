package conformance

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestEngineImportsStandardLibraryOnly(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	needle := "gar" + "nish"
	seen := false
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		seen = true
		path := filepath.Join(".", name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		if strings.Contains(strings.ToLower(string(data)), strings.ToLower(needle)) {
			t.Errorf("%s names the consumer repository", path)
		}
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, data, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parsing %s: %v", path, err)
		}
		for _, imp := range file.Imports {
			importPath, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatalf("unquoting an import of %s: %v", path, err)
			}
			if importPath == "reflect" {
				t.Errorf("%s imports reflect", path)
			}
			first := importPath
			if i := strings.Index(importPath, "/"); i >= 0 {
				first = importPath[:i]
			}
			if strings.Contains(first, ".") {
				t.Errorf("%s imports %q: the first path element contains a dot", path, importPath)
			}
		}
	}
	if !seen {
		t.Fatalf("no .go files in the package directory")
	}
}
