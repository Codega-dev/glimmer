package docx

import (
	"archive/zip"
	"bytes"
	"github.com/ricochet2200/glimmer/editors"
	"strings"
	"testing"
)

// FuzzDocxOpen feeds mutated archives to OpenDocx: it must never panic or
// hang, and any success must yield a usable tree. Failures return errors
// (surfaced as open failures), never partial state.
func FuzzDocxOpen(f *testing.F) {
	seeds := [][]byte{}
	// Valid minimal doc.
	fl := DocxFlavor{}
	if data, err := fl.SaveDocx(fl.Parse("# Hi\n\ntext")); err == nil {
		seeds = append(seeds, data)
	}
	// Bare strings, truncated zips, relocated signatures.
	seeds = append(seeds,
		[]byte(""),
		[]byte("PK"),
		[]byte("not a zip at all, just text"),
		[]byte{0x50, 0x4b, 0x03, 0x04, 0x00},
	)
	// A zip with a hostile document.xml but valid framing.
	seeds = append(seeds, zippedPartForFuzz("word/document.xml",
		`<w:document xmlns:w="x"><w:body><w:p><w:r><w:t>unclosed`))
	seeds = append(seeds, zippedPartForFuzz("word/document.xml",
		`<?xml version="1.0"?><w:document xmlns:w="x"><w:body>`+
			`<w:tbl><w:tr><w:tc><w:tbl><w:tr><w:tc><w:tbl><w:p><w:r><w:t>deep</w:t></w:r></w:p>`))
	// Deeply nested elements (decoder/stack stress).
	deep := `<w:document xmlns:w="x"><w:body><w:p>`
	for i := 0; i < 500; i++ {
		deep += `<w:ins>`
	}
	deep += `<w:r><w:t>x</w:t></w:r>`
	for i := 0; i < 500; i++ {
		deep += `</w:ins>`
	}
	deep += `</w:p></w:body></w:document>`
	seeds = append(seeds, zippedPartForFuzz("word/document.xml", deep))
	// Entity games (XXE/billion-laughs shapes must fail fast, never fetch).
	seeds = append(seeds, zippedPartForFuzz("word/document.xml",
		`<?xml version="1.0"?><!DOCTYPE lolz [<!ENTITY lol "lollollollollollollollol">]>`+
			`<w:document xmlns:w="x"><w:body><w:p><w:r><w:t>&lol;&lol;&lol;</w:t></w:r></w:p></w:body></w:document>`))
	seeds = append(seeds, zippedPartForFuzz("word/document.xml",
		`<?xml version="1.0"?><!DOCTYPE r [<!ENTITY xxe SYSTEM "file:///etc/passwd">]>`+
			`<w:document xmlns:w="x"><w:body><w:p><w:r><w:t>&xxe;</w:t></w:r></w:p></w:body></w:document>`))
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		fl, doc, err := OpenDocx(data)
		if err != nil {
			return
		}
		if doc == nil || len(editors.LeavesInOrder(doc)) == 0 {
			t.Fatalf("OpenDocx success with unusable tree (len %d)", len(data))
		}
		// The tree must serialize without panicking.
		_ = fl.Serialize(doc)
		// And re-saving must not panic either.
		_, _ = fl.SaveDocx(doc)
	})
}

// FuzzDocxSaveCycle fuzzes markdown sources through parse→save→open and
// requires the second cycle to be a fixed point (degradations converge).
func FuzzDocxSaveCycle(f *testing.F) {
	for _, s := range []string{
		"hello",
		"# H\n\npara with **b** and `c`",
		"- a\n  - b\n    - c\n1. x\n2. y",
		"| A | B |\n| --- | --- |\n| **x** | [y](https://z.test) |",
		"> quote\n\n```go\nx := 1\n```\n\n---",
		"- [ ] t\n- [x] d\n\n<div>\nhtml\n</div>",
		"[ref][r]\n\n[r]: https://r.test\n\nfoo  \nbar",
		"```\n```\ninside\n```\n```",
		"a|b|c\n",
		"标志 Manuale русский عربى 🎉",
		"\x00\x01\x02 binary \xff\xfe bytes",
		"[x](javascript:alert(1))",
		"| unclosed table",
		"****",
		"![alt]()",
		"{{weird}}} {{{",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		fl := DocxFlavor{}
		doc := fl.Parse(src)
		data, err := fl.SaveDocx(doc)
		if err != nil {
			t.Fatalf("SaveDocx failed: %v", err)
		}
		// Every output must be well-formed XML, sanitized or not.
		assertWellFormedXML(t, "fuzz document.xml", docxPartString(data, "word/document.xml"))
		// Inputs needing XML sanitization (control bytes, invalid
		// UTF-8) sit outside the fixed-point contract: no substitution
		// preserves emphasis parsing in general (goldmark treats \x02
		// as a boundary but U+FFFD as matchable). They still require
		// the robustness leg below: valid output that reopens.
		stable := !docxNeedsSanitize(src)
		_, doc1, err := OpenDocx(data)
		if err != nil {
			t.Fatalf("OpenDocx failed on own output: %v", err)
		}
		if !stable {
			return
		}
		s1 := editors.MarkdownFlavor{}.Serialize(doc1)
		fl2 := DocxFlavor{}
		data2, err := fl2.SaveDocx(doc1)
		if err != nil {
			t.Fatalf("re-save failed: %v", err)
		}
		_, doc2, err := OpenDocx(data2)
		if err != nil {
			t.Fatalf("re-open failed: %v", err)
		}
		s2 := editors.MarkdownFlavor{}.Serialize(doc2)
		if s1 != s2 {
			t.Fatalf("second cycle unstable:\n  c1: %q\n  c2: %q\n  src: %q", s1, s2, src)
		}
	})
}

// docxNeedsSanitize reports whether s changes under the writer's XML
// sanitization (invalid UTF-8 or XML-1.0-illegal runes). Such inputs are
// robustness-tested (valid output, clean reopen) but exempt from the
// fixed-point assertion, which no substitution can honor in general.
func docxNeedsSanitize(s string) bool {
	return strings.Map(xmlLegalRune, strings.ToValidUTF8(s, "�")) != s
}

// docxPartString extracts one part's text from an archive ("" when absent).
func docxPartString(data []byte, name string) string {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return ""
	}
	for _, f := range zr.File {
		if f.Name == name {
			rc, err := f.Open()
			if err != nil {
				return ""
			}
			defer rc.Close()
			var b bytes.Buffer
			_, _ = b.ReadFrom(rc)
			return b.String()
		}
	}
	return ""
}

func zippedPartForFuzz(name, body string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fw, err := zw.Create(name)
	if err != nil {
		panic(err)
	}
	if _, err := fw.Write([]byte(body)); err != nil {
		panic(err)
	}
	if err := zw.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
