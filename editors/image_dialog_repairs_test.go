package editors

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/files"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The repair and auto-open tests share the fixture from image_dialog_test.go
// (newImageDialogEditor, openImageDialog, fakeImageHost, firstImageEmbed) and
// png1x1Base64 / fakeImageImporter from image_paste_test.go. They are laid out
// at 600x400 with the dialog closed in t.Cleanup.

// tapNoticeAction lays the notice out so its action button exists (the button
// is built during Layout from ActionLabel), then clicks it. It fails when
// ActionLabel is empty: no action button exists then.
func tapNoticeAction(t *testing.T, d *ImageDialog) {
	t.Helper()
	if d.notice.ActionLabel == "" {
		t.Fatal("notice has no ActionLabel, so no action button exists")
	}
	d.notice.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 60})
	for _, c := range d.notice.Children() {
		if b, ok := c.(*inputs.Button); ok && b.Text == d.notice.ActionLabel {
			b.TriggerClick()
			return
		}
	}
	t.Fatalf("notice shows no action button for %q", d.notice.ActionLabel)
}

// dataImageURI is the inline image the repair tests open on: png1x1Base64 as
// a data address, the shape parseImageDataURI accepts.
const dataImageURI = "data:image/png;base64," + png1x1Base64

// mustPNG1x1 decodes png1x1Base64 into bytes, failing on an unexpected
// payload.
func mustPNG1x1(t *testing.T) []byte {
	t.Helper()
	data, ext, ok := parseImageDataURI(dataImageURI)
	if !ok {
		t.Fatal("dataImageURI is not a parseable data address")
	}
	if ext != "png" {
		t.Fatalf("dataImageURI ext = %q, want png", ext)
	}
	return data
}

// installShotDispatcher installs a throwaway dispatcher with an overlay layer
// for the test: a modal pushed with no dispatcher would be dropped. It returns
// the previous active dispatcher so the caller can restore it.
func installShotDispatcher(t *testing.T) *dispatch.Dispatcher {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachOverlayLayer(overlay.NewLayer())
	return dispatch.SetActiveDispatcher(d)
}

// newPagedImageEditor parents e under a laid-out container, so
// core.RootOf(e) != e and the dialog may auto-open on a paste or drop.
func newPagedImageEditor(t *testing.T, e *Editor) {
	t.Helper()
	host := inputs.NewContainer("paste-host")
	host.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	host.AddChild(e)
	host.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
}

// captureReplacePicker subscribes to the picker the Replace… action publishes
// and returns a function that hands the picker it captured to fn, failing when
// the action published none. The teardown it returns disposes the picker.
func captureReplacePicker(t *testing.T, fn func(*files.OpenFileDialog)) func() {
	t.Helper()
	var picker *files.OpenFileDialog
	unsub := replaceImagePicker.Subscribe(func(p *files.OpenFileDialog) { picker = p })
	return func() {
		unsub()
		if picker == nil {
			t.Fatal("the Replace… action published no file picker")
		}
		fn(picker)
		picker.Dispose()
	}
}

// tapReplaceOpen picks the file in the picker and presses Open: the picker is
// walked to dir, its name field names the file, and the Open button commits.
// It fails when the button is dead or the name unresolved (the picker refuses
// the file), so a repair that never reached OnInsertImage is reported here and
// not further down. The picker's own close is not the check: accept runs
// OnAccept before it closes the frame, and this test's OnAccept disposes the
// picker in place.
func tapReplaceOpen(t *testing.T, picker *files.OpenFileDialog, dir, name string) {
	t.Helper()
	picker.Navigate(dir)
	nameInput := core.FindByID(picker, picker.ID()+".name").(*inputs.TextInput)
	nameInput.SetText(name)
	openBtn := core.FindByID(picker, picker.ID()+".open").(*inputs.Button)
	if !openBtn.Enabled {
		t.Fatalf("the picker's Open button is dead for %s", name)
	}
	openBtn.TriggerClick()
	if nameInput.ErrorText() != "" {
		t.Fatalf("the picker refused %s: %s", name, nameInput.ErrorText())
	}
}

