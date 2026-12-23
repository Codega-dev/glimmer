package docx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"github.com/ricochet2200/glimmer/editors"
	"image"
	"image/color"
	"io"
	"strings"
	"testing"
)

// docxTestImage returns a 4x4 red stub behind any URL.
func docxTestImage(url string) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 200, A: 255})
		}
	}
	return img
}

// docxParts unzips data into a name→content map.
func docxParts(t *testing.T, data []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("SaveDocx output is not a zip: %v", err)
	}
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %s: %v", f.Name, err)
		}
		var b bytes.Buffer
		_, _ = b.ReadFrom(rc)
		rc.Close()
		out[f.Name] = b.String()
	}
	return out
}

// assertWellFormedXML fails when part is not parseable XML.
func assertWellFormedXML(t *testing.T, name, part string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(part))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("%s is not well-formed XML: %v", name, err)
		}
	}
}

// docxRoundTrip saves src's tree and reopens it, returning both markdown
// serializations. Images are excluded: media URLs legitimately change.
func docxRoundTrip(t *testing.T, src string) (before, after string) {
	t.Helper()
	fl := DocxFlavor{}
	doc := fl.Parse(src)
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	before = fl.Serialize(doc)
	fl2, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	after = fl2.Serialize(doc2)
	return before, after
}

func TestDocx_SaveHasAllParts(t *testing.T) {
	fl := DocxFlavor{}
	data, err := fl.SaveDocx(fl.Parse("# Title\n\nHello **bold** world"))
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	for _, name := range []string{
		"[Content_Types].xml",
		"_rels/.rels",
		"word/document.xml",
		"word/_rels/document.xml.rels",
		"word/numbering.xml",
		"word/styles.xml",
	} {
		body, ok := parts[name]
		if !ok {
			t.Errorf("missing part %s", name)
			continue
		}
		assertWellFormedXML(t, name, body)
	}
	doc := parts["word/document.xml"]
	for _, want := range []string{"Heading1", "bold", "w:sectPr"} {
		if !strings.Contains(doc, want) {
			t.Errorf("document.xml lacks %q", want)
		}
	}
}

func TestDocx_RoundTripProse(t *testing.T) {
	src := "# Title\n\n" +
		"Hello **bold** *italic* ~~strike~~ `code` [link](https://x.test).\n\n" +
		"- bullet one\n- bullet two\n\n" +
		"3. three\n4. four\n\n" +
		"- [ ] todo\n- [x] done\n\n" +
		"> a quote\n\n" +
		"```go\nx := 1\n```\n\n" +
		"| Name | Note |\n| --- | --- |\n| **kept** | plain |"
	before, after := docxRoundTrip(t, src)
	if before != after {
		t.Errorf("prose fixed point broken:\n  save-tree: %q\n  reopened:  %q", before, after)
	}
	for _, want := range []string{"# Title", "**bold**", "*italic*", "~~strike~~", "`code`",
		"[link](https://x.test)", "- bullet one", "3. three", "- [ ] todo", "- [x] done",
		"> a quote", "```go", "| **kept** | plain |"} {
		if !strings.Contains(after, want) {
			t.Errorf("reopened doc lacks %q:\n%s", want, after)
		}
	}
}

func TestDocx_RoundTripNestedList(t *testing.T) {
	src := "- outer\n  - inner\n    - deep\n- back"
	before, after := docxRoundTrip(t, src)
	if before != after {
		t.Errorf("nested list fixed point:\n  save-tree: %q\n  reopened:  %q", before, after)
	}
}

func TestDocx_CodeWithFenceInside(t *testing.T) {
	// Fences inside code are plain lines in OOXML (no escaping needed):
	// the class of corruption the markdown serializer just fixed.
	src := "````\n```\ninner\n```\n````"
	before, after := docxRoundTrip(t, src)
	if before != after {
		t.Errorf("fenced code fixed point:\n  save-tree: %q\n  reopened:  %q", before, after)
	}
	if !strings.Contains(after, "inner") {
		t.Errorf("code content lost: %q", after)
	}
}

