package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestGPUParity runs cmd/gpu-parity — the harness that opens a real ebiten
// window and asserts the GPU backend paints the Tree frame the same way the
// CPU rasterizer does (exact border ring; primitives within AA tolerance).
//
// The CPU backend is the testing source of truth: it's cgo-free and runs on
// headless Linux, so the whole suite stays green with no GL or display. This
// test is the one place the GPU's agreement is checked, and it only runs when
// asked: set GLIMMER_GPU_PARITY=1 on a machine with a display. CI without the
// env var skips it.
func TestGPUParity(t *testing.T) {
	if os.Getenv("GLIMMER_GPU_PARITY") == "" {
		t.Skip("set GLIMMER_GPU_PARITY=1 to run the windowed GPU parity harness")
	}
	if testing.Short() {
		t.Skip("windowed harness; skipped under -short")
	}
	root, err := filepath.Abs("..") // the test runs in tests/; the module root is one up
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "./cmd/gpu-parity")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	t.Logf("gpu-parity output:\n%s", out)
	if err != nil {
		t.Fatalf("gpu-parity failed: %v", err)
	}
}
