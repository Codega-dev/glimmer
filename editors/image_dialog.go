package editors

import (
	"path/filepath"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/files"
	"github.com/ricochet2200/glimmer/inputs"
)

// ImageFolder is one location the host lets an image live in: the Label the
// dialog's Location field shows, and the address Prefix it stands for
// ("images/", "/images/"). glimmer knows no folder names of its own.
type ImageFolder struct {
	Label  string
	Prefix string
}

// ImageDialogHost is the host seam behind the image dialog: the locations it
// offers, and what it knows about one image address.
//
// **invariant:** every method is called on the UI goroutine and answers from
// memory without blocking; a host that must read storage decides first and
// answers here from what it already knows.
type ImageDialogHost interface {
	// ImageFolders lists the locations the Location field offers, in the
	// order the host wants them shown.
	ImageFolders() []ImageFolder
	// ImageRenamable reports whether the image at url may be renamed: its
	// bytes are not stored under that name yet.
	ImageRenamable(url string) bool
	// ImageMissing reports whether no image can be loaded from url.
	ImageMissing(url string) bool
}

// ImageAddressChangedEvent is published when the image dialog moves an image
// to a new address. The host decides what that means for the stored bytes:
// the editor only wrote the embed's url attr.
type ImageAddressChangedEvent struct {
	NodeID string
	Old    string
	New    string
}

// ImageDialog edits one image embed's alt text, file name, location and
// width, applying them as one undo step. Hosts open it with
// Editor.OpenImageDialog. Its notice offers the repair for the image's
// condition — an inline image stored as a file, a remote image imported as a
// copy, or a missing image replaced by an upload — each repair one undo step
// on the url attr.
//
// **invariant:** it edits exactly the image it was opened for (nodeID),
// reading the fields' live values only at Apply time; every op Apply records
// lands in one undo group, so one undo restores the whole edit.
type ImageDialog struct {
	*dialogs.Dialog

	editor *Editor
	nodeID string

	// oldAlt, oldURL and oldTitle are the image's attrs at open time. Apply
	// diffs against them, so an unchanged field records no op.
	oldAlt, oldURL, oldTitle string
	// oldExt is the current address's extension, lower-cased with its dot.
	// A rename must keep it: the stored bytes are still that format.
	oldExt string
	// hasScheme is true when the address carries a scheme (https:, data:).
	// A file name and location have no meaning then, so they hide and the
	// address shows instead.
	hasScheme bool
	// folderPrefix is the address's folder at open time, kept while the
	// Location field is hidden.
	folderPrefix string
	// widthEnabled is false when the title is hover text rather than a size
	// title: the width field then has nothing to edit and is disabled.
	widthEnabled bool
	// height is the height the old size title carried, kept when the width
	// is rewritten so editing one side never drops the other.
	height int

	notice  *inputs.Notice
	address *inputs.Label
	alt     *inputs.TextInput
	name    *inputs.TextInput
	folder  *inputs.ComboBox
	width   *inputs.TextInput
	cancel  *inputs.Button
	apply   *inputs.Button
}

// NewImageDialog builds an empty image dialog. Hosts use
// Editor.OpenImageDialog, which binds it to one image embed and fills the
// fields.
func NewImageDialog(id string) *ImageDialog {
	d := &ImageDialog{Dialog: dialogs.NewDialog(id)}
	d.Title = "Image"
	d.Build()
	d.wire()
	return d
}

// OpenForShot opens the dialog for a picture tool at the resting open
// frame. It delegates to the embedded Dialog's Show, the same call live
// code uses.
func (d *ImageDialog) OpenForShot(screenW, screenH int) {
	d.Dialog.Show(screenW, screenH)
}

var _ catalog.ShotOpener = (*ImageDialog)(nil)

