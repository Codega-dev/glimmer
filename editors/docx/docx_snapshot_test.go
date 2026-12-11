package docx

import (
	"bytes"
	"encoding/xml"
	"github.com/ricochet2200/glimmer/editors"
	"image"
	"io"
	"strings"
	"testing"
)

// Aggressive edge coverage for the paired snapshot write, the live-fence
// materialize on read, and the preview-drop recombine. Each test pins a
// no-drop / no-dup / no-crash rule the cover suite doesn't reach.

func fenceDocForSnapshot(info, body string) editors.Node {
	doc := editors.NewDocNode()
	p := editors.NewParagraphNode()
	p.AppendChild(editors.NewFenceEmbed(info, body))
	doc.AppendChild(p)
	return doc
}

func countEmbeds(doc editors.Node, kind string) int {
	n := 0
	for _, leaf := range editors.LeavesInOrder(doc) {
		if eb, ok := leaf.(*editors.EmbedNode); ok && eb.Kind() == kind {
			n++
		}
	}
	return n
}

func liveFenceBodies(doc editors.Node) map[string]string {
	out := map[string]string{}
	for _, leaf := range editors.LeavesInOrder(doc) {
		eb, ok := leaf.(*editors.EmbedNode)
		if !ok || eb.Kind() != "fence" || eb.Renderer == nil {
			continue
		}
		info, _ := eb.Attr(editors.FenceInfoAttr).(string)
		body, _ := eb.Attr(editors.FenceBodyAttr).(string)
		out[info] = body
	}
	return out
}

// TestDocxSnapshot_ByteDeterministic: two saves of the same live doc
// produce identical archives — media naming, rel IDs, and style
// collection are all first-seen ordered, never map-ordered.
func TestDocxSnapshot_ByteDeterministic(t *testing.T) {
	fl := DocxFlavor{Snapshot: func(info, body string) image.Image { return docxTestImage("") }}
	doc := fenceDocForSnapshot("mermaid", "graph TD\n  A-->B")
	a, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("save 1: %v", err)
	}
	b, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("save 2: %v", err)
	}
	if !bytes.Equal(a, b) {
		t.Error("identical trees saved to different bytes — nondeterministic emission")
	}
}

// TestDocxSnapshot_DedupesIdenticalBodies: repeated embeds share one
// media part (two drawings, one part); distinct bodies get distinct parts.
func TestDocxSnapshot_DedupesIdenticalBodies(t *testing.T) {
	fl := DocxFlavor{Snapshot: func(info, body string) image.Image { return docxTestImage("") }}
	doc := editors.NewDocNode()
	for _, b := range []string{"graph TD\n  A-->B", "graph TD\n  A-->B", "graph TD\n  X-->Y"} {
		p := editors.NewParagraphNode()
		p.AppendChild(editors.NewFenceEmbed("mermaid", b))
		doc.AppendChild(p)
	}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	media := 0
	for name := range parts {
		if strings.HasPrefix(name, "word/media/") {
			media++
		}
	}
	if media != 2 {
		t.Errorf("media parts = %d, want 2 (one shared, one distinct)", media)
	}
	if n := strings.Count(parts["word/document.xml"], "<w:drawing>"); n != 3 {
		t.Errorf("drawings = %d, want 3 (one per fence)", n)
	}
}

// TestDocxSnapshot_HugeClamped: a monster preview clamps to the 6.5in
// text column instead of blowing out the page.
func TestDocxSnapshot_HugeClamped(t *testing.T) {
	fl := DocxFlavor{Snapshot: func(info, body string) image.Image {
		return image.NewRGBA(image.Rect(0, 0, 2000, 2000))
	}}
	data, err := fl.SaveDocx(fenceDocForSnapshot("mermaid", "graph TD"))
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	if body := docxParts(t, data)["word/document.xml"]; !strings.Contains(body, `cx="5943600"`) {
		t.Error("huge snapshot not clamped to the text column")
	}
}

// TestDocxSnapshot_SecondCycleNoStacking: reopen (preview dropped,
// fence live) and re-save emits exactly one preview again — previews
// never accumulate across cycles.
func TestDocxSnapshot_SecondCycleNoStacking(t *testing.T) {
	fl := DocxFlavor{Snapshot: func(info, body string) image.Image { return docxTestImage("") }}
	data1, err := fl.SaveDocx(fenceDocForSnapshot("mermaid", "graph TD\n  A-->B"))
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
	if n := strings.Count(docxParts(t, data2)["word/document.xml"], "<w:drawing>"); n != 1 {
		t.Errorf("re-save drawings = %d, want 1 (no stacking)", n)
	}
	_, doc2, err := OpenDocx(data2)
	if err != nil {
		t.Fatalf("open 2: %v", err)
	}
	if got := liveFenceBodies(doc2)["mermaid"]; got != "graph TD\n  A-->B" {
		t.Errorf("second-cycle body = %q", got)
	}
}

