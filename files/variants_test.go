package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestFileExplorerVariantsPinRowChrome(t *testing.T) {
	fe := NewFileExplorer("fe")
	if !fe.MinimalChrome || !fe.IndentGuides {
		t.Fatalf("constructor default drifted from Tree: minimal=%v guides=%v", fe.MinimalChrome, fe.IndentGuides)
	}
	if err := catalog.ApplyVariant(fe, "FileExplorer", "List"); err != nil {
		t.Fatal(err)
	}
	if fe.MinimalChrome || fe.IndentGuides {
		t.Errorf("List: minimal=%v guides=%v, want both off", fe.MinimalChrome, fe.IndentGuides)
	}
	if err := catalog.ApplyVariant(fe, "FileExplorer", "Tree"); err != nil {
		t.Fatal(err)
	}
	if !fe.MinimalChrome || !fe.IndentGuides {
		t.Errorf("List -> Tree must restore the resting look: minimal=%v guides=%v", fe.MinimalChrome, fe.IndentGuides)
	}
}

func TestOpenFileDialogVariantsPinMode(t *testing.T) {
	want := map[string]FileDialogMode{
		"FilesOnly":   DialogFilesOnly,
		"DirsOnly":    DialogDirsOnly,
		"FilesOrDirs": DialogFilesOrDirs,
	}
	for name, mode := range want {
		d := NewOpenFileDialog("d")
		d.Mode = DialogFilesOrDirs
		if name == "FilesOrDirs" {
			d.Mode = DialogDirsOnly // start elsewhere so the pin has to move it
		}
		if err := catalog.ApplyVariant(d, "OpenFileDialog", name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if d.Mode != mode {
			t.Errorf("%s: Mode=%v, want %v", name, d.Mode, mode)
		}
	}
}
