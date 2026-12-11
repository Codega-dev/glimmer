package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The blank-import list in main.go is the generator's only view of the catalog,
// and omitting a package from it fails SILENTLY: catalog.All() simply lacks
// those widgets, the snapshot regenerates without complaint, and the drift test
// passes because it links exactly the same imports. The widget then does not
// exist for any headless consumer — mci cannot name it on a ticket, so a bug
// filed against it can never be shown.
//
// That is how charts sat unrepresented: LineChart and Sparkline were
// registered, catalogued, and usable in the designer, yet absent from every
// snapshot regeneration for as long as the package existed.
//
// So the list is checked against the tree rather than trusted.
func TestEveryRegisteringPackageIsImported(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	imported := string(src)

	// Repo root relative to this package (cmd/catalogsnapshot-gen).
	const widgetDirs = "../.."
	entries, err := os.ReadDir(widgetDirs)
	if err != nil {
		t.Fatalf("read %s: %v", widgetDirs, err)
	}

	var missing []string
	found := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(widgetDirs, e.Name())
		if !registersAWidget(t, dir) {
			continue
		}
		found++
		if !strings.Contains(imported, `_ "github.com/ricochet2200/glimmer/`+e.Name()+`"`) {
			missing = append(missing, e.Name())
		}
	}

	if found == 0 {
		t.Fatal("no package under the repo root calls catalog.Register — this test is asserting nothing")
	}
	if len(missing) > 0 {
		t.Errorf("%d package(s) register catalog widgets but are not blank-imported by main.go, "+
			"so their widgets are missing from every snapshot: %s\n"+
			"Add `_ \"github.com/ricochet2200/glimmer/<pkg>\"` to main.go and re-run go generate.",
			len(missing), strings.Join(missing, ", "))
	}
}

// registersAWidget reports whether any non-test Go file in dir calls
// catalog.Register. Test files are excluded because a fixture registration is
// not a shipped widget.
func registersAWidget(t *testing.T, dir string) bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatalf("glob %s: %v", dir, err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if strings.Contains(string(data), "catalog.Register(") {
			return true
		}
	}
	return false
}