func TestDocx_ImageRoundTrip(t *testing.T) {
	fl := DocxFlavor{MarkdownFlavor: editors.MarkdownFlavor{OnLoadImage: docxTestImage}}
	doc := fl.Parse("before\n\n![alt text](pic.png)\n\nafter")
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	raw, ok := parts["word/media/image1.png"]
	if !ok {
		t.Fatalf("no media part; parts: %v", namesOf(parts))
	}
	img, format, err := image.Decode(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("media is not a decodable image: %v", err)
	}
	if format != "png" {
		t.Errorf("media format = %q, want png transcode", format)
	}
	if img.Bounds().Dx() != 4 || img.Bounds().Dy() != 4 {
		t.Errorf("media size = %v, want 4x4", img.Bounds())
	}
	if !strings.Contains(parts["word/document.xml"], "r:embed") {
		t.Error("document.xml has no image reference")
	}

	fl2, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	found := false
	for _, leaf := range editors.LeavesInOrder(doc2) {
		if eb, ok := leaf.(*editors.EmbedNode); ok && eb.Kind() == "image" {
			found = true
			if url, _ := eb.Attr("url").(string); url != "word/media/image1.png" {
				t.Errorf("image url = %q", url)
			}
			if alt, _ := eb.Attr("alt").(string); alt != "alt text" {
				t.Errorf("image alt = %q", alt)
			}
			// The reopened flavor serves its own media: resolve it.
			if got := fl2.loadMedia(urlOf(eb)); got == nil {
				t.Error("reopened flavor cannot resolve its own media")
			} else if got.Bounds().Dx() != 4 {
				t.Errorf("resolved image size = %v, want 4x4", got.Bounds())
			}
		}
	}
	if !found {
		t.Fatalf("no image embed after reopen: %q", fl2.Serialize(doc2))
	}

	// Second save keeps serving media: the image fixed point.
	data2, err := fl2.SaveDocx(doc2)
	if err != nil {
		t.Fatalf("re-save: %v", err)
	}
	if _, ok := docxParts(t, data2)["word/media/image1.png"]; !ok {
		t.Error("re-save dropped the media part")
	}
}

func urlOf(eb *editors.EmbedNode) string {
	url, _ := eb.Attr("url").(string)
	return url
}

func namesOf(parts map[string]string) []string {
	var out []string
	for k := range parts {
		out = append(out, k)
	}
	return out
}

func TestDocx_UnresolvableImageSkipped(t *testing.T) {
	fl := DocxFlavor{} // no loader
	doc := fl.Parse("before\n\n![gone](missing.png)\n\nafter")
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	for name := range parts {
		if strings.HasPrefix(name, "word/media/") {
			t.Errorf("unexpected media part %s", name)
		}
	}
	_, _, err = OpenDocx(data)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
}

func TestDocx_CorruptInput(t *testing.T) {
	if _, _, err := OpenDocx([]byte("not a zip")); err == nil {
		t.Error("OpenDocx(garbage) should fail")
	}
	f := &DocxFlavor{}
	doc := f.ParseDocx([]byte("not a zip"))
	if doc == nil || len(editors.LeavesInOrder(doc)) == 0 {
		t.Fatal("ParseDocx(garbage) must still yield an editable doc")
	}
	if _, _, err := OpenDocx([]byte("PK\x03\x04empty")); err == nil {
		t.Error("OpenDocx(zip without document.xml) should fail")
	}
}

func TestDocx_EmptyDoc(t *testing.T) {
	fl := DocxFlavor{}
	doc := fl.Parse("")
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if len(editors.LeavesInOrder(doc2)) == 0 {
		t.Error("reopened empty doc has no editable leaf")
	}
}

