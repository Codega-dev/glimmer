package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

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
