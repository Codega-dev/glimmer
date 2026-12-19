package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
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
// Editor.OpenImageDialog.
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
	d.name.SubscribeChanged(func(string) { d.refresh() })
	d.width.SubscribeChanged(func(string) { d.refresh() })
	d.folder.SubscribeChanged(func(inputs.ComboChangeEvent) { d.refresh() })
}

// child returns the dialog's descendant with the id suffix (e.g. ".name"),
// panicking when Build no longer declares it: a missing control is a wiring
// bug, not a state to handle.
func (d *ImageDialog) child(suffix string) core.Widget {
	// AllChildren, not Children: the fields live in the dialog's body and its
	// action band, which Children doesn't walk while the dialog is closed.
	for _, root := range d.Dialog.AllChildren() {
		if w := findWidget(root, d.ID()+suffix); w != nil {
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
	if !e.editable {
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
// dialog moves an image to another address. Returns a handle that
// unsubscribes fn.
func (e *Editor) SubscribeImageAddressChanged(fn func(ImageAddressChangedEvent)) func() {
	return e.imageAddressChanged.Subscribe(fn)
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

	if host != nil && host.ImageMissing(d.oldURL) {
		d.notice.SetSeverity(inputs.NoticeError)
		d.notice.SetBody("No image at " + d.oldURL + ".")
		d.notice.SetVisible(true)
	}
	d.refresh()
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
