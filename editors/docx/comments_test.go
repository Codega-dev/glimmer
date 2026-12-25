package docx

import (
	"archive/zip"
	"bytes"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
)

// leafWithText returns the first leaf whose text equals text, or nil.
// Local copy of the base suggest_test helper: the docx revision test
// needs it and test helpers do not cross package boundaries.
func leafWithText(e *editors.Editor, text string) editors.Node {
	for _, l := range editors.LeavesInOrder(e.Doc) {
		if l.Text() == text {
			return l
		}
	}
	return nil
}

func zippedParts(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range sortedKeys(parts) {
		fw, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write([]byte(parts[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestDocxComments_ReadIntoThreads(t *testing.T) {
	docXML := `<?xml version="1.0"?><w:document xmlns:w="x"><w:body>` +
		`<w:p><w:r><w:t>review this sentence carefully</w:t></w:r></w:p>` +
		`<w:p><w:commentRangeStart w:id="7"/><w:r><w:t>flagged text here</w:t></w:r><w:commentRangeEnd w:id="7"/>` +
		`<w:r><w:t> tail</w:t></w:r></w:p>` +
		`<w:p><w:r><w:t>after</w:t></w:r></w:p>` +
		`<w:sectPr/></w:body></w:document>`
	commentsXML := `<?xml version="1.0"?><w:comments xmlns:w="x">` +
		`<w:comment w:id="7" w:author="ada" w:date="2026-10-01T10:00:00Z">` +
		`<w:p><w:r><w:t>needs work</w:t></w:r></w:p>` +
		`<w:p><w:r><w:t>second para</w:t></w:r></w:p></w:comment>` +
		`<w:comment w:id="9" w:author="bob"><w:p><w:r><w:t>orphan: no range</w:t></w:r></w:p></w:comment>` +
		`</w:comments>`
	data := zippedParts(t, map[string]string{
		"word/document.xml": docXML,
		"word/comments.xml": commentsXML,
	})
	fl, doc, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if fl.Comments == nil {
		t.Fatal("no comment store parsed")
	}
	threads := fl.Comments.Threads()
	if len(threads) != 2 {
		t.Fatalf("threads: %d, want 2 (ranged + orphan)", len(threads))
	}
	ranged := threads[0]
	if ranged.Author != "ada" || ranged.Text != "needs work\nsecond para" {
		t.Errorf("thread: %+v", ranged)
	}
	if ranged.At == 0 {
		t.Error("comment date not parsed")
	}
	r, st := fl.Comments.Resolve(ranged, doc)
	if st != editors.AnchorAttached {
		t.Fatalf("status = %d, want attached", st)
	}
	// The range spans two runs; read across leaves like paint does.
	ed := editors.NewEditor("e", editors.MarkdownFlavor{})
	defer ed.Close()
	ed.Doc = doc
	var buf strings.Builder
	for _, span := range ed.SpansOfRange(r) {
		for _, l := range editors.LeavesInOrder(doc) {
			if l.NodeID() == span.ID {
				runes := []rune(l.Text())
				buf.WriteString(string(runes[span.Start:span.End]))
			}
		}
	}
	if buf.String() != "flagged text here" {
		t.Errorf("anchor covers %q", buf.String())
	}
	orphan := threads[1]
	if _, st := fl.Comments.Resolve(orphan, doc); st != editors.AnchorOrphaned {
		t.Errorf("dangling status = %d, want orphaned", st)
	}
	// Highlights surface the attached thread only.
	if hs := fl.Comments.Highlights(doc); len(hs) != 1 || hs[0].ThreadID != ranged.ID {
		t.Errorf("highlights: %+v", hs)
	}
}

func TestDocxComments_AbsentPartMeansNil(t *testing.T) {
	data := zippedPart(t, "word/document.xml",
		`<?xml version="1.0"?><w:document xmlns:w="x"><w:body><w:p><w:r><w:t>hi</w:t></w:r></w:p><w:sectPr/></w:body></w:document>`)
	fl, _, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if fl.Comments != nil {
		t.Error("Comments should be nil with no comments.xml")
	}
}

func TestDocxComments_WriteBackRoundTrip(t *testing.T) {
	docXML := `<?xml version="1.0"?><w:document xmlns:w="x"><w:body>` +
		`<w:p><w:commentRangeStart w:id="3"/><w:r><w:t>review this</w:t></w:r><w:commentRangeEnd w:id="3"/>` +
		`<w:r><w:t> sentence</w:t></w:r></w:p>` +
		`<w:sectPr/></w:body></w:document>`
	commentsXML := `<?xml version="1.0"?><w:comments xmlns:w="x">` +
		`<w:comment w:id="3" w:author="ada" w:date="2026-10-01T10:00:00Z">` +
		`<w:p><w:r><w:t>needs work</w:t></w:r></w:p></w:comment>` +
		`</w:comments>`
	data := zippedParts(t, map[string]string{
		"word/document.xml": docXML,
		"word/comments.xml": commentsXML,
	})
	fl, doc, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if fl.Comments == nil || len(fl.Comments.Threads()) != 1 {
		t.Fatalf("threads: %+v", fl.Comments)
	}
	// Reply in-session, then save: both posts must survive the cycle.
	// Replies have no legacy OOXML shape, so they merge into the entry
	// text (words preserved, threading flattened — documented).
	th := fl.Comments.Threads()[0]
	fl.Comments.Reply(th.ID, "bob", "on it", 0)
	data2, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data2)
	comments, ok := parts["word/comments.xml"]
	if !ok {
		t.Fatal("comments.xml not written back")
	}
	for _, want := range []string{"needs work", "bob: on it", `w:author="ada"`} {
		if !strings.Contains(comments, want) {
			t.Errorf("comments.xml lacks %q:\n%s", want, comments)
		}
	}
	if !strings.Contains(parts["word/document.xml"], "commentRangeStart") {
		t.Error("no range markers written")
	}
	assertWellFormedXML(t, "comments.xml", comments)
	// Reopen: merged text, still attached.
	fl2, doc2, err := OpenDocx(data2)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if fl2.Comments == nil || len(fl2.Comments.Threads()) != 1 {
		t.Fatalf("threads after cycle: %+v", fl2.Comments)
	}
	got := fl2.Comments.Threads()[0]
	if got.Text != "needs work\nbob: on it" || len(got.Replies) != 0 {
		t.Errorf("thread after cycle: %+v", got)
	}
	if _, st := fl2.Comments.Resolve(got, doc2); st != editors.AnchorAttached {
		t.Errorf("status = %d, want attached", st)
	}
	// Second cycle is a fixed point.
	data3, err := fl2.SaveDocx(doc2)
	if err != nil {
		t.Fatalf("re-save: %v", err)
	}
	_, doc3, err := OpenDocx(data3)
	if err != nil {
		t.Fatalf("re-open: %v", err)
	}
	s2 := editors.MarkdownFlavor{}.Serialize(doc2)
	s3 := editors.MarkdownFlavor{}.Serialize(doc3)
	if s2 != s3 || len(fl2.Comments.Threads()) != 1 {
		t.Errorf("unstable:\n  c2: %q\n  c3: %q", s2, s3)
	}
}

func TestDocxCarry_PreservesForeignParts(t *testing.T) {
	headerXML := `<?xml version="1.0"?><w:hdr xmlns:w="x"><w:p><w:r><w:t>HDR</w:t></w:r></w:p></w:hdr>`
	data := zippedParts(t, map[string]string{
		"word/document.xml": `<?xml version="1.0"?><w:document xmlns:w="x"><w:body>` +
			`<w:p><w:r><w:t>body text</w:t></w:r></w:p><w:sectPr/></w:body></w:document>`,
		"word/header1.xml":   headerXML,
		"word/fontTable.xml": `<w:fonts xmlns:w="x"/>`,
	})
	fl, doc, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	data2, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data2)
	if parts["word/header1.xml"] != headerXML {
		t.Error("header part not carried byte-for-byte")
	}
	if parts["word/fontTable.xml"] != `<w:fonts xmlns:w="x"/>` {
		t.Error("fontTable part not carried")
	}
	// And the carry survives a second cycle (re-read re-carries).
	fl2, doc2, err := OpenDocx(data2)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	data3, err := fl2.SaveDocx(doc2)
	if err != nil {
		t.Fatalf("re-save: %v", err)
	}
	if docxParts(t, data3)["word/header1.xml"] != headerXML {
		t.Error("header lost on second cycle")
	}
}

func TestDocxRevisions_RoundTrip(t *testing.T) {
	e := editors.NewEditorFromSource("e", "hello brave new world", editors.MarkdownFlavor{})
	defer e.Close()
	e.Suggesting = true
	leaf := editors.LeavesInOrder(e.Doc)[0]
	e.DeleteRange(editors.Range{
		Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: 11},
	})
	head := leafWithText(e, "hello ")
	e.InsertText(editors.Position{NodeID: head.NodeID(), Offset: 0}, "say ")
	fl := DocxFlavor{}
	data, err := fl.SaveDocx(e.Doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	body := parts["word/document.xml"]
	if !strings.Contains(body, "<w:ins") || !strings.Contains(body, "<w:del") {
		t.Errorf("no revision elements:\n%s", body)
	}
	assertWellFormedXML(t, "document.xml", body)
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	// Marks survive with provenance.
	ins, del := false, false
	for _, l := range editors.LeavesInOrder(doc2) {
		switch v, _ := l.Attr(editors.SuggestAttr).(string); v {
		case editors.SuggestIns:
			ins = true
			if by, _ := l.Attr(editors.SuggestByAttr).(string); by == "" {
				t.Error("ins lost author")
			}
		case editors.SuggestDel:
			del = true
		}
	}
	if !ins || !del {
		t.Errorf("revision marks lost: ins=%v del=%v", ins, del)
	}
	// Markdown export reads as if both were declined, and the review state
	// beside it holds both, under ids that do not change from read to read.
	if got := (editors.MarkdownFlavor{}).Serialize(doc2); got != "hello brave new world" {
		t.Errorf("stripped = %q", got)
	}
	first := editors.ExtractReview(doc2, nil, editors.Review{})
	if len(first.Suggestions) != 2 || first.Suggestions[0].ID == "" {
		t.Fatalf("review of a Word file: %+v", first)
	}
	if again := editors.ExtractReview(doc2, nil, editors.Review{}); !reflect.DeepEqual(first, again) {
		t.Errorf("reading twice differs: %+v, %+v", first, again)
	}
}
