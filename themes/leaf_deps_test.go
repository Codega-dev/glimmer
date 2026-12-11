package themes

// Import-graph tests for the editor, file-watcher and icon leaf splits
// (editors/golang, editors/docx, editors/lsp,
// files/watch, icons/svg).
//
// The blank imports below are what opts the test binary's catalog back
// in: the themes package itself imports only the base editors package,
// so GoEditor and the Go File / Word Document variants resolve here
// exactly as they do in hosts (cmd/showcase, garnish) that import the
// leaves explicitly. The file-watcher and svg leaves are likewise linked
// here so the theme-icon and live-refresh paths run through the real
// backends in this binary, exactly as they do in hosts. The dep-graph
// assertions shell out to `go list` against the PACKAGES (not this test
// binary), so these imports do not weaken them: `go list -deps
// ./themes` never sees test-only imports.
//
// Deliberately NOT asserted absent:
//
//   - github.com/yuin/goldmark STAYS in the base editors package by
//     design: markdown is the document format every surface reads.
//
// What IS asserted: the heavy leaf-only deps — x/tools/go/analysis
// (vet passes), archive/zip (docx), encoding/xml (oksvg SVG parsing) and
// github.com/fsnotify/fsnotify (file-explorer watcher) — reach neither
// themes, inputs, core, nor the base editors package itself. The base
// files package degrades to its no-op watcher and the base icons registry
// to its pre-rasterized fallbacks, so the default path stays lean and
// still behaves sensibly.

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	_ "github.com/ricochet2200/glimmer/editors/docx"
	_ "github.com/ricochet2200/glimmer/editors/golang"
	_ "github.com/ricochet2200/glimmer/editors/lsp"
	_ "github.com/ricochet2200/glimmer/files/watch"
	"github.com/ricochet2200/glimmer/icons/material"
	_ "github.com/ricochet2200/glimmer/icons/svg"
)

// leafBanned lists the dependency path fragments the base import graph
// must not contain after the splits.
var leafBanned = []string{
	"golang.org/x/tools/go/analysis",
	"archive/zip",
	"encoding/xml",
	"github.com/fsnotify/fsnotify",
}

func packageDeps(t *testing.T, pkg string) []string {
	t.Helper()
	out, err := exec.Command("go", "list", "-deps", pkg).Output()
	if err != nil {
		t.Fatalf("go list -deps %s: %v", pkg, err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

func assertNoLeafDeps(t *testing.T, pkg string) {
	t.Helper()
	for _, dep := range packageDeps(t, pkg) {
		for _, banned := range leafBanned {
			if strings.Contains(dep, banned) {
				t.Errorf("%s still pulls %s via %s", pkg, banned, dep)
			}
		}
	}
}

// TestThemesImportGraphLean pins the splits' headline goal: consumers of
// the theme + catalog (every cmd/*, every downstream app) no longer link
// the analysis framework, the docx reader, the XML stack or the file
// watcher through themes.
func TestThemesImportGraphLean(t *testing.T) {
	assertNoLeafDeps(t, "github.com/ricochet2200/glimmer/themes")
}

// TestInputsImportGraphLean pins the same for inputs on its own:
// inputs never imported the editor leaves, and still must not pull any
// leaf backend.
func TestInputsImportGraphLean(t *testing.T) {
	assertNoLeafDeps(t, "github.com/ricochet2200/glimmer/inputs")
}

// TestCoreImportGraphLean pins the same for core: the hub package
// never linked the leaf backends.
func TestCoreImportGraphLean(t *testing.T) {
	assertNoLeafDeps(t, "github.com/ricochet2200/glimmer/core")
}

// TestEditorsBaseImportGraphLean pins the mechanism: the base editors
// package itself no longer imports the analysis framework, the docx
// reader, the XML stack or the file watcher.
func TestEditorsBaseImportGraphLean(t *testing.T) {
	assertNoLeafDeps(t, "github.com/ricochet2200/glimmer/editors")
}

// TestLeafCatalogComplete pins the other half of the opt-in: with the
// leaves imported (as hosts do), the catalog holds the GoEditor widget
// and both leaf-owned Editor variants, so host catalogs are unchanged.
func TestLeafCatalogComplete(t *testing.T) {
	if _, ok := catalog.Get("GoEditor"); !ok {
		t.Error("GoEditor missing with leaves imported")
	}
	for _, name := range []string{"Go File", "Word Document"} {
		if _, ok := catalog.LookupVariant("Editor", name); !ok {
			t.Errorf("Editor/%q missing with leaves imported", name)
		}
	}
}

// TestLeafIconsComplete pins the icon half of the opt-in: with the svg
// leaf imported (as hosts do), every built-in material icon resolves.
func TestLeafIconsComplete(t *testing.T) {
	for _, name := range material.Names() {
		if material.Get(name, 24) == nil {
			t.Errorf("material icon %q missing with svg leaf imported", name)
		}
	}
}
