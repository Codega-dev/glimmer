package editors

import (
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/files"
)

// InsertCheckboxBlock creates a new paragraph with a checkbox embed at the
// current block position and places the caret on the text that follows.
// InsertCheckboxBlock turns the caret's block into a GFM task list item
// (a ListItemNode with task="unchecked" inside a ListNode), or toggles it
// back off when it's already a checkbox. Checkboxes are task list items in
// the unified list model — not standalone embeds — so they continue,
// exit-on-empty, and demote with the same gestures as bullet / ordered
// lists. A plain (non-task) list item is promoted to a checkbox in place.
func (e *Editor) InsertCheckboxBlock() {
	if !e.effectiveEditable() {
		return
	}
	p := e.Selection.Focus
	list, item, idx, _ := e.listItemContext(p)
	if list != nil && item != nil && idx >= 0 {
		if item.Task() != "" {
			// Already a checkbox → toggle off, back to a plain paragraph.
			e.unwrapListItem(list, item, idx)
			return
		}
		// Plain bullet/ordered item → promote it to a checkbox.
		_ = e.applyOp(&OpSetAttr{
			NodeID:   item.NodeID(),
			Key:      "task",
			Value:    "unchecked",
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
		return
	}
	// Plain block → wrap it as a task list item.
	e.wrapBlockInList(p, false, "unchecked")
}

// InsertTableBlock inserts a default 2×2 table embed (a header row + one
// empty body row) as a new block after the block containing the caret, and
// hands keyboard focus to the table's first cell.
func (e *Editor) InsertTableBlock() {
	if !e.effectiveEditable() {
		return
	}
	block := BlockOf(e.Doc, e.Selection.Focus.NodeID)
	if block == nil || block == e.Doc {
		return
	}
	idx := -1
	for i, b := range e.Doc.Children() {
		if b.NodeID() == block.NodeID() {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	embed := newTableEmbed(
		[]string{"Column 1", "Column 2"},
		[][]string{{"", ""}},
		nil,
	)
	para := NewParagraphNode()
	para.AppendChild(embed)
	op := &OpInsertNode{
		ParentID: e.Doc.NodeID(),
		Index:    idx + 1,
		Inserted: para,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}
	_ = e.applyOp(op)
	// Hand keyboard control to the new table so the user can type into it
	// immediately, entering at the top-left cell.
	e.focusEmbed(embed.NodeID(), EmbedEdgeTop)
}

// rootSize walks parents to the top of the tree and returns its bounds,
// used to size/center screen-level overlays like the file picker. Falls
// back to the editor's own bounds if the root hasn't been laid out.
func (e *Editor) rootSize() (int, int) {
	b := core.RootOf(e).Bounds()
	if b.W == 0 || b.H == 0 {
		b = e.Bounds()
	}
	return b.W, b.H
}

// imageEmbedFlavor is implemented by flavors that can build an image
// EmbedNode — MarkdownFlavor and, by embedding it, GlimmerDocFlavor.
type imageEmbedFlavor interface {
	newImageEmbed(url, alt string) *EmbedNode
}

// maxImageFileBytes caps an image the editor handles before handing bytes to
// OnInsertImage. The host applies its own, usually much lower, limit too.
const maxImageFileBytes = 64 << 20

// imageDataTypes maps a data-address media type to the extension the host
// stores, matching the riki wiki's upload set.
var imageDataTypes = map[string]string{
	"image/png":                "png",
	"image/jpeg":               "jpg",
	"image/jpg":                "jpg",
	"image/gif":                "gif",
	"image/webp":               "webp",
	"image/svg+xml":            "svg",
	"image/bmp":                "bmp",
	"image/avif":               "avif",
	"image/x-icon":             "ico",
	"image/vnd.microsoft.icon": "ico",
}

// imageExts are the image formats the editor knows, as extensions.
var imageExts = []string{"png", "jpg", "jpeg", "gif", "webp", "bmp", "svg", "avif", "ico"}

// ImageFormatHost is an optional part of an ImageDialogHost: the image formats it
// stores, as extensions ("png"). The file pickers offer those and no other file,
// and a pasted or dropped image of another format is not handed to OnInsertImage.
// "jpg" and "jpeg" each stand for both. A host that names none takes every format the
// editor knows.
//
// **invariant:** called as the methods of ImageDialogHost are.
type ImageFormatHost interface{ ImageFormats() []string }

// imageFormats are the extensions of the images that may come in, and whether the
// host named them.
func (e *Editor) imageFormats() (exts []string, named bool) {
	if h, ok := e.ImageDialogHost.(ImageFormatHost); ok {
		for _, ext := range h.ImageFormats() {
			ext = strings.TrimPrefix(strings.ToLower(ext), ".")
			if ext == "" || slices.Contains(exts, ext) {
				continue
			}
			if ext == "jpg" || ext == "jpeg" {
				exts = append(exts, "jpg", "jpeg")
				continue
			}
			exts = append(exts, ext)
		}
	}
	if len(exts) == 0 {
		return imageExts, false
	}
	return exts, true
}

// takesImage reports whether an image with extension ext may come in.
func (e *Editor) takesImage(ext string) bool {
	exts, _ := e.imageFormats()
	return slices.Contains(exts, strings.TrimPrefix(strings.ToLower(ext), "."))
}

// imageFileFilters are the filters of the pickers for an image file.
func (e *Editor) imageFileFilters() []files.FileFilter {
	exts, named := e.imageFormats()
	images := files.FileFilter{Label: "Images"}
	for _, ext := range exts {
		images.Patterns = append(images.Patterns, "*."+ext)
	}
	if named {
		return []files.FileFilter{images}
	}
	return []files.FileFilter{images, {Label: "All Files", Patterns: []string{"*"}}}
}

// storeImage hands image bytes to the host's OnInsertImage and returns the address
// it stored them at. The host owns storage; the editor only normalizes the
// extension it names the format with, and holds back a format the host does not
// store.
func (e *Editor) storeImage(data []byte, ext string) (string, error) {
	if e.OnInsertImage == nil {
		return "", errors.New("insert image: no OnInsertImage handler")
	}
	ext = strings.TrimPrefix(strings.ToLower(ext), ".")
	if _, named := e.imageFormats(); named && !e.takesImage(ext) {
		return "", fmt.Errorf("%s images are not supported here", strings.ToUpper(ext))
	}
	if ext == "jpeg" {
		ext = "jpg"
	}
	url, err := e.OnInsertImage(data, ext)
	if err != nil {
		return "", err
	}
	if url == "" {
		return "", errors.New("insert image: OnInsertImage returned an empty address")
	}
	return url, nil
}

// parseImageDataURI decodes a base64 image data address (`data:<type>;base64,
// <payload>`, scheme and type case-insensitive, payload whitespace ignored).
// Anything else, an unsupported type, or an empty or oversized result reports
// ok false so the caller can fall back to pasting the text.
func parseImageDataURI(s string) (data []byte, ext string, ok bool) {
	s = strings.TrimSpace(s)
	if len(s) < 5 || !strings.EqualFold(s[:5], "data:") {
		return nil, "", false
	}
	rest := s[5:]
	comma := strings.IndexByte(rest, ',')
	if comma < 0 {
		return nil, "", false
	}
	meta := rest[:comma]
	const base64Suffix = ";base64"
	if len(meta) <= len(base64Suffix) || !strings.EqualFold(meta[len(meta)-len(base64Suffix):], base64Suffix) {
		return nil, "", false
	}
	ext, ok = imageDataTypes[strings.ToLower(meta[:len(meta)-len(base64Suffix)])]
	if !ok {
		return nil, "", false
	}
	payload := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, rest[comma+1:])
	// Refuse an oversized payload before DecodeString allocates the bytes.
	if len(payload) > base64.StdEncoding.EncodedLen(maxImageFileBytes) {
		return nil, "", false
	}
	decoded, err := base64.StdEncoding.DecodeString(payload)
	if err != nil || len(decoded) == 0 || len(decoded) > maxImageFileBytes {
		return nil, "", false
	}
	return decoded, ext, true
}

// insertImageBlockAfter inserts an image paragraph at top-level index
// blockIdx, parks the caret on the image, and returns the embed. nil when
// the editor is read-only, the active flavor can't build image embeds, url
// is empty, or the insert op fails.
func (e *Editor) insertImageBlockAfter(blockIdx int, url, alt, title string) *EmbedNode {
	if !e.effectiveEditable() || url == "" {
		return nil
	}
	f, ok := e.Flavor.(imageEmbedFlavor)
	if !ok {
		return nil
	}
	embed := f.newImageEmbed(url, alt)
	if title != "" {
		embed.SetAttr("title", title)
	}
	para := NewParagraphNode()
	para.AppendChild(embed)
	if err := e.applyOp(&OpInsertNode{
		ParentID: e.Doc.NodeID(),
		Index:    blockIdx,
		Inserted: para,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}); err != nil {
		return nil
	}
	e.Selection = Range{
		Anchor: Position{NodeID: embed.NodeID(), Offset: 0},
		Focus:  Position{NodeID: embed.NodeID(), Offset: 0},
	}
	return embed
}

// insertImageBytes stores image bytes through storeImage and inserts the returned
// address at blockIdx.
func (e *Editor) insertImageBytes(data []byte, ext, alt, title string, blockIdx int) (*EmbedNode, error) {
	url, err := e.storeImage(data, ext)
	if err != nil {
		return nil, err
	}
	return e.insertImageBlockAfter(blockIdx, url, alt, title), nil
}

// ReplaceImageAddress rewrites every image whose url is exactly old to new
// and returns how many changed, in one undo group. Hosts call it when image
// storage saves the bytes under a different name than the address it first
// answered; it works on read-only editors because the host initiates it.
func (e *Editor) ReplaceImageAddress(old, new string) int {
	if old == "" || new == "" || old == new {
		return 0
	}
	var ids []string
	for _, leaf := range LeavesInOrder(e.Doc) {
		eb, ok := leaf.(*EmbedNode)
		if !ok || eb.Kind() != "image" {
			continue
		}
		if url, _ := eb.Attr("url").(string); url == old {
			ids = append(ids, eb.NodeID())
		}
	}
	if len(ids) == 0 {
		return 0
	}
	e.beginUndoGroup()
	changed := 0
	for _, id := range ids {
		if err := e.applyOp(&OpSetAttr{
			NodeID:   id,
			Key:      "url",
			Value:    new,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		}); err != nil {
			continue
		}
		changed++
	}
	e.endUndoGroup()
	return changed
}

// indexAfterCaretBlock returns the top-level insertion index just after the
// block containing the caret (the caret may sit nested inside a list or
// blockquote). Falls back to the end of the document.
func (e *Editor) indexAfterCaretBlock() int {
	for i, b := range e.Doc.Children() {
		if FindNode(b, e.Selection.Focus.NodeID) != nil {
			return i + 1
		}
	}
	return len(e.Doc.Children())
}

// insertPickedImage handles a file chosen in the Insert Image picker. With a
// host storage seam it sends the file's bytes through OnInsertImage so the
// embedded address is the stored one, not the local path; without one it
// embeds the path directly as before.
func (e *Editor) insertPickedImage(entry files.FileEntry) {
	if e.OnInsertImage == nil {
		e.InsertImageBlock(entry.Path, "")
		return
	}
	if data, ext, ok := e.readPickedImage(entry); ok {
		e.insertImageFile(data, ext)
	}
}

// readPickedImage reads an image file chosen in a picker. It refuses a file that is
// no image the editor takes, or a larger one than it handles.
func (e *Editor) readPickedImage(entry files.FileEntry) (data []byte, ext string, ok bool) {
	ext = strings.TrimPrefix(filepath.Ext(entry.Path), ".")
	if !e.takesImage(ext) || entry.Size > maxImageFileBytes {
		return nil, "", false
	}
	data, err := files.DefaultReadFile(entry.Path)
	return data, ext, err == nil && len(data) <= maxImageFileBytes
}

// insertImageFile stores the bytes of a chosen file and inserts them as an image
// after the caret's block.
func (e *Editor) insertImageFile(data []byte, ext string) {
	eb, err := e.insertImageBytes(data, ext, "", "", e.indexAfterCaretBlock())
	if err == nil && eb != nil {
		// The dialog follows the pick so the writer can name the file and
		// fill the alt text right away.
		e.maybeAutoOpenImageDialog(eb.NodeID())
	}
}

// maybeAutoOpenImageDialog opens the image dialog on nodeID when the editor is
// part of a page: a bare editor (no parent) is a test or an embedding that
// has no page to open a screen-level modal against, so it opens nothing.
func (e *Editor) maybeAutoOpenImageDialog(nodeID string) {
	if nodeID == "" || core.RootOf(e) == e {
		return
	}
	e.OpenImageDialog(nodeID)
}

// pasteImageSource handles a clipboard text that is a base64 image data
// address, either bare or as a single markdown image. It reports whether it
// consumed the paste; false leaves the text to the ordinary text-paste path.
func (e *Editor) pasteImageSource(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" {
		return false
	}
	url, alt, title := "", "", ""
	if _, _, ok := parseImageDataURI(t); ok {
		url = t
	} else if _, ok := e.Flavor.(imageEmbedFlavor); ok {
		doc := MarkdownFlavor{}.Parse(t)
		blocks := doc.Children()
		if len(blocks) != 1 {
			return false
		}
		para, ok := blocks[0].(*ParagraphNode)
		if !ok {
			return false
		}
		var embed *EmbedNode
		for _, leaf := range LeavesInOrder(para) {
			// Empty text leaves carry no pasted content; a single image
			// embed is the only thing this paste accepts.
			if leaf.RuneCount() == 0 {
				continue
			}
			eb, ok := leaf.(*EmbedNode)
			if !ok || eb.Kind() != "image" || embed != nil {
				return false
			}
			embed = eb
		}
		if embed == nil {
			return false
		}
		url, _ = embed.Attr("url").(string)
		alt, _ = embed.Attr("alt").(string)
		title, _ = embed.Attr("title").(string)
	} else {
		return false
	}
	if isRemoteImageURL(url) && e.ImageImporter != nil {
		blockID := caretTopLevelBlockID(e)
		pastedAlt, pastedTitle := alt, title
		e.ImageImporter.ImportImage(url, func(storedURL string, err error) {
			if err != nil || storedURL == "" || !e.effectiveEditable() {
				return
			}
			e.beginUndoGroup()
			blockIdx := e.indexAfterCaretBlock()
			if i, ok := topLevelBlockIndex(e, blockID); ok {
				blockIdx = i + 1
			}
			e.insertImageBlockAfter(blockIdx, storedURL, pastedAlt, pastedTitle)
			e.endUndoGroup()
		})
		return true
	}

	data, ext, ok := parseImageDataURI(url)
	if !ok || e.OnInsertImage == nil {
		return false
	}
	stored, err := e.storeImage(data, ext)
	if err != nil {
		return true // the address is no text to paste, and what is selected stays
	}
	e.beginUndoGroup()
	if !e.Selection.IsCollapsed() {
		e.DeleteRange(e.Selection)
	}
	e.insertImageBlockAfter(e.indexAfterCaretBlock(), stored, alt, title)
	e.endUndoGroup()
	return true
}

// InsertImageBlock inserts an image embed (![alt](url)) as its own block
// immediately after the caret's top-level block, then parks the caret on
// the image. No-op when the active flavor can't build image embeds or
// url is empty. Shared by clipboard paste, the Insert-Image dialog, and
// file-add from the explorer.
func (e *Editor) InsertImageBlock(url, alt string) {
	if !e.effectiveEditable() || url == "" {
		return
	}
	e.insertImageBlockAfter(e.indexAfterCaretBlock(), url, alt, "")
}

// pasteClipboardImage stores an image pulled from the clipboard via the
// host's OnInsertImage seam and inserts it. Returns false when there's no
// image-paste support or storage failed, so the caller falls back to text
// paste.
func (e *Editor) pasteClipboardImage() bool {
	if e.OnClipboardImage == nil || e.OnInsertImage == nil {
		return false
	}
	data, ext, ok := e.OnClipboardImage()
	if !ok || len(data) == 0 {
		return false
	}
	url, err := e.storeImage(data, ext)
	if err != nil {
		return false
	}
	e.beginUndoGroup()
	eb := e.insertImageBlockAfter(e.indexAfterCaretBlock(), url, "", "")
	e.endUndoGroup()
	if eb != nil {
		// One image just landed from the clipboard: open the dialog so the
		// writer names the file and fills the alt text right away.
		e.maybeAutoOpenImageDialog(eb.NodeID())
	}
	return eb != nil
}

// openInsertImageDialog opens a file picker to insert an image at the
// current cursor position: the platform's file chooser where there is one
// (chooseImage), else glimmer's own. When OnInsertImage is wired, the chosen
// file's bytes are routed through it (so the image is stored the same way a
// pasted one is — local now, B2 later); otherwise the path picked in glimmer's
// is embedded directly.
func (e *Editor) openInsertImageDialog() {
	if !e.effectiveEditable() {
		return
	}
	if _, ok := e.Flavor.(imageEmbedFlavor); !ok {
		return
	}
	if e.chooseImage(e.insertImageFile) {
		return
	}
	dlg := files.NewOpenFileDialog("insert-image-dlg")
	dlg.Title = "Insert Image"
	dlg.Filters = e.imageFileFilters()
	dlg.OnAccept = func(entries []files.FileEntry) {
		defer dlg.Dispose() // stop the fsnotify watcher goroutine
		if len(entries) == 0 {
			return
		}
		e.insertPickedImage(entries[0])
	}
	dlg.OnCancel = func() { dlg.Dispose() }
	w, h := e.rootSize()
	dlg.Show(w, h)
}
