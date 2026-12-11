package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// The corpus gate: every construct the reader accepts must survive
// parse→serialize→parse→serialize byte-for-byte. Unknown constructs ride
// opaque raw embeds; these tests pin the fixed points.

func TestCorpusGate_HTMLBlockSurvives(t *testing.T) {
	src := "<div>\nhello\n</div>"
	assertRoundTrip(t, src, src)
	assertStable(t, src)
}

func TestCorpusGate_HTMLBetweenParagraphs(t *testing.T) {
	src := "before\n\n<div class=\"x\">\nraw & <b>kept</b>\n</div>\n\nafter"
	assertRoundTrip(t, src, src)
	assertStable(t, src)
}

func TestCorpusGate_RawEmbedCarriesAttrs(t *testing.T) {
	doc := (MarkdownFlavor{}).Parse("<aside>\nnote\n</aside>")
	var raw *EmbedNode
	for _, leaf := range LeavesInOrder(doc) {
		if eb, ok := leaf.(*EmbedNode); ok && eb.Kind() == "raw" {
			raw = eb
		}
	}
	if raw == nil {
		t.Fatal("HTML block did not parse to a raw embed")
	}
	if got, _ := raw.Attr(rawFormatAttr).(string); got != "html" {
		t.Errorf("format attr: %q, want html", got)
	}
	if got, _ := raw.Attr(rawDataAttr).(string); got != "<aside>\nnote\n</aside>" {
		t.Errorf("data attr: %q", got)
	}
	if raw.Renderer == nil {
		t.Error("raw embed should carry a renderer for view-only display")
	}
}

func TestCorpusGate_RawEmbedMeasures(t *testing.T) {
	n := newRawEmbed("html", "<div>\nhello\n</div>")
	sz := n.Measure(render.Constraints{}, nil)
	if sz.W <= 0 || sz.H < 2*render.BasicTextHeight {
		t.Errorf("raw embed measured %v, want multi-line text extent", sz)
	}
}

func TestCorpusGate_RawSerializesWithoutRenderer(t *testing.T) {
	// Attrs are the truth: even with no process-local renderer (e.g. a
	// replayed op), the payload must emit.
	n := newRawEmbed("html", "<div>\nx\n</div>")
	n.Renderer = nil
	doc := NewDocNode()
	para := NewParagraphNode()
	para.AppendChild(n)
	doc.AppendChild(para)
	if got := (MarkdownFlavor{}).Serialize(doc); got != "<div>\nx\n</div>" {
		t.Errorf("renderer-less raw serialize: %q", got)
	}
}

func TestCorpusGate_NoReplacementCharLeak(t *testing.T) {
	// The embed slot char must never reach serialized source: it marks an
	// atomic leaf in the rune stream, not content.
	srcs := []string{
		"before\n\n<div>\nhtml\n</div>\n\nafter",
		"before\n\n| a |\n| --- |\n| b |\n\nafter",
		"head ![alt](u.png) tail",
	}
	for _, src := range srcs {
		doc := (MarkdownFlavor{}).Parse(src)
		if got := (MarkdownFlavor{}).Serialize(doc); strings.Contains(got, "￼") {
			t.Errorf("U+FFFC leaked into serialize of %q: %q", src, got)
		}
	}
}

// TestCorpusGate_RawSurvivesEdits edits around an opaque block and
// requires the payload byte-identical afterwards: untouched constructs
// must not shed when the user edits neighboring text.
func TestCorpusGate_RawSurvivesEdits(t *testing.T) {
	e := NewEditorFromSource("e", "first\n\n<div>\nkeep me\n</div>\n\nlast", MarkdownFlavor{})
	defer e.Close()
	before := e.Source()
	// Type at the end of the first paragraph.
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()},
	}
	e.InsertText(e.Selection.Focus, "!")
	if got := e.Source(); got != "first!\n\n<div>\nkeep me\n</div>\n\nlast" {
		t.Fatalf("edit shed the raw block:\n  before: %q\n  got:    %q", before, got)
	}
	e.Undo()
	if got := e.Source(); got != before {
		t.Fatalf("undo did not restore raw block: %q", got)
	}
}
