package files

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRenameCommit_PublishesFileRenamed guards the FileRenamed signal: a
// successful rename commit must publish the old and new paths so hosts
// holding per-path state (open tabs) can follow the move.
func TestRenameCommit_PublishesFileRenamed(t *testing.T) {
	fe, root := newExplorerOnTempTree(t)
	fe.OnRename = func(e FileEntry, name string) error {
		return os.Rename(e.Path, filepath.Join(filepath.Dir(e.Path), name))
	}
	var got []FileRenamedEvent
	fe.SubscribeFileRenamed(func(ev FileRenamedEvent) { got = append(got, ev) })

	var aIdx int
	for i, n := range fe.VisibleNodes() {
		if n.Label == "a.txt" {
			aIdx = i
			break
		}
	}
	selectByRow(fe, aIdx)
	fe.beginRename()
	fe.renameInput.SetText("renamed.txt")
	fe.commitRename()

	if len(got) != 1 {
		t.Fatalf("expected one FileRenamed event, got %d", len(got))
	}
	if got[0].OldPath != filepath.Join(root, "a.txt") {
		t.Errorf("OldPath = %q, want the pre-rename path", got[0].OldPath)
	}
	if got[0].NewPath != filepath.Join(root, "renamed.txt") {
		t.Errorf("NewPath = %q, want the post-rename path", got[0].NewPath)
	}
	if got[0].IsDir {
		t.Errorf("IsDir = true for a file rename")
	}
}

// TestRenameCommit_NoEventOnFailedRename guards the signal's failure path:
// when OnRename reports an error the move didn't land, so no event may
// fire (a host acting on it would point tabs at a path that doesn't exist).
func TestRenameCommit_NoEventOnFailedRename(t *testing.T) {
	fe, _ := newExplorerOnTempTree(t)
	fe.OnRename = func(FileEntry, string) error { return os.ErrPermission }
	var got []FileRenamedEvent
	fe.SubscribeFileRenamed(func(ev FileRenamedEvent) { got = append(got, ev) })

	var aIdx int
	for i, n := range fe.VisibleNodes() {
		if n.Label == "a.txt" {
			aIdx = i
			break
		}
	}
	selectByRow(fe, aIdx)
	fe.beginRename()
	fe.renameInput.SetText("renamed.txt")
	fe.commitRename()

	if len(got) != 0 {
		t.Errorf("failed rename published %d events, want none", len(got))
	}
}

// TestRenameCommit_NoEventWhenNameUnchanged guards the no-op path: renaming
// to the same name returns before OnRename, so no event may fire either.
func TestRenameCommit_NoEventWhenNameUnchanged(t *testing.T) {
	fe, _ := newExplorerOnTempTree(t)
	fe.OnRename = func(FileEntry, string) error { return nil }
	var got []FileRenamedEvent
	fe.SubscribeFileRenamed(func(ev FileRenamedEvent) { got = append(got, ev) })

	var aIdx int
	for i, n := range fe.VisibleNodes() {
		if n.Label == "a.txt" {
			aIdx = i
			break
		}
	}
	selectByRow(fe, aIdx)
	fe.beginRename()
	fe.renameInput.SetText("a.txt")
	fe.commitRename()

	if len(got) != 0 {
		t.Errorf("unchanged rename published %d events, want none", len(got))
	}
}