// wire resolves the controls Build declared and connects them to the dialog.
// Kept out of Build so the glimmer file stays a pure tree declaration, and
// done by id so a rewritten Build can't silently leave a control unwired.
func (d *ImageDialog) wire() {
	d.notice = d.child(".notice").(*inputs.Notice)
	d.address = d.child(".address").(*inputs.Label)
	d.alt = d.child(".alt").(*inputs.TextInput)
	d.name = d.child(".name").(*inputs.TextInput)
	d.folder = d.child(".folder").(*inputs.ComboBox)
	d.width = d.child(".width").(*inputs.TextInput)
	d.cancel = d.child(".cancel").(*inputs.Button)
	d.apply = d.child(".apply").(*inputs.Button)
	d.apply.SubscribeClicked(d.applyImage)
	d.cancel.SubscribeClicked(d.Close)
	d.notice.SubscribeActionTapped(d.repairNotice)
	d.name.SubscribeChanged(func(string) { d.refresh() })
	d.width.SubscribeChanged(func(string) { d.refresh() })
	d.folder.SubscribeChanged(func(inputs.ComboChangeEvent) { d.refresh() })
}

// SetAltText writes the alt text field. It is the catalog field AltText's
// save access (catalog-save-access): the spec's Set goes through this method,
// so a designer's edit and a saved page's agree.
func (d *ImageDialog) SetAltText(s string) { d.alt.SetText(s) }

// SetFileName writes the file name field, as SetAltText does for alt text.
func (d *ImageDialog) SetFileName(s string) { d.name.SetText(s) }

// SetLocation writes the location field's value: the address prefix the file
// name is joined onto. The combo has no AddOption, so the setter offers the
// prefix itself when no option carries it (labelled with the prefix, as
// fillFolders labels the image's own off-list folder) and then selects it: the
// setter always has an effect a designer can see, so it never leaves the field
// showing nothing while reading the prefix back.
func (d *ImageDialog) SetLocation(s string) {
	if d.folder.IsVisible() && s != "" && !d.offersLocation(s) {
		pairs := append([]inputs.ComboOption(nil), d.folderOptionPairs()...)
		pairs = append([]inputs.ComboOption{{Value: s, Label: s}}, pairs...)
		d.folder.SetOptionPairs(pairs)
	}
	d.folder.SetValue(s)
}

// Location offers the prefix as an option's value: true when one of the combo's
// option values is s.
func (d *ImageDialog) offersLocation(s string) bool {
	for _, v := range d.folder.OptionValues() {
		if v == s {
			return true
		}
	}
	return false
}

// folderOptionPairs returns the location field's options as (value, label)
// pairs, so SetLocation can add one without dropping what fillFolders offered.
func (d *ImageDialog) folderOptionPairs() []inputs.ComboOption {
	labels, values := d.folder.Options(), d.folder.OptionValues()
	if len(values) != len(labels) {
		values = labels
	}
	pairs := make([]inputs.ComboOption, len(labels))
	for i := range labels {
		pairs[i] = inputs.ComboOption{Value: values[i], Label: labels[i]}
	}
	return pairs
}

// SetWidthPx writes the width field from a pixel count: 0 clears it, so an
// unset width leaves the image's title alone rather than writing width=0.
func (d *ImageDialog) SetWidthPx(n int) { d.width.SetText(imageDialogWidthText(n)) }

// AltText, FileName, Location and WidthPx read the fields back through the
// same accessors the catalog specs use, so a saved page and a designer's
// edit report one value.
func (d *ImageDialog) AltText() string  { return d.alt.Text() }
func (d *ImageDialog) FileName() string { return d.name.Text() }
func (d *ImageDialog) Location() string { return d.folder.Value() }
func (d *ImageDialog) WidthPx() int     { return imageDialogWidth(d) }

