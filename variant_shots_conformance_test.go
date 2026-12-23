package glimmer_test

import (
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/cmd/variant-shots/shots"
)

// TestDocScreenshotsMatchCatalog enforces the rule "doc screenshots match the
// catalog": docs/kb/widgets/shots.manifest lists every committed widget
// screenshot with a hash of its catalog inputs, and recomputing those inputs
// from the catalog finds no screenshot missing, orphaned or changed. It is
// source-only — it never renders a widget — and cannot see a widget's drawing
// code change; regenerate with `go run ./cmd/variant-shots` after visual work.
func TestDocScreenshotsMatchCatalog(t *testing.T) {
	root := filepath.Join("docs", "kb", "widgets")
	problems, err := shots.Check(root)
	if err != nil {
		t.Fatalf("shots.Check(%s): %v (regenerate with `go run ./cmd/variant-shots`)", root, err)
	}
	for _, p := range problems {
		t.Errorf("%s: %s (%s)", p.Kind, p.Path, p.Detail)
	}
	if len(problems) > 0 {
		t.Errorf("%d stale screenshot(s) against %s; regenerate with `go run ./cmd/variant-shots`", len(problems), filepath.Join(root, shots.ManifestName))
	}
}