func TestDocx_SecondCycleStable(t *testing.T) { // One-way degradations (nested quotes, raw HTML) must still reach a
	// fixed point by the second cycle.
	src := "> outer\n>\n> > inner\n\n<div>\nraw\n</div>\n\npara"
	fl := DocxFlavor{}
	data1, err := fl.SaveDocx(fl.Parse(src))
	if err != nil {
		t.Fatalf("save 1: %v", err)
	}
	_, doc1, err := OpenDocx(data1)
	if err != nil {
		t.Fatalf("open 1: %v", err)
	}
	fl2 := DocxFlavor{}
	data2, err := fl2.SaveDocx(doc1)
	if err != nil {
		t.Fatalf("save 2: %v", err)
	}
	_, doc2, err := OpenDocx(data2)
	if err != nil {
		t.Fatalf("open 2: %v", err)
	}
	s1 := editors.MarkdownFlavor{}.Serialize(doc1)
	s2 := editors.MarkdownFlavor{}.Serialize(doc2)
	if s1 != s2 {
		t.Errorf("not stable at second cycle:\n  cycle1: %q\n  cycle2: %q", s1, s2)
	}
}

// TestDocx_AdjacentSameStartListsStaySeparate is the fuzzer-found
// regression: two blank-separated "2. " lists merged into one on read
// (the second renumbering to "3. ") because every ordered list shared a
// num. Every ListNode now owns its num, so the second cycle is stable.
// The markdown serializer alternates "." and ")" delimiters for adjacent
// ordered lists (the second list is written with ")"), so markdown keeps
// them separate when parsed again.
func TestDocx_AdjacentSameStartListsStaySeparate(t *testing.T) {
	// Two sibling ordered lists both starting at 2 (goldmark merges
	// same-marker input, so build the tree directly): shared nums used
	// to merge them into one list on read, renumbering the second.
	mkList := func(text string) *editors.ListNode {
		l := editors.NewListNode(true)
		l.SetAttr("start", 2)
		l.SetAttr("tight", true)
		li := editors.NewListItemNode()
		para := editors.NewParagraphNode()
		para.AppendChild(editors.NewTextRunNode(text))
		li.AppendChild(para)
		l.AppendChild(li)
		return l
	}
	doc := editors.NewDocNode()
	doc.AppendChild(mkList("a"))
	doc.AppendChild(mkList("b"))
	fl := DocxFlavor{}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	// Structure: two top-level ordered lists, each starting at 2 with
	// one item ("a" then "b").
	kids := doc2.Children()
	if len(kids) != 2 {
		t.Fatalf("top-level children = %d, want 2", len(kids))
	}
	wantTexts := []string{"a", "b"}
	for i, kid := range kids {
		l, ok := kid.(*editors.ListNode)
		if !ok {
			t.Fatalf("child %d is %T, want *editors.ListNode", i, kid)
		}
		if !l.Ordered() {
			t.Errorf("list %d is not ordered", i)
		}
		if s := l.Start(); s != 2 {
			t.Errorf("list %d Start() = %d, want 2", i, s)
		}
		items := l.Children()
		if len(items) != 1 {
			t.Fatalf("list %d has %d items, want 1", i, len(items))
		}
		var got string
		for _, leaf := range editors.LeavesInOrder(items[0]) {
			got += leaf.Text()
		}
		if got != wantTexts[i] {
			t.Errorf("list %d text = %q, want %q", i, got, wantTexts[i])
		}
	}
	// Markdown: the second list uses ")" so a CommonMark reader keeps the
	// two lists separate.
	if got := (editors.MarkdownFlavor{}).Serialize(doc2); got != "2. a\n\n2) b" {
		t.Errorf("lists merged or renumbered: %q", got)
	}
	// Parse that markdown back: it must still yield two ordered lists
	// that each start at 2.
	doc3 := (editors.MarkdownFlavor{}).Parse("2. a\n\n2) b")
	kids3 := doc3.Children()
	if len(kids3) != 2 {
		t.Fatalf("re-parsed markdown top-level children = %d, want 2", len(kids3))
	}
	for i, kid := range kids3 {
		l, ok := kid.(*editors.ListNode)
		if !ok {
			t.Fatalf("re-parsed child %d is %T, want *editors.ListNode", i, kid)
		}
		if !l.Ordered() {
			t.Errorf("re-parsed list %d is not ordered", i)
		}
		if s := l.Start(); s != 2 {
			t.Errorf("re-parsed list %d Start() = %d, want 2", i, s)
		}
	}
}

