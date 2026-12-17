package docx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"github.com/ricochet2200/glimmer/editors"
	"io"
	"strconv"
	"strings"
	"time"
)

// This file parses Word .docx into the editor's node model: the inverse of
// docx_write.go and the reader half of the DOCX subset contract. Only the
// standard library is used; element matching is by XML local name so
// foreign prefixes and reordered attributes never matter.
//
// Read policy per construct:
//   - Paragraphs, headings (Heading 1–6/Title styles), bold/italic/strike/
//     underline/code-span/link runs, lists (bullet/decimal/letter/roman via
//     numbering.xml, with start overrides), tables, and images (media parts
//     decoded for display, re-encoded on save) round-trip.
//   - Revisions are accepted: insertions kept, deletions dropped.
//   - Headers, footers, footnotes, endnotes, textboxes, VML pictures, and
//     math outside paragraphs are dropped (body text kept where the walk
//     meets it; floating/secondary-part text is lost).
//   - Comments read into a CommentStore (comments.xml + range markers);
//     dangling markers and part-less ranges are ignored.
//   - Subscript/superscript, colors, highlighting, alignment, and indents
//     have no tree model yet: text kept, formatting dropped.
//   - Merged table cells flatten into their primary cell (text appended,
//     structure lost); nested tables flatten into the parent cell.
//   - Task glyphs (☐/☒, the writer's own checklist spelling) lift back to
//     task items; Word-native checkbox controls flatten to text.

// docxComment is one parsed comments.xml entry: authorship plus text.
type docxComment struct {
	author string
	at     int64 // unix seconds; 0 when the date is missing or unparsable
	text   string
}

// docxRevision is one open w:ins/w:del marker: the suggestion kind plus
// Word authorship for the tree's provenance attrs.
type docxRevision struct {
	kind   string // editors.SuggestIns | editors.SuggestDel
	author string
	at     int64
}

// docxRevisionMark reads a w:ins/w:del marker's kind plus Word
// authorship for the tree's suggestion provenance attrs.
func docxRevisionMark(e xml.StartElement, kind string) docxRevision {
	m := docxRevision{kind: kind}
	m.author, _ = xmlAttr(e, "author")
	if ds, ok := xmlAttr(e, "date"); ok {
		if ts, err := time.Parse(time.RFC3339, ds); err == nil {
			m.at = ts.Unix()
		}
	}
	return m
}

// docxRel is one package/document relationship.
type docxRel struct {
	typ      string
	target   string
	external bool
}

// docxNum maps a numbering numId to its abstract and start overrides.
type docxNum struct {
	abstract  int
	starts    map[int]int // ilvl → start override
	ordered   bool        // resolved from the abstract's level formats
	hasLevels bool
}

// docxRead carries the parsed support parts while walking document.xml.
type docxRead struct {
	flav      *DocxFlavor
	rels      map[string]docxRel
	nums      map[int]*docxNum
	abstracts map[int]map[int]string // abstractId → ilvl → numFmt
	styles    map[string]string      // normalized style id → role
	codeInfo  map[string]string      // normalized style id → code language
	styleName map[string]string      // normalized style id → display name
	synOrder  map[int]bool           // synthetic numId → ordered (style lists)
	// commentLeaves records tree leaf IDs per comment-range ID for anchor
	// building once the tree completes.
	commentLeaves map[string][]string
	media         map[string][]byte
}

// docxArchiveLimits bound hostile input: declared sizes gate the total
// before any decompression, and each part reads through a limiter so a
// lying header cannot balloon memory either. Real documents are kilobytes
// to low megabytes; these caps sit orders of magnitude above that.
const (
	docxMaxArchiveBytes = 64 << 20
	docxMaxPartBytes    = 32 << 20
	docxMaxFiles        = 10000
)