// TestDocxSnapshot_ResaveWithoutProviderKeepsBinding: dropping the
// provider later still round-trips the fence as code — the binding is
// never held hostage by the preview.
func TestDocxSnapshot_ResaveWithoutProviderKeepsBinding(t *testing.T) {
	withSnap := DocxFlavor{Snapshot: func(info, body string) image.Image { return docxTestImage("") }}
	data, err := withSnap.SaveDocx(fenceDocForSnapshot("mermaid", "graph TD"))
	if err != nil {
		t.Fatalf("save 1: %v", err)
	}
	_, doc, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("open 1: %v", err)
	}
	data2, err := DocxFlavor{}.SaveDocx(doc)
	if err != nil {
		t.Fatalf("save 2: %v", err)
	}
	if body := docxParts(t, data2)["word/document.xml"]; strings.Contains(body, "<w:drawing>") {
		t.Error("provider-less re-save should be code alone")
	}
	_, doc2, err := OpenDocx(data2)
	if err != nil {
		t.Fatalf("open 2: %v", err)
	}
	if got := liveFenceBodies(doc2)["mermaid"]; got != "graph TD" {
		t.Errorf("binding lost without provider: %q", got)
	}
}

// TestDocxSnapshot_MarkerMismatchKeepsImage: a snapshot drawing whose
// marker names a different fence than the one that follows is NOT
// dropped — position alone never merges content.
func TestDocxSnapshot_MarkerMismatchKeepsImage(t *testing.T) {
	doc := editors.NewDocNode()
	p1 := editors.NewParagraphNode()
	img := editors.NewEmbedNode(nil)
	img.SetAttr("kind", "image")
	img.SetAttr("url", "pic.png")
	img.SetAttr("alt", "live-fence:graph")
	p1.AppendChild(img)
	doc.AppendChild(p1)
	p2 := editors.NewParagraphNode()
	p2.AppendChild(editors.NewFenceEmbed("mermaid", "graph TD"))
	doc.AppendChild(p2)

	fl := DocxFlavor{MarkdownFlavor: editors.MarkdownFlavor{OnLoadImage: docxTestImage}}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if n := countEmbeds(doc2, "image"); n != 1 {
		t.Errorf("mismatched preview image dropped: images = %d, want 1", n)
	}
	if got := liveFenceBodies(doc2)["mermaid"]; got != "graph TD" {
		t.Errorf("fence body = %q", got)
	}
}