// TestDocx_ListAfterNestingStaysSeparate pins the second fuzz finding: a
// list following a nested sublist with a different num must start a
// sibling list, not merge into the outer one (merging renumbers across
// the boundary and never converges).
func TestDocx_ListAfterNestingStaysSeparate(t *testing.T) {
	fl := DocxFlavor{}
	data1, err := fl.SaveDocx(fl.Parse("- *\n  + 0000000000000000000"))
	if err != nil {
		t.Fatalf("save 1: %v", err)
	}
	_, doc1, err := OpenDocx(data1)
	if err != nil {
		t.Fatalf("open 1: %v", err)
	}
	data2, err := fl.SaveDocx(doc1)
	if err != nil {
		t.Fatalf("save 2: %v", err)
	}
	_, doc2, err := OpenDocx(data2)
	if err != nil {
		t.Fatalf("open 2: %v", err)
	}
	s1 := editors.MarkdownFlavor{}.Serialize(doc1)
	s2 := editors.MarkdownFlavor{}.Serialize(doc2)
	if s1 != s2 {
		t.Errorf("list-after-nesting unstable:\n  cycle1: %q\n  cycle2: %q", s1, s2)
	}
	if !strings.Contains(s2, "0000000000000000000") {
		t.Errorf("nested content lost: %q", s2)
	}
}

// TestDocx_SublistOnlyItemSurvives pins the degenerate shape behind the
// same fuzz finding: a bullet item holding only a nested list anchors on
// an empty paragraph instead of vanishing, and the anchored shape is a
// fixed point from the second cycle.
func TestDocx_SublistOnlyItemSurvives(t *testing.T) {
	fl := DocxFlavor{}
	data1, err := fl.SaveDocx(fl.Parse("* 2)\n2)"))
	if err != nil {
		t.Fatalf("save 1: %v", err)
	}
	_, doc1, err := OpenDocx(data1)
	if err != nil {
		t.Fatalf("open 1: %v", err)
	}
	s1 := editors.MarkdownFlavor{}.Serialize(doc1)
	if !strings.Contains(s1, "2. ") {
		t.Fatalf("nested list lost:\n  cycle1: %q", s1)
	}
	data2, err := fl.SaveDocx(doc1)
	if err != nil {
		t.Fatalf("save 2: %v", err)
	}
	_, doc2, err := OpenDocx(data2)
	if err != nil {
		t.Fatalf("open 2: %v", err)
	}
	if s2 := (editors.MarkdownFlavor{}).Serialize(doc2); s1 != s2 {
		t.Errorf("sublist-only item unstable:\n  cycle1: %q\n  cycle2: %q", s1, s2)
	}
}

// TestDocx_NamespacesResolve strict-decodes document.xml: every element
// and attribute prefix must be declared in scope. Lenient parsers
// (including our own local-name walk) accept undeclared prefixes, but
// strict ones — Word, lxml — reject the file. This caught the missing
// wp declaration on drawings.
func TestDocx_NamespacesResolve(t *testing.T) {
	fl := DocxFlavor{MarkdownFlavor: editors.MarkdownFlavor{OnLoadImage: docxTestImage}}
	doc := fl.Parse("# H\n\nText **b** [l](https://e.test) ![i](im.png).\n\n- a\n\n| H |\n| --- |\n| x |\n\n```go\ny();\n```\n")
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	dec := xml.NewDecoder(strings.NewReader(parts["word/document.xml"]))
	dec.Strict = true
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("strict decode failed (undeclared prefix?): %v", err)
		}
	}
}