func (f *DocxFlavor) parseDocx(data []byte) (editors.Node, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		f.media = nil
		return nil, fmt.Errorf("docx: not a zip archive: %v", err)
	}
	// Zip-bomb guard on declared sizes (no decompression yet): hostile
	// archives claim gigabytes. Totals stay far above any real document.
	if len(zr.File) > docxMaxFiles {
		f.media = nil
		return nil, fmt.Errorf("docx: too many files (%d)", len(zr.File))
	}
	var total uint64
	for _, fz := range zr.File {
		total += fz.UncompressedSize64
		if total > docxMaxArchiveBytes {
			f.media = nil
			return nil, fmt.Errorf("docx: archive too large")
		}
	}
	var docXML, relsXML, numberingXML, stylesXML, commentsXML, coreXML, customXML []byte
	media := map[string][]byte{}
	carried := map[string][]byte{}
	for _, fz := range zr.File {
		name := fz.Name
		var part []byte
		read := func() bool {
			rc, err := fz.Open()
			if err != nil {
				return false
			}
			defer rc.Close()
			// Limited read: a lying header must not balloon memory.
			part, err = io.ReadAll(io.LimitReader(rc, docxMaxPartBytes+1))
			return err == nil && len(part) <= docxMaxPartBytes
		}
		switch {
		case name == "word/document.xml":
			if read() {
				docXML = part
			}
		case name == "word/_rels/document.xml.rels":
			if read() {
				relsXML = part
			}
		case name == "word/numbering.xml":
			if read() {
				numberingXML = part
			}
		case name == "word/styles.xml":
			if read() {
				stylesXML = part
			}
		case name == "word/comments.xml":
			if read() {
				commentsXML = part
			}
		case name == docxPropsCore || name == docxPropsCustom:
			// Parsed into Meta, and also kept: the writer patches the
			// elements it models and copies the rest through.
			if read() {
				carried[name] = part
				if name == docxPropsCore {
					coreXML = part
				} else {
					customXML = part
				}
			}
		case name == "[Content_Types].xml" || name == "_rels/.rels":
			// Regenerated unconditionally: skipped, never carried.
		case strings.HasPrefix(name, "word/media/"):
			if read() {
				media[name] = part
			}
		default:
			// Unmodeled parts (headers, footers, footnotes, settings,
			// per-part rels, …) carry through byte-for-byte for
			// re-emission on save.
			if read() {
				carried[name] = part
			}
		}
	}
	if docXML == nil {
		f.media = nil
		return nil, fmt.Errorf("docx: word/document.xml missing")
	}
	d := &docxRead{
		flav:      f,
		rels:      parseDocxRels(relsXML),
		nums:      map[int]*docxNum{},
		abstracts: map[int]map[int]string{},
		styles:    map[string]string{},
		codeInfo:  map[string]string{},
		styleName: map[string]string{},
		synOrder: map[int]bool{
			docxSynBulletNum:  false,
			docxSynOrderedNum: true,
		},
		media: media,
	}
	if numberingXML != nil {
		d.parseNumbering(numberingXML)
	}
	if stylesXML != nil {
		d.parseStyles(stylesXML)
	}
	doc, err := d.parseDocument(docXML)
	if err != nil {
		f.media = nil
		f.Comments = nil
		f.carriedParts = nil
		return nil, err
	}
	f.media = media
	// Deterministic IDs before comment anchoring: anchors resolve against
	// this tree, so they must see the final (shared-across-replicas) IDs.
	// The walk recorded comment-range leaves under pre-renumber IDs —
	// translate those records onto the final tree.
	remap := editors.RenumberDeterministic(doc)
	for cid, leaves := range d.commentLeaves {
		for i, id := range leaves {
			if nid, ok := remap[id]; ok {
				leaves[i] = nid
			}
		}
		d.commentLeaves[cid] = leaves
	}
	if dn, ok := doc.(*editors.DocNode); ok {
		dn.SetMeta(readDocxProps(coreXML, customXML, f.metaSchema()))
	}
	f.Comments = d.commentThreads(parseDocxComments(commentsXML), doc)
	f.carriedParts = carried
	return doc, nil
}

// --- support parts ---
func xmlAttr(e xml.StartElement, local string) (string, bool) {
	for _, a := range e.Attr {
		if a.Name.Local == local {
			return a.Value, true
		}
	}
	return "", false
}
func xmlAttrInt(e xml.StartElement, local string) int {
	v, ok := xmlAttr(e, local)
	if !ok {
		return 0
	}
	n, _ := strconv.Atoi(v)
	return n
}

// docxOnOff reads an OOXML on/off attribute: absent means true.
func docxOnOff(e xml.StartElement) bool {
	v, ok := xmlAttr(e, "val")
	if !ok {
		return true
	}
	switch strings.ToLower(v) {
	case "false", "0", "off", "none":
		return false
	}
	return true
}
func parseDocxRels(data []byte) map[string]docxRel {
	out := map[string]docxRel{}
	if data == nil {
		return out
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "Relationship" {
			continue
		}
		id, _ := xmlAttr(se, "Id")
		typ, _ := xmlAttr(se, "Type")
		target, _ := xmlAttr(se, "Target")
		mode, _ := xmlAttr(se, "TargetMode")
		if id == "" {
			continue
		}
		out[id] = docxRel{typ: typ, target: target, external: mode == "External"}
	}
}
