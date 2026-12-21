package docx

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
)

// brRunSeq collects one paragraph's run sequence from a document.xml:
// "t:<text>" for a text run, "br" for a line-break run. A bare <w:br/> with
// no text run around it is what a HardBreakNode must become — the newline
// inside a w:t would reach Word as a space.
func brRunSeq(t *testing.T, doc string) []string {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(doc))
	var runs []string
	var text strings.Builder
	inText := false
	for {
		tok, err := dec.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			t.Fatalf("parse word/document.xml: %v", err)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "br":
				runs = append(runs, "br")
			case "t":
				inText = true
				text.Reset()
			}
		case xml.EndElement:
			if el.Name.Local == "t" && inText {
				inText = false
				runs = append(runs, "t:"+text.String())
			}
		case xml.CharData:
			if inText {
				text.Write(el)
			}
		}
	}
	return runs
}

// breakDocWith builds a one-paragraph document holding the given leaves:
// "\x00br" is a hard break, "" an empty text run, anything else a text run.
func breakDocWith(texts ...string) (*editors.ParagraphNode, DocxFlavor) {
	para := editors.NewParagraphNode()
	for _, s := range texts {
		switch {
		case s == "\x00br":
			para.AppendChild(editors.NewHardBreakNode())
		case s == "":
			para.AppendChild(editors.NewTextRunNode(""))
		default:
			para.AppendChild(editors.NewTextRunNode(s))
		}
	}
	return para, DocxFlavor{}
}

func saveDoc(t *testing.T, fl DocxFlavor, doc editors.Node) string {
	t.Helper()
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	body, ok := parts["word/document.xml"]
	if !ok {
		t.Fatalf("archive has no word/document.xml: %v", namesOf(parts))
	}
	return body
}

// TestDocxHardBreakWritesBr pins the writer half of the break round trip:
// runs a, break, b emit as three runs — "a", <w:r><w:br/></w:r>, "b" — and
// no w:t holds the newline.
func TestDocxHardBreakWritesBr(t *testing.T) {
	para, fl := breakDocWith("a", "\x00br", "b")
	doc := editors.NewDocNode()
	doc.AppendChild(para)
	body := saveDoc(t, fl, doc)
	want := []string{"t:a", "br", "t:b"}
	if got := brRunSeq(t, body); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("run sequence = %v, want %v\n%s", got, want, body)
	}
	if strings.Count(body, "<w:r><w:br/></w:r>") != 1 {
		t.Errorf("break must be its own empty run, not text:\n%s", body)
	}
	for _, frag := range strings.Split(body, `<w:t xml:space="preserve">`)[1:] {
		end := strings.Index(frag, `</w:t>`)
		if end < 0 {
			continue
		}
		if strings.Contains(frag[:end], "\n") {
			t.Errorf("w:t holds a newline: %q", frag[:end])
		}
	}
}

// TestDocxHardBreakInsideLinkKeepsLinkOnBothSides pins the link shape: each
// linked text run keeps its own hyperlink element and the break sits outside
// both, so the reader gives back both text runs linked and the break plain.
func TestDocxHardBreakInsideLinkKeepsLinkOnBothSides(t *testing.T) {
	doc := editors.NewDocNode()
	para := editors.NewParagraphNode()
	for _, s := range []string{"a", "\x00br", "b"} {
		if s == "\x00br" {
			para.AppendChild(editors.NewHardBreakNode())
			continue
		}
		tr := editors.NewTextRunNode(s)
		tr.SetAttr("linkURL", "u")
		para.AppendChild(tr)
	}
	doc.AppendChild(para)
	body := saveDoc(t, DocxFlavor{}, doc)
	if strings.Contains(body, `<w:hyperlink`) == false {
		t.Fatalf("no hyperlink emitted:\n%s", body)
	}
	// The break run stands between the two hyperlink elements, inside none.
	// Each hyperlink element closes before the next opens, so a segment
	// starting at one holds exactly its own runs.
	for _, seg := range strings.Split(body, "<w:hyperlink")[1:] {
		end := strings.Index(seg, "</w:hyperlink>")
		if end < 0 {
			continue
		}
		if strings.Contains(seg[:end], `<w:r><w:br/></w:r>`) {
			t.Errorf("break sits inside a hyperlink element:\n%s", body)
		}
	}
	doc2, _ := saveOpen(t, DocxFlavor{}, doc)
	para2, ok := doc2.Children()[0].(*editors.ParagraphNode)
	if !ok {
		t.Fatalf("block 0 is %T, want paragraph", doc2.Children()[0])
	}
	kids := para2.Children()
	if len(kids) != 3 {
		t.Fatalf("paragraph has %d children, want 3", len(kids))
	}
	tr0, ok := kids[0].(*editors.TextRunNode)
	if !ok || tr0.Text() != "a" {
		t.Fatalf("child 0 = %T(%q), want text run %q", kids[0], kids[0].Text(), "a")
	}
	if got, _ := tr0.Attr("linkURL").(string); got != "u" {
		t.Errorf("run before break linkURL = %q, want u", got)
	}
	if _, ok := kids[1].(*editors.HardBreakNode); !ok {
		t.Errorf("child 1 = %T, want hard break", kids[1])
	}
	tr2, ok := kids[2].(*editors.TextRunNode)
	if !ok || tr2.Text() != "b" {
		t.Fatalf("child 2 = %T(%q), want text run %q", kids[2], kids[2].Text(), "b")
	}
	if got, _ := tr2.Attr("linkURL").(string); got != "u" {
		t.Errorf("run after break linkURL = %q, want u", got)
	}
	if got, _ := kids[1].Attr("linkURL").(string); got != "" {
		t.Errorf("break carries linkURL %q, want none", got)
	}
}

