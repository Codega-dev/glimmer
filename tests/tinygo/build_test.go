// Package tinygo holds the check that glimmer compiles with TinyGo. It is a
// package of its own so the slow build has its own test timeout.
package tinygo

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const module = "github.com/ricochet2200/glimmer"

// notForApps names the packages an app never imports: host tools, tests and
// what serves them. An internal package is compiled through its importer.
var notForApps = []string{"cmd", "tests", "testutil", "scenes", "catalogsnapshot", "imagediff"}

// TestGlimmerBuildsWithTinyGo compiles every package an app can import with
// TinyGo for wasm, so a new package is covered without being listed here. It
// stops at LLVM bitcode: writing the machine code takes several times as long
// and checks LLVM, not glimmer. It does not run the result, so it cannot see a
// build that compiles and then panics or draws nothing.
func TestGlimmerBuildsWithTinyGo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped in -short: a TinyGo build of glimmer takes minutes")
	}
	if _, err := exec.LookPath("tinygo"); err != nil {
		t.Skip("tinygo is not installed; docs/kb/tinygo.md names the version, and CI's tinygo job always has it")
	}

	// The program has to sit inside the module to resolve its imports. The go
	// command ignores testdata, and git ignores tmp.
	parent := filepath.Join("testdata", "tmp")
	if err := os.MkdirAll(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll("testdata") })
	dir, err := os.MkdirTemp(parent, "app")
	if err != nil {
		t.Fatal(err)
	}

	var src strings.Builder
	src.WriteString("package main\n\nimport (\n")
	for _, pkg := range appPackages(t) {
		fmt.Fprintf(&src, "\t_ %q\n", pkg)
	}
	src.WriteString(")\n\nfunc main() {}\n")
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("tinygo", "build", "-target", "wasm", "-opt=0", "-no-debug",
		"-o", filepath.Join(t.TempDir(), "app.bc"), "./"+filepath.ToSlash(dir))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", strings.Join(cmd.Args, " "), err, out)
	}
}

// appPackages lists glimmer's packages that build for a browser and that an
// app can import. It also reads every package's directory: go test reuses an
// old result unless a file the test itself looked at has changed, and it does
// not see what tinygo reads.
func appPackages(t *testing.T) []string {
	t.Helper()
	cmd := exec.Command("go", "list", "-f", `{{if and .GoFiles (ne .Name "main")}}{{.ImportPath}}|{{.Dir}}{{end}}`, module+"/...")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	var pkgs []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		pkg, dir, _ := strings.Cut(line, "|")
		if _, err := os.ReadDir(dir); err != nil {
			t.Fatal(err)
		}
		if forApps(strings.TrimPrefix(pkg, module+"/")) {
			pkgs = append(pkgs, pkg)
		}
	}
	if len(pkgs) == 0 {
		t.Fatal("go list found no packages to build")
	}
	return pkgs
}

func forApps(rel string) bool {
	parts := strings.Split(rel, "/")
	for _, name := range notForApps {
		if parts[0] == name {
			return false
		}
	}
	for _, part := range parts {
		if part == "internal" {
			return false
		}
	}
	return true
}
