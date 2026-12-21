package mainwindow

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/ricochet2200/glimmer/core"
)

func TestReadDroppedFSReadsRootFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"b.txt":     &fstest.MapFile{Data: []byte("bee")},
		"a.png":     &fstest.MapFile{Data: []byte("ay")},
		"dir/c.png": &fstest.MapFile{Data: []byte("see")},
	}
	got := readDroppedFS(fsys, 1024)
	if len(got) != 2 {
		t.Fatalf("got %d files, want 2: %+v", len(got), got)
	}
	if got[0].Name != "a.png" || string(got[0].Data) != "ay" || got[0].Err != nil {
		t.Errorf("first = %+v, want a.png with ay and no error", got[0])
	}
	if got[1].Name != "b.txt" || string(got[1].Data) != "bee" || got[1].Err != nil {
		t.Errorf("second = %+v, want b.txt with bee and no error", got[1])
	}
}

func TestReadDroppedFSRefusesLargeFile(t *testing.T) {
	fsys := fstest.MapFS{
		"big.bin": &fstest.MapFile{Data: []byte("12345")},
	}
	got := readDroppedFS(fsys, 4)
	if len(got) != 1 {
		t.Fatalf("got %d files, want 1: %+v", len(got), got)
	}
	if !errors.Is(got[0].Err, core.ErrDroppedFileTooLarge) {
		t.Errorf("Err = %v, want ErrDroppedFileTooLarge", got[0].Err)
	}
	if got[0].Data != nil {
		t.Errorf("Data = %q, want nil", got[0].Data)
	}
}
