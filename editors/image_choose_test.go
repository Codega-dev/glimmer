package editors

import (
	"slices"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/browser"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// fakeChooser stands in for the platform's file chooser and keeps what it was asked.
type fakeChooser struct {
	asked  []browser.FileRequest
	answer func([]browser.File)
}

func installFakeChooser(t *testing.T) *fakeChooser {
	t.Helper()
	c := &fakeChooser{}
	browser.SetFileChooser(func(req browser.FileRequest, done func([]browser.File)) {
		c.asked = append(c.asked, req)
		c.answer = done
	})
	t.Cleanup(func() { browser.SetFileChooser(nil) })
	return c
}

// The Image button asks with the platform's chooser where there is one, and the
// chosen file goes where a pasted one does, in the editor's next Update. It used to
// open glimmer's own file list, which in a browser has no disk to read.
func TestImageButtonUsesThePlatformsChooser(t *testing.T) {
	c := installFakeChooser(t)
	d, root, tb, e := toolbarOverEditor(t, "one\n\ntwo")
	var stored []string
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		stored = append(stored, ext+":"+string(data))
		return "images/a.png", nil
	}
	tb.Update()

	clickCommand(t, d, root, tb, "Image")
	if len(c.asked) != 1 {
		t.Fatalf("the chooser was asked %d times, want once", len(c.asked))
	}
	if req := c.asked[0]; !slices.Contains(req.Accept, ".png") || req.Multiple || req.MaxBytes != maxImageFileBytes {
		t.Errorf("the chooser was asked for %+v", req)
	}
	if d.Focused() != core.Widget(e) {
		t.Errorf("focus is on %v, want the document", d.Focused())
	}

	// Cancelled: no answer comes. The next one is asked for all the same.
	clickCommand(t, d, root, tb, "Image")
	if len(c.asked) != 2 {
		t.Fatalf("the chooser was asked %d times, want twice", len(c.asked))
	}
	c.answer([]browser.File{{Name: "Pier.PNG", Data: []byte("bytes")}})
	if len(stored) != 0 {
		t.Error("the image was stored outside of the editor's Update")
	}
	e.Update()
	if !slices.Equal(stored, []string{"png:bytes"}) {
		t.Errorf("OnInsertImage got %q", stored)
	}
	if got, want := strings.TrimSpace(e.Source()), "one\n\n![](images/a.png)\n\ntwo"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

// What a drop would not bring in does not come in from the chooser either.
func TestChosenFileThatIsNotTaken(t *testing.T) {
	c := installFakeChooser(t)
	e := NewEditorFromSource("e", "one", MarkdownFlavor{})
	defer e.Close()
	e.OnInsertImage = func([]byte, string) (string, error) {
		t.Error("the host was given the file")
		return "x.png", nil
	}
	choose := func(f browser.File) {
		e.openImageCommand()
		c.answer([]browser.File{f})
	}
	choose(browser.File{Name: "notes.txt", Data: []byte("a")})
	e.Update()
	choose(browser.File{Name: "large.png", Err: browser.ErrFileTooLarge})
	e.Update()
	choose(browser.File{Name: "late.png", Data: []byte("a")})
	e.SetEditable(false)
	e.Update()
	if got := strings.TrimSpace(e.Source()); got != "one" {
		t.Errorf("Source = %q, want it as it was", got)
	}
}

// A chooser gives bytes and no path, so without a host to store them the Image
// button is off, but for the image that is selected.
func TestImageButtonWithoutAHostToStore(t *testing.T) {
	enabled := func(e *Editor) bool {
		for _, cmd := range e.Flavor.Commands() {
			if cmd.Label == "Image" {
				return cmd.IsEnabled(e)
			}
		}
		t.Fatal("no Image command")
		return false
	}
	e := NewEditorFromSource("e", "one\n\n![](a.png)", MarkdownFlavor{})
	defer e.Close()
	if !enabled(e) {
		t.Error("off without a chooser, where glimmer's own dialog gives a path")
	}
	installFakeChooser(t)
	if enabled(e) {
		t.Error("on with nothing to do with the file")
	}
	e.SelectEmbed(firstImageEmbed(t, e).NodeID())
	if !enabled(e) {
		t.Error("off for the selected image, which it edits")
	}
}

// Replace… on a missing image asks with the same chooser.
func TestReplaceMissingImageUsesThePlatformsChooser(t *testing.T) {
	prev := installShotDispatcher(t)
	defer dispatch.SetActiveDispatcher(prev)
	c := installFakeChooser(t)
	e := newImageDialogEditor(t, "![Logo](images/logo.png)", fakeImageHost{renamable: true, missing: true})
	e.OnInsertImage = func([]byte, string) (string, error) { return "images/new.png", nil }
	d := openImageDialog(t, e, firstImageEmbed(t, e))
	tapNoticeAction(t, d)
	if c.answer == nil {
		t.Fatal("the chooser was not asked")
	}
	c.answer([]browser.File{{Name: "new.png", Data: []byte("a")}})
	e.Update()
	if got, want := e.Source(), "![Logo](images/new.png)"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}
