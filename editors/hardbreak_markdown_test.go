package editors

import (
	"strings"
	"testing"
)

func hardBreakCount(n Node) int {
	c := 0
	if isHardBreak(n) {
		c++
	}
	for _, ch := range n.Children() {
		c += hardBreakCount(ch)
	}
	return c
}

func findParagraph(n Node) *ParagraphNode {
	if p, ok := n.(*ParagraphNode); ok {
		return p
	}
	for _, ch := range n.Children() {
		if p := findParagraph(ch); p != nil {
			return p
		}
	}
	return nil
}

func paragraphWithLine(line string) *ParagraphNode {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("a"))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode(line))
	return p
}

func TestGM_BackslashHardBreakRoundTrips(t *testing.T) {
	s := "a\\\nb"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
	assertRoundTrip(t, "Line one\\\nLine two", "Line one\\\nLine two")
	assertStable(t, "Line one\\\nLine two")
}

func TestGM_TwoSpaceHardBreakBecomesBackslash(t *testing.T) {
	assertRoundTrip(t, "a  \nb", "a\\\nb")
	assertRoundTrip(t, "a   \nb", "a\\\nb")
	assertStable(t, "a\\\nb")
}

func TestGM_CRLFHardBreaksParse(t *testing.T) {
	assertRoundTrip(t, "a\\\r\nb", "a\\\nb")
	assertRoundTrip(t, "a  \r\nb", "a\\\nb")
	assertStable(t, "a\\\nb")
}

func TestGM_BackslashBeforeBlankLineIsText(t *testing.T) {
	s := "a\\\n\nb"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
	if n := hardBreakCount(gmParse(t, s)); n != 0 {
		t.Errorf("backslash before blank line produced %d HardBreakNodes", n)
	}
}

func TestGM_BackslashAtDocumentEndIsText(t *testing.T) {
	if n := hardBreakCount(gmParse(t, "a\\")); n != 0 {
		t.Errorf(`"a\\" produced %d HardBreakNodes`, n)
	}
	assertRoundTrip(t, "a\\", "a\\")
	assertStable(t, "a\\")
	if n := hardBreakCount(gmParse(t, "a\\\n")); n != 0 {
		t.Errorf(`"a\\\n" produced %d HardBreakNodes`, n)
	}
	assertRoundTrip(t, "a\\\n", "a\\")
	assertStable(t, "a\\")
}

func TestGM_SpacesBeforeBackslashAreKept(t *testing.T) {
	s := "a \\\nb"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_HardBreakInsideEmphasisStaysInside(t *testing.T) {
	s := "**a\\\nb**"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_HardBreakAtEmphasisEdgeMovesOutside(t *testing.T) {
	s := "**a**\\\nb"
	assertRoundTrip(t, s, s)
	assertStable(t, s)

	doc := NewDocNode()
	p := NewParagraphNode()
	a := NewTextRunNode("a")
	a.SetAttr("bold", true)
	p.AppendChild(a)
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode("b"))
	doc.AppendChild(p)
	if got := serializeGLFM(doc); got != s {
		t.Errorf("hand-built edge break: got %q, want %q", got, s)
	}
}

func TestGM_HardBreakNextToInlineHTMLInEmphasis(t *testing.T) {
	s := "**<kbd>a</kbd>\\\nb**"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_HardBreakBetweenCodeSpans(t *testing.T) {
	s := "`a`\\\n`b`"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_HardBreakInListItemIndents(t *testing.T) {
	s := "- a\\\n  b"
	assertRoundTrip(t, s, s)
	assertStable(t, s)

	// Flat list paragraphs (the shape the editor creates directly) indent
	// continuation lines by the marker width too.
	doc := NewDocNode()
	doc.AppendChild(paragraphWithLine("b"))
	if got := serializeGLFM(doc); got != "a\\\nb" {
		t.Errorf("flat paragraph: got %q, want %q", got, "a\\\nb")
	}
	flat := NewParagraphNode()
	flat.SetAttr("listType", "bullet")
	flat.AppendChild(NewTextRunNode("a"))
	flat.AppendChild(NewHardBreakNode())
	flat.AppendChild(NewTextRunNode("b"))
	flatDoc := NewDocNode()
	flatDoc.AppendChild(flat)
	if got := serializeGLFM(flatDoc); got != s {
		t.Errorf("flat bullet paragraph: got %q, want %q", got, s)
	}
}

func TestGM_HardBreakInOrderedItem10(t *testing.T) {
	s := "1. a\n2. b\n3. c\n4. d\n5. e\n6. f\n7. g\n8. h\n9. i\n10. a\\\n    b"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_HardBreakInBlockquote(t *testing.T) {
	s := "> a\\\n> b"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_HardBreakInSetextHeading(t *testing.T) {
	h1 := "a\\\nb\n==="
	assertRoundTrip(t, h1, h1)
	assertStable(t, h1)
	h2 := "a\\\nb\n---"
	assertRoundTrip(t, h2, h2)
	assertStable(t, h2)
}

func TestGM_HardBreakInDeepHeadingBecomesSpace(t *testing.T) {
	for level := 3; level <= 6; level++ {
		doc := NewDocNode()
		p := paragraphWithLine("b")
		p.SetAttr("headerLevel", level)
		doc.AppendChild(p)
		want := strings.Repeat("#", level) + " a b"
		if got := serializeGLFM(doc); got != want {
			t.Errorf("H%d: got %q, want %q", level, got, want)
		}
		assertRoundTrip(t, want, want)
		assertStable(t, want)
	}
}

func TestGM_TrailingHardBreakIsDropped(t *testing.T) {
	doc := NewDocNode()
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("a"))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode(""))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode(""))
	doc.AppendChild(p)
	if got := serializeGLFM(doc); got != "a" {
		t.Errorf("trailing breaks: got %q, want %q", got, "a")
	}
	assertRoundTrip(t, "a", "a")
	assertStable(t, "a")
}

func TestGM_LeadingSpaceAfterHardBreakIsDropped(t *testing.T) {
	assertRoundTrip(t, "a\\\n   b", "a\\\nb")
	assertStable(t, "a\\\nb")

	doc := NewDocNode()
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("a"))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode("  b"))
	doc.AppendChild(p)
	if got := serializeGLFM(doc); got != "a\\\nb" {
		t.Errorf("leading spaces: got %q, want %q", got, "a\\\nb")
	}
}