// TestStoreInlineImageAsFile: the notice on a data: address offers "Store as a
// file"; the action hands the decoded bytes to OnInsertImage, the answered
// address replaces the image's, and one Undo restores the data address.
func TestStoreInlineImageAsFile(t *testing.T) {
	var storedData []byte
	var storedExt string
	host := func(data []byte, ext string) (string, error) {
		storedData, storedExt = data, ext
		return "stored.png", nil
	}
	// The notice is built when the dialog opens, so the storage seam must be
	// wired before the open for the action to be offered.
	e := newImageDialogEditor(t, "![Chart]("+dataImageURI+")", nil)
	e.OnInsertImage = host
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	if got, want := d.notice.Severity, inputs.NoticeInfo; got != want {
		t.Errorf("notice severity = %v, want %v", got, want)
	}
	if got, want := d.notice.BodyText(), "This image is stored inside the page."; got != want {
		t.Errorf("notice body = %q, want %q", got, want)
	}
	if got, want := d.notice.ActionLabel, "Store as a file"; got != want {
		t.Fatalf("action label = %q, want %q", got, want)
	}
	tapNoticeAction(t, d)

	if got, want := e.Source(), "![Chart](stored.png)"; got != want {
		t.Fatalf("after the action Source = %q, want %q", got, want)
	}
	if string(storedData) != string(mustPNG1x1(t)) {
		t.Errorf("OnInsertImage got %d bytes, want the decoded PNG (%d bytes)", len(storedData), len(mustPNG1x1(t)))
	}
	if storedExt != "png" {
		t.Errorf("OnInsertImage ext = %q, want png", storedExt)
	}
	if !e.Undo() {
		t.Fatal("Undo returned false")
	}
	if got := e.Source(); got != "![Chart]("+dataImageURI+")" {
		t.Errorf("after one Undo Source = %q, want the data address", got)
	}
}

// TestStoreInlineImageWithoutHostHasNoAction: with OnInsertImage nil there is
// no way to store the inline image, so the notice carries no action button.
func TestStoreInlineImageWithoutHostHasNoAction(t *testing.T) {
	e := newImageDialogEditor(t, "![Chart]("+dataImageURI+")", nil)
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	if got, want := d.notice.ActionLabel, ""; got != want {
		t.Errorf("action label = %q, want empty with no OnInsertImage", got)
	}
	d.notice.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 60})
	for _, c := range d.notice.Children() {
		if b, ok := c.(*inputs.Button); ok {
			t.Errorf("notice built an action button (%q) with no OnInsertImage", b.Text)
		}
	}
}

// TestImportRemoteImageReplacesAddress: the notice on a remote address offers
// "Import a copy" when an ImageImporter is set; the action hands the address
// to the importer, and the stored address it answers with replaces the
// image's in one undo step.
func TestImportRemoteImageReplacesAddress(t *testing.T) {
	imp := &fakeImageImporter{}
	e := newImageDialogEditor(t, "![Logo](https://other.example/logo.png)", nil)
	e.ImageImporter = imp
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	if got, want := d.notice.Severity, inputs.NoticeWarning; got != want {
		t.Errorf("notice severity = %v, want %v", got, want)
	}
	if got, want := d.notice.BodyText(), "This image is on another site, so it may not show for other readers."; got != want {
		t.Errorf("notice body = %q, want %q", got, want)
	}
	if got, want := d.notice.ActionLabel, "Import a copy"; got != want {
		t.Fatalf("action label = %q, want %q", got, want)
	}
	tapNoticeAction(t, d)

	if imp.src != "https://other.example/logo.png" {
		t.Fatalf("importer asked for %q", imp.src)
	}
	if imp.done == nil {
		t.Fatal("importer was never given its done callback")
	}
	// Nothing changes before the importer answers.
	if got, want := e.Source(), "![Logo](https://other.example/logo.png)"; got != want {
		t.Fatalf("before the answer Source = %q, want %q", got, want)
	}
	imp.done("stored/logo.png", nil)

	if got, want := e.Source(), "![Logo](stored/logo.png)"; got != want {
		t.Fatalf("after the import Source = %q, want %q", got, want)
	}
	if !e.Undo() {
		t.Fatal("Undo returned false")
	}
	if got := e.Source(); got != "![Logo](https://other.example/logo.png)" {
		t.Errorf("after one Undo Source = %q, want the remote address", got)
	}
}

