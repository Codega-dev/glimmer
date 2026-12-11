package theme

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestTokensGenDrift runs the gentokens generator into a temp file and asserts
// it matches the committed tokens_gen.go. Failure means theme.Tokens changed
// without a regen — run `go generate ./theme/...` and commit.
//
// Skipped under -short so the fast loop isn't slowed by AST loading.
func TestTokensGenDrift(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped in -short")
	}
	repoRoot := tokensGenFindRoot(t)
	tmpDir := t.TempDir()
	tmpOut := filepath.Join(tmpDir, "tokens_gen.go")

	cmd := exec.Command("go", "run", "./cmd/gentokens",
		"-in", filepath.Join("theme", "theme.go"),
		"-out", tmpOut,
	)
	cmd.Dir = repoRoot
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("generator failed: %v\n%s", err, stderr.String())
	}

	committed := filepath.Join(repoRoot, "theme", "tokens_gen.go")
	want, err := os.ReadFile(committed)
	if err != nil {
		t.Fatalf("read committed tokens_gen.go: %v", err)
	}
	got, err := os.ReadFile(tmpOut)
	if err != nil {
		t.Fatalf("read generated output: %v", err)
	}
	if !bytes.Equal(want, got) {
		t.Fatalf("tokens_gen.go is stale; run `go generate ./theme/...` and commit.")
	}
}

func tokensGenFindRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not find go.mod above %s", dir)
		}
		dir = parent
	}
}
