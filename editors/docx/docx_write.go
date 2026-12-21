package docx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"github.com/ricochet2200/glimmer/editors"
	"image"
	"image/png"
	"sort"
	"strings"
	"time"
)

// This file renders a document tree as a Word .docx (OOXML) archive with
// only the standard library (archive/zip + encoding/xml for escaping).
// It is the bounded-output half of the DOCX contract: every construct the
// tree can hold maps to Word XML here, and the reader (docx_read.go)
// degrades into exactly this subset.
//
// Conventions: parts are zipped in a fixed order with no timestamps, so
// output is byte-deterministic for a given tree. Styles carry structure
// (Heading 1–6, Quote, Code) so the reader — and Word — recover blocks
// without guessing from direct formatting.

const (
	docxNSW   = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	docxNSR   = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	docxNSWP  = "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"
	docxNSRel = "http://schemas.openxmlformats.org/package/2006/relationships"
	docxCT    = "http://schemas.openxmlformats.org/package/2006/content-types"

	docxRelOfficeDoc = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
	docxRelNumbering = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering"
	docxRelStyles    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles"
	docxRelImage     = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image"
	docxRelHyperlink = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink"
	docxRelComments  = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/comments"

	docxTypeDocument  = "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"
	docxTypeNumbering = "application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"
	docxTypeStyles    = "application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"
	docxTypeComments  = "application/vnd.openxmlformats-officedocument.wordprocessingml.comments+xml"

	// docxMonoFont is the direct-formatting face for inline code. The Code
	// paragraph style sets the same face for code blocks.
	docxMonoFont = "Consolas"
	// docxEMUPerPx renders images at 96 dpi (OOXML EMUs are inch-based).
	docxEMUPerPx = 9525
	// docxMaxImageEMU clamps pasted/scanned monsters to a 6.5in text
	// column, scaling proportionally.
	docxMaxImageEMU = 6.5 * 914400

	docxTaskUnchecked = "☐ "
	docxTaskChecked   = "☒ "
)

// docxNumBullet and docxNumDecimal name the two static abstracts. Num IDs
// themselves allocate per list (see docxListNum).
const (
	docxNumBullet  = 0
	docxNumDecimal = 1
)

// docxListNum is one allocated numbering entry. Every ListNode gets its
// own num — even with identical type/start/depth — so blank-separated
// lists never merge on read (merging renumbers: a second "2. " list would
// come back "3. "). Allocation order keeps output deterministic.
type docxListNum struct {
	id          int
	abstract    int // 0 bullet, 1 decimal
	start, ilvl int
	hasStart    bool
}

type docxWriter struct {
	onLoad func(string) image.Image

	relSeq int
	docPr  int
	// images dedupes media parts: one part per image URL, first-seen
	// order (slice) for deterministic emission. A struct per URL — never
	// suffixed map keys, which an adversarial URL could collide with.
	images     []*docxImagePart
	imageByURL map[string]*docxImagePart
	// linkByTarget dedupes external hyperlink rels.
	linkByTarget map[string]string
	links        []string
	// commentMarks maps leaf IDs to thread IDs for range emission.
	commentMarks map[string][]string
	// commentNums numbers threads for w:comment ids in store order — the
	// single numbering commentsXML shares.
	commentNums map[string]int
	// hasComments records whether this save emits comments.xml (drives
	// the content-type override and the document rel).
	hasComments bool
	commentsRel string
	// hasCore, hasCustom and hasApp say which docProps parts this save
	// writes or carries; they drive the package rels and content types.
	hasCore, hasCustom, hasApp bool
	// listNums allocates one num per ListNode in first-seen order.
	listNums []*docxListNum
	// codeInfos collects fenced-code languages in first-seen order; each
	// gets a Code_<sanitized> style so the language round-trips (OOXML
	// has no code-language slot).
	codeInfos  []string
	codeStyles map[string]string
	// snapshot renders a live fence embed (graph/mermaid/table) to a
	// preview image for Word. Nil when the host supplies none — the fence
	// then degrades to a code block alone. Guarded against panics.
	snapshot func(info, body string) image.Image
}

// docxImagePart is one word/media part: the transcoded PNG, its rel ID,
// and the resolved pixel size (so the loader runs once per URL).
type docxImagePart struct {
	url  string
	file string
	rel  string
	alt  string
	png  []byte
	dx   int
	dy   int
}

