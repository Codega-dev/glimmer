package canvas

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
	"testing"
)

func TestPDFTextString(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Plain title", "(Plain title)"},
		{`a (b) c\d`, `(a \(b\) c\\d)`},
		{"Café", "<FEFF00430061006600E9>"},
		{"😀", "<FEFFD83DDE00>"},
		{"line\nbreak", "<FEFF006C0069006E0065000A0062007200650061006B>"},
		{"", "()"},
	}
	for _, c := range cases {
		if got := PDFTextString(c.in); got != c.want {
			t.Errorf("PDFTextString(%q) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestPDFInfoDictOmitsEmpty(t *testing.T) {
	got := PDFInfo{Title: "T", Keywords: "a, b"}.Dict()
	if got != "<< /Title (T) /Keywords (a, b) >>\n" {
		t.Errorf("Dict = %q", got)
	}
}

func TestPDFInfoXMPWellFormed(t *testing.T) {
	info := PDFInfo{
		Title:    `Fish & <Chips> "2"` + "\x01\x00\uFFFE",
		Author:   "Ana Ruiz; Bo Li",
		Subject:  "Ünïcode ]]> text",
		Keywords: "x, y",
	}
	raw := info.XMP()
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var chars []string
	for {
		tok, err := dec.Token()
		if err != nil {
			if err.Error() != "EOF" {
				t.Fatalf("XMP is not well-formed: %v\n%s", err, raw)
			}
			break
		}
		if cd, ok := tok.(xml.CharData); ok {
			if s := strings.TrimSpace(string(cd)); s != "" {
				chars = append(chars, s)
			}
		}
	}
	want := []string{`Fish & <Chips> "2"`, "Ana Ruiz", "Bo Li", "Ünïcode ]]> text", "x, y"}
	if strings.Join(chars, "|") != strings.Join(want, "|") {
		t.Errorf("XMP text = %q, want %q", chars, want)
	}
	if bytes.Contains(raw, []byte("<dc:creator><rdf:Seq><rdf:li>Ana Ruiz</rdf:li><rdf:li>Bo Li</rdf:li>")) == false {
		t.Errorf("authors are not an ordered list:\n%s", raw)
	}
}

func writeInfoDoc(t *testing.T, info *PDFInfo) []byte {
	t.Helper()
	d := NewPDFDocument(200, 100, 96)
	d.AddPage()
	if info != nil {
		d.SetInfo(*info)
	}
	var buf bytes.Buffer
	if err := d.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPDFDocumentInfoObjects(t *testing.T) {
	raw := writeInfoDoc(t, &PDFInfo{Title: "Café (draft)", Author: `A\B`, Subject: "S", Keywords: "k"})
	s := string(raw)
	for _, want := range []string{
		"/Info 5 0 R", "/Metadata 6 0 R", "/Type /Metadata /Subtype /XML",
		"/Title <FEFF004300610066", `/Author (A\\B)`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
	if !strings.Contains(s, "<< /Type /Catalog /Pages 2 0 R /Metadata 6 0 R >>") {
		t.Error("catalog does not reference the XMP stream")
	}
	checkXref(t, raw)
}

func TestPDFDocumentEmptyInfoIsByteIdentical(t *testing.T) {
	plain := writeInfoDoc(t, nil)
	empty := writeInfoDoc(t, &PDFInfo{})
	if !bytes.Equal(plain, empty) {
		t.Error("an empty PDFInfo changed the output")
	}
	if bytes.Contains(plain, []byte("/Info")) || bytes.Contains(plain, []byte("/Metadata")) {
		t.Error("a document without info mentions /Info or /Metadata")
	}
	if !bytes.Contains(plain, []byte("trailer\n<< /Size 5 /Root 1 0 R >>")) {
		t.Error("trailer is not the legacy form")
	}
}

// checkXref verifies that each xref entry points at its object header.
func checkXref(t *testing.T, raw []byte) {
	t.Helper()
	at := bytes.LastIndex(raw, []byte("xref\n0 "))
	if at < 0 {
		t.Fatal("no xref")
	}
	lines := strings.Split(string(raw[at:]), "\n")
	var n int
	fmt.Sscanf(lines[1], "0 %d", &n)
	for i := 1; i < n; i++ {
		var off int
		fmt.Sscanf(lines[2+i], "%d", &off)
		if want := fmt.Sprintf("%d 0 obj", i); off <= 0 || !strings.HasPrefix(string(raw[off:]), want) {
			t.Errorf("xref entry %d (offset %d) does not point at %q", i, off, want)
		}
	}
}
