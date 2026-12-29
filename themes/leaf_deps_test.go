package themes

// Import-graph tests for the editor, file-watcher and icon leaf splits
// (editors/golang, editors/docx, editors/lsp,
// files/watch, icons/svg).
//
// The blank imports below are what opts the test binary's catalog back
// in: the themes package itself imports only the base editors package,
// so GoEditor and the Go File / Word Document variants resolve here
// exactly as they do in hosts (garnish) that import the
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
	_ "github.com/ricochet2200/glimmer/editors/slidetext"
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

// xmlThroughEbiten are the packages encoding/xml may reach a base package
// through, and the only ones. go-text/typesetting imports it from v0.3.1 on
// (its font package reads SVG glyph tables), and Ebiten decides which release
// glimmer links: Ebiten 2.9.9 requires v0.3.0, which does not, Ebiten
// v2.11.0-alpha and the fork's December 2026 build require v0.3.5, which does,
// and Ebiten's own text/v2 has SVG glyph readers of its own (oksvg in the
// alpha, opentypesvg in the fork). docs/kb/ebiten-upgrade.md, "encoding/xml",
// records the cause. Nothing else may import it: a glimmer package, or any
// other dependency, that does fails the test below as it always did.
var xmlThroughEbiten = []string{
	"github.com/go-text/typesetting/",
	"github.com/hajimehoshi/ebiten/v2/",
}

// importers lists, for every package in pkg's dependencies, the packages that
// import path directly (non-test imports).
func importers(t *testing.T, pkg, path string) []string {
	t.Helper()
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", pkg).Output()
	if err != nil {
		t.Fatalf("go list -deps %s: %v", pkg, err)
	}
	var found []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		for _, imp := range fields[1:] {
			if imp == path {
				found = append(found, fields[0])
			}
		}
	}
	return found
}

func assertNoLeafDeps(t *testing.T, pkg string) {
	t.Helper()
	for _, dep := range packageDeps(t, pkg) {
		for _, banned := range leafBanned {
			if banned == "encoding/xml" {
				continue // by importer, below
			}
			if strings.Contains(dep, banned) {
				t.Errorf("%s still pulls %s via %s", pkg, banned, dep)
			}
		}
	}
	// encoding/xml stays banned on every path but the one through Ebiten's
	// go-text/typesetting (see xmlThroughEbiten): each package in the graph
	// that imports it must be one of those, so a glimmer package, an icon
	// backend or any other module that does fails here.
	for _, imp := range importers(t, pkg, "encoding/xml") {
		allowed := false
		for _, prefix := range xmlThroughEbiten {
			allowed = allowed || strings.HasPrefix(imp, prefix)
		}
		if !allowed {
			t.Errorf("%s still pulls encoding/xml via %s", pkg, imp)
		}
	}
}

// TestGlimmerBasePackagesDoNotImportXML: whatever the dependencies bring, no
// package of this module in the base import graphs imports encoding/xml itself;
// that is the half of the ban that no Ebiten release can excuse.
func TestGlimmerBasePackagesDoNotImportXML(t *testing.T) {
	// The check is not vacuous: the svg leaf does import it through its own
	// oksvg, and importers sees that.
	seen := false
	for _, imp := range importers(t, "github.com/ricochet2200/glimmer/icons/svg", "encoding/xml") {
		seen = seen || strings.HasPrefix(imp, "github.com/ricochet2200/glimmer/icons/svg")
	}
	if !seen {
		t.Fatal("importers does not see icons/svg's own encoding/xml import, so this test proves nothing")
	}
	for _, pkg := range []string{"themes", "inputs", "core", "editors"} {
		for _, imp := range importers(t, "github.com/ricochet2200/glimmer/"+pkg, "encoding/xml") {
			if strings.HasPrefix(imp, "github.com/ricochet2200/glimmer") {
				t.Errorf("%s: glimmer's own %s imports encoding/xml", pkg, imp)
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
