package glimmer_test

import (
	"os/exec"
	"testing"
)

// The Go editor's browser build is standard Go for js/wasm
// (scripts are not involved: GOOS=js GOARCH=wasm with no build tags), and
// nothing else in the repository's gates compiles that target — so without
// this test a desktop-only dependency (go/analysis vet passes, the `go
// list -export` importer) could silently re-enter the browser build, where
// there is no `go` command and no local file system for it to run
// against. Run it yourself without -short:
// `go test -run TestEditorsGolangBuildsForBrowser .`.
func TestEditorsGolangBuildsForBrowser(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped in -short: vet-checks the browser build of the Go editor")
	}
	cmd := exec.Command("go", "vet", "./editors/golang/")
	cmd.Env = append(cmd.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go vet ./editors/golang/ for js/wasm: %v\n%s", err, out)
	}
}
