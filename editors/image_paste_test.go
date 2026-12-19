package editors

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// png1x1Base64 is a valid 1 by 1 PNG; data-address tests decode it to check
// the host receives the image bytes, not the address text.
const png1x1Base64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="

// TestPasteClipboardImage inserts an image embed when the clipboard holds
// an image: OnClipboardImage supplies the bytes, OnInsertImage persists
// them and returns the URL to embed (the host's storage seam — local file
// now, B2 later). The pasted image serializes as ![](url).
func TestPasteClipboardImage(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true

	var stored []byte
	var storedExt string
	e.OnClipboardImage = func() ([]byte, string, bool) {
		return []byte("PNGDATA"), "png", true
	}
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		stored, storedExt = data, ext
		return "images/pasted-1.png", nil
	}
	// Caret at end of "hello".
	leaf := LeavesInOrder(e.Doc)[0]
	end := Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}
	e.Selection = Range{Anchor: end, Focus: end}

	e.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})

	if string(stored) != "PNGDATA" || storedExt != "png" {
		t.Fatalf("OnInsertImage got (%q,%q), want (PNGDATA,png)", stored, storedExt)
	}
	if got := e.Source(); got != "hello\n\n![](images/pasted-1.png)" {
		t.Fatalf("after image paste Source = %q", got)
	}
}

// TestPasteFallsBackToTextWhenNoImage confirms text paste still works when
// the clipboard has no image (OnClipboardImage returns false).
func TestPasteFallsBackToTextWhenNoImage(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: FirstPosition(e.Doc)}

	imageChecked := false
	e.OnClipboardImage = func() ([]byte, string, bool) { imageChecked = true; return nil, "", false }
	e.OnInsertImage = func([]byte, string) (string, error) { return "x", nil }
	paste(e, "just text")

	if !imageChecked {
		t.Error("paste should consult OnClipboardImage first")
	}
	if got := e.Source(); got != "just text" {
		t.Fatalf("text paste Source = %q, want %q", got, "just text")
	}
}

// TestInsertImageBlock_GlimmerDoc verifies image insertion works on the
// GlimmerDoc flavor too (it embeds MarkdownFlavor, so satisfies the image
// interface) — not just bare MarkdownFlavor.
func TestInsertImageBlock_GlimmerDoc(t *testing.T) {
	e := NewEditorFromSource("e", "doc", NewGlimmerDocFlavor())
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{Anchor: Position{NodeID: leaf.NodeID(), Offset: 3}, Focus: Position{NodeID: leaf.NodeID(), Offset: 3}}

	e.InsertImageBlock("pic.png", "alt")
	if got := e.Source(); got != "doc\n\n![alt](pic.png)" {
		t.Fatalf("GlimmerDoc image insert Source = %q", got)
	}
}

// TestPasteDataURIStoresBytes pastes a bare base64 image data address: the
// host receives the decoded PNG bytes and the editor embeds its returned
// address as one undoable block.
func TestPasteDataURIStoresBytes(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: FirstPosition(e.Doc)}

	var stored []byte
	var storedExt string
	e.OnClipboardImage = func() ([]byte, string, bool) { return nil, "", false }
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		stored, storedExt = data, ext
		return "stored.png", nil
	}
	paste(e, "data:image/png;base64,"+png1x1Base64)

	want, err := base64.StdEncoding.DecodeString(png1x1Base64)
	if err != nil {
		t.Fatalf("test PNG constant is not valid base64: %v", err)
	}
	if string(stored) != string(want) {
		t.Fatalf("OnInsertImage got %d bytes, want the decoded PNG (%d bytes)", len(stored), len(want))
	}
	if storedExt != "png" {
		t.Fatalf("OnInsertImage ext = %q, want png", storedExt)
	}
	if got := strings.TrimSpace(e.Source()); got != "![](stored.png)" {
		t.Fatalf("after data URI paste Source = %q, want %q", got, "![](stored.png)")
	}
	if !e.Undo() {
		t.Fatal("Undo should report removing the pasted image")
	}
	if got := e.Source(); got != "" {
		t.Fatalf("after Undo Source = %q, want empty", got)
	}
}

// TestPasteMarkdownDataImageKeepsAltAndTitle confirms a lone markdown image
// around a data address keeps its alt and title on the stored address.
func TestPasteMarkdownDataImageKeepsAltAndTitle(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: FirstPosition(e.Doc)}

	var storedExt string
	e.OnClipboardImage = func() ([]byte, string, bool) { return nil, "", false }
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		storedExt = ext
		return "stored.png", nil
	}
	paste(e, `![Logo](data:image/png;base64,`+png1x1Base64+` "width=40")`)

	if storedExt != "png" {
		t.Fatalf("OnInsertImage ext = %q, want png", storedExt)
	}
	if got := strings.TrimSpace(e.Source()); got != `![Logo](stored.png "width=40")` {
		t.Fatalf("after markdown data image paste Source = %q", got)
	}
}

// TestPasteDataURIWithoutHostPastesText confirms that with no OnInsertImage
// host the data address stays clipboard text, as it did before.
func TestPasteDataURIWithoutHostPastesText(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: FirstPosition(e.Doc)}

	e.OnClipboardImage = func() ([]byte, string, bool) { return nil, "", false }
	uri := "data:image/png;base64," + png1x1Base64
	paste(e, uri)

	if got := e.Source(); got != uri {
		t.Fatalf("text paste Source = %q, want %q", got, uri)
	}
}