// imageDialogWidth is the width field read as the number it holds: 0 for an
// empty field, the field's digits otherwise. A field holding anything else
// (a hover-text title's disabled field) reads 0, the value Apply ignores.
func imageDialogWidth(d *ImageDialog) int {
	s := d.width.Text()
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// imageDialogWidthText is the width field's value as the text it holds: an
// empty field for 0, not "0", so clearing the width clears the field.
func imageDialogWidthText(n int) string {
	if n <= 0 {
		return ""
	}
	return itoa(n)
}

// child returns the dialog's descendant with the id suffix (e.g. ".name"),
// panicking when Build no longer declares it: a missing control is a wiring
// bug, not a state to handle.
func (d *ImageDialog) child(suffix string) core.Widget {
	// AllChildren, not Children: the fields live in the dialog's body and its
	// action band, which Children doesn't walk while the dialog is closed.
	for _, root := range d.Dialog.AllChildren() {
		if w := core.FindByID(root, d.ID()+suffix); w != nil {
			return w
		}
	}
	panic("image dialog: Build declares no child " + d.ID() + suffix)
}

// OpenImageDialog opens the image dialog on the image embed nodeID. It
// returns false and opens nothing when the editor is read-only, nodeID does
// not name an image embed, or the editor has no laid-out size yet to place
// the modal against.
func (e *Editor) OpenImageDialog(nodeID string) bool {
	if e.imageDialog != nil {
		e.imageDialog.Close()
		e.imageDialog = nil
	}
	if !e.effectiveEditable() {
		return false
	}
	eb, ok := FindNode(e.Doc, nodeID).(*EmbedNode)
	if !ok || eb.Kind() != "image" {
		return false
	}
	w, h := e.rootSize()
	if w == 0 || h == 0 {
		return false
	}
	d := NewImageDialog("image-dialog")
	d.editor = e
	d.fill(eb)
	d.Show(w, h)
	e.imageDialog = d
	return true
}

// openImageCommand is the toolbar's Image action: it edits the selected image
// embed when there is one, and otherwise inserts an image as before.
func (e *Editor) openImageCommand() {
	if id := e.SelectedEmbedID(); id != "" {
		if eb, ok := FindNode(e.Doc, id).(*EmbedNode); ok && eb.Kind() == "image" {
			if e.OpenImageDialog(id) {
				return
			}
		}
	}
	e.openInsertImageDialog()
}

// SubscribeImageAddressChanged registers fn to be called when the image
// dialog moves an image to another address, on either side of the seam: the
// editor publishes it for a host that follows the stored bytes, and the dialog
// forwards it for a designer wire. Returns a handle that unsubscribes fn.
func (e *Editor) SubscribeImageAddressChanged(fn func(ImageAddressChangedEvent)) func() {
	return e.imageAddressChanged.Subscribe(fn)
}

// SubscribeImageAddressChanged publishes on the editor the dialog is bound
// to: every address a repair or an Apply moves the image to reaches the
// editor's own subscribers. A dialog with no editor (the bare NewImageDialog
// a designer places) has nothing to publish to, so the handle is a no-op and
// the subscription is harmless.
func (d *ImageDialog) SubscribeImageAddressChanged(fn func(ImageAddressChangedEvent)) func() {
	if d.editor == nil {
		return func() {}
	}
	return d.editor.SubscribeImageAddressChanged(fn)
}

// fill seeds the fields from the image the dialog opened on.
func (d *ImageDialog) fill(eb *EmbedNode) {
	e := d.editor
	host := e.ImageDialogHost
	d.nodeID = eb.NodeID()
	d.oldAlt, _ = eb.Attr("alt").(string)
	d.oldURL, _ = eb.Attr("url").(string)
	d.oldTitle, _ = eb.Attr("title").(string)
	_, oldName := splitImageAddress(d.oldURL)
	d.oldExt = strings.ToLower(imageAddressExt(oldName))
	d.alt.SetText(d.oldAlt)

	folder, name := splitImageAddress(d.oldURL)
	d.hasScheme = imageAddressHasScheme(d.oldURL)
	d.folderPrefix = folder
	// A scheme address is opaque: there is no folder to pick or file name to
	// rename, so those fields hide and the address itself shows.
	d.address.SetVisible(d.hasScheme)
	d.name.SetVisible(!d.hasScheme)
	d.folder.SetVisible(!d.hasScheme && host != nil)
	if d.hasScheme {
		d.address.SetText(displayImageAddress(d.oldURL))
	}
	d.name.SetText(name)
	d.fillFolders(host, folder)

	renamable := host != nil && host.ImageRenamable(d.oldURL)
	d.name.SetEnabled(renamable)
	d.folder.SetEnabled(renamable)
	const renameHelper = "Only an image that hasn't been saved yet can be renamed."
	if !renamable {
		d.name.SetHelperText(renameHelper)
		d.folder.SetHelperText(renameHelper)
	}

	d.width.SetText("")
	d.height = 0
	d.widthEnabled = true
	switch w, h, ok := parseImageSizeTitle(d.oldTitle); {
	case d.oldTitle == "":
		// No title: the width field starts empty and free.
	case ok:
		d.height = h
		if w > 0 {
			d.width.SetText(itoa(w))
		}
	default:
		// Hover text, not a size title: rewriting it would destroy what the
		// author wrote, so the field is disabled instead (the riki popup
		// overwrites it; we don't).
		d.widthEnabled = false
		d.width.SetEnabled(false)
		d.width.SetHelperText("This image's title is hover text, so it has no width.")
	}

	d.setupNotice()
	d.refresh()
}

// setupNotice picks the notice's first applicable case for the image's current
// address and offers its repair as the action. The action is only offered when
// the host seam that performs the repair is wired (OnInsertImage for the
// inline-store and the replacement, ImageImporter for a remote copy).
func (d *ImageDialog) setupNotice() {
	e := d.editor
	url := d.oldURL
	d.notice.ActionLabel = ""
	d.notice.SetVisible(false)
	host := e.ImageDialogHost
	switch {
	case parseImageDataURIAccepts(url):
		d.notice.SetSeverity(inputs.NoticeInfo)
		d.notice.SetBody("This image is stored inside the page.")
		if e.OnInsertImage != nil {
			d.notice.ActionLabel = "Store as a file"
		}
		d.notice.SetVisible(true)
	case isRemoteImageURL(url):
		d.notice.SetSeverity(inputs.NoticeWarning)
		d.notice.SetBody("This image is on another site, so it may not show for other readers.")
		if e.ImageImporter != nil {
			d.notice.ActionLabel = "Import a copy"
		}
		d.notice.SetVisible(true)
	case host != nil && host.ImageMissing(url):
		d.notice.SetSeverity(inputs.NoticeError)
		d.notice.SetBody("No image at " + url + ".")
		if e.OnInsertImage != nil {
			d.notice.ActionLabel = "Replace…"
		}
		d.notice.SetVisible(true)
	}
}

// parseImageDataURIAccepts reports whether url is a base64 image data address
// parseImageDataURI accepts.
func parseImageDataURIAccepts(url string) bool {
	_, _, ok := parseImageDataURI(url)
	return ok
}

// fillFolders lists the host's locations plus, when the image's folder is one
// the host doesn't offer, a first option naming it, then selects the image's.
func (d *ImageDialog) fillFolders(host ImageDialogHost, folder string) {
	var pairs []inputs.ComboOption
	matched := false
	if host != nil {
		for _, f := range host.ImageFolders() {
			pairs = append(pairs, inputs.ComboOption{Value: f.Prefix, Label: f.Label})
			if f.Prefix == folder {
				matched = true
			}
		}
	}
	if !matched {
		label := folder
		if label == "" {
			label = "./"
		}
		pairs = append([]inputs.ComboOption{{Value: folder, Label: label}}, pairs...)
	}
	d.folder.SetOptionPairs(pairs)
	d.folder.SetValue(folder)
}

// refresh re-checks the fields and disables Apply while one fails. A field
// that is hidden or disabled is not checked: its value is never used.
func (d *ImageDialog) refresh() {
	ok := true
	if d.name.IsVisible() && d.name.Enabled {
		msg := d.nameProblem()
		d.name.SetErrorText(msg)
		d.name.SetError(msg != "")
		if msg != "" {
			ok = false
		}
	}
	if d.width.Enabled {
		msg := d.widthProblem()
		d.width.SetErrorText(msg)
		d.width.SetError(msg != "")
		if msg != "" {
			ok = false
		}
	}
	d.apply.SetEnabled(ok)
}

// nameProblem reports why the file name can't be used, or "" when it can. The
// extension must stay the image's own: the stored bytes are still that
// format, and only the address changes here.
func (d *ImageDialog) nameProblem() string {
	n := d.name.Text()
	switch {
	case n == "" || n == "." || n == "..":
		return "Enter a file name."
	case strings.ContainsAny(n, "/\\\x00"):
		return "A file name can't contain / or \\."
	case d.oldExt != "" && strings.ToLower(imageAddressExt(n)) != d.oldExt:
		return "Keep the " + d.oldExt + " extension."
	}
	return ""
}

// widthProblem reports why the width can't be used, or "" when it can. A
// width of at most five digits with no leading zero and at most 10000 is what
// a size title can hold.
func (d *ImageDialog) widthProblem() string {
	s := d.width.Text()
	if s == "" {
		return ""
	}
	const msg = "Enter a width from 1 to 10000."
	if s[0] < '1' || s[0] > '9' || len(s) > 5 {
		return msg
	}
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return msg
		}
		n = n*10 + int(c-'0')
	}
	if n > 10000 {
		return msg
	}
	return ""
}

