package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

func TestPDFInfoFor(t *testing.T) {
	s := testMetaSchema()
	m, _ := ParseFrontMatter("---\ntitle: Café (v1.10)\nsummary: A short summary\nowner: Ana\nlabels: [a, b]\nversion: \"2\"\nweight: 3\nscratch: x\n---\n")
	got := PDFInfoFor(m, s)
	want := canvas.PDFInfo{Title: "Café (v1.10)", Author: "Ana", Subject: "A short summary", Keywords: "a, b"}
	if got != want {
		t.Errorf("PDFInfoFor = %+v, want %+v", got, want)
	}
}

func TestPDFInfoForExcludesInternalAndCustom(t *testing.T) {
	s := testMetaSchema()
	s.Fields = append(s.Fields, MetaField{Key: "secret", Label: "Secret", Type: MetaFieldText, Standard: MetaDescription, Export: MetaExportInternal})
	m, _ := ParseFrontMatter("---\nsecret: hidden note\nweight: 3\nstatus: draft\nunknown_key: u\n---\n")
	got := PDFInfoFor(m, s)
	if !got.IsZero() {
		t.Errorf("internal and custom keys leaked: %+v", got)
	}
	m2, _ := ParseFrontMatter("---\nsecret: hidden note\nsummary: Public\n---\n")
	if g := PDFInfoFor(m2, s); g.Subject != "Public" {
		t.Errorf("Subject = %q, want the non-internal field", g.Subject)
	}
}

func TestPDFInfoForUsesLexeme(t *testing.T) {
	m, _ := ParseFrontMatter("---\ntitle: 1.10\n---\n")
	if got := PDFInfoFor(m, testMetaSchema()); got.Title != "1.10" {
		t.Errorf("Title = %q, want the source spelling 1.10", got.Title)
	}
}

func TestPDFInfoForNoMeta(t *testing.T) {
	if !PDFInfoFor(nil, testMetaSchema()).IsZero() {
		t.Error("nil meta gave info")
	}
	bad, _ := ParseFrontMatter("---\ntitle: [unclosed\n---\n")
	if !PDFInfoFor(bad, testMetaSchema()).IsZero() {
		t.Error("invalid meta gave info")
	}
}
