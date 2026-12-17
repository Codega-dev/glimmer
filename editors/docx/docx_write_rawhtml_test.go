package docx

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
)

func TestDocxInlineHTMLWritesAsText(t *testing.T) {
	doc := editors.MarkdownFlavor{}.Parse("a <kbd>x</kbd> b")
	fl := DocxFlavor{}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	if strings.Contains(parts["word/document.xml"], "{{raw:") {
		t.Error("document.xml contains {{raw:")
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	var para *editors.ParagraphNode
	for _, b := range doc2.Children() {
		if p, ok := b.(*editors.ParagraphNode); ok {
			para = p
			break
		}
	}
	if para == nil {
		t.Fatal("no paragraph")
	}
	var got string
	for _, l := range editors.LeavesInOrder(para) {
		got += l.Text()
	}
	if got != "a <kbd>x</kbd> b" {
		t.Errorf("concatenated text = %q, want %q", got, "a <kbd>x</kbd> b")
	}
}
