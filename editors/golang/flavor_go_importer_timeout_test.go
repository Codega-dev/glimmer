//go:build !js

package golang

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestListExportTimesOut pins the bound on the go command: a command that
// blocks is killed at listExportTimeout and reported as a timeout, and the
// failure is remembered for that path, so a second lookup starts no process.
func TestListExportTimesOut(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not available to build the blocking command")
	}
	const path = "glimmer.invalid/never/resolves/times-out"

	// A command that sleeps far longer than the timeout.
	blocking := filepath.Join(t.TempDir(), "blocking-go")
	if err := os.WriteFile(blocking, []byte("#!/bin/sh\nexec sleep 5\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	prevCommand, prevTimeout := listExportCommand, listExportTimeout
	t.Cleanup(func() {
		listExportCommand, listExportTimeout = prevCommand, prevTimeout
	})
	listExportCommand = blocking
	listExportTimeout = 100 * time.Millisecond

	start := time.Now()
	_, err := exportData(path)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatalf("exportData(%s) succeeded against a command that never exits", path)
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("error = %v, want one that says it timed out", err)
	}
	// A small multiple of the timeout: the kill happened, and Output did
	// not wait out the sleeping command.
	if elapsed > 10*listExportTimeout {
		t.Fatalf("exportData returned after %s, want within a small multiple of %s", elapsed, listExportTimeout)
	}

	// The failure is remembered: the second lookup must return it without
	// starting a process. A command that cannot be started makes a retry
	// visible as a different error.
	listExportCommand = "glimmer-no-such-command"
	start = time.Now()
	_, err = exportData(path)
	elapsed = time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("second lookup error = %v, want the remembered timeout", err)
	}
	if elapsed > listExportTimeout {
		t.Fatalf("second lookup took %s, want the remembered failure at once", elapsed)
	}
	exportFiles.mu.Lock()
	remembered := exportFiles.fails[path]
	exportFiles.mu.Unlock()
	if remembered == nil {
		t.Fatalf("the timeout for %s was not remembered", path)
	}
}