// TestDocxSnapshot_UnregisteredKeepsPreview: a fence no builder claims
// still gets its drawing, and both drawing and code survive the reopen —
// the preview is the only visual in a builder-less process.
func TestDocxSnapshot_UnregisteredKeepsPreview(t *testing.T) {
	doc := editors.NewDocNode()
	p := editors.NewParagraphNode()
	fence := editors.NewEmbedNode(nil)
	fence.SetAttr("kind", "fence")
	fence.SetAttr(editors.FenceInfoAttr, "sql")
	fence.SetAttr(editors.FenceBodyAttr, "select 1")
	p.AppendChild(fence)
	doc.AppendChild(p)

	fl := DocxFlavor{Snapshot: func(info, body string) image.Image { return docxTestImage("") }}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	if body := docxParts(t, data)["word/document.xml"]; strings.Count(body, "<w:drawing>") != 1 {
		t.Error("unregistered fence should still bank its preview drawing")
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if n := countEmbeds(doc2, "image"); n != 1 {
		t.Errorf("preview dropped with no live fence to replace it: images = %d", n)
	}
	if got := (editors.MarkdownFlavor{}).Serialize(doc2); !strings.Contains(got, "```sql") || !strings.Contains(got, "select 1") {
		t.Errorf("code fallback lost: %q", got)
	}
}

// TestDocxSnapshot_ForeignImagePlusCodeUntouched: an ordinary captioned
// image before a fence is never mistaken for a preview — only the
// live-fence: marker pairs.
func TestDocxSnapshot_ForeignImagePlusCodeUntouched(t *testing.T) {
	doc := editors.NewDocNode()
	p1 := editors.NewParagraphNode()
	img := editors.NewEmbedNode(nil)
	img.SetAttr("kind", "image")
	img.SetAttr("url", "pic.png")
	img.SetAttr("alt", "site photo")
	p1.AppendChild(img)
	doc.AppendChild(p1)
	p2 := editors.NewParagraphNode()
	p2.AppendChild(editors.NewFenceEmbed("mermaid", "graph TD"))
	doc.AppendChild(p2)

	fl := DocxFlavor{MarkdownFlavor: editors.MarkdownFlavor{OnLoadImage: docxTestImage}}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	if n := countEmbeds(doc2, "image"); n != 1 {
		t.Errorf("foreign image dropped: images = %d, want 1", n)
	}
	if got := liveFenceBodies(doc2)["mermaid"]; got != "graph TD" {
		t.Errorf("fence body = %q", got)
	}
}

// TestDocxSnapshot_EmptyBody: an empty fence still pairs (drawing +
// empty code) and reopens live with its empty body.
func TestDocxSnapshot_EmptyBody(t *testing.T) {
	fl := DocxFlavor{Snapshot: func(info, body string) image.Image { return docxTestImage("") }}
	data, err := fl.SaveDocx(fenceDocForSnapshot("mermaid", ""))
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	bodies := liveFenceBodies(doc2)
	got, ok := bodies["mermaid"]
	if !ok {
		t.Fatal("empty fence did not reopen live")
	}
	if got != "" {
		t.Errorf("empty body came back %q", got)
	}
}

// TestDocxSnapshot_InfoWithExtraWords: the marker keys on the registry
// word while the full info string round-trips for the round-trip.
func TestDocxSnapshot_InfoWithExtraWords(t *testing.T) {
	fl := DocxFlavor{Snapshot: func(info, body string) image.Image { return docxTestImage("") }}
	data, err := fl.SaveDocx(fenceDocForSnapshot("mermaid LR", "A-->B"))
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	body := docxParts(t, data)["word/document.xml"]
	if !strings.Contains(body, "live-fence:mermaid") {
		t.Error("marker should key on the registry word, not the full info")
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	bodies := liveFenceBodies(doc2)
	got, ok := bodies["mermaid LR"]
	if !ok {
		t.Fatalf("multi-word info did not reopen live (bodies: %v)", bodies)
	}
	if got != "A-->B" {
		t.Errorf("body = %q", got)
	}
	if n := countEmbeds(doc2, "image"); n != 0 {
		t.Errorf("paired preview not dropped: images = %d", n)
	}
}

// TestDocxSnapshot_HostileBodies: markup, quotes, emoji, and delimiter
// runs ride the code paragraphs verbatim; XML-illegal controls become
// U+FFFD per the documented save-cycle policy — never malformed XML,
// never a dropped fence.
func TestDocxSnapshot_HostileBodies(t *testing.T) {
	cases := map[string]string{
		"markup":   `<w:p attr="x">А & "quotes" 'squib'`,
		"emoji":    "done 🎉 ünïcodé ✓",
		"delims":   "```\n````\n~~~~",
		"cdataEnd": "a]]>b",
		"control":  "ab",
	}
	for name, body := range cases {
		fl := DocxFlavor{Snapshot: func(info, b string) image.Image { return docxTestImage("") }}
		data, err := fl.SaveDocx(fenceDocForSnapshot("mermaid", body))
		if err != nil {
			t.Fatalf("%s: SaveDocx: %v", name, err)
		}
		assertWellFormedXML(t, name+" document.xml", docxParts(t, data)["word/document.xml"])
		_, doc2, err := OpenDocx(data)
		if err != nil {
			t.Fatalf("%s: OpenDocx: %v", name, err)
		}
		got, ok := liveFenceBodies(doc2)["mermaid"]
		if !ok {
			t.Fatalf("%s: fence did not reopen live", name)
		}
		want := body
		if name == "control" {
			want = "a�b"
		}
		if got != want {
			t.Errorf("%s: body = %q, want %q", name, got, want)
		}
	}
}

// TestDocxSnapshot_OrderPreserved: prose around a paired fence keeps its
// order with exactly the drawing removed.
func TestDocxSnapshot_OrderPreserved(t *testing.T) {
	doc := editors.NewDocNode()
	before := editors.NewParagraphNode()
	before.AppendChild(editors.NewTextRunNode("before"))
	doc.AppendChild(before)
	fp := editors.NewParagraphNode()
	fp.AppendChild(editors.NewFenceEmbed("mermaid", "graph TD"))
	doc.AppendChild(fp)
	after := editors.NewParagraphNode()
	after.AppendChild(editors.NewTextRunNode("after"))
	doc.AppendChild(after)

	fl := DocxFlavor{Snapshot: func(info, body string) image.Image { return docxTestImage("") }}
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	_, doc2, err := OpenDocx(data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	kids := doc2.Children()
	if len(kids) != 3 {
		t.Fatalf("blocks = %d, want 3 (before, fence, after)", len(kids))
	}
	if got := (editors.MarkdownFlavor{}).Serialize(doc2); got != "before\n\n```mermaid\ngraph TD\n```\n\nafter" {
		t.Errorf("order/content mangled: %q", got)
	}
}

// TestDocxSnapshot_StrictXML: the preview drawing uses only declared
// namespaces — Word and strict parsers must accept the file.
func TestDocxSnapshot_StrictXML(t *testing.T) {
	fl := DocxFlavor{Snapshot: func(info, body string) image.Image { return docxTestImage("") }}
	data, err := fl.SaveDocx(fenceDocForSnapshot("mermaid", "graph TD"))
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	dec := xml.NewDecoder(strings.NewReader(docxParts(t, data)["word/document.xml"]))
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

// TestLiveFenceMarker pins the pairing vocabulary.
func TestLiveFenceMarker(t *testing.T) {
	for info, want := range map[string]string{
		"":           "live-fence:",
		"mermaid":    "live-fence:mermaid",
		"mermaid LR": "live-fence:mermaid",
		"  ":         "live-fence:",
	} {
		if got := liveFenceMarker(info); got != want {
			t.Errorf("liveFenceMarker(%q) = %q, want %q", info, got, want)
		}
	}
}
