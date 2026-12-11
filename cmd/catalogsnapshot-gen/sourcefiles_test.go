package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestSourceFiles_RootSpellingDoesNotMatter pins that the result depends on
// the directory root names, not on how it is spelled: the top-level cmd, docs
// and web directories must be skipped for an uncleaned spelling exactly as
// for the clean one. go generate passes "..", the drift test "../..", and on
// Windows the walked paths come back with backslashes. A small synthetic
// tree keeps the test fast; walking the real repository once per spelling
// takes close to a minute.
func TestSourceFiles_RootSpellingDoesNotMatter(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	files := map[string]string{
		"widgets/button.go": "package widgets\n\ntype Button struct{}\n",
		"cmd/tool/main.go":  "package main\n\ntype Tool struct{}\n",
		"docs/doc.go":       "package docs\n\ntype Doc struct{}\n",
		"web/web.go":        "package web\n\ntype Web struct{}\n",
	}
	for rel, src := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	want := map[string]string{"Button": "widgets/button.go"}
	if got := sourceFiles(root); !reflect.DeepEqual(got, want) {
		t.Fatalf("sourceFiles(%q) = %v, want %v", root, got, want)
	}
	sep := string(filepath.Separator)
	for _, spelling := range []string{
		root + sep,
		root + sep + ".",
		base + sep + "." + sep + "repo",
		root + sep + "cmd" + sep + "..",
	} {
		if got := sourceFiles(spelling); !reflect.DeepEqual(got, want) {
			t.Errorf("sourceFiles(%q) = %v, want %v", spelling, got, want)
		}
	}
}
