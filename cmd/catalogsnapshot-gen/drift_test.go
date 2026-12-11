package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// snapshotPath is the committed snapshot, relative to this test's package
// directory (cmd/catalogsnapshot-gen).
const snapshotPath = "../../catalogsnapshot/snapshot_gen.go"

// glimmerSrc is the repository root this test indexes for widget
// source files, relative to this package directory.
const glimmerSrc = "../.."

// TestSnapshotUpToDate is the drift gate: the committed catalog snapshot must
// match what a fresh regeneration would produce. Adding, removing, or
// renaming a catalog widget (or editing a Summary) without regenerating the
// snapshot fails CI here, with the fix in the message.
func TestSnapshotUpToDate(t *testing.T) {
	want, err := os.ReadFile(snapshotPath)
	if err != nil {
		t.Fatalf("read committed snapshot: %v", err)
	}
	got := render(catalog.All(), sourceFiles(glimmerSrc))
	if !bytes.Equal(got, want) {
		t.Fatalf("catalog snapshot is stale — run: go generate ./catalogsnapshot")
	}
}
