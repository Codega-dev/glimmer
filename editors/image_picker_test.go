package editors

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/files"
)

// TestPickedImageGoesThroughOnInsertImage picks an uppercase-extension PNG
// file: the host receives its bytes and the normalized "png" extension, and
// the editor embeds the address the host returned.
func TestPickedImageGoesThroughOnInsertImage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.PNG")
	data := []byte("\x89PNG\r\n\x1a\npicked-image-bytes")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write test image: %v", err)
	}

	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)

	var stored []byte
	var storedExt string
	e.OnInsertImage = func(b []byte, ext string) (string, error) {
		stored, storedExt = b, ext
		return "images/x.png", nil
	}
	e.insertPickedImage(files.FileEntry{Path: path, Name: "x.PNG", Size: int64(len(data))})

	if string(stored) != string(data) {
		t.Fatalf("OnInsertImage got %q, want %q", stored, data)
	}
	if storedExt != "png" {
		t.Fatalf("OnInsertImage ext = %q, want png", storedExt)
	}
	if got := strings.TrimSpace(e.Source()); got != "![](images/x.png)" {
		t.Fatalf("picked image Source = %q, want %q", got, "![](images/x.png)")
	}
}

// TestPickedImageWithoutHostEmbedsPath confirms the picker still embeds the
// picked file's path directly when no OnInsertImage host is wired.
func TestPickedImageWithoutHostEmbedsPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.PNG")
	if err := os.WriteFile(path, []byte("png"), 0o600); err != nil {
		t.Fatalf("write test image: %v", err)
	}

	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.insertPickedImage(files.FileEntry{Path: path, Name: "x.PNG", Size: 3})

	want := "![](" + path + ")"
	if got := strings.TrimSpace(e.Source()); got != want {
		t.Fatalf("picked image Source = %q, want %q", got, want)
	}
}

// TestPickedNonImageInsertsNothing confirms a non-image pick never reads the
// file or calls the image host, and leaves the document unchanged.
func TestPickedNonImageInsertsNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	data := []byte("hello")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	called := false
	e.OnInsertImage = func([]byte, string) (string, error) {
		called = true
		return "images/notes.png", nil
	}
	e.insertPickedImage(files.FileEntry{Path: path, Name: "notes.txt", Size: int64(len(data))})

	if called {
		t.Error("non-image pick must not call OnInsertImage")
	}
	if got := e.Source(); got != "" {
		t.Fatalf("document after non-image pick = %q, want empty", got)
	}
}

// TestReplaceImageAddress rewrites only the two images whose url is the old
// address, and one Undo restores both at once.
func TestReplaceImageAddress(t *testing.T) {
	src := "![a](images/a.png)\n\n![b](images/a.png)\n\n![c](images/b.png)"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)

	if n := e.ReplaceImageAddress("images/a.png", "images/a_1.png"); n != 2 {
		t.Fatalf("ReplaceImageAddress returned %d, want 2", n)
	}
	want := "![a](images/a_1.png)\n\n![b](images/a_1.png)\n\n![c](images/b.png)"
	if got := e.Source(); got != want {
		t.Fatalf("after ReplaceImageAddress Source = %q, want %q", got, want)
	}
	if !e.Undo() {
		t.Fatal("Undo should report restoring the replaced image addresses")
	}
	if got := e.Source(); got != src {
		t.Fatalf("after Undo Source = %q, want %q", got, src)
	}
}