// SaveDocx renders root as a .docx archive. Images resolve through the
// flavor's OnLoadImage and are re-encoded as PNG into word/media: this is
// an in-memory transcode, not a stored conversion. Embeds whose images
// cannot be resolved are skipped; nothing else is dropped —
// unknown embeds fall back to literal or code-block text. Live fence
// embeds additionally consult Snapshot for a Word-side preview image: the
// archive then carries drawing + code, and the reader drops the drawing
// once the fence materializes live again. Comment threads
// (f.Comments) write back to comments.xml with range markers; unmodeled
// carried parts re-emit byte-for-byte.
func (f DocxFlavor) SaveDocx(root editors.Node) ([]byte, error) {
	if root == nil {
		return nil, fmt.Errorf("docx: nil document")
	}
	w := &docxWriter{
		onLoad:       f.OnLoadImage,
		snapshot:     f.Snapshot,
		imageByURL:   map[string]*docxImagePart{},
		linkByTarget: map[string]string{},
		codeStyles:   map[string]string{},
		commentMarks: map[string][]string{},
		commentNums:  map[string]int{},
	}
	w.mapCommentThreads(f.Comments, root)
	w.hasComments = f.Comments != nil && len(f.Comments.Threads()) > 0
	body := w.blocks(root.Children(), 0)
	props := docxPropsFor(editors.MetaOf(root), f.metaSchema(), f.carriedParts[docxPropsCore], f.carriedParts[docxPropsCustom])
	w.hasCore, w.hasCustom = props.core != "", props.custom != ""
	_, w.hasApp = f.carriedParts[docxPropsApp]
	parts := [][2]string{
		{"[Content_Types].xml", w.contentTypes()},
		{"_rels/.rels", w.packageRels()},
		{"word/document.xml", w.document(body)},
		{"word/_rels/document.xml.rels", w.documentRels()},
		{"word/numbering.xml", w.numbering()},
		{"word/styles.xml", w.styles()},
	}
	// commentsXML runs twice (once for the hasComments flag above, once
	// here): pure builder, no side effects, keeps the flow readable.
	if genComments := w.commentsXML(f.Comments); genComments != "" {
		parts = append(parts, [2]string{"word/comments.xml", genComments})
	}
	if w.hasCore {
		parts = append(parts, [2]string{docxPropsCore, props.core})
	}
	if w.hasCustom {
		parts = append(parts, [2]string{docxPropsCustom, props.custom})
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	writePart := func(name, body string) error {
		fw, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = fw.Write([]byte(body))
		return err
	}
	writeBytes := func(name string, data []byte) error {
		fw, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = fw.Write(data)
		return err
	}
	for _, p := range parts {
		if err := writePart(p[0], p[1]); err != nil {
			return nil, err
		}
	}
	for _, part := range w.images {
		if err := writeBytes("word/media/"+part.file, part.png); err != nil {
			return nil, err
		}
	}
	for _, name := range sortedCarriedNames(f.carriedParts, w.hasComments) {
		if err := writeBytes(name, f.carriedParts[name]); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// sortedCarriedNames orders carried parts deterministically. Nil-safe. A
// regenerated comments.xml shadows any carried copy.
func sortedCarriedNames(carried map[string][]byte, hasComments bool) []string {
	var out []string
	for name := range carried {
		if hasComments && name == "word/comments.xml" {
			continue
		}
		if name == docxPropsCore || name == docxPropsCustom {
			continue // written by SaveDocx, patched from the carried original
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// xmlText escapes s for element content. Invalid UTF-8 is replaced, and
// XML-1.0-illegal runes (C0 controls other than tab/LF/CR) become U+FFFD:
// raw control bytes would emit malformed XML that neither Word nor our
// own reader accepts back unchanged, breaking the save cycle.
func xmlText(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(strings.Map(xmlLegalRune, strings.ToValidUTF8(s, "�"))))
	return b.String()
}

// xmlLegalRune maps XML-1.0-illegal runes to the replacement character.
// Legal: #x9 | #xA | #xD | [#x20-#xD7FF] | [#xE000-#xFFFD] | beyond BMP.
func xmlLegalRune(r rune) rune {
	switch {
	case r == 0x9 || r == 0xA || r == 0xD:
		return r
	case r < 0x20 || r == 0xFFFE || r == 0xFFFF:
		return 0xFFFD
	}
	return r
}

func docxXMLHeader() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
}

// --- package parts ---

func (w *docxWriter) contentTypes() string {
	var b strings.Builder
	b.WriteString(docxXMLHeader())
	b.WriteString(`<Types xmlns="` + docxCT + `">`)
	b.WriteString(`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`)
	b.WriteString(`<Default Extension="xml" ContentType="application/xml"/>`)
	b.WriteString(`<Default Extension="png" ContentType="image/png"/>`)
	b.WriteString(`<Override PartName="/word/document.xml" ContentType="` + docxTypeDocument + `"/>`)
	b.WriteString(`<Override PartName="/word/numbering.xml" ContentType="` + docxTypeNumbering + `"/>`)
	b.WriteString(`<Override PartName="/word/styles.xml" ContentType="` + docxTypeStyles + `"/>`)
	if w.hasComments {
		b.WriteString(`<Override PartName="/word/comments.xml" ContentType="` + docxTypeComments + `"/>`)
	}
	if w.hasCore {
		b.WriteString(`<Override PartName="/docProps/core.xml" ContentType="` + docxTypeCore + `"/>`)
	}
	if w.hasCustom {
		b.WriteString(`<Override PartName="/docProps/custom.xml" ContentType="` + docxTypeCustom + `"/>`)
	}
	if w.hasApp {
		b.WriteString(`<Override PartName="/docProps/app.xml" ContentType="` + docxTypeApp + `"/>`)
	}
	b.WriteString(`</Types>`)
	return b.String()
}

func (w *docxWriter) packageRels() string {
	var b strings.Builder
	b.WriteString(docxXMLHeader())
	b.WriteString(`<Relationships xmlns="` + docxNSRel + `">`)
	b.WriteString(`<Relationship Id="rId1" Type="` + docxRelOfficeDoc + `" Target="word/document.xml"/>`)
	if w.hasCore {
		b.WriteString(`<Relationship Id="rId2" Type="` + docxRelCore + `" Target="docProps/core.xml"/>`)
	}
	if w.hasCustom {
		b.WriteString(`<Relationship Id="rId3" Type="` + docxRelCustom + `" Target="docProps/custom.xml"/>`)
	}
	if w.hasApp {
		b.WriteString(`<Relationship Id="rId4" Type="` + docxRelApp + `" Target="docProps/app.xml"/>`)
	}
	b.WriteString(`</Relationships>`)
	return b.String()
}

func (w *docxWriter) documentRels() string {
	var b strings.Builder
	b.WriteString(docxXMLHeader())
	b.WriteString(`<Relationships xmlns="` + docxNSRel + `">`)
	b.WriteString(`<Relationship Id="rIdNum" Type="` + docxRelNumbering + `" Target="numbering.xml"/>`)
	b.WriteString(`<Relationship Id="rIdStyles" Type="` + docxRelStyles + `" Target="styles.xml"/>`)
	// Deterministic rel IDs: images first (first-seen), then hyperlinks,
	// then the comments part.
	for _, part := range w.images {
		b.WriteString(`<Relationship Id="` + part.rel + `" Type="` + docxRelImage + `" Target="media/` + part.file + `"/>`)
	}
	for _, target := range w.links {
		b.WriteString(`<Relationship Id="` + w.linkByTarget[target] + `" Type="` + docxRelHyperlink + `" Target="` + xmlText(target) + `" TargetMode="External"/>`)
	}
	if w.hasComments {
		if w.commentsRel == "" {
			w.commentsRel = w.nextRel()
		}
		b.WriteString(`<Relationship Id="` + w.commentsRel + `" Type="` + docxRelComments + `" Target="comments.xml"/>`)
	}
	b.WriteString(`</Relationships>`)
	return b.String()
}

func (w *docxWriter) document(body string) string {
	var b strings.Builder
	b.WriteString(docxXMLHeader())
	// All drawing prefixes are declared here (w and r always; wp only
	// when images are present would fragment caching — declare always).
	b.WriteString(`<w:document xmlns:w="` + docxNSW + `" xmlns:r="` + docxNSR + `" xmlns:wp="` + docxNSWP + `"><w:body>`)
	b.WriteString(body)
	b.WriteString(`<w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/></w:sectPr>`)
	b.WriteString(`</w:body></w:document>`)
	return b.String()
}

// nextRel mints a document rel ID (rId3, rId4, …; rId1/2 are reserved by
// convention here for numbering/styles only as literal IDs above — actual
// rel IDs below start at rId3 to avoid colliding with them).
func (w *docxWriter) nextRel() string {
	w.relSeq++
	return fmt.Sprintf("rId%d", w.relSeq+2)
}

// imagePart registers url's media part, transcoding through PNG. Returns
// nil when the image cannot be resolved (skipped). The host loader
// runs at most once per URL, guarded against panics.
func (w *docxWriter) imagePart(url, alt string) *docxImagePart {
	if p, ok := w.imageByURL[url]; ok {
		return p
	}
	img := w.safeResolve(url)
	if img == nil {
		return nil
	}
	// A zero-area image has nothing to show: skip it rather than emit a
	// placeholder drawing.
	if img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
		return nil
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		return nil
	}
	bounds := img.Bounds()
	p := &docxImagePart{
		url:  url,
		file: fmt.Sprintf("image%d.png", len(w.images)+1),
		rel:  w.nextRel(),
		alt:  alt,
		png:  pngBuf.Bytes(),
		dx:   bounds.Dx(),
		dy:   bounds.Dy(),
	}
	w.imageByURL[url] = p
	w.images = append(w.images, p)
	return p
}

// safeSnapshot runs the fence snapshot provider, converting panics and
// unusable images to nil: a save must not crash on a hostile provider,
// and a fence without a preview still keeps its code fallback.
func (w *docxWriter) safeSnapshot(info, body string) (img image.Image) {
	if w.snapshot == nil {
		return nil
	}
	defer func() {
		if recover() != nil {
			img = nil
		}
	}()
	img = w.snapshot(info, body)
	if img == nil || img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
		return nil
	}
	return img
}

// snapshotPart registers a fence preview image as a media part. The
// dedupe key folds info+body so identical embeds share one part; the alt
// carries the live-fence marker the reader matches the drawing back to
// its fence with. Returns nil when PNG encoding fails.
func (w *docxWriter) snapshotPart(info, body string, img image.Image) *docxImagePart {
	key := "fence-snapshot\x00" + info + "\x00" + body
	if p, ok := w.imageByURL[key]; ok {
		return p
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		return nil
	}
	bounds := img.Bounds()
	p := &docxImagePart{
		url:  key,
		file: fmt.Sprintf("image%d.png", len(w.images)+1),
		rel:  w.nextRel(),
		alt:  liveFenceMarker(info),
		png:  pngBuf.Bytes(),
		dx:   bounds.Dx(),
		dy:   bounds.Dy(),
	}
	w.imageByURL[key] = p
	w.images = append(w.images, p)
	return p
}

// liveFenceMarker is the drawing alt text pairing a preview image with
// its fence: the registry key (info's first word), so the reader can
// drop the drawing once the fence materializes live. Human alt text is
// deliberately not preserved here — the drawing is a derived preview,
// and the fence body remains the source of truth.
func liveFenceMarker(info string) string {
	if f := strings.Fields(info); len(f) > 0 {
		return "live-fence:" + f[0]
	}
	return "live-fence:"
}

// snapshotDrawingPara renders a fence preview image as a lone paragraph.
// Returns "" when the image cannot be stored.
func (w *docxWriter) snapshotDrawingPara(info, body string, img image.Image) string {
	part := w.snapshotPart(info, body, img)
	if part == nil {
		return ""
	}
	cx := int64(part.dx) * docxEMUPerPx
	cy := int64(part.dy) * docxEMUPerPx
	if cx > docxMaxImageEMU {
		cy = cy * docxMaxImageEMU / cx
		cx = docxMaxImageEMU
	}
	if cx <= 0 {
		cx = docxEMUPerPx
	}
	if cy <= 0 {
		cy = docxEMUPerPx
	}
	w.docPr++
	var b strings.Builder
	b.WriteString(`<w:p><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0">`)
	fmt.Fprintf(&b, `<wp:extent cx="%d" cy="%d"/><wp:docPr id="%d" name="%s" descr="%s"/>`, cx, cy, w.docPr, xmlText(part.alt), xmlText(part.alt))
	b.WriteString(`<a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="0" name="` + xmlText(part.alt) + `"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="` + part.rel + `"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/>`)
	fmt.Fprintf(&b, `<a:ext cx="%d" cy="%d"/>`, cx, cy)
	b.WriteString(`</a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`)
	return b.String()
}

// safeResolve runs the host image loader, converting panics to nil: a
// save must not crash on a hostile loader.
func (w *docxWriter) safeResolve(url string) (img image.Image) {
	if w.onLoad == nil {
		return nil
	}
	defer func() {
		if recover() != nil {
			img = nil
		}
	}()
	return w.onLoad(url)
}

// linkRel registers an external hyperlink target.
func (w *docxWriter) linkRel(target string) string {
	if id, ok := w.linkByTarget[target]; ok {
		return id
	}
	id := w.nextRel()
	w.linkByTarget[target] = id
	w.links = append(w.links, target)
	return id
}

// docxIlvl clamps a nesting depth to the levels numbering.xml defines.
func docxIlvl(ilvl int) int {
	if ilvl < 0 {
		return 0
	}
	if ilvl > 8 {
		return 8
	}
	return ilvl
}

// numForList allocates the num ID for one ListNode: a fresh num every
// time, so adjacent lists never merge on read. Depths clamp to the eight
// levels numbering.xml defines; starts below 1 normalize to 1 (Word has
// no zero/negative starts).
func (w *docxWriter) numForList(ordered bool, start, ilvl int) int {
	ilvl = docxIlvl(ilvl)
	n := &docxListNum{id: len(w.listNums) + 1}
	if ordered {
		n.abstract = docxNumDecimal
		if start > 1 {
			n.start, n.ilvl, n.hasStart = start, ilvl, true
		}
	} else {
		n.abstract = docxNumBullet
	}
	w.listNums = append(w.listNums, n)
	return n.id
}

func (w *docxWriter) numbering() string {
	var b strings.Builder
	b.WriteString(docxXMLHeader())
	b.WriteString(`<w:numbering xmlns:w="` + docxNSW + `">`)
	b.WriteString(`<w:abstractNum w:abstractNumId="0">`)
	for i := 0; i <= 8; i++ {
		fmt.Fprintf(&b, `<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="•"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="%d" w:hanging="360"/></w:pPr></w:lvl>`, i, 720*(i+1))
	}
	b.WriteString(`</w:abstractNum>`)
	b.WriteString(`<w:abstractNum w:abstractNumId="1">`)
	for i := 0; i <= 8; i++ {
		fmt.Fprintf(&b, `<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%%%d."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="%d" w:hanging="360"/></w:pPr></w:lvl>`, i, i+1, 720*(i+1))
	}
	b.WriteString(`</w:abstractNum>`)
	// One num per allocated list, in allocation (first-seen) order.
	for _, n := range w.listNums {
		fmt.Fprintf(&b, `<w:num w:numId="%d"><w:abstractNumId w:val="%d"/>`, n.id, n.abstract)
		if n.hasStart {
			fmt.Fprintf(&b, `<w:lvlOverride w:ilvl="%d"><w:startOverride w:val="%d"/></w:lvlOverride>`, n.ilvl, n.start)
		}
		b.WriteString(`</w:num>`)
	}
	b.WriteString(`</w:numbering>`)
	return b.String()
}

func (w *docxWriter) styles() string {
	var b strings.Builder
	b.WriteString(docxXMLHeader())
	b.WriteString(`<w:styles xmlns:w="` + docxNSW + `">`)
	b.WriteString(`<w:style w:type="paragraph" w:styleId="Normal" w:default="1"><w:name w:val="Normal"/><w:rPr><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:style>`)
	sizes := []int{32, 28, 26, 24, 22, 20}
	for i, sz := range sizes {
		fmt.Fprintf(&b, `<w:style w:type="paragraph" w:styleId="Heading%d"><w:name w:val="heading %d"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="%d"/></w:pPr><w:rPr><w:b/><w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr></w:style>`, i+1, i+1, i, sz, sz)
	}
	b.WriteString(`<w:style w:type="paragraph" w:styleId="Quote"><w:name w:val="Quote"/><w:basedOn w:val="Normal"/><w:pPr><w:ind w:left="720"/><w:pBdr><w:left w:val="single" w:sz="6" w:space="8" w:color="auto"/></w:pBdr></w:pPr><w:rPr><w:i/></w:rPr></w:style>`)
	b.WriteString(`<w:style w:type="paragraph" w:styleId="Code"><w:name w:val="Code"/><w:basedOn w:val="Normal"/><w:pPr><w:shd w:val="clear" w:fill="F2F2F2"/></w:pPr><w:rPr><w:rFonts w:ascii="` + docxMonoFont + `" w:hAnsi="` + docxMonoFont + `"/><w:sz w:val="18"/><w:szCs w:val="18"/></w:rPr></w:style>`)
	// Per-language code styles, collected during the walk (first-seen
	// order keeps output deterministic). The raw info rides w:name; the
	// ID is sanitized for XML safety.
	for _, info := range w.codeInfos {
		id := w.codeStyles[info]
		fmt.Fprintf(&b, `<w:style w:type="paragraph" w:styleId="%s"><w:name w:val="%s"/><w:basedOn w:val="Code"/></w:style>`, id, xmlText(info))
	}
	b.WriteString(`</w:styles>`)
	return b.String()
}

// codeStyleFor returns the paragraph style for a fenced-code info string,
// collecting per-language styles. "" is the bare Code style.
func (w *docxWriter) codeStyleFor(info string) string {
	if info == "" {
		return "Code"
	}
	if id, ok := w.codeStyles[info]; ok {
		return id
	}
	var sb strings.Builder
	for _, r := range info {
		if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			sb.WriteRune(r)
		} else {
			sb.WriteRune('_')
		}
	}
	id := "Code_" + sb.String()
	if len(id) > 32 {
		id = id[:32]
	}
	// Dedupe sanitized collisions (c++ vs c#) in first-seen order.
	used := map[string]bool{"Code": true}
	for _, have := range w.codeStyles {
		used[have] = true
	}
	base, n := id, 2
	for used[id] {
		id = fmt.Sprintf("%s_%d", base, n)
		n++
	}
	w.codeStyles[info] = id
	w.codeInfos = append(w.codeInfos, info)
	return id
}

// --- body walk ---

// docxRun is one serialized run: literal text plus its marks, or a linked,
// imaged, or line-broken variant.
type docxRun struct {
	text string
	// brk marks a Word line break: a table cell's <br> must reach Word as
	// a break, never as literal text.
	brk        bool
	bold       bool
	italic     bool
	strike     bool
	underline  bool
	code       bool
	fontSize   int
	fontFamily string
	link       string
	imageURL   string
	imageAlt   string
	// comments carries comment IDs whose range covers the run (reader
	// only; the writer never emits comment markup).
	comments []string
	// suggest carries a tracked-change revision (reader from w:ins/w:del,
	// writer back out; empty when direct).
	suggest   string
	suggestBy string
	suggestAt int64
}

// runOf converts a text leaf's attrs into a docxRun.
func runOf(leaf editors.Node) docxRun {
	r := docxRun{text: leaf.Text()}
	if v, _ := leaf.Attr("bold").(bool); v {
		r.bold = true
	}
	if v, _ := leaf.Attr("italic").(bool); v {
		r.italic = true
	}
	if v, _ := leaf.Attr("strike").(bool); v {
		r.strike = true
	}
	if v, _ := leaf.Attr("underline").(bool); v {
		r.underline = true
	}
	if v, _ := leaf.Attr("code").(bool); v {
		r.code = true
	}
	if v, _ := leaf.Attr("linkURL").(string); v != "" {
		r.link = v
	}
	if v, _ := leaf.Attr("fontSize").(int); v > 0 {
		r.fontSize = v
	}
	if v, _ := leaf.Attr("fontFamily").(string); v != "" {
		r.fontFamily = v
	}
	if v, _ := leaf.Attr(editors.SuggestAttr).(string); v == editors.SuggestIns || v == editors.SuggestDel {
		readSuggest(leaf, &r)
	}
	return r
}

// readSuggest merges suggestion marks from a leaf into a run. Lenient
// numeric read: undo replay and future codecs may decode the timestamp
// as int or float64 rather than int64.
func readSuggest(leaf editors.Node, r *docxRun) {
	if v, _ := leaf.Attr(editors.SuggestAttr).(string); v == editors.SuggestIns || v == editors.SuggestDel {
		r.suggest = v
		r.suggestBy, _ = leaf.Attr(editors.SuggestByAttr).(string)
		switch at := leaf.Attr(editors.SuggestAtAttr).(type) {
		case int64:
			r.suggestAt = at
		case int:
			r.suggestAt = int64(at)
		case float64:
			r.suggestAt = int64(at)
		}
	}
}

// runsOfParagraph flattens a paragraph's leaves into runs. Mid-text image
// embeds become image runs; other embeds degrade to their text fallback
// (checkbox glyphs, sentinel literals) so nothing silently vanishes.
func (w *docxWriter) runsOfParagraph(block editors.Node) []docxRun {
	var out []docxRun
	for _, leaf := range block.Children() {
		if eb, ok := leaf.(*editors.EmbedNode); ok {
			switch eb.Kind() {
			case "image":
				url, _ := eb.Attr("url").(string)
				alt, _ := eb.Attr("alt").(string)
				ir := docxRun{imageURL: url, imageAlt: alt}
				readSuggest(eb, &ir)
				ir.comments = w.commentMarks[eb.NodeID()]
				out = append(out, ir)
			case "checkbox":
				if checked, _ := eb.Attr("checked").(bool); checked {
					out = append(out, docxRun{text: docxTaskChecked})
				} else {
					out = append(out, docxRun{text: docxTaskUnchecked})
				}
			case "table", "fence":
				// Block-level embeds never sit mid-text from the parser;
				// a hand-built tree gets a placeholder, not a drop.
				out = append(out, docxRun{text: "[" + eb.Kind() + "]"})
			case "raw":
				data, _ := eb.Attr(editors.RawDataAttr).(string)
				rr := docxRun{text: data}
				if v, _ := eb.Attr("bold").(bool); v {
					rr.bold = true
				}
				if v, _ := eb.Attr("italic").(bool); v {
					rr.italic = true
				}
				if v, _ := eb.Attr("strike").(bool); v {
					rr.strike = true
				}
				if v, _ := eb.Attr("linkURL").(string); v != "" {
					rr.link = v
					rr.underline = true
				}
				readSuggest(eb, &rr)
				rr.comments = w.commentMarks[eb.NodeID()]
				out = append(out, rr)
			default:
				if kind := eb.Kind(); kind != "" {
					id, _ := eb.Attr("id").(string)
					out = append(out, docxRun{text: "{{" + kind + ":" + id + "}}"})
				}
			}
			continue
		}
		if hb, ok := leaf.(*editors.HardBreakNode); ok {
			// Word shows a hard break as its own <w:br/> run. The break
			// never carries a link: it sits between the two runs'
			// hyperlink elements, and the reader gives the text runs back
			// linked and the break unlinked.
			br := docxRun{brk: true}
			readSuggest(hb, &br)
			br.comments = w.commentMarks[hb.NodeID()]
			out = append(out, br)
			continue
		}
		if leaf.Text() == "" {
			continue
		}
		tr := runOf(leaf)
		tr.comments = w.commentMarks[leaf.NodeID()]
		out = append(out, tr)
	}
	return out
}

// runsOfMarkdown re-parses cell markdown into runs so table cells keep
// their marks. Block structure inside a cell flattens to run text.
func runsOfMarkdown(md string) []docxRun {
	doc := editors.MarkdownFlavor{}.Parse(md)
	var out []docxRun
	for _, block := range doc.Children() {
		for _, leaf := range editors.LeavesInOrder(block) {
			if eb, ok := leaf.(*editors.EmbedNode); ok {
				// A cell's <br> is a Word line break, not text: keep-inline-html
				// would otherwise carry the tag's literal form into Word.
				if editors.IsTableCellBreak(leaf) {
					out = append(out, docxRun{brk: true})
					continue
				}
				if eb.Kind() == "image" {
					url, _ := eb.Attr("url").(string)
					alt, _ := eb.Attr("alt").(string)
					out = append(out, docxRun{imageURL: url, imageAlt: alt})
					continue
				}
				if eb.Kind() == "raw" {
					data, _ := eb.Attr(editors.RawDataAttr).(string)
					rr := docxRun{text: data}
					if v, _ := eb.Attr("bold").(bool); v {
						rr.bold = true
					}
					if v, _ := eb.Attr("italic").(bool); v {
						rr.italic = true
					}
					if v, _ := eb.Attr("strike").(bool); v {
						rr.strike = true
					}
					if v, _ := eb.Attr("linkURL").(string); v != "" {
						rr.link = v
						rr.underline = true
					}
					out = append(out, rr)
					continue
				}
				continue
			}
			if leaf.Text() == "" {
				continue
			}
			out = append(out, runOf(leaf))
		}
	}
	return out
}

// mapCommentThreads resolves every thread against the tree, numbering
// attached ones for range markers and recording leaf coverage. Orphaned
// and document-level threads keep their comments.xml entries but no
// ranges. Nil/empty stores map nothing.
func (w *docxWriter) mapCommentThreads(store *editors.CommentStore, root editors.Node) {
	if store == nil {
		return
	}
	for _, th := range store.Threads() {
		w.commentNums[th.ID] = len(w.commentNums)
		r, st := store.Resolve(th, root)
		if st != editors.AnchorAttached {
			continue
		}
		for _, leaf := range editors.RangeLeaves(root, r) {
			w.commentMarks[leaf.NodeID()] = append(w.commentMarks[leaf.NodeID()], th.ID)
		}
	}
}

// emitParaRuns writes runs with comment-range markers: ids open ahead of
// their first covered run and close (with the anchor reference) after
// their last, tracked across the stream in open order. Thread IDs resolve
// to w:comment numbers through commentNums.
func (w *docxWriter) emitParaRuns(b *strings.Builder, runs []docxRun) {
	num := func(key string) (int, bool) {
		n, ok := w.commentNums[key]
		return n, ok
	}
	open := map[int]bool{}
	var order []int
	closeMissing := func(want map[int]bool) {
		for i := len(order) - 1; i >= 0; i-- {
			if !want[order[i]] {
				fmt.Fprintf(b, `<w:commentRangeEnd w:id="%d"/><w:commentReference w:id="%d"/>`, order[i], order[i])
				delete(open, order[i])
				order = append(order[:i], order[i+1:]...)
			}
		}
	}
	for _, r := range runs {
		want := map[int]bool{}
		var ids []int
		for _, key := range r.comments {
			n, ok := num(key)
			if !ok {
				continue
			}
			want[n] = true
			ids = append(ids, n)
		}
		closeMissing(want)
		for _, n := range ids {
			if !open[n] {
				fmt.Fprintf(b, `<w:commentRangeStart w:id="%d"/>`, n)
				open[n] = true
				order = append(order, n)
			}
		}
		w.emitRun(b, r)
	}
	closeMissing(map[int]bool{})
}

// commentsXML renders the store as word/comments.xml: one entry per
// thread (opening post plus author-prefixed replies, newline-joined),
// or "" when there is nothing to write.
func (w *docxWriter) commentsXML(store *editors.CommentStore) string {
	if store == nil || len(store.Threads()) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(docxXMLHeader())
	b.WriteString(`<w:comments xmlns:w="` + docxNSW + `">`)
	for _, th := range store.Threads() {
		i, ok := w.commentNums[th.ID]
		if !ok {
			continue
		}
		fmt.Fprintf(&b, `<w:comment w:id="%d"`, i)
		if th.Author != "" {
			b.WriteString(` w:author="` + xmlText(th.Author) + `"`)
		}
		if th.At != 0 {
			b.WriteString(` w:date="` + time.Unix(th.At, 0).UTC().Format(time.RFC3339) + `"`)
		}
		b.WriteString(`>`)
		paras := []string{th.Text}
		for _, rp := range th.Replies {
			by := rp.Author
			if by == "" {
				by = "author"
			}
			paras = append(paras, by+": "+rp.Text)
		}
		wrote := false
		for _, p := range paras {
			for _, line := range strings.Split(p, "\n") {
				b.WriteString(`<w:p><w:r><w:t xml:space="preserve">` + xmlText(line) + `</w:t></w:r></w:p>`)
				wrote = true
			}
		}
		if !wrote {
			b.WriteString(`<w:p/>`)
		}
		b.WriteString(`</w:comment>`)
	}
	b.WriteString(`</w:comments>`)
	return b.String()
}
func (w *docxWriter) emitRun(b *strings.Builder, r docxRun) {
	if r.imageURL != "" {
		b.WriteString(w.drawingRun(r.imageURL, r.imageAlt, r))
		return
	}
	// A brk run has no text, so it must emit before the empty-text return.
	// Revision tags wrap it like suggested text does; a break with no
	// suggestion (every cell break) writes bare, so nothing changes there.
	if r.brk {
		open, close := revisionTags(r)
		b.WriteString(open)
		b.WriteString(`<w:r><w:br/></w:r>`)
		b.WriteString(close)
		return
	}
	if r.text == "" {
		return
	}
	if r.link != "" {
		b.WriteString(`<w:hyperlink r:id="` + w.linkRel(r.link) + `">`)
	}
	open, close := revisionTags(r)
	b.WriteString(open)
	b.WriteString(`<w:r>`)
	b.WriteString(w.runProps(r))
	b.WriteString(`<w:t xml:space="preserve">` + xmlText(r.text) + `</w:t>`)
	b.WriteString(`</w:r>`)
	b.WriteString(close)
	if r.link != "" {
		b.WriteString(`</w:hyperlink>`)
	}
}

// revisionTags renders the w:ins/w:del wrapper for a suggested run, with
// Word authorship when known. Empty pair when direct.
func revisionTags(r docxRun) (string, string) {
	var elem string
	switch r.suggest {
	case editors.SuggestIns:
		elem = "ins"
	case editors.SuggestDel:
		elem = "del"
	default:
		return "", ""
	}
	var b strings.Builder
	b.WriteString(`<w:` + elem)
	if r.suggestBy != "" {
		b.WriteString(` w:author="` + xmlText(r.suggestBy) + `"`)
	}
	if r.suggestAt != 0 {
		b.WriteString(` w:date="` + time.Unix(r.suggestAt, 0).UTC().Format(time.RFC3339) + `"`)
	}
	b.WriteString(`>`)
	return b.String(), `</w:` + elem + `>`
}

// runProps renders direct run formatting. Marks absent from the tree are
// absent from the XML — no defaults, no theme lookups.
func (w *docxWriter) runProps(r docxRun) string {
	var b strings.Builder
	has := r.bold || r.italic || r.strike || r.underline || r.code || r.fontSize > 0 || r.fontFamily != ""
	if !has {
		return ""
	}
	b.WriteString(`<w:rPr>`)
	if r.bold {
		b.WriteString(`<w:b/>`)
	}
	if r.italic {
		b.WriteString(`<w:i/>`)
	}
	if r.strike {
		b.WriteString(`<w:strike w:val="true"/>`)
	}
	if r.underline {
		b.WriteString(`<w:u w:val="single"/>`)
	}
	if r.code || r.fontFamily != "" {
		face := r.fontFamily
		if face == "" {
			face = docxMonoFont
		}
		b.WriteString(`<w:rFonts w:ascii="` + xmlText(face) + `" w:hAnsi="` + xmlText(face) + `"/>`)
		if r.code {
			b.WriteString(`<w:shd w:val="clear" w:fill="F2F2F2"/>`)
		}
	}
	if r.fontSize > 0 {
		fmt.Fprintf(&b, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, r.fontSize*2, r.fontSize*2)
	}
	b.WriteString(`</w:rPr>`)
	return b.String()
}

// drawingRun renders an image embed as an inline drawing, or "" when the
// image cannot be resolved (skipped). Revision marks wrap the run.
func (w *docxWriter) drawingRun(url, alt string, r docxRun) string {
	part := w.imagePart(url, alt)
	if part == nil {
		return ""
	}
	cx := int64(part.dx) * docxEMUPerPx
	cy := int64(part.dy) * docxEMUPerPx
	if cx > docxMaxImageEMU {
		cy = cy * docxMaxImageEMU / cx
		cx = docxMaxImageEMU
	}
	if cx <= 0 {
		cx = docxEMUPerPx
	}
	if cy <= 0 {
		cy = docxEMUPerPx
	}
	w.docPr++
	var b strings.Builder
	open, close := revisionTags(r)
	b.WriteString(open)
	fmt.Fprintf(&b, `<w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="%d" cy="%d"/><wp:docPr id="%d" name="%s" descr="%s"/>`, cx, cy, w.docPr, xmlText(alt), xmlText(alt))
	b.WriteString(`<a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="0" name="` + xmlText(alt) + `"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="` + part.rel + `"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/>`)
	fmt.Fprintf(&b, `<a:ext cx="%d" cy="%d"/>`, cx, cy)
	b.WriteString(`</a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`)
	b.WriteString(close)
	return b.String()
}

// --- blocks ---

// blocks renders top-level blocks. style carries the inherited paragraph
// style ("Quote" inside blockquotes); ilvl carries list nesting depth.
func (w *docxWriter) blocks(blocks []editors.Node, ilvl int) string {
	var b strings.Builder
	for _, block := range blocks {
		b.WriteString(w.block(block, "", ilvl))
	}
	out := b.String()
	if out == "" {
		return `<w:p/>`
	}
	return out
}

func (w *docxWriter) block(block editors.Node, style string, ilvl int) string {
	switch n := block.(type) {
	case *editors.CodeBlockNode:
		style := w.codeStyleFor(n.Info())
		var b strings.Builder
		for _, line := range strings.Split(n.CodeText(), "\n") {
			b.WriteString(w.styledPara(style, []docxRun{{text: line}}, ""))
		}
		return b.String()

	case *editors.ThematicBreakNode:
		return `<w:p><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="auto"/></w:pBdr></w:pPr></w:p>`

	case *editors.ListNode:
		start := n.Start()
		if start == 0 {
			start = 1
		}
		numID := w.numForList(n.Ordered(), start, ilvl)
		var b strings.Builder
		for _, item := range n.Children() {
			b.WriteString(w.listItem(item, numID, ilvl, style))
		}
		return b.String()

	case *editors.ContainerNode:
		// Blockquotes ride the Quote style; other chromes (and deeper
		// nesting) flatten into it rather than inventing structure.
		innerStyle := style
		if n.ChromeKind() == "blockquote" {
			innerStyle = "Quote"
		}
		var b strings.Builder
		for _, ch := range n.Children() {
			b.WriteString(w.block(ch, innerStyle, ilvl))
		}
		return b.String()

	default:
		return w.flowPara(block, style, ilvl)
	}
}

// listItem renders one ListItemNode: task glyphs, the item's own blocks,
// and nested sublists one level deeper. numID is the owning list's num —
// every list owns one, so adjacent lists never merge on read. Only the
// item's first paragraph carries the number; further blocks continue
// unnumbered. An item with no paragraph of its own (a bare sublist)
// anchors on an empty numbered paragraph so the item survives.
func (w *docxWriter) listItem(item editors.Node, numID, ilvl int, style string) string {
	li, _ := item.(*editors.ListItemNode)
	task := ""
	if li != nil {
		switch li.Task() {
		case "checked":
			task = docxTaskChecked
		case "unchecked":
			task = docxTaskUnchecked
		}
	}
	npr := func() string {
		return fmt.Sprintf(`<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, docxIlvl(ilvl), numID)
	}
	kids := item.Children()
	hasPara := false
	for _, ch := range kids {
		if _, ok := ch.(*editors.ParagraphNode); ok {
			hasPara = true
			break
		}
	}
	var b strings.Builder
	if len(kids) == 0 || !hasPara {
		b.WriteString(w.styledPara(style, []docxRun{{text: task}}, npr()))
	}
	first := true
	for _, ch := range kids {
		if sub, ok := ch.(*editors.ListNode); ok {
			subStart := sub.Start()
			if subStart == 0 {
				subStart = 1
			}
			subNum := w.numForList(sub.Ordered(), subStart, ilvl+1)
			for _, subItem := range sub.Children() {
				b.WriteString(w.listItem(subItem, subNum, ilvl+1, style))
			}
			first = false
			task = ""
			continue
		}
		if first {
			if para, ok := ch.(*editors.ParagraphNode); ok {
				runs := w.runsOfParagraph(para)
				if task != "" {
					runs = append([]docxRun{{text: task}}, runs...)
				}
				b.WriteString(w.styledPara(blockStyle(para, style), runs, npr()))
			} else {
				// Exotic first child (a quote or table inside the item):
				// structure wins over the number.
				b.WriteString(w.block(ch, style, ilvl))
			}
		} else {
			b.WriteString(w.block(ch, style, ilvl))
		}
		// Only the item's own first block carries the number; further
		// blocks (loose items) continue unnumbered.
		task = ""
		first = false
	}
	return b.String()
}

// blockStyle resolves a block's paragraph style: headings win, then the
// inherited style (Quote), else none.
func blockStyle(block editors.Node, inherited string) string {
	if hl, _ := block.Attr("headerLevel").(int); hl >= 1 && hl <= 6 {
		return fmt.Sprintf("Heading%d", hl)
	}
	return inherited
}

// flowPara renders a paragraph-like block: headings, flat legacy lists,
// embed-only paragraphs (tables/images/code fallbacks), and prose.
func (w *docxWriter) flowPara(block editors.Node, style string, ilvl int) string {
	// Legacy flat list shape (listType attr, editor-built). Each paragraph
	// owns a fresh num: flat paras are separate blocks, and sharing one
	// would merge them into a single list on read.
	if lt, _ := block.Attr("listType").(string); lt == "bullet" || lt == "ordered" {
		numID := w.numForList(lt == "ordered", 1, ilvl)
		numPr := fmt.Sprintf(`<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, docxIlvl(ilvl), numID)
		return w.styledPara(blockStyle(block, style), w.runsOfParagraph(block), numPr)
	}
	// Legacy flat checkbox line: runsOfParagraph already emits the
	// indicator glyph ahead of the text, so this is plain prose.
	if editors.LeadingCheckboxEmbed(block) != nil {
		return w.styledPara(blockStyle(block, style), w.runsOfParagraph(block), "")
	}
	// Embed-only blocks.
	if kids := block.Children(); len(kids) == 1 {
		if eb, ok := kids[0].(*editors.EmbedNode); ok {
			if out, done := w.embedBlock(eb); done {
				return out
			}
		}
	}
	return w.styledPara(blockStyle(block, style), w.runsOfParagraph(block), "")
}

// embedBlock renders a lone embed paragraph. done is false when the embed
// is inline content after all (fall back to run emission).
func (w *docxWriter) embedBlock(eb *editors.EmbedNode) (string, bool) {
	switch eb.Kind() {
	case "table":
		return w.table(eb), true
	case "image":
		url, _ := eb.Attr("url").(string)
		alt, _ := eb.Attr("alt").(string)
		ir := docxRun{imageURL: url, imageAlt: alt}
		readSuggest(eb, &ir)
		ir.comments = w.commentMarks[eb.NodeID()]
		out := w.styledPara("", []docxRun{ir}, "")
		// Unresolvable images drop the drawing but keep any comment
		// range (the thread survives in comments.xml either way).
		if !strings.Contains(out, "<w:drawing>") && !strings.Contains(out, "commentRangeStart") {
			return "", true
		}
		return out, true
	case "fence":
		// Live embeds (graph/mermaid/table/…) persist as a code
		// block keeping the language for the round-trip, preceded by a
		// preview drawing when the host supplies a snapshot: Word shows
		// the image, the host drops it once the fence goes live again.
		body, _ := eb.Attr(editors.FenceBodyAttr).(string)
		info, _ := eb.Attr(editors.FenceInfoAttr).(string)
		style := w.codeStyleFor(info)
		var b strings.Builder
		if img := w.safeSnapshot(info, body); img != nil {
			b.WriteString(w.snapshotDrawingPara(info, body, img))
		}
		for _, line := range strings.Split(body, "\n") {
			b.WriteString(w.styledPara(style, []docxRun{{text: line}}, ""))
		}
		return b.String(), true
	case "raw":
		// Foreign source (e.g. raw HTML) rides a code block rather than
		// vanishing: visible, verbatim, clearly marked as carried.
		data, _ := eb.Attr(editors.RawDataAttr).(string)
		var b strings.Builder
		for _, line := range strings.Split(data, "\n") {
			b.WriteString(w.styledPara("Code", []docxRun{{text: line}}, ""))
		}
		return b.String(), true
	}
	return "", false
}

// styledPara assembles one w:p: optional style, optional numbering, runs
// (with comment-range markers).
func (w *docxWriter) styledPara(style string, runs []docxRun, numPr string) string {
	var b strings.Builder
	b.WriteString(`<w:p>`)
	if style != "" || numPr != "" {
		b.WriteString(`<w:pPr>`)
		if style != "" {
			b.WriteString(`<w:pStyle w:val="` + style + `"/>`)
		}
		if numPr != "" {
			b.WriteString(numPr)
		}
		b.WriteString(`</w:pPr>`)
	}
	w.emitParaRuns(&b, runs)
	b.WriteString(`</w:p>`)
	return b.String()
}

// table renders a table embed with single borders. Cell markdown
// re-parses to runs so marks survive; the grid itself is structure-only.
func (w *docxWriter) table(eb *editors.EmbedNode) string {
	gh, gr := editors.TableGridOf(eb)
	ncols := len(gh)
	if ncols == 0 {
		return `<w:p/>`
	}
	var b strings.Builder
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="0" w:type="auto"/><w:tblBorders>`)
	for _, edge := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		b.WriteString(`<w:` + edge + ` w:val="single" w:sz="4" w:space="0" w:color="auto"/>`)
	}
	b.WriteString(`</w:tblBorders><w:tblLayout w:type="autofit"/></w:tblPr><w:tblGrid>`)
	for range gh {
		b.WriteString(`<w:gridCol/>`)
	}
	b.WriteString(`</w:tblGrid>`)
	emitRow := func(cells []editors.TableCell) {
		b.WriteString(`<w:tr>`)
		for c := 0; c < ncols; c++ {
			md := ""
			if c < len(cells) {
				md = cells[c].Markdown()
			}
			b.WriteString(`<w:tc><w:tcPr><w:tcW w:w="0" w:type="auto"/></w:tcPr>`)
			runs := runsOfMarkdown(md)
			if len(runs) == 0 {
				b.WriteString(`<w:p/>`)
			} else {
				b.WriteString(`<w:p>`)
				w.emitParaRuns(&b, runs)
				b.WriteString(`</w:p>`)
			}
			b.WriteString(`</w:tc>`)
		}
		b.WriteString(`</w:tr>`)
	}
	emitRow(gh)
	for _, row := range gr {
		emitRow(row)
	}
	b.WriteString(`</w:tbl>`)
	return b.String()
}
