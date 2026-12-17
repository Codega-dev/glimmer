package docx

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
)

// breakDocWrap wraps a body fragment in the minimal document skeleton.
func breakDocWrap(body string) string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>` +
		body +
		`<w:sectPr/></w:body></w:document>`
}

// breakDoc reads a body fragment as a document.
func breakDoc(t *testing.T, body string) editors.Node {
	t.Helper()
	_, doc, err := OpenDocx(zippedPart(t, "word/document.xml", breakDocWrap(body)))
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	return doc
}

// breakDocWithRels reads a body fragment alongside a hyperlink rel: a link
// target resolves only through the archive's rels part, which zippedPart
// cannot carry (it holds one part).
func breakDocWithRels(t *testing.T, body string) editors.Node {
	t.Helper()
	rels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rHx" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="https://br.test/x" TargetMode="External"/>` +
		`</Relationships>`
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	parts := []struct{ name, body string }{
		{"word/document.xml", breakDocWrap(body)},
		{"word/_rels/document.xml.rels", rels},
	}
	for _, p := range parts {
		fw, err := zw.Create(p.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write([]byte(p.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_, doc, err := OpenDocx(buf.Bytes())
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	return doc
}

// breakPara returns the single paragraph of a one-block document.
func breakPara(t *testing.T, doc editors.Node) *editors.ParagraphNode {
	t.Helper()
	para, ok := doc.Children()[0].(*editors.ParagraphNode)
	if !ok {
		t.Fatalf("block 0 is %T, want paragraph", doc.Children()[0])
	}
	return para
}

// assertBreakShape checks the paragraph holds exactly the text before the
// break, a hard break, then the text after it.
func assertBreakShape(t *testing.T, para *editors.ParagraphNode, before, after string) {
	t.Helper()
	kids := para.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if tr, ok := kids[0].(*editors.TextRunNode); !ok || tr.Text() != before {
		t.Errorf("child 0 = %T(%q), want text run %q", kids[0], kids[0].Text(), before)
	}
	if _, ok := kids[1].(*editors.HardBreakNode); !ok {
		t.Errorf("child 1 = %T, want hard break", kids[1])
	}
	if tr, ok := kids[2].(*editors.TextRunNode); !ok || tr.Text() != after {
		t.Errorf("child 2 = %T(%q), want text run %q", kids[2], kids[2].Text(), after)
	}
}

func TestDocxBrReadsAsHardBreak(t *testing.T) {
	doc := breakDoc(t, `<w:p><w:r><w:t>a</w:t><w:br/><w:t>b</w:t></w:r></w:p>`)
	assertBreakShape(t, breakPara(t, doc), "a", "b")
}

func TestDocxTextWrappingBrReadsAsHardBreak(t *testing.T) {
	// An explicit textWrapping type is the default; w:clear is ignored.
	doc := breakDoc(t, `<w:p><w:r><w:t>a</w:t><w:br w:type="textWrapping" w:clear="all"/><w:t>b</w:t></w:r></w:p>`)
	assertBreakShape(t, breakPara(t, doc), "a", "b")
}

func TestDocxCrReadsAsHardBreak(t *testing.T) {
	doc := breakDoc(t, `<w:p><w:r><w:t>a</w:t><w:cr/><w:t>b</w:t></w:r></w:p>`)
	assertBreakShape(t, breakPara(t, doc), "a", "b")
}

func TestDocxPageAndColumnBreaksStaySpace(t *testing.T) {
	doc := breakDoc(t, `<w:p><w:r><w:t>a</w:t><w:br w:type="page"/><w:t>b</w:t><w:br w:type="column"/><w:t>c</w:t></w:r></w:p>`)
	para := breakPara(t, doc)
	var text strings.Builder
	for _, l := range editors.LeavesInOrder(para) {
		if _, ok := l.(*editors.HardBreakNode); ok {
			t.Error("page/column break became a hard break")
		}
		text.WriteString(l.Text())
	}
	if got := text.String(); got != "a b c" {
		t.Errorf("text = %q, want %q", got, "a b c")
	}
}

func TestDocxBrAtParagraphEdgesKeepsRuns(t *testing.T) {
	// A break first in the paragraph: an empty run pads its outer side.
	doc := breakDoc(t, `<w:p><w:r><w:br/><w:t>b</w:t></w:r></w:p>`)
	kids := breakPara(t, doc).Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if tr, ok := kids[0].(*editors.TextRunNode); !ok || tr.Text() != "" {
		t.Errorf("child 0 = %T(%q), want empty text run", kids[0], kids[0].Text())
	}
	if _, ok := kids[1].(*editors.HardBreakNode); !ok {
		t.Errorf("child 1 = %T, want hard break", kids[1])
	}
	if tr, ok := kids[2].(*editors.TextRunNode); !ok || tr.Text() != "b" {
		t.Errorf("child 2 = %T(%q), want text run %q", kids[2], kids[2].Text(), "b")
	}

	// A break last: the empty run pads the other outer side.
	doc = breakDoc(t, `<w:p><w:r><w:t>a</w:t><w:br/></w:r></w:p>`)
	kids = breakPara(t, doc).Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	if tr, ok := kids[0].(*editors.TextRunNode); !ok || tr.Text() != "a" {
		t.Errorf("child 0 = %T(%q), want text run %q", kids[0], kids[0].Text(), "a")
	}
	if _, ok := kids[1].(*editors.HardBreakNode); !ok {
		t.Errorf("child 1 = %T, want hard break", kids[1])
	}
	if tr, ok := kids[2].(*editors.TextRunNode); !ok || tr.Text() != "" {
		t.Errorf("child 2 = %T(%q), want empty text run", kids[2], kids[2].Text())
	}
}

func TestDocxBrBetweenRunsKeepsMarks(t *testing.T) {
	doc := breakDoc(t, `<w:p><w:r><w:rPr><w:b/></w:rPr><w:t>a</w:t></w:r><w:r><w:br/></w:r><w:r><w:rPr><w:i/></w:rPr><w:t>b</w:t></w:r></w:p>`)
	kids := breakPara(t, doc).Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	tr, ok := kids[0].(*editors.TextRunNode)
	if !ok || tr.Text() != "a" {
		t.Fatalf("child 0 = %T(%q), want text run a", kids[0], kids[0].Text())
	}
	if v, _ := tr.Attr("bold").(bool); !v {
		t.Error("bold run lost its mark")
	}
	hb, ok := kids[1].(*editors.HardBreakNode)
	if !ok {
		t.Fatalf("child 1 = %T, want hard break", kids[1])
	}
	if v, _ := hb.Attr("bold").(bool); v {
		t.Error("break carries a bold mark")
	}
	if v, _ := hb.Attr("italic").(bool); v {
		t.Error("break carries an italic mark")
	}
	if v, _ := hb.Attr("linkURL").(string); v != "" {
		t.Errorf("break carries linkURL %q, want none", v)
	}
	tr2, ok := kids[2].(*editors.TextRunNode)
	if !ok || tr2.Text() != "b" {
		t.Fatalf("child 2 = %T(%q), want text run b", kids[2], kids[2].Text())
	}
	if v, _ := tr2.Attr("italic").(bool); !v {
		t.Error("italic run lost its mark")
	}
}

func TestDocxBrInsideHyperlink(t *testing.T) {
	doc := breakDocWithRels(t, `<w:p><w:hyperlink r:id="rHx"><w:r><w:t>a</w:t><w:br/><w:t>b</w:t></w:r></w:hyperlink></w:p>`)
	kids := breakPara(t, doc).Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	const target = "https://br.test/x"
	tr, ok := kids[0].(*editors.TextRunNode)
	if !ok || tr.Text() != "a" {
		t.Fatalf("child 0 = %T(%q), want text run a", kids[0], kids[0].Text())
	}
	if v, _ := tr.Attr("linkURL").(string); v != target {
		t.Errorf("child 0 linkURL = %q, want %q", v, target)
	}
	if _, ok := kids[1].(*editors.HardBreakNode); !ok {
		t.Fatalf("child 1 = %T, want hard break", kids[1])
	}
	if v, _ := kids[1].Attr("linkURL").(string); v != "" {
		t.Errorf("break carries linkURL %q, want none", v)
	}
	tr2, ok := kids[2].(*editors.TextRunNode)
	if !ok || tr2.Text() != "b" {
		t.Fatalf("child 2 = %T(%q), want text run b", kids[2], kids[2].Text())
	}
	if v, _ := tr2.Attr("linkURL").(string); v != target {
		t.Errorf("child 2 linkURL = %q, want %q", v, target)
	}
}

func TestDocxBrInTableCellIsCellBreak(t *testing.T) {
	doc := breakDoc(t, `<w:tbl><w:tr><w:tc><w:p><w:r><w:t>a</w:t><w:br/><w:t>b</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`)
	got := (editors.MarkdownFlavor{}).Serialize(doc)
	if !strings.Contains(got, "| a<br>b |") {
		t.Errorf("cell break lost from the cell markdown:\n%s", got)
	}
}
