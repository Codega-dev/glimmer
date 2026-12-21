package docx

import (
	"archive/zip"
	"bytes"
	"github.com/ricochet2200/glimmer/editors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

// This is the anti-self-compatibility test: hand-written Word-style markup
// (never produced by our writer) must parse to the expected tree. It pins
// the M1 reader policy for foreign constructs.

const docxFixtureNumbering = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
	`<w:abstractNum w:abstractNumId="5"><w:lvl w:ilvl="0"><w:numFmt w:val="upperRoman"/></w:lvl></w:abstractNum>` +
	`<w:abstractNum w:abstractNumId="6"><w:lvl w:ilvl="0"><w:numFmt w:val="bullet"/></w:lvl><w:lvl w:ilvl="1"><w:numFmt w:val="bullet"/></w:lvl></w:abstractNum>` +
	`<w:num w:numId="7"><w:abstractNumId w:val="5"/></w:num>` +
	`<w:num w:numId="8"><w:abstractNumId w:val="6"/></w:num>` +
	`</w:numbering>`

const docxFixtureStyles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
	`<w:style w:styleId="MyHead"><w:name w:val="Heading 2"/></w:style>` +
	`<w:style w:styleId="MyCode"><w:name w:val="Code"/></w:style>` +
	`<w:style w:styleId="Code_py"><w:name w:val="python"/></w:style>` +
	`</w:styles>`

const docxFixtureRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rHx" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="https://word.test/page" TargetMode="External"/>` +
	`<Relationship Id="rImg" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/p.png"/>` +
	`</Relationships>`

const docxFixtureDoc = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing">` +
	`<w:body>` +
	`<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Hi</w:t></w:r></w:p>` +
	`<w:p><w:pPr><w:pStyle w:val="MyHead"/></w:pPr><w:r><w:t>Sub</w:t></w:r></w:p>` +
	`<w:p><w:pPr><w:pStyle w:val="Title"/></w:pPr><w:r><w:t>Doc title</w:t></w:r></w:p>` +
	`<w:p>` +
	`<w:r><w:rPr><w:rStyle w:val="Strong"/></w:rPr><w:t>strong</w:t></w:r>` +
	`<w:r><w:rPr><w:rStyle w:val="Emphasis"/></w:rPr><w:t>emph</w:t></w:r>` +
	`<w:r><w:rPr><w:b w:val="false"/></w:rPr><w:t>plain</w:t></w:r>` +
	`<w:r><w:rPr><w:dstrike/></w:rPr><w:t>gone2</w:t></w:r>` +
	`<w:r><w:rPr><w:u w:val="none"/></w:rPr><w:t>plain2</w:t></w:r>` +
	`<w:r><w:rPr><w:vertAlign w:val="superscript"/><w:color w:val="FF0000"/></w:rPr><w:t>sup</w:t></w:r>` +
	`<w:r><w:rPr><w:vanish/></w:rPr><w:t>hidden</w:t></w:r>` +
	`<w:r><w:rPr><w:rFonts w:ascii="Courier"/></w:rPr><w:t>mono</w:t></w:r>` +
	`</w:p>` +
	`<w:p><w:hyperlink r:id="rHx"><w:r><w:t>linked</w:t></w:r></w:hyperlink>` +
	`<w:hyperlink w:anchor="top"><w:r><w:t>anchored</w:t></w:r></w:hyperlink></w:p>` +
	`<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="8"/></w:numPr></w:pPr><w:r><w:t>blt</w:t></w:r></w:p>` +
	`<w:p><w:pPr><w:numPr><w:ilvl w:val="1"/><w:numId w:val="8"/></w:numPr></w:pPr><w:r><w:t>nested</w:t></w:r></w:p>` +
	`<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="7"/></w:numPr></w:pPr><w:r><w:t>roman</w:t></w:r></w:p>` +
	`<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="99"/></w:numPr></w:pPr><w:r><w:t>mystery</w:t></w:r></w:p>` +
	`<w:p><w:r><w:t>a</w:t></w:r><w:r><w:tab/><w:t>b</w:t><w:br/><w:t>c</w:t><w:noBreakHyphen/><w:sym w:font="Wingdings" w:char="F06D"/></w:r>` +
	`<w:fldSimple w:instr="PAGE"><w:r><w:instrText>PAGE</w:instrText></w:r><w:r><w:t>42</w:t></w:r></w:fldSimple></w:p>` +
	`<w:p><w:commentRangeStart w:id="0"/><w:r><w:t>kept</w:t></w:r><w:commentRangeEnd w:id="0"/><w:r><w:ins><w:r><w:t>added</w:t></w:r></w:ins><w:del><w:r><w:t>removed</w:t></w:r></w:del></w:r><w:bookmarkStart w:name="b"/><w:proofErr w:type="spellStart"/><w:r><w:t>tail</w:t></w:r></w:p>` +
	`<w:p><w:pPr><w:pStyle w:val="MyCode"/></w:pPr><w:r><w:t>x = 1</w:t></w:r></w:p>` +
	`<w:p><w:pPr><w:pStyle w:val="Code_py"/></w:pPr><w:r><w:t>print(1)</w:t></w:r></w:p>` +
	`<w:tbl><w:tblPr/><w:tblGrid><w:gridCol/><w:gridCol/></w:tblGrid>` +
	`<w:tr><w:tc><w:p><w:r><w:t>h1</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>h2</w:t></w:r></w:p></w:tc></w:tr>` +
	`<w:tr><w:tc><w:tcPr><w:vMerge w:val="restart"/></w:tcPr><w:p><w:r><w:t>top</w:t></w:r></w:p></w:tc>` +
	`<w:tc><w:tcPr><w:gridSpan w:val="2"/></w:tcPr><w:p><w:r><w:t>wide</w:t></w:r></w:p>` +
	`<w:tbl><w:tr><w:tc><w:p><w:r><w:t>nested para</w:t></w:r></w:p></w:tc></w:tr></w:tbl></w:tc></w:tr>` +
	`<w:tr><w:tc><w:tcPr><w:vMerge/></w:tcPr><w:p><w:r><w:t>folded</w:t></w:r></w:p></w:tc>` +
	`<w:tc><w:p><w:r><w:t>cell</w:t></w:r></w:p></w:tc></w:tr>` +
	`</w:tbl>` +
	`<w:p><w:r><w:drawing><wp:inline><wp:extent cx="9525" cy="9525"/><wp:docPr id="1" name="pic" descr="a pic"/><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:blipFill><a:blip r:embed="rImg"/></pic:blipFill></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>` +
	`<w:p><w:r><w:pict><v:imagedata xmlns:v="urn:schemas-microsoft-com:vml" r:id="rImg"/></w:pict></w:r></w:p>` +
	`<w:sectPr><w:headerReference r:id="rHx"/><w:pgSz w:w="12240" w:h="15840"/></w:sectPr>` +
	`</w:body></w:document>`

// fixtureZip assembles the hand-written parts plus a 1x1 PNG medium.
func fixtureZip(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{G: 200, A: 255})
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("encode fixture png: %v", err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range map[string]string{
		"word/document.xml":            docxFixtureDoc,
		"word/_rels/document.xml.rels": docxFixtureRels,
		"word/numbering.xml":           docxFixtureNumbering,
		"word/styles.xml":              docxFixtureStyles,
		"[Content_Types].xml":          "<Types/>",
		"_rels/.rels":                  "<Rels/>",
	} {
		fw, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create: %v", err)
		}
		if _, err := fw.Write([]byte(body)); err != nil {
			t.Fatalf("zip write: %v", err)
		}
	}
	fw, err := zw.Create("word/media/p.png")
	if err != nil {
		t.Fatalf("zip create media: %v", err)
	}
	if _, err := fw.Write(pngBuf.Bytes()); err != nil {
		t.Fatalf("zip write media: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func fixtureDoc(t *testing.T) (DocxFlavor, editors.Node) {
	t.Helper()
	fl, doc, err := OpenDocx(fixtureZip(t))
	if err != nil {
		t.Fatalf("OpenDocx(fixture): %v", err)
	}
	return *fl, doc
}

func fixtureBlocks(t *testing.T) []editors.Node {
	t.Helper()
	_, doc := fixtureDoc(t)
	return doc.Children()
}

func TestDocxFixture_Headings(t *testing.T) {
	blocks := fixtureBlocks(t)
	if len(blocks) < 3 {
		t.Fatalf("blocks: %d", len(blocks))
	}
	for i, want := range []int{1, 2, 1} {
		hl, _ := blocks[i].Attr("headerLevel").(int)
		if hl != want {
			t.Errorf("block %d headerLevel = %d, want %d", i, hl, want)
		}
	}
}

func TestDocxFixture_RunMarks(t *testing.T) {
	blocks := fixtureBlocks(t)
	if len(blocks) < 4 {
		t.Fatalf("blocks: %d", len(blocks))
	}
	leaves := editors.LeavesInOrder(blocks[3])
	markOf := map[string]map[string]bool{}
	for _, l := range leaves {
		m := map[string]bool{}
		for _, k := range []string{"bold", "italic", "strike", "underline", "code", "linkURL"} {
			if v, _ := l.Attr(k).(bool); v {
				m[k] = true
			}
		}
		if u, _ := l.Attr("linkURL").(string); u != "" {
			m["linkURL"] = true
		}
		markOf[l.Text()] = m
	}
	cases := []struct {
		text string
		mark string // "" means no marks at all
	}{
		{"strong", "bold"},
		{"emph", "italic"},
		{"plain", ""},
		{"gone2", "strike"},
		{"plain2", ""},
		{"sup", ""}, // superscript dropped, text kept
		{"mono", "code"},
	}
	for _, c := range cases {
		m, ok := markOf[c.text]
		if !ok {
			t.Errorf("run %q missing", c.text)
			continue
		}
		if c.mark == "" {
			if len(m) != 0 {
				t.Errorf("run %q marks = %v, want none", c.text, m)
			}
			continue
		}
		if !m[c.mark] || len(m) != 1 {
			t.Errorf("run %q marks = %v, want only %s", c.text, m, c.mark)
		}
	}
	if _, ok := markOf["hidden"]; ok {
		t.Error("vanish run should be dropped")
	}
}

func TestDocxFixture_Links(t *testing.T) {
	blocks := fixtureBlocks(t)
	leaves := editors.LeavesInOrder(blocks[4])
	got := map[string]string{}
	for _, l := range leaves {
		if u, _ := l.Attr("linkURL").(string); u != "" {
			got[l.Text()] = u
		}
	}
	if got["linked"] != "https://word.test/page" {
		t.Errorf("external link: %v", got)
	}
	if _, ok := got["anchored"]; ok {
		t.Errorf("internal anchor should not link: %v", got)
	}
}

func TestDocxFixture_Lists(t *testing.T) {
	blocks := fixtureBlocks(t)
	// One list per numbering run: bullets (with a nested item), roman
	// (ordered), then the unknown numId degrading to bullets.
	bullet, ok := blocks[5].(*editors.ListNode)
	if !ok {
		t.Fatalf("block 5 is %T, want bullet list", blocks[5])
	}
	if bullet.Ordered() {
		t.Error("bullet list detected as ordered")
	}
	if len(bullet.Children()) != 1 {
		t.Fatalf("bullet items: %d, want 1 (nested inside)", len(bullet.Children()))
	}
	roman, ok := blocks[6].(*editors.ListNode)
	if !ok {
		t.Fatalf("block 6 is %T, want roman list", blocks[6])
	}
	if !roman.Ordered() {
		t.Error("roman list not detected as ordered")
	}
	if roman.Start() != 1 {
		t.Errorf("roman start = %d", roman.Start())
	}
	mystery, ok := blocks[7].(*editors.ListNode)
	if !ok {
		t.Fatalf("block 7 is %T, want degraded list", blocks[7])
	}
	if mystery.Ordered() {
		t.Error("unknown numId should degrade to bullets")
	}
}

func TestDocxFixture_SpecialsAndRevisions(t *testing.T) {
	blocks := fixtureBlocks(t)
	var text strings.Builder
	for _, l := range editors.LeavesInOrder(blocks[8]) {
		text.WriteString(l.Text())
	}
	got := text.String()
	// tab, br-as-hard-break, no-break hyphen, field text; sym + instr dropped.
	if !strings.Contains(got, "a\tb\nc‐") {
		t.Errorf("specials: %q", got)
	}
	if !strings.Contains(got, "42") || strings.Contains(got, "PAGE") {
		t.Errorf("field handling: %q", got)
	}

	var rev strings.Builder
	marks := map[string]string{}
	for _, l := range editors.LeavesInOrder(blocks[9]) {
		rev.WriteString(l.Text())
		if v, _ := l.Attr(editors.SuggestAttr).(string); v != "" {
			marks[l.Text()] = v
		}
	}
	rg := rev.String()
	// Phase 2: revisions are preserved as suggestion marks — insertions
	// and deletions both stay in the tree (flattened on markdown export).
	if !strings.Contains(rg, "keptaddedremovedtail") {
		t.Errorf("revision text lost: %q", rg)
	}
	if marks["added"] != editors.SuggestIns || marks["removed"] != editors.SuggestDel {
		t.Errorf("revision marks: %v", marks)
	}
	if _, ok := marks["kept"]; ok {
		t.Errorf("untracked text marked: %v", marks)
	}
}

func TestDocxFixture_CodeStyles(t *testing.T) {
	blocks := fixtureBlocks(t)
	cb1, ok := blocks[10].(*editors.CodeBlockNode)
	if !ok {
		t.Fatalf("block 10 is %T, want code", blocks[10])
	}
	if cb1.Info() != "" || cb1.CodeText() != "x = 1" {
		t.Errorf("name-styled code: info=%q text=%q", cb1.Info(), cb1.CodeText())
	}
	cb2, ok := blocks[11].(*editors.CodeBlockNode)
	if !ok {
		t.Fatalf("block 11 is %T, want code", blocks[11])
	}
	if cb2.Info() != "python" || cb2.CodeText() != "print(1)" {
		t.Errorf("per-language code: info=%q text=%q", cb2.Info(), cb2.CodeText())
	}
}

func TestDocxFixture_TableMergesAndNesting(t *testing.T) {
	blocks := fixtureBlocks(t)
	para, ok := blocks[12].(*editors.ParagraphNode)
	if !ok {
		t.Fatalf("block 12 is %T, want table paragraph", blocks[12])
	}
	eb, ok := para.Children()[0].(*editors.EmbedNode)
	if !ok || eb.Kind() != "table" {
		t.Fatalf("no table embed in block 13")
	}
	gh, gr := editors.TableGridOf(eb)
	if len(gh) != 2 || gh[0].Plain != "h1" || gh[1].Plain != "h2" {
		t.Fatalf("headers: %+v", gh)
	}
	if len(gr) != 2 {
		t.Fatalf("rows: %d", len(gr))
	}
	// Row 0: [top+folded] [wide]; nested table text flattened into wide.
	if gr[0][0].Plain != "top folded" {
		t.Errorf("vmerge fold: %q", gr[0][0].Plain)
	}
	if !strings.Contains(gr[0][1].Plain, "wide") || !strings.Contains(gr[0][1].Plain, "nested para") {
		t.Errorf("gridspan/nesting: %q", gr[0][1].Plain)
	}
	if gr[1][0].Plain != "cell" || gr[1][1].Plain != "" {
		t.Errorf("row 1: %+v", gr[1])
	}
}

func TestDocxFixture_ImageAndPict(t *testing.T) {
	fl, doc := fixtureDoc(t)
	_ = fl
	var imgs []*editors.EmbedNode
	for _, leaf := range editors.LeavesInOrder(doc) {
		if eb, ok := leaf.(*editors.EmbedNode); ok && eb.Kind() == "image" {
			imgs = append(imgs, eb)
		}
	}
	// Drawing image kept; VML pict dropped.
	if len(imgs) != 1 {
		t.Fatalf("images: %d, want 1 (drawing only)", len(imgs))
	}
	if url, _ := imgs[0].Attr("url").(string); url != "word/media/p.png" {
		t.Errorf("url = %q", url)
	}
	if alt, _ := imgs[0].Attr("alt").(string); alt != "a pic" {
		t.Errorf("alt = %q", alt)
	}
}
