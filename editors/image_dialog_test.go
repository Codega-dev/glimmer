package editors

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// fakeImageHost is the test host: it offers two locations and answers
// renamable / missing from its fields.
type fakeImageHost struct {
	renamable bool
	missing   bool
}

func (h fakeImageHost) ImageFolders() []ImageFolder {
	return []ImageFolder{
		{Label: "This page", Prefix: "images/"},
		{Label: "Shared", Prefix: "/images/"},
	}
}

func (h fakeImageHost) ImageRenamable(string) bool { return h.renamable }
func (h fakeImageHost) ImageMissing(string) bool   { return h.missing }

// newImageDialogEditor builds a markdown editor laid out at 600x400 with host
// as its ImageDialogHost, and closes any dialog it opens afterwards. It sets a
// theme because headless layout and paint read tokens: an empty theme leaves
// the spacing grid at zero and the dialog collapses. editors cannot import
// themes (themes imports editors), so it reuses the active theme when one is
// set and otherwise installs a minimal one with a non-zero spacing grid.
func newImageDialogEditor(t *testing.T, src string, host ImageDialogHost) *Editor {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	if prev.Tokens.SpacingBase == 0 {
		theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	}
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.ImageDialogHost = host
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	t.Cleanup(func() {
		if e.imageDialog != nil {
			e.imageDialog.Close()
			e.imageDialog = nil
		}
	})
	return e
}

// firstImageEmbed returns the document's first image embed.
func firstImageEmbed(t *testing.T, e *Editor) *EmbedNode {
	t.Helper()
	for _, leaf := range LeavesInOrder(e.Doc) {
		if eb, ok := leaf.(*EmbedNode); ok && eb.Kind() == "image" {
			return eb
		}
	}
	t.Fatal("document has no image embed")
	return nil
}

// openImageDialog opens the dialog on eb and returns it, failing when it
// refused.
func openImageDialog(t *testing.T, e *Editor, eb *EmbedNode) *ImageDialog {
	t.Helper()
	if !e.OpenImageDialog(eb.NodeID()) {
		t.Fatal("OpenImageDialog returned false")
	}
	if e.imageDialog == nil {
		t.Fatal("OpenImageDialog left imageDialog nil")
	}
	return e.imageDialog
}

// imageCommand returns the markdown toolbar's Image command.
func imageCommand(t *testing.T) Command {
	t.Helper()
	for _, c := range (MarkdownFlavor{}).Commands() {
		if c.Label == "Image" {
			return c
		}
	}
	t.Fatal("no Image command in MarkdownFlavor.Commands()")
	return Command{}
}

func TestImageDialogShowsFields(t *testing.T) {
	e := newImageDialogEditor(t, `![Logo](images/logo.png "width=120")`, fakeImageHost{renamable: true})
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	if got, want := d.alt.Text(), "Logo"; got != want {
		t.Errorf("alt = %q, want %q", got, want)
	}
	if got, want := d.name.Text(), "logo.png"; got != want {
		t.Errorf("name = %q, want %q", got, want)
	}
	if got, want := d.folder.Value(), "images/"; got != want {
		t.Errorf("folder = %q, want %q", got, want)
	}
	if got, want := d.width.Text(), "120"; got != want {
		t.Errorf("width = %q, want %q", got, want)
	}
	if !d.apply.Enabled {
		t.Error("Apply is disabled on a valid image")
	}
	if d.notice.IsVisible() {
		t.Error("notice is visible for an image the host reports present")
	}
	if d.address.IsVisible() {
		t.Error("address is visible for a relative image")
	}
	if !d.name.Enabled || !d.folder.Enabled() {
		t.Error("name or location is disabled although the host allows a rename")
	}
}