// applyImage writes the fields as one undo step and closes. Only changed attrs
// record an op, so an untouched Apply leaves no undo entry, and an address
// change is published for the host.
func (d *ImageDialog) applyImage() {
	e := d.editor
	if e == nil {
		d.Close()
		return
	}
	alt := d.alt.Text()
	url := d.oldURL
	if !d.hasScheme && d.name.IsVisible() && d.name.Enabled {
		prefix := d.folderPrefix
		if d.folder.IsVisible() {
			prefix = d.folder.Value()
		}
		url = prefix + d.name.Text()
	}
	title := d.oldTitle
	if d.widthEnabled {
		w := 0
		for _, c := range d.width.Text() {
			w = w*10 + int(c-'0')
		}
		title = formatImageSizeTitle(w, d.height)
	}

	if alt == d.oldAlt && url == d.oldURL && title == d.oldTitle {
		d.Close()
		return
	}
	e.beginUndoGroup()
	if alt != d.oldAlt {
		_ = e.SetEmbedAttr(d.nodeID, "alt", alt)
	}
	if url != d.oldURL {
		_ = e.SetEmbedAttr(d.nodeID, "url", url)
	}
	if title != d.oldTitle {
		_ = e.SetEmbedAttr(d.nodeID, "title", title)
	}
	e.endUndoGroup()

	if url != d.oldURL {
		e.imageAddressChanged.Publish(ImageAddressChangedEvent{NodeID: d.nodeID, Old: d.oldURL, New: url})
	}
	d.Close()
}

