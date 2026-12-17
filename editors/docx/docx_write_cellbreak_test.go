package docx

import (
	"encoding/xml"
	"io"
	"reflect"
	"strings"
	"testing"
)

// cellRunSeq collects each table cell's run sequence from a document.xml:
// "t:<text>" for a text run, "br" for a line-break run.
func cellRunSeq(t *testing.T, doc string) [][]string {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(doc))
	var cells [][]string
	var cur []string
	var text strings.Builder
	depth := 0
	inText := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return cells
		}
		if err != nil {
			t.Fatalf("parse word/document.xml: %v", err)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "tc":
				depth++
				cur = nil
			case "br":
				cur = append(cur, "br")
			case "t":
				inText = true
				text.Reset()
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "tc":
				if depth > 0 {
					depth--
					if depth == 0 {
						cells = append(cells, cur)
					}
				}
			case "t":
				if inText {
					inText = false
					cur = append(cur, "t:"+text.String())
				}
			}
		case xml.CharData:
			if inText {
				text.Write(el)
			}
		}
	}
	return cells
}

// TestDocxTableCellBreakWritesBr pins the cell break's Word form: a cell
// source "a<br>b" must write as three runs — "a", a real <w:br/>, "b".
// Escaping the tag as text would show Word the literal "<br>".
func TestDocxTableCellBreakWritesBr(t *testing.T) {
	fl := DocxFlavor{}
	data, err := fl.SaveDocx(fl.Parse("| h |\n| --- |\n| a<br>b |"))
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	doc, ok := docxParts(t, data)["word/document.xml"]
	if !ok {
		t.Fatal("word/document.xml missing from the archive")
	}
	if !strings.Contains(doc, `<w:r><w:br/></w:r>`) {
		t.Error("document.xml lacks a <w:r><w:br/></w:r> run")
	}
	if strings.Contains(doc, "&lt;br") || strings.Contains(doc, "&lt;BR") {
		t.Errorf("document.xml carries the break as escaped text:\n%s", doc)
	}
	var got []string
	found := false
	for _, cell := range cellRunSeq(t, doc) {
		for _, r := range cell {
			if r == "br" {
				got, found = cell, true
			}
		}
	}
	if !found {
		t.Fatal("no cell run carries a line break")
	}
	if want := []string{"t:a", "br", "t:b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("cell runs = %v, want %v", got, want)
	}
}
