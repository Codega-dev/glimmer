package docx

import (
	"archive/zip"
	"bytes"
	"github.com/ricochet2200/glimmer/editors"
	"image"
	"strings"
	"testing"
)

// Gap-targeted tests for the DOCX subset: branches the round-trip and
// fixture suites don't reach (fallback paths, legacy flat shapes,
// malformed-but-tolerated input). Each pins a no-drop/no-crash rule.

func saveOpen(t *testing.T, fl DocxFlavor, doc editors.Node) (editors.Node, *DocxFlavor) {
	t.Helper()
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	fl2, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	return doc2, fl2
}

func TestDocxCover_FlatListShapes(t *testing.T) {
	doc := editors.NewDocNode()
	bullet := editors.NewParagraphNode()
	bullet.SetAttr("listType", "bullet")
	bullet.AppendChild(editors.NewTextRunNode("b1"))
	ordered := editors.NewParagraphNode()
	ordered.SetAttr("listType", "ordered")
	ordered.AppendChild(editors.NewTextRunNode("o1"))
	doc.AppendChild(bullet)
	doc.AppendChild(ordered)

	fl := DocxFlavor{}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	body := parts["word/document.xml"]
	if strings.Count(body, "<w:numPr>") != 2 {
		t.Errorf("flat lists emitted %d numPr, want 2", strings.Count(body, "<w:numPr>"))
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if got := (editors.MarkdownFlavor{}).Serialize(doc2); !strings.Contains(got, "b1") || !strings.Contains(got, "o1") {
		t.Errorf("flat lists lost: %q", got)
	}
}

func TestDocxCover_MidTextEmbeds(t *testing.T) {
	doc := editors.NewDocNode()
	para := editors.NewParagraphNode()
	para.AppendChild(editors.NewTextRunNode("a "))
	para.AppendChild(editors.NewRawEmbed("html", "<b>x</b>"))
	img := editors.NewEmbedNode(nil)
	img.SetAttr("kind", "image")
	img.SetAttr("url", "nowhere.png")
	img.SetAttr("alt", "gone")
	para.AppendChild(img)
	cb := editors.NewEmbedNode(editors.NewCheckboxEmbedRenderer())
	cb.SetAttr("kind", "checkbox")
	cb.SetAttr("checked", true)
	para.AppendChild(cb)
	para.AppendChild(editors.NewTextRunNode(""))
	sent := editors.NewEmbedNode(nil)
	sent.SetAttr("kind", "widget")
	sent.SetAttr("id", "w1")
	para.AppendChild(sent)
	bare := editors.NewEmbedNode(nil)
	para.AppendChild(bare)
	doc.AppendChild(para)

	fl := DocxFlavor{MarkdownFlavor: editors.MarkdownFlavor{OnLoadImage: docxTestImage}}
	before := fl.Serialize(doc)
	doc2, _ := saveOpen(t, fl, doc)
	after := (editors.MarkdownFlavor{}).Serialize(doc2)
	// Unresolvable image dropped; checkbox glyph, sentinel literal kept.
	for _, want := range []string{"a", "☒", "{{widget:w1}}"} {
		if !strings.Contains(after, want) {
			t.Errorf("mid-text fallback lacks %q:\nbefore: %q\nafter:  %q", want, before, after)
		}
	}
	if strings.Contains(after, "nowhere.png") {
		t.Errorf("unresolvable mid-text image should drop: %q", after)
	}
}

func TestDocxCover_EmbedBlockFallbacks(t *testing.T) {
	doc := editors.NewDocNode()
	fence := editors.NewEmbedNode(nil)
	fence.SetAttr("kind", "fence")
	fence.SetAttr(editors.FenceInfoAttr, "mermaid")
	fence.SetAttr(editors.FenceBodyAttr, "graph TD")
	fp := editors.NewParagraphNode()
	fp.AppendChild(fence)
	raw := editors.NewParagraphNode()
	raw.AppendChild(editors.NewRawEmbed("html", "<div>\nraw line\n</div>"))
	unk := editors.NewEmbedNode(nil)
	unk.SetAttr("kind", "mystery")
	unk.SetAttr("id", "z9")
	up := editors.NewParagraphNode()
	up.AppendChild(unk)
	doc.AppendChild(fp)
	doc.AppendChild(raw)
	doc.AppendChild(up)

	fl := DocxFlavor{}
	doc2, _ := saveOpen(t, fl, doc)
	after := (editors.MarkdownFlavor{}).Serialize(doc2)
	for _, want := range []string{"```mermaid", "graph TD", "raw line", "{{mystery:z9}}"} {
		if !strings.Contains(after, want) {
			t.Errorf("embed fallback lacks %q:\n%s", want, after)
		}
	}
}

func TestDocxCover_ImageOnlyUnresolvableDoc(t *testing.T) {
	doc := editors.NewDocNode()
	para := editors.NewParagraphNode()
	img := editors.NewEmbedNode(nil)
	img.SetAttr("kind", "image")
	img.SetAttr("url", "gone.png")
	para.AppendChild(img)
	doc.AppendChild(para)

	fl := DocxFlavor{}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	// No block rendered anything: the writer still emits a valid body.
	parts := docxParts(t, data)
	if !strings.Contains(parts["word/document.xml"], "w:sectPr") {
		t.Error("body lost its sectPr")
	}
	if _, _, err := OpenDocx(data); err != nil {
		t.Fatalf("reopen: %v", err)
	}
}

func TestDocxCover_CodeStyleVariants(t *testing.T) {
	w := &docxWriter{codeStyles: map[string]string{}}
	if got := w.codeStyleFor(""); got != "Code" {
		t.Errorf("bare = %q", got)
	}
	if got, again := w.codeStyleFor("go"), w.codeStyleFor("go"); got != again || got != "Code_go" {
		t.Errorf("reuse = %q/%q", got, again)
	}
	// Sanitized collision dedupes deterministically.
	a, b := w.codeStyleFor("c++"), w.codeStyleFor("c#")
	if a == b || a != "Code_c__" {
		t.Errorf("collision: %q vs %q", a, b)
	}
	long := w.codeStyleFor("averylonglanguagenamethatexceedslimits")
	if len(long) > 32 {
		t.Errorf("untruncated: %q", long)
	}
	if got := w.codeStyleFor("F#"); got == "" || got == "Code" {
		t.Errorf("odd name: %q", got)
	}
}

func TestDocxCover_IlvlAndStartClamps(t *testing.T) {
	if docxIlvl(-3) != 0 || docxIlvl(99) != 8 || docxIlvl(4) != 4 {
		t.Error("docxIlvl clamps wrong")
	}
	w := &docxWriter{}
	// Every list allocates its own num, even identical ones: adjacent
	// lists must never merge on read.
	a, b := w.numForList(true, 2, 0), w.numForList(true, 2, 0)
	if a == b {
		t.Error("identical lists shared a num")
	}
	if w.numForList(true, 0, 0) == 0 || w.numForList(false, 1, 0) == 0 {
		t.Error("allocation failed")
	}
}

func TestDocxCover_LoadMediaPaths(t *testing.T) {
	f := &DocxFlavor{media: map[string][]byte{"word/media/a.png": {0}}}
	if f.loadMedia("word/media/a.png") != nil {
		t.Error("garbage bytes should not decode")
	}
	if f.loadMedia("missing.png") != nil {
		t.Error("missing should be nil without host")
	}
	// Bare filename resolves against the media folder.
	f.media["word/media/bare.png"] = []byte{1}
	if f.loadMedia("bare.png") != nil {
		t.Error("garbage bare bytes should not decode")
	}
	// Host fallback serves what the archive lacks.
	f.hostLoader = docxTestImage
	f.wired = true
	if img := f.loadMedia("anything.png"); img == nil || img.Bounds().Dx() != 4 {
		t.Error("host fallback not consulted")
	}
	var nilFlavor *DocxFlavor
	if nilFlavor.loadMedia("x") != nil {
		t.Error("nil flavor should resolve nil")
	}
}

func TestDocxCover_MonoFaces(t *testing.T) {
	for _, f := range []string{"Consolas", "courier new", "Menlo", "UI-Monospace"} {
		if !docxMonoFace(f) {
			t.Errorf("%q should read as mono", f)
		}
	}
	for _, f := range []string{"Calibri", "Arial", "", "Wingdings"} {
		if docxMonoFace(f) {
			t.Errorf("%q should not read as mono", f)
		}
	}
}

func TestDocxCover_JoinCellText(t *testing.T) {
	if joinCellText("", "") != "" || joinCellText("a", "") != "a" ||
		joinCellText("", "b") != "b" || joinCellText("a", "b") != "a b" {
		t.Error("joinCellText combos wrong")
	}
}

func TestDocxCover_StyleListInference(t *testing.T) {
	if ordered, ilvl, ok := styleListInfo("ListBullet", ""); ordered || ilvl != 0 || !ok {
		t.Errorf("ListBullet = %v/%d/%v", ordered, ilvl, ok)
	}
	if ordered, ilvl, ok := styleListInfo("List Bullet 2", ""); ordered || ilvl != 1 || !ok {
		t.Errorf("List Bullet 2 = %v/%d/%v", ordered, ilvl, ok)
	}
	if ordered, ilvl, ok := styleListInfo("ListNumber3", ""); !ordered || ilvl != 2 || !ok {
		t.Errorf("ListNumber3 = %v/%d/%v", ordered, ilvl, ok)
	}
	if ordered, ilvl, ok := styleListInfo("Custom", "List Number"); !ordered || ilvl != 0 || !ok {
		t.Errorf("name fallback = %v/%d/%v", ordered, ilvl, ok)
	}
	if _, _, ok := styleListInfo("ListParagraph", ""); ok {
		t.Error("ListParagraph must not infer a list")
	}
	if _, _, ok := styleListInfo("Normal", ""); ok {
		t.Error("Normal must not infer a list")
	}
	// End to end: style-only bullets nest by level suffix.
	docXML := `<?xml version="1.0"?><w:document xmlns:w="x"><w:body>` +
		`<w:p><w:pPr><w:pStyle w:val="List Bullet"/></w:pPr><w:r><w:t>a</w:t></w:r></w:p>` +
		`<w:p><w:pPr><w:pStyle w:val="List Bullet 2"/></w:pPr><w:r><w:t>b</w:t></w:r></w:p>` +
		`<w:p><w:pPr><w:pStyle w:val="List Number"/></w:pPr><w:r><w:t>c</w:t></w:r></w:p>` +
		`<w:sectPr/></w:body></w:document>`
	_, doc, err := OpenDocx(zippedPart(t, "word/document.xml", docXML))
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	got := (editors.MarkdownFlavor{}).Serialize(doc)
	if got != "- a\n  - b\n\n1. c" {
		t.Errorf("style lists:\n%s", got)
	}
}

func TestDocxCover_EmptyBodyDoc(t *testing.T) {
	data := zippedPart(t, "word/document.xml",
		`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
			`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`+
			`<w:body><w:sectPr/></w:body></w:document>`)
	_, doc, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if len(editors.LeavesInOrder(doc)) == 0 {
		t.Error("empty body must still yield an editable leaf")
	}
}

func TestDocxCover_NestedTableSpansIsolated(t *testing.T) { // gridSpan/vMerge markers inside a nested (flattened) table must not
	// leak onto the outer cell.
	docXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
		`<w:tbl><w:tr><w:tc><w:p><w:r><w:t>outer</w:t></w:r></w:p>` +
		`<w:tbl><w:tr><w:tc><w:tcPr><w:gridSpan w:val="3"/><w:vMerge/></w:tcPr>` +
		`<w:p><w:r><w:t>inner</w:t></w:r></w:p></w:tc></w:tr></w:tbl>` +
		`</w:tc></w:tr></w:tbl>` +
		`<w:sectPr/></w:body></w:document>`
	data := zippedPart(t, "word/document.xml", docXML)
	_, doc, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	got := (editors.MarkdownFlavor{}).Serialize(doc)
	if !strings.Contains(got, "outer") || !strings.Contains(got, "inner") {
		t.Errorf("nested text lost: %q", got)
	}
}

// zippedPart builds a minimal archive holding one part.
func zippedPart(t *testing.T, name, body string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fw, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDocxCover_TableCellLinkAndImage(t *testing.T) {
	src := "| A |\n| --- |\n| [t](https://c.test) ![i](im.png) |"
	fl := DocxFlavor{MarkdownFlavor: editors.MarkdownFlavor{OnLoadImage: docxTestImage}}
	doc := fl.Parse(src)
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	// Hyperlink targets live in the rels (referenced by ID from the body).
	if !strings.Contains(parts["word/document.xml"], "w:hyperlink") {
		t.Error("cell link lost from body")
	}
	if !strings.Contains(parts["word/_rels/document.xml.rels"], "https://c.test") {
		t.Error("cell link target lost from rels")
	}
	fl2, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	_ = fl2
	after := (editors.MarkdownFlavor{}).Serialize(doc2)
	for _, want := range []string{"[t](https://c.test)", "![i](word/media/image1.png)"} {
		if !strings.Contains(after, want) {
			t.Errorf("cell content lacks %q:\n%s", want, after)
		}
	}
}

// TestDocxCover_HostileStructure feeds structurally malformed document XML// (stray table parts, misnested runs, impossible numbering, dangling
// references): the walker must never panic, and surviving text must come
// out intact. Well-formedness of the XML envelope itself is still
// required — that gate lives one layer down.
func TestDocxCover_HostileStructure(t *testing.T) {
	docXML := `<?xml version="1.0"?><w:document xmlns:w="x" xmlns:r="y"><w:body>` +
		`<w:tr><w:tc><w:p><w:r><w:t>stray row</w:t></w:r></w:p></w:tc></w:tr>` +
		`<w:r><w:t>run outside para</w:t></w:r>` +
		`<w:p><w:r><w:p><w:r><w:t>nested para</w:t></w:r></w:p></w:r></w:p>` +
		`<w:p><w:pPr><w:numPr><w:ilvl w:val="99"/><w:numId w:val="-5"/></w:numPr></w:pPr>` +
		`<w:r><w:t>wild numbering</w:t></w:r></w:p>` +
		`<w:p><w:pPr><w:numPr><w:ilvl w:val="abc"/><w:numId/></w:numPr></w:pPr>` +
		`<w:r><w:t>bad numbering</w:t></w:r></w:p>` +
		`<w:p><w:hyperlink><w:r><w:t>no id link</w:t></w:r></w:hyperlink>` +
		`<w:hyperlink r:id="missing"><w:r><w:t>dangling link</w:t></w:r></w:hyperlink></w:p>` +
		`<w:p><w:r><w:drawing><wp:inline><a:blip/></wp:inline></w:drawing></w:r></w:p>` +
		`<w:p><w:r><w:drawing><wp:inline><a:blip r:embed="ghost"/></wp:inline></w:drawing></w:r></w:p>` +
		`<w:t>stray text</w:t>` +
		`<w:tbl></w:tbl>` +
		`<w:tbl><w:tr></w:tr></w:tbl>` +
		`<w:tbl><w:tr><w:tc></w:tc></w:tr></w:tbl>` +
		`<w:tbl><w:tr><w:tc><w:p><w:r><w:t>c</w:t></w:r></w:p></w:tc></w:tr></w:tbl>` +
		`<w:p><w:r><w:t>tail</w:t></w:r></w:p>` +
		`<w:sectPr/></w:body></w:document>`
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("walker panicked: %v", r)
		}
	}()
	_, doc, err := OpenDocx(zippedPart(t, "word/document.xml", docXML))
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	var text strings.Builder
	for _, leaf := range editors.LeavesInOrder(doc) {
		if _, ok := leaf.(*editors.EmbedNode); !ok {
			text.WriteString(leaf.Text())
			text.WriteString("\x00")
		}
	}
	got := text.String()
	for _, want := range []string{
		"stray row", "nested para", "wild numbering", "bad numbering",
		"no id link", "dangling link", "tail",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("hostile doc lost %q (got %q)", want, got)
		}
	}
	if strings.Contains(got, "run outside para") || strings.Contains(got, "stray text") {
		t.Errorf("stray runs leaked into content: %q", got)
	}
	// Single-row tables read as headers; cell text lives in the attr.
	_, doc2, err := OpenDocx(zippedPart(t, "word/document.xml", docXML))
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	found := false
	for _, leaf := range editors.LeavesInOrder(doc2) {
		if eb, ok := leaf.(*editors.EmbedNode); ok && eb.Kind() == "table" {
			gh, _ := editors.TableGridOf(eb)
			if len(gh) == 1 && gh[0].Plain == "c" {
				found = true
			}
		}
	}
	if !found {
		t.Error("1x1 hostile table lost its cell")
	}
}

func TestDocxCover_MathParaKeepsText(t *testing.T) {
	// oMathPara is a paragraph for text purposes: its m:t runs survive
	// even though math structure has no model.
	docXML := `<?xml version="1.0"?><w:document xmlns:w="x" xmlns:m="y"><w:body>` +
		`<m:oMathPara><m:oMath><m:r><m:t>x+y</m:t></m:r></m:oMath></m:oMathPara>` +
		`<w:sectPr/></w:body></w:document>`
	_, doc, err := OpenDocx(zippedPart(t, "word/document.xml", docXML))
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if got := (editors.MarkdownFlavor{}).Serialize(doc); !strings.Contains(got, "x+y") {
		t.Errorf("math text lost: %q", got)
	}
}

func TestDocxCover_ImageSizeClamps(t *testing.T) {
	loader := func(url string) image.Image {
		switch url {
		case "huge.png":
			return image.NewRGBA(image.Rect(0, 0, 2000, 2000))
		case "flat.png":
			return image.NewRGBA(image.Rect(0, 0, 0, 0))
		}
		return nil
	}
	fl := DocxFlavor{MarkdownFlavor: editors.MarkdownFlavor{OnLoadImage: loader}}
	doc := editors.NewDocNode()
	for _, url := range []string{"huge.png", "flat.png"} {
		p := editors.NewParagraphNode()
		img := editors.NewEmbedNode(nil)
		img.SetAttr("kind", "image")
		img.SetAttr("url", url)
		p.AppendChild(img)
		doc.AppendChild(p)
	}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	body := docxParts(t, data)["word/document.xml"]
	// 6.5in cap = 5943600 EMU; the zero-area image is skipped outright.
	if !strings.Contains(body, `cx="5943600"`) {
		t.Error("huge image not clamped to the text column")
	}
	if strings.Count(body, "<w:drawing>") != 1 {
		t.Errorf("drawings: %d, want 1 (zero-area skipped)", strings.Count(body, "<w:drawing>"))
	}
}

// TestDocxCover_WriterShapes covers writer branches the markdown-derived
// trees rarely hit: legacy flat checkbox lines, thematic breaks, image
// dedupe, deep-nesting clamps, out-of-range heading levels, empty code,
// nil roots, and marked headings.
func TestDocxCover_WriterShapes(t *testing.T) {
	fl := DocxFlavor{MarkdownFlavor: editors.MarkdownFlavor{OnLoadImage: docxTestImage}}

	// Legacy flat checkbox line + thematic break + marked heading.
	doc := editors.NewDocNode()
	cb := editors.NewParagraphNode()
	embed := editors.NewEmbedNode(editors.NewCheckboxEmbedRenderer())
	embed.SetAttr("kind", "checkbox")
	embed.SetAttr("checked", true)
	cb.AppendChild(embed)
	cb.AppendChild(editors.NewTextRunNode("task text"))
	doc.AppendChild(cb)
	doc.AppendChild(editors.NewThematicBreakNode())
	h := editors.NewParagraphNode()
	h.SetAttr("headerLevel", 6)
	bold := editors.NewTextRunNode("deep head")
	bold.SetAttr("bold", true)
	h.AppendChild(bold)
	doc.AppendChild(h)
	odd := editors.NewParagraphNode()
	odd.SetAttr("headerLevel", 7)
	odd.AppendChild(editors.NewTextRunNode("not a heading"))
	doc.AppendChild(odd)
	doc2, _ := saveOpen(t, fl, doc)
	after := (editors.MarkdownFlavor{}).Serialize(doc2)
	for _, want := range []string{"☒", "task text", "---", "######", "**deep head**", "not a heading"} {
		if !strings.Contains(after, want) {
			t.Errorf("writer shape lacks %q:\n%s", want, after)
		}
	}

	// Image dedupe: one part, one rel, both embeds resolve.
	imgDoc := editors.NewDocNode()
	for i := 0; i < 2; i++ {
		p := editors.NewParagraphNode()
		img := editors.NewEmbedNode(nil)
		img.SetAttr("kind", "image")
		img.SetAttr("url", "same.png")
		img.SetAttr("alt", "dup")
		p.AppendChild(img)
		imgDoc.AppendChild(p)
	}
	data, err := fl.SaveDocx(imgDoc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	media := 0
	for name := range parts {
		if strings.HasPrefix(name, "word/media/") {
			media++
		}
	}
	if media != 1 {
		t.Errorf("duplicated media parts: %d", media)
	}
	if n := strings.Count(parts["word/document.xml"], "r:embed"); n != 2 {
		t.Errorf("drawing refs: %d, want 2 (one rel, two uses)", n)
	}

	// Deep nesting clamps instead of emitting invalid ilvls.
	deep := editors.NewDocNode()
	top := editors.NewListNode(false)
	cur := top
	for i := 0; i < 15; i++ {
		li := editors.NewListItemNode()
		para := editors.NewParagraphNode()
		para.AppendChild(editors.NewTextRunNode("lvl"))
		li.AppendChild(para)
		cur.AppendChild(li)
		sub := editors.NewListNode(false)
		li.AppendChild(sub)
		cur = sub
	}
	deep.AppendChild(top)
	deepData, err := fl.SaveDocx(deep)
	if err != nil {
		t.Fatalf("deep save: %v", err)
	}
	deepParts := docxParts(t, deepData)
	for _, bad := range []string{`w:ilvl w:val="9"`, `w:ilvl w:val="15"`, `w:ilvl w:val="12"`} {
		if strings.Contains(deepParts["word/document.xml"], bad) {
			t.Errorf("unclamped ilvl emitted: %s", bad)
		}
	}
	if _, _, err := OpenDocx(deepData); err != nil {
		t.Fatalf("deep reopen: %v", err)
	}

	// Empty code block + nil root.
	empty := editors.NewDocNode()
	empty.AppendChild(editors.NewCodeBlockNode("", ""))
	if _, err := fl.SaveDocx(empty); err != nil {
		t.Errorf("empty code save: %v", err)
	}
	if _, err := fl.SaveDocx(nil); err == nil {
		t.Error("SaveDocx(nil) should fail")
	}
}

// TestDocxCover_FenceReadsLive: a code-styled block whose info names a
// registered fence builder reopens as that live embed — docx carries
// bindings, not just source text. Unregistered infos stay code blocks.
func TestDocxCover_FenceReadsLive(t *testing.T) {
	doc := editors.NewDocNode()
	graph := editors.NewParagraphNode()
	graph.AppendChild(editors.NewFenceEmbed("mermaid", "graph TD\n  A-->B"))
	doc.AppendChild(graph)
	plain := editors.NewDocNode()
	plain.AppendChild(editors.NewCodeBlockNode("select 1", "sql"))
	for _, ch := range plain.Children() {
		doc.AppendChild(ch)
	}

	fl := DocxFlavor{}
	doc2, _ := saveOpen(t, fl, doc)
	foundFence, foundCode := false, false
	for _, b := range doc2.Children() {
		if cb, ok := b.(*editors.CodeBlockNode); ok && cb.Info() == "sql" {
			foundCode = true
		}
	}
	for _, leaf := range editors.LeavesInOrder(doc2) {
		eb, ok := leaf.(*editors.EmbedNode)
		if !ok || eb.Kind() != "fence" || eb.Renderer == nil {
			continue
		}
		if info, _ := eb.Attr(editors.FenceInfoAttr).(string); info == "mermaid" {
			foundFence = true
		}
	}
	if !foundFence {
		t.Error("mermaid fence did not materialize live (no live fence embed with info mermaid)")
	}
	if !foundCode {
		t.Error("unregistered sql block should stay a code block")
	}
	if got := (editors.MarkdownFlavor{}).Serialize(doc2); !strings.Contains(got, "```mermaid") || !strings.Contains(got, "A-->B") {
		t.Errorf("live fence lost its body: %q", got)
	}
}

// TestDocxCover_SnapshotPairedWrite: with Snapshot set, a fence saves as
// drawing + code; reopening drops the drawing once the fence is live, so
// Word shows save-time pixels while garnish re-queries. Nil/zero-area
// snapshots degrade to code alone, and a panicking provider never fails
// the save.
func TestDocxCover_SnapshotPairedWrite(t *testing.T) {
	fenceDoc := func() editors.Node {
		doc := editors.NewDocNode()
		p := editors.NewParagraphNode()
		p.AppendChild(editors.NewFenceEmbed("mermaid", "graph TD\n  A-->B"))
		doc.AppendChild(p)
		return doc
	}

	fl := DocxFlavor{Snapshot: func(info, body string) image.Image {
		if info != "mermaid" || !strings.Contains(body, "A-->B") {
			t.Errorf("snapshot args = %q/%q", info, body)
		}
		return docxTestImage("")
	}}
	data, err := fl.SaveDocx(fenceDoc())
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	body := parts["word/document.xml"]
	if strings.Count(body, "<w:drawing>") != 1 {
		t.Error("paired write should emit exactly one preview drawing")
	}
	if !strings.Contains(body, "live-fence:mermaid") {
		t.Error("preview drawing lacks the live-fence marker")
	}
	media := 0
	for name := range parts {
		if strings.HasPrefix(name, "word/media/") {
			media++
		}
	}
	if media != 1 {
		t.Errorf("media parts = %d, want 1", media)
	}

	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	images, fences := 0, 0
	for _, leaf := range editors.LeavesInOrder(doc2) {
		if eb, ok := leaf.(*editors.EmbedNode); ok {
			switch eb.Kind() {
			case "image":
				images++
			case "fence":
				fences++
			}
		}
	}
	if images != 0 || fences != 1 {
		t.Errorf("reopen = %d images + %d fences, want 0 + 1 (preview dropped, fence live)", images, fences)
	}
	if got := (editors.MarkdownFlavor{}).Serialize(doc2); !strings.Contains(got, "A-->B") {
		t.Errorf("fence body lost through the paired round-trip: %q", got)
	}

	// Degrades: nil, zero-area, and panicking providers keep code alone.
	for name, snap := range map[string]func(info, body string) image.Image{
		"nil":       nil,
		"zero-area": func(info, body string) image.Image { return image.NewRGBA(image.Rect(0, 0, 0, 0)) },
		"panic":     func(info, body string) image.Image { panic("hostile provider") },
	} {
		data, err := DocxFlavor{Snapshot: snap}.SaveDocx(fenceDoc())
		if err != nil {
			t.Fatalf("%s: SaveDocx: %v", name, err)
		}
		if got := docxParts(t, data)["word/document.xml"]; strings.Contains(got, "<w:drawing>") {
			t.Errorf("%s: should degrade to code alone, got a drawing", name)
		}
	}
}
