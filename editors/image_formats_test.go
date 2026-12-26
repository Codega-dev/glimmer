package editors

import (
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

type formatHost []string

func (formatHost) ImageFolders() []ImageFolder { return nil }
func (formatHost) ImageRenamable(string) bool  { return false }
func (formatHost) ImageMissing(string) bool    { return false }
func (h formatHost) ImageFormats() []string    { return h }

// The pickers offer what the host stores, and everything for a host that does not
// say.
func TestImagePickersOfferWhatTheHostStores(t *testing.T) {
	e := NewEditorFromSource("e", "x", MarkdownFlavor{})
	for _, h := range []ImageDialogHost{nil, formatHost(nil), formatHost{""}} {
		e.ImageDialogHost = h
		if got := e.imageFileFilters(); len(got) != 2 || !slices.Contains(got[0].Patterns, "*.svg") {
			t.Errorf("with %#v: %+v", h, got)
		}
	}
	e.ImageDialogHost = formatHost{"png", ".GIF", "jpeg", "jpg", "png"}
	if got := e.imageFileFilters(); len(got) != 1 || !slices.Equal(got[0].Patterns, []string{"*.png", "*.gif", "*.jpg", "*.jpeg"}) {
		t.Errorf("with a host that says: %+v", got)
	}
}

// Paste and drop take the same formats as the pickers.
func TestOnlyFormatsTheHostStoresReachIt(t *testing.T) {
	e := NewEditorFromSource("e", "x", MarkdownFlavor{})
	var stored []string
	e.OnInsertImage = func(_ []byte, ext string) (string, error) {
		stored = append(stored, ext)
		return "stored." + ext, nil
	}
	e.ImageDialogHost = formatHost{"png", "jpg"}
	clip := ""
	e.OnClipboardImage = func() ([]byte, string, bool) { return []byte{1}, clip, true }
	drop := func(names ...string) bool {
		ev := &core.FileDropEvent{}
		for _, name := range names {
			ev.Files = append(ev.Files, core.DroppedFile{Name: name, Data: []byte{1}})
		}
		e.DropFiles(ev)
		return ev.Handled
	}
	if clip = "bmp"; e.pasteClipboardImage() {
		t.Error("a bmp was pasted")
	}
	if clip = "png"; !e.pasteClipboardImage() {
		t.Error("a png was not pasted")
	}
	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: LastPosition(e.Doc)}
	was := e.Source()
	if !e.pasteImageSource("data:image/svg+xml;base64,PHN2Zy8+") || e.Source() != was {
		t.Errorf("after an svg address over a selection: %q, want %q", e.Source(), was)
	}
	if drop("a.svg") {
		t.Error("a drop of an svg was handled")
	}
	if !drop("a.svg", "B.JPEG") {
		t.Error("a drop with a jpeg was not handled")
	}
	if !slices.Equal(stored, []string{"png", "jpg"}) {
		t.Errorf("the host got %q", stored)
	}
}