// TestPasteUnknownDataTypePastesText confirms an unsupported data-address
// media type is pasted as text and never reaches the image host.
func TestPasteUnknownDataTypePastesText(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: FirstPosition(e.Doc)}

	called := false
	e.OnClipboardImage = func() ([]byte, string, bool) { return nil, "", false }
	e.OnInsertImage = func([]byte, string) (string, error) {
		called = true
		return "stored.png", nil
	}
	uri := "data:image/tiff;base64,AAAA"
	paste(e, uri)

	if called {
		t.Error("unsupported data type must not call OnInsertImage")
	}
	if got := e.Source(); got != uri {
		t.Fatalf("text paste Source = %q, want %q", got, uri)
	}
}

// fakeImageImporter records the source it is asked to import and lets a test
// answer later, mirroring a host that fetches on another goroutine.
type fakeImageImporter struct {
	src  string
	done func(string, error)
}

func (f *fakeImageImporter) ImportImage(src string, done func(string, error)) {
	f.src = src
	f.done = done
}

// TestPasteRemoteImageImportsThenInserts: a pasted markdown image whose
// address is on another site is handed to the importer; nothing changes
// until the importer answers, then the stored address is inserted after the
// caret's block.
func TestPasteRemoteImageImportsThenInserts(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true

	leaf := LeavesInOrder(e.Doc)[0]
	end := Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}
	e.Selection = Range{Anchor: end, Focus: end}

	e.OnClipboardImage = func() ([]byte, string, bool) { return nil, "", false }
	imp := &fakeImageImporter{}
	e.ImageImporter = imp

	paste(e, `![Logo](https://x.test/a.png)`)

	if imp.src != "https://x.test/a.png" {
		t.Fatalf("importer got src %q, want %q", imp.src, "https://x.test/a.png")
	}
	if got := e.Source(); got != "hello" {
		t.Fatalf("before answer Source = %q, want %q", got, "hello")
	}
	if imp.done == nil {
		t.Fatal("importer was not given a done callback")
	}
	imp.done("images/a.png", nil)

	if got := e.Source(); got != "hello\n\n![Logo](images/a.png)" {
		t.Fatalf("after answer Source = %q, want %q", got, "hello\n\n![Logo](images/a.png)")
	}
}

// TestPasteRemoteImageFailureInsertsNothing: an importer failure leaves the
// document exactly as it was.
func TestPasteRemoteImageFailureInsertsNothing(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true

	leaf := LeavesInOrder(e.Doc)[0]
	end := Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}
	e.Selection = Range{Anchor: end, Focus: end}

	e.OnClipboardImage = func() ([]byte, string, bool) { return nil, "", false }
	imp := &fakeImageImporter{}
	e.ImageImporter = imp

	paste(e, `![Logo](https://x.test/a.png)`)
	imp.done("", errors.New("boom"))

	if got := e.Source(); got != "hello" {
		t.Fatalf("after failed import Source = %q, want %q", got, "hello")
	}
}

// TestPasteRemoteImageWithoutImporterPastesText: with no importer the markdown
// pastes as ordinary text, as before.
func TestPasteRemoteImageWithoutImporterPastesText(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: FirstPosition(e.Doc)}

	e.OnClipboardImage = func() ([]byte, string, bool) { return nil, "", false }
	paste(e, `![Logo](https://x.test/a.png)`)

	if got := e.Source(); got != `![Logo](https://x.test/a.png)` {
		t.Fatalf("text paste Source = %q, want %q", got, `![Logo](https://x.test/a.png)`)
	}
}

// TestPasteBareURLIsText: a bare remote URL is text and never reaches the
// importer.
func TestPasteBareURLIsText(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: FirstPosition(e.Doc)}

	imp := &fakeImageImporter{}
	e.ImageImporter = imp
	e.OnClipboardImage = func() ([]byte, string, bool) { return nil, "", false }

	paste(e, "https://x.test/a.png")

	if imp.src != "" || imp.done != nil {
		t.Error("bare URL must not call the importer")
	}
	if got := e.Source(); got != "https://x.test/a.png" {
		t.Fatalf("text paste Source = %q, want %q", got, "https://x.test/a.png")
	}
}

// TestPasteRemoteImageUndoIsOneStep: the imported image inserts as a single
// undo entry.
func TestPasteRemoteImageUndoIsOneStep(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: FirstPosition(e.Doc)}

	e.OnClipboardImage = func() ([]byte, string, bool) { return nil, "", false }
	imp := &fakeImageImporter{}
	e.ImageImporter = imp

	paste(e, `![Logo](https://x.test/a.png)`)
	if imp.done == nil {
		t.Fatal("importer was not given a done callback")
	}
	imp.done("images/a.png", nil)

	if n := len(e.History.undos[e.Author]); n != 1 {
		t.Fatalf("imported image should be ONE undo entry, got %d", n)
	}
	if !e.Undo() {
		t.Fatal("Undo should report removing the imported image")
	}
	if got := e.Source(); got != "" {
		t.Fatalf("after Undo Source = %q, want empty", got)
	}
}