func TestImageDialogApplyIsOneUndo(t *testing.T) {
	const src = `![Logo](images/logo.png "width=120")`
	e := newImageDialogEditor(t, src, fakeImageHost{renamable: true})
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	d.alt.SetText("New")
	d.width.SetText("200")
	if !d.apply.Enabled {
		t.Fatal("Apply is disabled on valid fields")
	}
	d.apply.TriggerClick()

	if got, want := e.Source(), `![New](images/logo.png "width=200")`; got != want {
		t.Fatalf("after Apply Source = %q, want %q", got, want)
	}
	if !e.Undo() {
		t.Fatal("Undo returned false")
	}
	if got := e.Source(); got != src {
		t.Errorf("after one Undo Source = %q, want %q", got, src)
	}
}

func TestImageDialogRenamePublishesAddressChange(t *testing.T) {
	e := newImageDialogEditor(t, "![Logo](images/logo.png)", fakeImageHost{renamable: true})
	var events []ImageAddressChangedEvent
	unsub := e.SubscribeImageAddressChanged(func(ev ImageAddressChangedEvent) {
		events = append(events, ev)
	})
	defer unsub()

	d := openImageDialog(t, e, firstImageEmbed(t, e))
	d.folder.SetValue("/images/")
	d.apply.TriggerClick()

	if got, want := e.Source(), "![Logo](/images/logo.png)"; got != want {
		t.Fatalf("Source = %q, want %q", got, want)
	}
	if len(events) != 1 {
		t.Fatalf("got %d address events, want 1", len(events))
	}
	if events[0].Old != "images/logo.png" || events[0].New != "/images/logo.png" {
		t.Errorf("event = %+v, want Old \"images/logo.png\" New \"/images/logo.png\"", events[0])
	}
}

func TestImageDialogNameLockedWhenNotRenamable(t *testing.T) {
	e := newImageDialogEditor(t, "![Logo](images/logo.png)", fakeImageHost{})
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	const helper = "Only an image that hasn't been saved yet can be renamed."
	if d.name.Enabled {
		t.Error("name is enabled although the host refuses the rename")
	}
	if got := d.name.HelperText(); got != helper {
		t.Errorf("name helper = %q, want %q", got, helper)
	}
	if d.folder.Enabled() {
		t.Error("location is enabled although the host refuses the rename")
	}
	// The locked fields still let alt text and width be edited.
	d.name.SetText("other.png")
	d.alt.SetText("New")
	if !d.apply.Enabled {
		t.Fatal("Apply is disabled with only a locked name changed")
	}
	d.apply.TriggerClick()
	if got, want := e.Source(), "![New](images/logo.png)"; got != want {
		t.Errorf("Source = %q, want %q (a locked name must not be written)", got, want)
	}
}

func TestImageDialogRejectsBadName(t *testing.T) {
	e := newImageDialogEditor(t, "![Logo](images/logo.png)", fakeImageHost{renamable: true})
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	for _, bad := range []string{"a/b.png", "logo.jpg", "", ".", "..", "a\\b.png", "a\x00.png"} {
		d.name.SetText(bad)
		if d.apply.Enabled {
			t.Errorf("Apply is enabled with name %q", bad)
		}
		if d.name.ErrorText() == "" {
			t.Errorf("name %q shows no error text", bad)
		}
	}
	d.name.SetText("logo-2.png")
	if !d.apply.Enabled {
		t.Error("Apply is disabled with a valid name")
	}
}

func TestImageDialogHoverTitleDisablesWidth(t *testing.T) {
	const src = `![Logo](images/logo.png "A hover caption")`
	e := newImageDialogEditor(t, src, fakeImageHost{renamable: true})
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	const helper = "This image's title is hover text, so it has no width."
	if d.width.Enabled {
		t.Error("width is enabled although the title is hover text")
	}
	if got := d.width.HelperText(); got != helper {
		t.Errorf("width helper = %q, want %q", got, helper)
	}
	if got := d.width.Text(); got != "" {
		t.Errorf("width = %q, want empty", got)
	}
	d.alt.SetText("New")
	d.apply.TriggerClick()
	if got, want := e.Source(), `![New](images/logo.png "A hover caption")`; got != want {
		t.Errorf("Source = %q, want %q (the hover title must survive)", got, want)
	}
}