// repairNotice runs the notice's action: the repair that fixes the condition
// the notice reports (inline image → file, remote image → stored copy,
// missing image → uploaded replacement). A failed repair stays visible: the
// notice body turns into the error and the action drops, so a second tap has
// nothing to repeat.
func (d *ImageDialog) repairNotice() {
	e := d.editor
	if e == nil {
		return
	}
	url := d.oldURL
	switch {
	case parseImageDataURIAccepts(url):
		data, ext, _ := parseImageDataURI(url)
		stored, err := e.storeImage(data, ext)
		if err != nil {
			d.repairFailed("Couldn't store the image: " + err.Error())
			return
		}
		d.applyNewAddress(stored)
	case isRemoteImageURL(url):
		d.notice.ActionLabel = ""
		e.ImageImporter.ImportImage(url, func(storedURL string, err error) {
			if err != nil {
				d.repairFailed("Couldn't import the image: " + err.Error())
				return
			}
			// The import is asynchronous: the dialog (and its image) may
			// be gone by the time the host answers.
			if FindNode(e.Doc, d.nodeID) == nil {
				return
			}
			d.applyNewAddress(storedURL)
		})
	case e.ImageDialogHost != nil && e.ImageDialogHost.ImageMissing(url):
		d.openReplacePicker(url)
	}
}

// repairFailed turns the notice into the failure body: no action button, so
// the failed repair cannot be retried from the dialog.
func (d *ImageDialog) repairFailed(body string) {
	d.notice.ActionLabel = ""
	d.notice.SetSeverity(inputs.NoticeError)
	d.notice.SetBody(body)
}

