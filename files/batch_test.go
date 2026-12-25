package files

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
)

// snapshot is every file and folder of m, for comparing before and after.
func snapshot(m *MemFS) []string {
	var out []string
	for p, data := range m.files {
		out = append(out, p+"="+string(data))
	}
	for p := range m.dirs {
		out = append(out, p+"/")
	}
	slices.Sort(out)
	return out
}

func batchFS(t *testing.T) (*MemFS, *[]FSChange) {
	t.Helper()
	m := NewMemFS()
	if err := m.Seed(map[string]string{"/a.txt": "a", "/b.txt": "b", "/dir/c.txt": "c"}); err != nil {
		t.Fatal(err)
	}
	var changes []FSChange
	m.Changes().Subscribe(func(c FSChange) { changes = append(changes, c) })
	return m, &changes
}

func runBatch(t *testing.T, fsys FS, ops []BatchOp) BatchResult {
	t.Helper()
	calls := 0
	var res BatchResult
	ApplyBatch(fsys, ops, func(r BatchResult) { res, calls = r, calls+1 })
	if calls != 1 {
		t.Fatalf("done called %d times", calls)
	}
	return res
}

var goodOps = []BatchOp{
	{Kind: BatchWrite, Path: "/new/n.txt", Data: []byte("n")},
	{Kind: BatchRemove, Path: "/a.txt"},
	{Kind: BatchRename, Path: "/dir", NewPath: "/moved"},
	{Kind: BatchWrite, Path: "/moved/c.txt", Data: []byte("c2")},
}

var goodResult = []string{"//", "/b.txt=b", "/moved/", "/moved/c.txt=c2", "/new/", "/new/n.txt=n"}

// onlyFS hides MemFS's Batcher so ApplyBatch takes its one-at-a-time path.
type onlyFS struct{ FS }

func TestMemFSBatchSuccess(t *testing.T) {
	m, changes := batchFS(t)
	if res := runBatch(t, m, goodOps); res.Err != nil || len(res.PathErrs) != 0 {
		t.Fatalf("result = %+v", res)
	}
	if got := snapshot(m); !slices.Equal(got, goodResult) {
		t.Fatalf("tree = %v, want %v", got, goodResult)
	}
	if want := []FSChange{{Kind: FSChangeReload}}; !slices.Equal(*changes, want) {
		t.Fatalf("changes = %+v, want %+v", *changes, want)
	}

	m, changes = batchFS(t)
	runBatch(t, m, goodOps[:2])
	want := []FSChange{{Kind: FSChangeWrite, Path: "/new/n.txt"}, {Kind: FSChangeRemove, Path: "/a.txt"}}
	if !slices.Equal(*changes, want) {
		t.Fatalf("changes = %+v, want %+v", *changes, want)
	}
}

func TestMemFSBatchFailureAppliesNothing(t *testing.T) {
	m, changes := batchFS(t)
	before := snapshot(m)
	ops := append(slices.Clone(goodOps),
		BatchOp{Kind: BatchWrite, Path: "/new", Data: []byte("x")}, // a folder by now
		BatchOp{Kind: BatchOpKind(99), Path: "/b.txt"},
	)
	res := runBatch(t, m, ops)
	if !errors.Is(res.Err, fs.ErrInvalid) || len(res.PathErrs) != 2 || res.PathErrs["/new"] == nil || res.PathErrs["/b.txt"] == nil {
		t.Fatalf("result = %+v", res)
	}
	if got := snapshot(m); !slices.Equal(got, before) {
		t.Fatalf("tree = %v, want untouched %v", got, before)
	}
	if len(*changes) != 0 {
		t.Fatalf("changes = %+v after a failed batch", *changes)
	}
}

func TestApplyBatchFallback(t *testing.T) {
	m, _ := batchFS(t)
	if res := runBatch(t, onlyFS{m}, goodOps); res.Err != nil || len(res.PathErrs) != 0 {
		t.Fatalf("result = %+v", res)
	}
	if got := snapshot(m); !slices.Equal(got, goodResult) {
		t.Fatalf("tree = %v, want %v", got, goodResult)
	}

	m, _ = batchFS(t)
	res := runBatch(t, onlyFS{m}, []BatchOp{
		{Kind: BatchRemove, Path: "/a.txt"},
		{Kind: BatchWrite, Path: "/dir", Data: []byte("x")},
		{Kind: BatchRemove, Path: "/b.txt"},
	})
	if !errors.Is(res.Err, fs.ErrInvalid) || !errors.Is(res.PathErrs["/dir"], fs.ErrInvalid) ||
		!errors.Is(res.PathErrs["/b.txt"], ErrBatchNotAttempted) || len(res.PathErrs) != 2 {
		t.Fatalf("result = %+v", res)
	}
	// Not atomic: the op before the failure stays, the one after never ran.
	want := []string{"//", "/b.txt=b", "/dir/", "/dir/c.txt=c"}
	if got := snapshot(m); !slices.Equal(got, want) {
		t.Fatalf("tree = %v, want %v", got, want)
	}
}