func TestGM_ConsecutiveHardBreaks(t *testing.T) {
	s := "a\\\n\\\nb"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_HardBreakAtParagraphStart(t *testing.T) {
	s := "\\\nb"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_LineAfterBreakNeverStartsABlock(t *testing.T) {
	lines := []string{
		"# x", "- x", "+ x", "* x", "1. x", "1) x", "> x",
		"```", "~~~", "***", "---", "___", "===",
		"<div>", "<!-- c -->", "<script>", "<pre>",
	}
	for _, line := range lines {
		for _, ctx := range []string{"paragraph", "list", "blockquote"} {
			t.Run(ctx+"/"+line, func(t *testing.T) {
				doc := NewDocNode()
				p := paragraphWithLine(line)
				switch ctx {
				case "paragraph":
					doc.AppendChild(p)
				case "list":
					list := NewListNode(false)
					list.SetAttr("tight", true)
					item := NewListItemNode()
					item.AppendChild(p)
					list.AppendChild(item)
					doc.AppendChild(list)
				case "blockquote":
					bq := NewContainerNode(blockquoteChrome{})
					bq.AppendChild(p)
					doc.AppendChild(bq)
				}
				out := serializeGLFM(doc)
				parsed := gmParse(t, out)
				if len(blocks(parsed)) != 1 {
					t.Fatalf("serialised text parsed to %d top-level blocks: %q", len(blocks(parsed)), out)
				}
				gotPara := findParagraph(parsed)
				if gotPara == nil {
					t.Fatalf("no paragraph after re-parse of %q", out)
				}
				if n := hardBreakCount(parsed); n != 1 {
					t.Fatalf("re-parse of %q holds %d HardBreakNodes, want 1", out, n)
				}
				children := gotPara.Children()
				bi := -1
				for i, ch := range children {
					if isHardBreak(ch) {
						bi = i
						break
					}
				}
				var joined strings.Builder
				for _, ch := range children[bi+1:] {
					if tr, ok := ch.(*TextRunNode); ok {
						joined.WriteString(tr.Text())
					}
				}
				unescaped := strings.Replace(joined.String(), "\\", "", 1)
				if unescaped != line {
					t.Errorf("line after break: joined %q unescaped %q, want %q (serialised %q)",
						joined.String(), unescaped, line, out)
				}
				if again := roundTripGLFM(t, out); again != out {
					t.Errorf("not stable\n  out:   %q\n  again: %q", out, again)
				}
				assertStable(t, out)
			})
		}
	}
}

func TestGM_LineAfterBreakEscapesOnlyWhenNeeded(t *testing.T) {
	for _, s := range []string{"a\\\n2. b", "a\\\n| b |"} {
		assertRoundTrip(t, s, s)
		assertStable(t, s)
	}
}

func TestGM_BreakBeforeBlockHTMLBecomesSpace(t *testing.T) {
	doc := NewDocNode()
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("a"))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(newRawEmbed("html", "<div>"))
	doc.AppendChild(p)
	got := serializeGLFM(doc)
	if got != "a <div>" {
		t.Errorf("raw HTML after break: got %q, want %q", got, "a <div>")
	}
	assertRoundTrip(t, "a <div>", "a <div>")
	assertStable(t, "a <div>")
}

func TestGM_TableCellNeverHoldsHardBreak(t *testing.T) {
	s := "| h |\n| --- |\n| a<br>b |"
	doc := gmParse(t, s)
	if n := hardBreakCount(doc); n != 0 {
		t.Errorf("table cell produced %d HardBreakNodes", n)
	}
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestSerializeInlineSingleLineWritesNoNewline(t *testing.T) {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode("a"))
	p.AppendChild(NewHardBreakNode())
	p.AppendChild(NewTextRunNode("b"))
	var b strings.Builder
	serializeInline(p, &b, inlineSingleLine)
	if got := b.String(); got != "a b" || strings.Contains(got, "\n") {
		t.Errorf("inlineSingleLine: got %q, want %q with no newline", got, "a b")
	}
}
