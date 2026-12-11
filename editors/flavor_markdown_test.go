package editors

import (
	"context"
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestMarkdownFlavor_ImageRoundtrip(t *testing.T) {
	flavor := MarkdownFlavor{}
	cases := []string{
		"![alt](foo.png)",
		"see ![logo](https://example.com/x.png) here",
		"![](empty-alt.png)",
	}
	for _, src := range cases {
		doc := flavor.Parse(src)
		if got := flavor.Serialize(doc); got != src {
			t.Errorf("image roundtrip: got %q want %q", got, src)
		}
	}
}

func TestMarkdownFlavor_ImageProducesEmbedNode(t *testing.T) {
	flavor := MarkdownFlavor{}
	doc := flavor.Parse("![logo](foo.png)")
	leaves := LeavesInOrder(doc)
	if len(leaves) != 1 {
		t.Fatalf("expected exactly one leaf (the embed), got %d", len(leaves))
	}
	embed, ok := leaves[0].(*EmbedNode)
	if !ok {
		t.Fatalf("expected *EmbedNode leaf, got %T", leaves[0])
	}
	if embed.Kind() != "image" {
		t.Fatalf("EmbedNode.Kind: got %q want image", embed.Kind())
	}
	if got, _ := embed.Attr("url").(string); got != "foo.png" {
		t.Errorf("url attr: got %q want foo.png", got)
	}
	if got, _ := embed.Attr("alt").(string); got != "logo" {
		t.Errorf("alt attr: got %q want logo", got)
	}
}

func TestMarkdownFlavor_OnLoadImageCalledForEachImage(t *testing.T) {
	var requested []string
	stub := image.NewRGBA(image.Rect(0, 0, 4, 4))
	flavor := MarkdownFlavor{
		OnLoadImage: func(url string) image.Image {
			requested = append(requested, url)
			return stub
		},
	}
	doc := flavor.Parse("![a](one.png) and ![b](two.png)")
	// Image resolution is lazy — fire it by asking each embed renderer
	// for its measured size.
	for _, leaf := range LeavesInOrder(doc) {
		if e, ok := leaf.(*EmbedNode); ok && e.Renderer != nil {
			e.Renderer.Measure()
		}
	}
	if len(requested) != 2 || requested[0] != "one.png" || requested[1] != "two.png" {
		t.Fatalf("expected loader called with [one.png two.png], got %v", requested)
	}
}

func TestMarkdownFlavor_BlockquoteRoundtrip(t *testing.T) {
	flavor := MarkdownFlavor{}
	// Canonical CommonMark forms (what the goldmark front-end + GLFM
	// serializer round-trip to): consecutive quote lines are one
	// soft-wrapped paragraph, blocks are blank-line separated.
	cases := []string{
		"> hello",
		"> a b c",                  // three quote lines coalesce to one paragraph
		"plain before\n\n> quote",  // blank line separates paragraph from quote
		"> a\n\n> b",               // blank line → two separate blockquotes
		"> # heading inside quote", // heading attr round-trips through container
	}
	for _, src := range cases {
		got := flavor.Serialize(flavor.Parse(src))
		if got != src {
			t.Errorf("blockquote roundtrip: got %q want %q", got, src)
		}
	}
}

func TestMarkdownFlavor_BlockquoteProducesContainerNode(t *testing.T) {
	flavor := MarkdownFlavor{}
	// A blank quote line ("> first\n>\n> second") yields two paragraphs
	// inside the one blockquote container — the CommonMark way to keep
	// quote lines as separate blocks (without it they soft-wrap into one).
	doc := flavor.Parse("> first\n>\n> second")
	if got := len(doc.Children()); got != 1 {
		t.Fatalf("expected one container child for the blockquote, got %d", got)
	}
	c, ok := doc.Children()[0].(*ContainerNode)
	if !ok {
		t.Fatalf("expected *ContainerNode, got %T", doc.Children()[0])
	}
	if c.ChromeKind() != "blockquote" {
		t.Fatalf("chrome kind: got %q want blockquote", c.ChromeKind())
	}
	if got := len(c.Children()); got != 2 {
		t.Fatalf("blockquote should contain 2 paragraphs, got %d", got)
	}
}

func TestMarkdownFlavor_ImageMalformedFallsBackToLiteral(t *testing.T) {
	flavor := MarkdownFlavor{}
	// No closing `)` — must NOT crash and must round-trip unchanged.
	src := "before ![alt](unfinished"
	doc := flavor.Parse(src)
	if got := flavor.Serialize(doc); got != src {
		t.Errorf("malformed ![]() should serialize back unchanged: got %q want %q", got, src)
	}
	for _, leaf := range LeavesInOrder(doc) {
		if _, ok := leaf.(*EmbedNode); ok {
			t.Fatal("malformed image should not produce an EmbedNode")
		}
	}
}

func TestMarkdownFlavor_HeadingRoundtrip(t *testing.T) {
	flavor := MarkdownFlavor{}
	cases := []string{
		"# h1",
		"## h2",
		"### h3",
		"plain text",
	}
	for _, src := range cases {
		doc := flavor.Parse(src)
		if got := flavor.Serialize(doc); got != src {
			t.Errorf("roundtrip: got %q want %q", got, src)
		}
	}
}

func TestMarkdownFlavor_ListRoundtrip(t *testing.T) {
	flavor := MarkdownFlavor{}
	src := "- one\n- two\n- three"
	doc := flavor.Parse(src)
	if got := flavor.Serialize(doc); got != src {
		t.Errorf("roundtrip: got %q want %q", got, src)
	}
}

func TestMarkdownFlavor_BoldItalicCode(t *testing.T) {
	flavor := MarkdownFlavor{}
	src := "**bold** and *italic* and `code`"
	doc := flavor.Parse(src)
	leaves := LeavesInOrder(doc)
	gotBold, gotItalic, gotCode := false, false, false
	for _, leaf := range leaves {
		if v, _ := leaf.Attr("bold").(bool); v && leaf.Text() == "bold" {
			gotBold = true
		}
		if v, _ := leaf.Attr("italic").(bool); v && leaf.Text() == "italic" {
			gotItalic = true
		}
		if v, _ := leaf.Attr("code").(bool); v && leaf.Text() == "code" {
			gotCode = true
		}
	}
	if !gotBold || !gotItalic || !gotCode {
		t.Fatalf("missing mark; bold=%v italic=%v code=%v", gotBold, gotItalic, gotCode)
	}
	if got := flavor.Serialize(doc); got != src {
		t.Errorf("roundtrip: got %q want %q", got, src)
	}
}

func TestMarkdownFlavor_LinkParse(t *testing.T) {
	flavor := MarkdownFlavor{}
	doc := flavor.Parse("see [docs](https://example.com)")
	leaves := LeavesInOrder(doc)
	gotLink := false
	for _, leaf := range leaves {
		if url, _ := leaf.Attr("linkURL").(string); url == "https://example.com" {
			gotLink = true
			if leaf.Text() != "docs" {
				t.Errorf("link text = %q", leaf.Text())
			}
		}
	}
	if !gotLink {
		t.Fatalf("link attr not found in leaves")
	}
}

// TestMarkdownFlavor_TrailingWhitespaceNormalized documents that the
// goldmark front-end strips trailing whitespace during parse (CommonMark
// normalization), so the editor never holds — or needs to diagnose — a
// trailing-space line. The old hand parser preserved it and flagged it;
// goldmark makes the diagnostic moot.
func TestMarkdownFlavor_TrailingWhitespaceNormalized(t *testing.T) {
	doc := (MarkdownFlavor{}).Parse("hello   ")
	if got := (MarkdownFlavor{}).Serialize(doc); got != "hello" {
		t.Fatalf("trailing whitespace should be normalized away: got %q", got)
	}
}

func TestMarkdownFlavor_UnmatchedEmphasis(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("this is *not closed")
	d := MarkdownFlavor{}.Validate(context.Background(), doc)
	gotUnmatched := false
	for _, diag := range d {
		if diag.Source == "markdown" && diag.Severity == SeverityWarning {
			gotUnmatched = true
		}
	}
	if !gotUnmatched {
		t.Fatalf("expected unmatched-emphasis diagnostic, got %+v", d)
	}
}

// TestMarkdownFlavor_StrikeCommand pins the strikethrough toolbar affordance:
// the model already round-tripped ~~strike~~, but no command or shortcut
// reached it. The command toggles the strike mark; Ctrl+Shift+X (not
// Ctrl+Shift+S, which is the host's save-all) fires the same toggle.
func TestMarkdownFlavor_StrikeCommand(t *testing.T) {
	var strike *Command
	for _, c := range (MarkdownFlavor{}).Commands() {
		if !c.Separator && c.Label == "Strike" {
			c := c
			strike = &c
		}
	}
	if strike == nil {
		t.Fatal("no Strike command in MarkdownFlavor.Commands()")
	}
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 5},
	}
	strike.Apply(e)
	if v, _ := LeavesInOrder(e.Doc)[0].Attr("strike").(bool); !v {
		t.Fatal("Strike command did not set the strike mark")
	}
	if !strike.IsActive(e) {
		t.Error("Strike IsActive should report true inside struck text")
	}
	if got := e.Source(); got != "~~hello~~" {
		t.Fatalf("strike toggle serialized as %q, want %q", got, "~~hello~~")
	}
	if !(MarkdownFlavor{}).Keymap().Match(core.KeyX, core.ModCtrl|core.ModShift, e) {
		t.Fatal("Ctrl+Shift+X did not match the markdown keymap")
	}
}