// TestDocxSuggestedHardBreakWritesInsideIns pins the tracked-change shape:
// a suggested break sits inside its w:ins like suggested text does, so the
// revision survives the save.
func TestDocxSuggestedHardBreakWritesInsideIns(t *testing.T) {
	doc := editors.NewDocNode()
	para := editors.NewParagraphNode()
	para.AppendChild(editors.NewTextRunNode("a"))
	hb := editors.NewHardBreakNode()
	hb.SetAttr(editors.SuggestAttr, editors.SuggestIns)
	hb.SetAttr(editors.SuggestByAttr, "author")
	hb.SetAttr(editors.SuggestAtAttr, int64(1700000000))
	para.AppendChild(hb)
	para.AppendChild(editors.NewTextRunNode("b"))
	doc.AppendChild(para)
	body := saveDoc(t, DocxFlavor{}, doc)
	if strings.Count(body, `<w:ins w:author="author"`) != 1 {
		t.Fatalf("break not inside one w:ins:\n%s", body)
	}
	i := strings.Index(body, "<w:ins")
	j := strings.Index(body, `<w:r><w:br/></w:r>`)
	k := strings.Index(body, "</w:ins>")
	if i < 0 || j < 0 || k < 0 || !(i < j && j < k) {
		t.Errorf("break run does not sit inside the w:ins element:\n%s", body)
	}
}

// leafShape describes one reopened leaf for the round trip.
type leafShape struct {
	kind string
	text string
}

func shapesOf(para *editors.ParagraphNode) []leafShape {
	var out []leafShape
	for _, ch := range para.Children() {
		switch n := ch.(type) {
		case *editors.TextRunNode:
			out = append(out, leafShape{"text", n.Text()})
		case *editors.HardBreakNode:
			out = append(out, leafShape{"br", n.Text()})
		}
	}
	return out
}

// TestDocxHardBreakRoundTrips saves a break paragraph and reopens it: the
// break survives at its position, and the reader's padding runs (a break
// with no text beside it gains an empty run) come back as empty text runs.
// A leading or trailing break is written as is — Word shows the empty line.
func TestDocxHardBreakRoundTrips(t *testing.T) {
	cases := []struct {
		name  string
		build func() *editors.ParagraphNode
		want  []leafShape
	}{
		{
			name: "between runs",
			build: func() *editors.ParagraphNode {
				p := editors.NewParagraphNode()
				p.AppendChild(editors.NewTextRunNode("a"))
				p.AppendChild(editors.NewHardBreakNode())
				p.AppendChild(editors.NewTextRunNode("b"))
				return p
			},
			want: []leafShape{{"text", "a"}, {"br", "\n"}, {"text", "b"}},
		},
		{
			name: "trailing break",
			build: func() *editors.ParagraphNode {
				p := editors.NewParagraphNode()
				p.AppendChild(editors.NewTextRunNode("a"))
				p.AppendChild(editors.NewHardBreakNode())
				return p
			},
			want: []leafShape{{"text", "a"}, {"br", "\n"}, {"text", ""}},
		},
		{
			name: "leading break",
			build: func() *editors.ParagraphNode {
				p := editors.NewParagraphNode()
				p.AppendChild(editors.NewHardBreakNode())
				p.AppendChild(editors.NewTextRunNode("b"))
				return p
			},
			want: []leafShape{{"text", ""}, {"br", "\n"}, {"text", "b"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := editors.NewDocNode()
			doc.AppendChild(tc.build())
			doc2, _ := saveOpen(t, DocxFlavor{}, doc)
			para2, ok := doc2.Children()[0].(*editors.ParagraphNode)
			if !ok {
				t.Fatalf("block 0 is %T, want paragraph", doc2.Children()[0])
			}
			got := shapesOf(para2)
			if len(got) != len(tc.want) {
				t.Fatalf("leaves = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("leaf %d = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}
