package llmchat

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInputsDoesNotImportLLMChatOrNetHTTP asserts package inputs never
// imports this package or net/http (it must stay network-free).
func TestInputsDoesNotImportLLMChatOrNetHTTP(t *testing.T) {
	entries, err := filepath.Glob("../inputs/*.go")
	if err != nil || len(entries) == 0 {
		t.Fatalf("glob inputs: %v", err)
	}
	fset := token.NewFileSet()
	for _, path := range entries {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if p == "net/http" || strings.Contains(p, "/llmchat") {
				t.Errorf("%s imports %s", path, p)
			}
		}
		_ = os.Getenv
		_ = ast.IsExported
	}
}
