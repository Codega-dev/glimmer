package files

import (
	"errors"
	"io/fs"
	"sort"
	"testing"
)

// collectDir is a synchronous helper: MemFS invokes done before returning,
// so the closure has run by the time ReadDir returns.
func collectDir(m *MemFS, p string) ([]FileEntry, error) {
	var got []FileEntry
	var gotErr error
	m.ReadDir(p, "", func(e []FileEntry, err error) { got, gotErr = e, err })
	return got, gotErr
}

func names(es []FileEntry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Name
	}
	sort.Strings(out)
	return out
}

func TestMemFS_WriteRead(t *testing.T) {
	m := NewMemFS()
	m.WriteFile("/docs/readme.md", []byte("hello"), func(err error) {
		if err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	})
	var got []byte
	m.ReadFile("docs/readme.md", "", func(b []byte, err error) {
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		got = b
	})
	if string(got) != "hello" {
		t.Fatalf("ReadFile = %q, want %q", got, "hello")
	}
}

func TestMemFS_ReadDirListsAncestorsAndSortsDirsFirst(t *testing.T) {
	m := NewMemFS()
	m.Seed(map[string]string{
		"/src/main.go":   "package main",
		"/src/util/x.go": "package util",
		"/README.md":     "# top",
	})
	root, err := collectDir(m, "/")
	if err != nil {
		t.Fatalf("ReadDir(/): %v", err)
	}
	// Root holds dir "src" then file "README.md" — directories first.
	if len(root) != 2 || !root[0].IsDir || root[0].Name != "src" || root[1].Name != "README.md" {
		t.Fatalf("ReadDir(/) = %+v, want [src/, README.md]", root)
	}
	src, _ := collectDir(m, "/src")
	if got := names(src); len(got) != 2 || got[0] != "main.go" || got[1] != "util" {
		t.Fatalf("ReadDir(/src) names = %v, want [main.go util]", got)
	}
}

func TestMemFS_ReadMissingIsNotExist(t *testing.T) {
	m := NewMemFS()
	m.ReadFile("/nope", "", func(_ []byte, err error) {
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("ReadFile missing err = %v, want ErrNotExist", err)
		}
	})
	m.ReadDir("/missingdir", "", func(_ []FileEntry, err error) {
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("ReadDir missing err = %v, want ErrNotExist", err)
		}
	})
}

func TestMemFS_MkdirSurvivesEmpty(t *testing.T) {
	m := NewMemFS()
	m.Mkdir("/empty", func(err error) {
		if err != nil {
			t.Fatalf("Mkdir: %v", err)
		}
	})
	root, _ := collectDir(m, "/")
	if len(root) != 1 || !root[0].IsDir || root[0].Name != "empty" {
		t.Fatalf("ReadDir(/) = %+v, want [empty/]", root)
	}
}

func TestMemFS_RemoveDirRecursive(t *testing.T) {
	m := NewMemFS()
	m.Seed(map[string]string{"/a/b/c.txt": "x", "/a/d.txt": "y", "/keep.txt": "z"})
	m.Remove("/a", func(err error) {
		if err != nil {
			t.Fatalf("Remove: %v", err)
		}
	})
	root, _ := collectDir(m, "/")
	if len(root) != 1 || root[0].Name != "keep.txt" {
		t.Fatalf("after Remove(/a), root = %+v, want [keep.txt]", root)
	}
}

func TestMemFS_RenameMovesSubtree(t *testing.T) {
	m := NewMemFS()
	m.Seed(map[string]string{"/old/x.txt": "1", "/old/sub/y.txt": "2"})
	m.Rename("/old", "/new", func(err error) {
		if err != nil {
			t.Fatalf("Rename: %v", err)
		}
	})
	if got, _ := collectDir(m, "/old"); len(got) != 0 {
		// /old should be gone (ReadDir returns ErrNotExist → empty slice).
		t.Fatalf("ReadDir(/old) = %+v, want empty", got)
	}
	var moved []byte
	m.ReadFile("/new/sub/y.txt", "", func(b []byte, err error) {
		if err != nil {
			t.Fatalf("ReadFile moved: %v", err)
		}
		moved = b
	})
	if string(moved) != "2" {
		t.Fatalf("moved content = %q, want %q", moved, "2")
	}
}

func TestMemFS_WriteOverDirectoryFails(t *testing.T) {
	m := NewMemFS()
	m.Mkdir("/docs", func(error) {})
	var got []FSChange
	m.Changes().Subscribe(func(c FSChange) { got = append(got, c) })
	var werr error
	m.WriteFile("/docs", []byte("x"), func(err error) { werr = err })
	if !errors.Is(werr, fs.ErrInvalid) {
		t.Fatalf("WriteFile over a directory err = %v, want ErrInvalid", werr)
	}
	if len(got) != 0 {
		t.Fatalf("failed WriteFile published %+v, want nothing", got)
	}
	root, _ := collectDir(m, "/")
	if len(root) != 1 || !root[0].IsDir || root[0].Name != "docs" {
		t.Fatalf("ReadDir(/) = %+v, want [docs/] untouched", root)
	}
}

func TestMemFS_SeedReturnsWriteFileError(t *testing.T) {
	m := NewMemFS()
	if err := m.Seed(map[string]string{"/docs/a.md": "a", "/b.txt": "b"}); err != nil {
		t.Fatalf("Seed of plain files: %v", err)
	}
	// "/docs" is now a directory, so writing a file there is the one failing
	// entry; Seed must hand that WriteFile error back rather than drop it.
	err := m.Seed(map[string]string{"/docs": "clobber"})
	var pe *fs.PathError
	if !errors.As(err, &pe) || pe.Path != "/docs" || !errors.Is(err, fs.ErrInvalid) {
		t.Fatalf("Seed err = %v, want the *fs.PathError for /docs wrapping ErrInvalid", err)
	}
}

func TestMemFS_PublishesChanges(t *testing.T) {
	m := NewMemFS()
	var got []FSChange
	m.Changes().Subscribe(func(c FSChange) { got = append(got, c) })
	m.WriteFile("/a.txt", []byte("x"), func(error) {})
	m.Remove("/a.txt", func(error) {})
	if len(got) != 2 || got[0].Kind != FSChangeWrite || got[1].Kind != FSChangeRemove {
		t.Fatalf("changes = %+v, want [Write, Remove]", got)
	}
}
