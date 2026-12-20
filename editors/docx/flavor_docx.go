package docx

import (
	"bytes"
	"github.com/ricochet2200/glimmer/editors"
	"image"

	// Register image decoders for the DOCX media loader: Word embeds PNG,
	// JPEG, GIF, TIFF, BMP, and WebP. All pure Go (stdlib + x/image) —
	// no cgo, so wasm and headless builds keep working. (TIFF comes from
	// x/image: this toolchain's stdlib omits image/tiff.)
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// DocxFlavor reads and writes Word .docx (OOXML) documents. It embeds
// MarkdownFlavor, so the toolbar, keymap, proportional mode, and the
// string Parse all behave like markdown: the document tree is the same
// node model, and Serialize is the same markdown dump (the dirty-tracking
// and clipboard proxy). The .docx wire format enters through OpenDocx /
// ParseDocx and leaves through SaveDocx — Flavor.Parse takes a string,
// so binary needs this side channel.
//
// Media embeds resolve through the flavor's own loader: OpenDocx stashes
// the archive's word/media parts and serves them back decoded, with an
// optional host OnLoadImage as fallback (e.g. the document directory).
// The writer re-encodes resolved images as PNG into word/media.
//
// Live fence embeds (graph/mermaid/table) persist as code + an
// optional preview drawing: Snapshot, when set, renders (info, body) to
// the image Word shows. The reader drops the drawing once the fence
// materializes live again, so the host always pulls the latest data while
// Word shows the save-time pixels. Nil renders code alone.
//
// Document properties: the document's Meta (see editors.MetaOf) is written
// to docProps/core.xml and docProps/custom.xml through the export policy and
// read back from them, so metadata survives a markdown to docx to markdown
// round trip. The two parts are modeled, never carried; a carried
// docProps/app.xml is kept and referenced. With no Meta nothing is written.
//
// Scope: view-first. Headers, footers, footnotes, and tracked
// revisions do not round-trip — revisions are accepted (insertions kept,
// deletions dropped), the rest is dropped with body text kept. Comments
// read into Comments; the writer does not emit them. See
// docx_read.go for the per-construct policy.
//
// **invariant:** media is nil until OpenDocx/ParseDocx runs; loadMedia
// never panics on unknown URLs or undecodable bytes (returns nil, and the
// embed paints its placeholder); Comments reflects the last parse (nil on
// failure or when the archive holds no comment entries); carriedParts
// holds every non-modeled part verbatim for re-emission on save.
type DocxFlavor struct {
	editors.MarkdownFlavor

	media map[string][]byte
	// hostLoader is the image fallback captured on first wiring — the
	// OnLoadImage the host set before OpenDocx/ParseDocx ran. Kept
	// aside so rewiring never stacks closures on itself.
	hostLoader func(string) image.Image
	wired      bool
	// Comments holds the threads parsed from comments.xml, anchored
	// against the returned tree. Nil when the archive has none; reset
	// on every parse (failed parses clear it).
	Comments *editors.CommentStore
	// carriedParts holds archive parts the model doesn't cover
	// (headers, footers, footnotes, settings, …) byte-for-byte for
	// re-emission. Regenerated parts (document, numbering, styles,
	// rels, media) are never carried. Unreferenced carried parts are
	// valid-but-dead weight — bloat over loss, by design.
	carriedParts map[string][]byte
	// Snapshot renders a live fence embed to its save-time preview
	// image for Word. Called at SaveDocx time with the fence's info
	// and body; nil (the default) keeps the code-only fallback.
	// Panics and unusable images degrade to code alone, never a
	// failed save.
	Snapshot func(info, body string) image.Image
	// MetaSchema is the host's metadata schema. It decides which keys
	// supply Word's standard properties and which never leave (the export
	// policy, editors.MetaExport), and which key a read property lands
	// under. Nil is the default policy: well-known keys standard, every
	// other key custom.
	MetaSchema *editors.MetaSchema
}

// metaSchema returns the host schema, or the empty one.
func (f DocxFlavor) metaSchema() editors.MetaSchema {
	if f.MetaSchema == nil {
		return editors.MetaSchema{}
	}
	return *f.MetaSchema
}

// Name reports "docx" so FlavorKindFromFlavor maps back to FlavorKindDocx.
func (DocxFlavor) Name() string { return "docx" }

// OpenDocx reads a .docx archive into a document tree, returning the wired
// flavor (serving the archive's own images) alongside it. The error reports
// corrupt archives; callers surface it instead of opening an empty doc.
func OpenDocx(data []byte) (*DocxFlavor, editors.Node, error) {
	f := &DocxFlavor{}
	doc, err := f.parseDocx(data)
	if err != nil {
		return nil, nil, err
	}
	f.wireMedia()
	return f, doc, nil
}

// ParseDocx reads a .docx archive into a document tree, wiring the flavor
// to serve the archive's images. A corrupt archive yields a single empty
// paragraph (the Flavor invariant: never nil, always an editable leaf);
// use OpenDocx when the caller must distinguish failure.
func (f *DocxFlavor) ParseDocx(data []byte) editors.Node {
	doc, err := f.parseDocx(data)
	if err != nil {
		doc = editors.NewDocNode()
		para := editors.NewParagraphNode()
		para.AppendChild(editors.NewTextRunNode(""))
		doc.AppendChild(para)
		f.carriedParts = nil
	}
	f.wireMedia()
	return doc
}

// wireMedia installs the image loader serving the last-parsed archive's
// media parts, keeping any host loader set before the first parse as
// fallback. The media lookup runs first, so archive images always win for
// their own document. Hosts must set their fallback before OpenDocx /
// ParseDocx; rewiring the same flavor never stacks loaders.
func (f *DocxFlavor) wireMedia() {
	if !f.wired {
		f.hostLoader = f.MarkdownFlavor.OnLoadImage
		f.wired = true
	}
	f.OnLoadImage = f.loadMedia
}

// loadMedia resolves an image URL from the last-parsed archive's media
// parts (stored under "word/media/..."), falling back to the captured host
// loader. Undecodable bytes resolve to nil and the embed paints its
// placeholder box.
func (f *DocxFlavor) loadMedia(url string) image.Image {
	if f != nil && f.media != nil {
		if data, ok := f.media[url]; ok {
			if img, _, err := image.Decode(bytes.NewReader(data)); err == nil {
				return img
			}
			return nil
		}
		// Bare filenames resolve against the media folder.
		if data, ok := f.media["word/media/"+url]; ok {
			if img, _, err := image.Decode(bytes.NewReader(data)); err == nil {
				return img
			}
			return nil
		}
	}
	if f != nil && f.hostLoader != nil {
		return f.hostLoader(url)
	}
	return nil
}