// TestImportRemoteImageErrorShowsNotice: a failed import turns the notice body
// into the error and drops the action, leaving the image's address alone.
func TestImportRemoteImageErrorShowsNotice(t *testing.T) {
	imp := &fakeImageImporter{}
	e := newImageDialogEditor(t, "![Logo](https://other.example/logo.png)", nil)
	e.ImageImporter = imp
	d := openImageDialog(t, e, firstImageEmbed(t, e))
	tapNoticeAction(t, d)

	if imp.done == nil {
		t.Fatal("importer never answered")
	}
	imp.done("", errors.New("host unreachable"))

	if got, want := d.notice.Severity, inputs.NoticeError; got != want {
		t.Errorf("notice severity = %v, want %v", got, want)
	}
	if got, want := d.notice.BodyText(), "Couldn't import the image: host unreachable"; got != want {
		t.Errorf("notice body = %q, want %q", got, want)
	}
	if got := d.notice.ActionLabel; got != "" {
		t.Errorf("action label = %q, want empty after a failed import", got)
	}
	if got, want := e.Source(), "![Logo](https://other.example/logo.png)"; got != want {
		t.Errorf("Source = %q, want the remote address untouched", got)
	}
}

// TestReplaceMissingImage: the notice on a missing image offers "Replace…";
// the action opens the same file picker as the Insert Image command, and the
// picked file's bytes go to OnInsertImage whose answered address replaces the
// image's.
func TestReplaceMissingImage(t *testing.T) {
	prev := installShotDispatcher(t)
	defer dispatch.SetActiveDispatcher(prev)

	dir := t.TempDir()
	pngPath := filepath.Join(dir, "replacement.png")
	png := mustPNG1x1(t)
	if err := os.WriteFile(pngPath, png, 0o600); err != nil {
		t.Fatalf("write test image: %v", err)
	}

	var storedData []byte
	e := newImageDialogEditor(t, "![Logo](images/logo.png)", fakeImageHost{renamable: true, missing: true})
	// The notice is built when the dialog opens, so the storage seam must be
	// wired before the open for the action to be offered.
	e.OnInsertImage = func(data []byte, _ string) (string, error) {
		storedData = data
		return "images/replacement.png", nil
	}
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	if got, want := d.notice.Severity, inputs.NoticeError; got != want {
		t.Errorf("notice severity = %v, want %v", got, want)
	}
	if got, want := d.notice.BodyText(), "No image at images/logo.png."; got != want {
		t.Errorf("notice body = %q, want %q", got, want)
	}
	if got, want := d.notice.ActionLabel, "Replace…"; got != want {
		t.Fatalf("action label = %q, want %q", got, want)
	}
	// Drive the picker's accept with the temp png the way picking the file
	// in the dialog does. The picker arrives through the publisher the repair
	// uses to hand it over.
	done := captureReplacePicker(t, func(picker *files.OpenFileDialog) {
		tapReplaceOpen(t, picker, dir, "replacement.png")
	})
	tapNoticeAction(t, d)
	done()

	if string(storedData) != string(png) {
		t.Fatalf("OnInsertImage got %d bytes, want the picked png (%d bytes)", len(storedData), len(png))
	}
	if got, want := e.Source(), "![Logo](images/replacement.png)"; got != want {
		t.Fatalf("after the replacement Source = %q, want %q", got, want)
	}
	if !e.Undo() {
		t.Fatal("Undo returned false")
	}
	if got := e.Source(); got != "![Logo](images/logo.png)" {
		t.Errorf("after one Undo Source = %q, want the missing address", got)
	}
}