func TestImageDialogKeepsHeight(t *testing.T) {
	e := newImageDialogEditor(t, `![Logo](images/logo.png "width=10 height=20")`, fakeImageHost{renamable: true})
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	if got, want := d.width.Text(), "10"; got != want {
		t.Fatalf("width = %q, want %q", got, want)
	}
	d.width.SetText("30")
	d.apply.TriggerClick()
	if got, want := e.Source(), `![Logo](images/logo.png "width=30 height=20")`; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestImageDialogMissingShowsNotice(t *testing.T) {
	e := newImageDialogEditor(t, "![Logo](images/logo.png)", fakeImageHost{renamable: true, missing: true})
	d := openImageDialog(t, e, firstImageEmbed(t, e))

	if !d.notice.IsVisible() {
		t.Fatal("notice is hidden for an image the host reports missing")
	}
	if got, want := d.notice.Severity, inputs.NoticeError; got != want {
		t.Errorf("notice severity = %v, want %v", got, want)
	}
	if got, want := d.notice.BodyText(), "No image at images/logo.png."; got != want {
		t.Errorf("notice body = %q, want %q", got, want)
	}
}

func TestDoubleClickImageOpensDialog(t *testing.T) {
	e := newImageDialogEditor(t, "![Logo](images/logo.png)", nil)
	eb := firstImageEmbed(t, e)
	surf := core.NewOffscreenSurface(600, 400)
	e.Draw(surf)
	rect, ok := e.embedBounds[eb.NodeID()]
	if !ok {
		t.Fatalf("embedBounds not populated for %s after Draw", eb.NodeID())
	}
	e.OnDoubleClick(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos: render.Point{
			X: e.Bounds().X + rect.X + rect.W/2,
			Y: e.Bounds().Y + rect.Y + rect.H/2,
		},
	})
	if e.imageDialog == nil {
		t.Fatal("double-clicking an image did not open the image dialog")
	}
}

func TestImageCommandOpensDialogForSelectedImage(t *testing.T) {
	e := newImageDialogEditor(t, "![Logo](images/logo.png)", nil)
	eb := firstImageEmbed(t, e)
	e.SelectEmbed(eb.NodeID())

	imageCommand(t).Apply(e)

	if e.imageDialog == nil {
		t.Fatal("the Image command did not open the image dialog for the selected image")
	}
}

func TestImageRendererFollowsURLChange(t *testing.T) {
	var requested []string
	flavor := MarkdownFlavor{OnLoadImage: func(url string) image.Image {
		requested = append(requested, url)
		return image.NewRGBA(image.Rect(0, 0, 4, 4))
	}}
	e := NewEditorFromSource("e", "![Logo](images/logo.png)", flavor)
	t.Cleanup(e.Close)
	e.ImageDialogHost = fakeImageHost{renamable: true}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	t.Cleanup(func() {
		if e.imageDialog != nil {
			e.imageDialog.Close()
			e.imageDialog = nil
		}
	})
	eb := firstImageEmbed(t, e)
	d := openImageDialog(t, e, eb)

	d.name.SetText("renamed.png")
	d.apply.TriggerClick()

	// The renderer caches its resolved picture, so the redraw only happens if
	// syncEmbedRenderers reset it. Ask it to measure the way a paint would.
	reb, ok := FindNode(e.Doc, eb.NodeID()).(*EmbedNode)
	if !ok {
		t.Fatal("the image embed left the document")
	}
	reb.Renderer.Measure()
	if len(requested) == 0 || requested[len(requested)-1] != "images/renamed.png" {
		t.Errorf("OnLoadImage requested %v, want the new url last", requested)
	}
}
