//go:build !js

package golang

import (
	"go/token"
	"testing"
)

// The analyzers' importer resolves the standard library by asking the go
// command, so it works in a binary built with -trimpath, which carries no
// GOROOT. The plan gates build that way: with go/importer.Default every
// import failed there and the printf analyzer reported nothing.
func TestAnalyzerImporter_ResolvesTheStandardLibrary(t *testing.T) {
	pkg, err := analyzerImporter(token.NewFileSet()).Import("fmt")
	if err != nil {
		t.Fatalf("importing fmt: %v", err)
	}
	if pkg.Scope().Lookup("Sprintf") == nil {
		t.Fatal("fmt was imported without Sprintf")
	}
}

// An import path the go command cannot resolve is asked about once: the
// failure is remembered, so a document that imports it does not start a go
// command on every validation.
func TestAnalyzerImporter_RemembersAnUnresolvedPath(t *testing.T) {
	const path = "glimmer.invalid/no/such/package"
	if _, err := analyzerImporter(token.NewFileSet()).Import(path); err == nil {
		t.Fatalf("importing %s succeeded", path)
	}
	exportFiles.mu.Lock()
	remembered := exportFiles.fails[path]
	exportFiles.mu.Unlock()
	if remembered == nil {
		t.Fatalf("the failure to resolve %s was not remembered", path)
	}
}