// TestPasteImageOpensDialog: a clipboard image paste in an editor that is part
// of a page leaves the image dialog open on the new image.
func TestPasteImageOpensDialog(t *testing.T) {
	prev := installShotDispatcher(t)
	defer dispatch.SetActiveDispatcher(prev)

	e := newImageDialogEditor(t, "a\n\nb", nil)
	newPagedImageEditor(t, e)
	e.OnClipboardImage = func() ([]byte, string, bool) {
		return []byte("PNGDATA"), "png", true
	}
	e.OnInsertImage = func([]byte, string) (string, error) {
		return "stored-paste.png", nil
	}
	if !e.pasteClipboardImage() {
		t.Fatal("pasteClipboardImage returned false")
	}
	if e.imageDialog == nil {
		t.Fatal("the paste did not open the image dialog")
	}
	eb := firstImageEmbed(t, e)
	if e.imageDialog.nodeID != eb.NodeID() {
		t.Errorf("dialog opened on %q, want the new image %q", e.imageDialog.nodeID, eb.NodeID())
	}
}

// TestDropOneImageOpensDialog: a drop that inserted exactly one image opens
// the image dialog on it.
func TestDropOneImageOpensDialog(t *testing.T) {
	prev := installShotDispatcher(t)
	defer dispatch.SetActiveDispatcher(prev)

	e := newImageDialogEditor(t, "a\n\nb", nil)
	newPagedImageEditor(t, e)
	e.OnInsertImage = func([]byte, string) (string, error) {
		return "stored-drop.png", nil
	}
	ev := &core.FileDropEvent{
		Pos:   render.Point{X: e.Bounds().X + 4, Y: e.Bounds().Y + 4},
		Files: []core.DroppedFile{{Name: "x.png", Data: []byte("PNG")}},
	}
	e.DropFiles(ev)

	if !ev.Handled {
		t.Fatal("drop should be handled")
	}
	if e.imageDialog == nil {
		t.Fatal("a one-image drop did not open the image dialog")
	}
	eb := firstImageEmbed(t, e)
	if e.imageDialog.nodeID != eb.NodeID() {
		t.Errorf("dialog opened on %q, want the new image %q", e.imageDialog.nodeID, eb.NodeID())
	}
}

// TestDropTwoImagesOpensNoDialog: a drop of several images opens nothing — the
// dialog follows a single image only.
func TestDropTwoImagesOpensNoDialog(t *testing.T) {
	prev := installShotDispatcher(t)
	defer dispatch.SetActiveDispatcher(prev)

	e := newImageDialogEditor(t, "a\n\nb", nil)
	newPagedImageEditor(t, e)
	e.OnInsertImage = func([]byte, string) (string, error) {
		return "stored-drop.png", nil
	}
	ev := &core.FileDropEvent{
		Pos: render.Point{X: e.Bounds().X + 4, Y: e.Bounds().Y + 4},
		Files: []core.DroppedFile{
			{Name: "x.png", Data: []byte("PNG1")},
			{Name: "y.png", Data: []byte("PNG2")},
		},
	}
	e.DropFiles(ev)

	if !ev.Handled {
		t.Fatal("drop should be handled")
	}
	if e.imageDialog != nil {
		t.Fatal("a several-image drop must not open the image dialog")
	}
}

// TestBareEditorPasteOpensNoDialog: a bare editor (no parent) is not part of a
// page, so a clipboard image paste opens nothing.
func TestBareEditorPasteOpensNoDialog(t *testing.T) {
	prev := installShotDispatcher(t)
	defer dispatch.SetActiveDispatcher(prev)

	e := newImageDialogEditor(t, "a", nil)
	e.OnClipboardImage = func() ([]byte, string, bool) {
		return []byte("PNGDATA"), "png", true
	}
	e.OnInsertImage = func([]byte, string) (string, error) {
		return "stored-paste.png", nil
	}
	if !e.pasteClipboardImage() {
		t.Fatal("pasteClipboardImage returned false")
	}
	if e.imageDialog != nil {
		t.Fatal("a bare editor's paste must not open the image dialog")
	}
}