// applyNewAddress replaces the image's address in one undo step, publishes the
// change for the host, and refills the dialog's fields from the new address.
func (d *ImageDialog) applyNewAddress(newURL string) {
	e := d.editor
	if newURL == "" || newURL == d.oldURL {
		return
	}
	e.beginUndoGroup()
	if err := e.SetEmbedAttr(d.nodeID, "url", newURL); err != nil {
		e.endUndoGroup()
		return
	}
	e.endUndoGroup()
	e.imageAddressChanged.Publish(ImageAddressChangedEvent{NodeID: d.nodeID, Old: d.oldURL, New: newURL})
	if eb, ok := FindNode(e.Doc, d.nodeID).(*EmbedNode); ok {
		d.fill(eb)
	}
}

const replaceImageDialogID = "replace-image-dlg"

// replaceImagePicker publishes the file picker the notice on a missing image
// opens, so the picker reaches its driver without the editor holding a picker
// field of its own: the dialog owns the picker it opens for a repair.
var replaceImagePicker = &core.Publisher[*files.OpenFileDialog]{}

// openReplacePicker opens the same file picker as the Insert Image command and
// replaces the missing image with the picked file: its bytes go through
// OnInsertImage and the answered address replaces the image's.
func (d *ImageDialog) openReplacePicker(missingURL string) {
	e := d.editor
	nodeID := d.nodeID
	dlg := files.NewOpenFileDialog(replaceImageDialogID)
	dlg.Title = "Insert Image"
	dlg.Filters = e.imageFileFilters()
	dlg.OnAccept = func(entries []files.FileEntry) {
		defer dlg.Dispose() // stop the fsnotify watcher goroutine
		if len(entries) == 0 {
			return
		}
		entry := entries[0]
		ext := strings.TrimPrefix(filepath.Ext(entry.Path), ".")
		if !e.takesImage(ext) || entry.Size > maxImageFileBytes {
			return
		}
		// Read the same way insertPickedImage reads a pick, so a replacement
		// honours the same size limits.
		data, err := files.DefaultReadFile(entry.Path)
		if err != nil || len(data) > maxImageFileBytes {
			return
		}
		stored, err := e.storeImage(data, ext)
		if err != nil {
			return
		}
		if FindNode(e.Doc, nodeID) == nil {
			return
		}
		d.applyNewAddress(stored)
	}
	dlg.OnCancel = func() { dlg.Dispose() }
	w, h := e.rootSize()
	dlg.Show(w, h)
	// The picker lives past this call: publish it so whoever drives the
	// repair (a host, a test) can reach the picker the notice opened.
	replaceImagePicker.Publish(dlg)
}

// splitImageAddress splits a url into its folder (up to and including the last
// slash, "" when it has none) and the file name after it.
func splitImageAddress(url string) (folder, name string) {
	if i := strings.LastIndex(url, "/"); i >= 0 {
		return url[:i+1], url[i+1:]
	}
	return "", url
}

// imageAddressExt returns the extension of a file name including its dot, or
// "" when it has none.
func imageAddressExt(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i:]
	}
	return ""
}

// imageAddressHasScheme reports whether url starts with a scheme, the
// ^[A-Za-z][A-Za-z0-9+.-]*: an address like https: or data: that is not a
// path relative to the page.
func imageAddressHasScheme(url string) bool {
	for i := 0; i < len(url); i++ {
		c := url[i]
		if c == ':' {
			return i > 0
		}
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if i == 0 {
			if !letter {
				return false
			}
			continue
		}
		if !letter && (c < '0' || c > '9') && c != '+' && c != '.' && c != '-' {
			return false
		}
	}
	return false
}

// displayImageAddress is what the address field shows: a data: address is a
// wall of base64, so only its head is worth reading.
func displayImageAddress(url string) string {
	const max = 40
	if !strings.HasPrefix(strings.ToLower(url), "data:") {
		return url
	}
	r := []rune(url)
	if len(r) <= max {
		return url
	}
	return string(r[:max]) + "…"
}
