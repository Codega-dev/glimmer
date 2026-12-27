package editors

import (
	"slices"
	"strings"
	"testing"
)

// roundTripGLFM parses src with the goldmark front-end and serializes the
// resulting tree back with serializeGLFM. The two are inverses, so the
// output should equal the canonical form of src (markers / fences / blank
// lines normalised to what the serializer emits).
func roundTripGLFM(t *testing.T, src string) string {
	t.Helper()
	doc := (MarkdownFlavor{}).parseGoldmark(src)
	return serializeGLFM(doc)
}

// assertRoundTrip checks that parse→serialize yields want. want is the
// CANONICAL serialization (the form the writer produces), which may
// normalise the input (e.g. `*` bullets → `-`, blank-line block sep).
func assertRoundTrip(t *testing.T, src, want string) {
	t.Helper()
	got := roundTripGLFM(t, src)
	if got != want {
		t.Errorf("round-trip mismatch\n  src:  %q\n  got:  %q\n  want: %q", src, got, want)
	}
}

// assertStable checks src is a fixed point: parse→serialize→parse→serialize
// is idempotent (the canonical form round-trips to itself).
func assertStable(t *testing.T, canonical string) {
	t.Helper()
	once := roundTripGLFM(t, canonical)
	twice := roundTripGLFM(t, once)
	if once != twice {
		t.Errorf("not idempotent\n  canonical: %q\n  once:      %q\n  twice:     %q", canonical, once, twice)
	}
}

func TestSerGLFM_Paragraphs(t *testing.T) {
	// Two paragraphs separated by a blank line round-trip; a soft-wrapped
	// pair collapses to one paragraph (CommonMark) and serializes as one
	// line.
	assertRoundTrip(t, "para one\n\npara two", "para one\n\npara two")
	assertRoundTrip(t, "soft\nwrapped", "soft wrapped")
	assertStable(t, "para one\n\npara two")
}

func TestSerGLFM_Headings(t *testing.T) {
	assertRoundTrip(t, "# H1\n\n## H2\n\nbody", "# H1\n\n## H2\n\nbody")
	// Setext normalises to ATX.
	assertRoundTrip(t, "Title\n=====", "# Title")
}

func TestSerGLFM_InlineMarks(t *testing.T) {
	assertRoundTrip(t, "a **bold** b", "a **bold** b")
	assertRoundTrip(t, "a _italic_ b", "a *italic* b") // _ normalises to *
	assertRoundTrip(t, "a `code` b", "a `code` b")
	assertRoundTrip(t, "a ~~gone~~ b", "a ~~gone~~ b")
	assertRoundTrip(t, "[text](https://x.com)", "[text](https://x.com)")
}

// A wrapped paragraph splits an emphasised span into several text runs
// carrying identical marks. Emitting a marker pair per run wrote
// `**a ****b**` — stable, and it still rendered bold, but no author typed
// that, and every save of a hand-wrapped document produced it.
func TestSerGLFM_EmphasisAcrossSoftLineBreak(t *testing.T) {
	assertRoundTrip(t, "**bold across\na break**", "**bold across a break**")
	assertRoundTrip(t, "*ital across\na break*", "*ital across a break*")
	assertRoundTrip(t, "~~strike across\na break~~", "~~strike across a break~~")
	assertRoundTrip(t, "a **b\nc** d", "a **b c** d")
	// A nested mark splits its parent into three runs, which per-run
	// wrapping rendered as `**a *****b***** c**`.
	assertRoundTrip(t, "**a *b* c**", "**a *b* c**")
	assertRoundTrip(t, "**a ~~b~~ c**", "**a ~~b~~ c**")
	assertStable(t, "**a *b* c**")
}

// Adjacent code spans are separate spans the author wrote as two, so
// they must never be merged into one delimiter pair. Links are the
// writer's chosen exception: adjacent links sharing destination and
// title are one link's worth of leaves, so they merge into one span
// ([a](x)[b](x) writes as [ab](x)); links to different destinations
// stay two (TestGM_AdjacentLinksStayTwo).
func TestSerGLFM_AdjacentSpansDoNotMerge(t *testing.T) {
	assertRoundTrip(t, "`code` `span`", "`code` `span`")
	assertRoundTrip(t, "[a](x)[b](x)", "[ab](x)")
	assertStable(t, "[ab](x)")
}

// Marking a run that carries boundary whitespace — the mouse selection
// "fancy, " with its trailing space — must serialize to delimiters the
// parser reads back. Emitting the space inside (`**fancy, **`) is not
// right-flanking in CommonMark, so goldmark keeps it literal: every
// save/reload then litters markers no re-parse heals. The designer
// hit this as bold-on-canvas, commit, toggle Editable (rebuild),
// markers stuck. Boundary space belongs outside the pair.
func TestSerGLFM_EmphasisBoundaryWhitespace(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mark   string
		substr string
		want   string
	}{
		{"bold trailing space", "bold", "fancy, ", "doc with **fancy,** text here"},
		{"bold leading space", "bold", " fancy", "doc with **fancy**, text here"},
		{"italic trailing space", "italic", "fancy, ", "doc with *fancy,* text here"},
		{"strike trailing space", "strike", "fancy, ", "doc with ~~fancy,~~ text here"},
		{"interior space stays inside", "bold", "fancy, text", "doc with **fancy, text** here"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := NewEditorFromSource("e", "doc with fancy, text here", MarkdownFlavor{})
			defer e.Close()
			anchor, focus, ok := intraLeafRange(e, tc.substr)
			if !ok {
				t.Fatalf("setup: %q spans text segments", tc.substr)
			}
			e.Selection = Range{Anchor: anchor, Focus: focus}
			e.ToggleMark(tc.mark)
			if got := e.Source(); got != tc.want {
				t.Errorf("serialize mismatch\n  got:  %q\n  want: %q", got, tc.want)
			}
			// The designer loop: commit writes Source, a rebuild
			// re-parses it. No literal markers may survive, and the
			// mark must still be on the text.
			re := NewEditorFromSource("re", e.Source(), MarkdownFlavor{})
			defer re.Close()
			var text strings.Builder
			marked := false
			for _, l := range LeavesInOrder(re.Doc) {
				text.WriteString(l.Text())
				if v, _ := l.Attr(tc.mark).(bool); v {
					marked = true
				}
			}
			if strings.Contains(text.String(), "**") || strings.Contains(text.String(), "~~") {
				t.Errorf("literal markers survived re-parse: %q", text.String())
			}
			if !marked {
				t.Errorf("mark %q lost in round trip of %q", tc.mark, tc.want)
			}
		})
	}
}

// A padded run (spaces on both sides, as one leaf) peels both edges:
// goldmark splits such spans across text segments, so this case builds
// the tree directly instead of going through ToggleMark.
func TestSerGLFM_EmphasisPaddedRun(t *testing.T) {
	doc := NewDocNode()
	para := NewParagraphNode()
	para.AppendChild(NewTextRunNode("a"))
	mid := NewTextRunNode(" fancy ")
	mid.SetAttr("bold", true)
	para.AppendChild(mid)
	para.AppendChild(NewTextRunNode("b"))
	doc.AppendChild(para)
	if got := (MarkdownFlavor{}).Serialize(doc); got != "a **fancy** b" {
		t.Errorf("padded run mismatch\n  got:  %q\n  want: %q", got, "a **fancy** b")
	}
	assertStable(t, "a **fancy** b")
}

// Marking whitespace alone must not emit a delimiter pair: markers
// around nothing are literal text on re-parse.
func TestSerGLFM_EmphasisWhitespaceOnlyRun(t *testing.T) {
	e := NewEditorFromSource("e", "doc with text here", MarkdownFlavor{})
	defer e.Close()
	anchor, focus, ok := intraLeafRange(e, " ")
	if !ok {
		t.Fatal("setup: no single-space run in one leaf")
	}
	e.Selection = Range{Anchor: anchor, Focus: focus}
	e.ToggleMark("bold")
	if got := e.Source(); strings.Contains(got, "**") {
		t.Errorf("whitespace-only mark emitted delimiters: %q", got)
	}
}

// intraLeafRange maps the first occurrence of substr to a Range inside a
// single leaf, reporting false when goldmark split it across text
// segments (ApplyMark is intra-leaf only).
func intraLeafRange(e *Editor, substr string) (Position, Position, bool) {
	for _, l := range LeavesInOrder(e.Doc) {
		if i := strings.Index(l.Text(), substr); i >= 0 {
			a, b := runeOffset(l.Text(), i), runeOffset(l.Text(), i+len(substr))
			return Position{NodeID: l.NodeID(), Offset: a},
				Position{NodeID: l.NodeID(), Offset: b}, true
		}
	}
	return Position{}, Position{}, false
}

// runeOffset converts a byte index into a rune offset.
func runeOffset(s string, byteIdx int) int {
	return len([]rune(s[:byteIdx]))
}

func TestSerGLFM_FencedCode(t *testing.T) {
	assertRoundTrip(t, "```go\nx := 1\ny := 2\n```", "```go\nx := 1\ny := 2\n```")
	// Bare fence (no language).
	assertRoundTrip(t, "```\nplain\n```", "```\nplain\n```")
	assertStable(t, "```go\nx := 1\n```")
}

// A code body containing a fence run must serialize under a longer fence:
// emitting ``` around ```-carrying code closed the block early and every
// re-parse then spilled code into prose.
func TestSerGLFM_NestedFence(t *testing.T) {
	doc := NewDocNode()
	doc.AppendChild(NewCodeBlockNode("outer\n```\ninner\n```\nouter", "go"))
	got := (MarkdownFlavor{}).Serialize(doc)
	want := "````go\nouter\n```\ninner\n```\nouter\n````"
	if got != want {
		t.Fatalf("nested fence\n  got:  %q\n  want: %q", got, want)
	}
	assertStable(t, want)
	// Bare fence with nested run, and a four-run body needing five.
	assertStable(t, "````\n```\ncode\n```\n````")
	assertStable(t, "`````go\n````\ncode\n````\n`````")
}

// A code span containing a backtick must serialize under a longer run:
// single backticks around backtick-carrying text never re-parsed.
func TestSerGLFM_CodeSpanWithBacktick(t *testing.T) {
	assertRoundTrip(t, "``code `x` span``", "``code `x` span``")
	assertRoundTrip(t, "`plain span`", "`plain span`")
	assertStable(t, "``code `x` span``")
}

func TestSerGLFM_ThematicBreak(t *testing.T) {
	assertRoundTrip(t, "a\n\n---\n\nb", "a\n\n---\n\nb")
}

func TestSerGLFM_BulletList(t *testing.T) {
	assertRoundTrip(t, "- one\n- two\n- three", "- one\n- two\n- three")
	// `*` and `+` bullets normalise to `-`.
	assertRoundTrip(t, "* a\n* b", "- a\n- b")
	assertStable(t, "- one\n- two")
}

func TestSerGLFM_OrderedList(t *testing.T) {
	assertRoundTrip(t, "1. one\n2. two\n3. three", "1. one\n2. two\n3. three")
	// Counts from the list's start.
	assertRoundTrip(t, "3. three\n4. four", "3. three\n4. four")
}

func TestSerGLFM_NestedList(t *testing.T) {
	// Two-space / four-space input nesting normalises to the writer's
	// hang-indent (marker-width = 2 spaces for "- ").
	got := roundTripGLFM(t, "- outer\n    - inner")
	want := "- outer\n  - inner"
	if got != want {
		t.Errorf("nested list\n  got:  %q\n  want: %q", got, want)
	}
	assertStable(t, want)
}

func TestSerGLFM_TaskList(t *testing.T) {
	assertRoundTrip(t, "- [ ] todo\n- [x] done", "- [ ] todo\n- [x] done")
	assertStable(t, "- [ ] todo\n- [x] done")
}

func TestSerGLFM_Blockquote(t *testing.T) {
	assertRoundTrip(t, "> quoted", "> quoted")
	// Nested blockquote.
	got := roundTripGLFM(t, "> outer\n>\n> > inner")
	if got == "" {
		t.Fatalf("nested blockquote serialized empty")
	}
	assertStable(t, got)
}

func TestSerGLFM_Table(t *testing.T) {
	src := "| Name | Age |\n| :--- | ---: |\n| alice | 30 |"
	got := roundTripGLFM(t, src)
	// Re-parsing the serialized table must yield the same table again
	// (the GFM table writer's exact spacing is its own contract — assert
	// idempotency rather than byte layout).
	assertStable(t, got)
	if got == "" {
		t.Fatal("table serialized empty")
	}
}

// TestSerGLFM_MixedDocument is the integrative check: a document with most
// constructs round-trips and is idempotent.
func TestSerGLFM_MixedDocument(t *testing.T) {
	canonical := "# Title\n\n" +
		"Intro paragraph.\n\n" +
		"- bullet one\n- bullet two\n\n" +
		"1. first\n2. second\n\n" +
		"```go\nfn()\n```\n\n" +
		"> a quote\n\n" +
		"~~struck~~ and **bold**"
	assertStable(t, canonical)
}

// A link is written whole: one bracketed span per link, with the marks
// inside the brackets. The per-run form bracketed each linked leaf alone
// and saved [a **b** c](u) as [a ](u)[b](u)[ c](u) — bold lost.
func TestGM_EmphasisInsideLinkIsKept(t *testing.T) {
	s := "[a **b** c](u)"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

// A code span inside a link keeps its backticks: the per-run link form
// bracketed the run and dropped the code mark.
func TestGM_CodeInsideLinkIsKept(t *testing.T) {
	s := "[`x`](u)"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

// Inline HTML that is a whole link's text stays one link. The per-run
// form bracketed each fragment alone: [<kbd>](u)[x](u)[</kbd>](u).
func TestGM_InlineHTMLAsWholeLinkTextIsKept(t *testing.T) {
	s := "[<kbd>x</kbd>](u)"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_InlineHTMLInsideLinkTextIsKept(t *testing.T) {
	s := "[a <b>c</b> d](u)"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

// A link whose text is inline HTML keeps its brackets whole even though
// the plain text before it is not part of the link.
func TestGM_LinkedInlineHTMLAfterTextKeepsLink(t *testing.T) {
	s := "x [<b>c</b>](u)"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

// Two links to different destinations are two spans. (Adjacent links
// sharing destination and title merge into one — see
// TestSerGLFM_AdjacentSpansDoNotMerge.)
func TestGM_AdjacentLinksStayTwo(t *testing.T) {
	s := "[a](u)[b](v)"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_ImageTitleIsKept(t *testing.T) {
	s := `![Safety poster](https://x.test/y.png "height=480")`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

// The riki wiki stores image widths in the title; dropping it on save
// resized every image on the page.
func TestGM_ImageWidthTitleIsKept(t *testing.T) {
	s := `![alt](src.png "width=300")`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

// goldmark hands a title back with the source's backslash escapes
// intact, so the writer must not add a second escaping layer.
func TestGM_TitleQuotesAreEscaped(t *testing.T) {
	s := `[a](u "say \"hi\"")`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_SingleQuotedTitleBecomesDoubleQuoted(t *testing.T) {
	assertRoundTrip(t, "[a](u 't')", `[a](u "t")`)
	assertStable(t, `[a](u "t")`)
}

func TestGM_LinkTitleIsKept(t *testing.T) {
	s := `[a](https://x.test "T")`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_ImageTitleInTableCellIsKept(t *testing.T) {
	s := "| h |\n| --- |\n| ![](x.png \"width=30\") |"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

// InsertImageBlock keeps creating images with no title: newImageEmbed's
// signature is unchanged and the inserted embed carries no title attr,
// so the writer emits ![alt](url) with no quotes.
func TestGM_InsertedImageHasNoTitle(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true) // InsertImageBlock does nothing on a read-only editor
	e.InsertImageBlock("u.png", "a")
	if got := e.Source(); !strings.Contains(got, "![a](u.png)") || strings.Contains(got, `"`) {
		t.Errorf("inserted image: got %q, want ![a](u.png) and no title quotes", got)
	}
}

// A link whose text spans a hard break stays one link rather than splitting
// into two brackets around the break.
func TestGM_LinkAcrossHardBreakIsOneLink(t *testing.T) {
	s := "[a\\\nb](u)"
	assertRoundTrip(t, s, s)
	assertStable(t, s)

	doc := (MarkdownFlavor{}).parseGoldmark(s)
	leaves := doc.Children()[0].Children()
	if len(leaves) != 3 {
		t.Fatalf("want text run, break, text run; got %d leaves: %v", len(leaves), leafTexts(leaves))
	}
	if leaves[0].Text() != "a" || !isHardBreak(leaves[1]) || leaves[2].Text() != "b" {
		t.Fatalf("unexpected leaves: %v", leafTexts(leaves))
	}
	for _, idx := range []int{0, 2} {
		if u, _ := leaves[idx].Attr("linkURL").(string); u != "u" {
			t.Errorf("leaf %d linkURL = %q, want u", idx, u)
		}
	}
	if u, _ := leaves[1].Attr("linkURL").(string); u != "" {
		t.Errorf("break carries linkURL %q", u)
	}
}

// The break's link membership is decided by the nearest non-empty leaves on
// both sides, so it stays outside a break whose neighbours differ, and it
// joins a stretch whose neighbours match. Case (c) joins because the parser
// gives the break no link attrs and hands back the same tree as a link
// written across the break, and the canonical writer picks that one-link
// form.
func TestGM_BreakBetweenTwoLinksStaysOutside(t *testing.T) {
	// (a) Different destinations: the break stays outside both links.
	s := "[a](u)\\\n[b](v)"
	assertRoundTrip(t, s, s)
	assertStable(t, s)

	// (b) Same destination, different title: the break still stays out.
	titled := "[a](u \"t\")\\\n[b](u)"
	assertRoundTrip(t, titled, titled)
	assertStable(t, titled)

	// (c) Same destination and title: one link across the break.
	shared := "[a](u)\\\n[b](u)"
	assertRoundTrip(t, shared, "[a\\\nb](u)")
	assertStable(t, shared)
}

// H3-H6 cannot hold a line break, so a link spanning one writes the break
// as a space inside the single link span.
func TestGM_LinkAcrossBreakInDeepHeadingIsOneLink(t *testing.T) {
	doc := NewDocNode()
	h := NewParagraphNode()
	h.SetAttr("headerLevel", 3)
	a := NewTextRunNode("a")
	a.SetAttr("linkURL", "u")
	b := NewTextRunNode("b")
	b.SetAttr("linkURL", "u")
	h.AppendChild(a)
	h.AppendChild(NewHardBreakNode())
	h.AppendChild(b)
	doc.AppendChild(h)
	want := "### [a b](u)"
	if got := serializeGLFM(doc); got != want {
		t.Errorf("deep heading link across break: got %q, want %q", got, want)
	}
	assertStable(t, want)
}

// A run without text between two others changes nothing of what is written, and
// neither does code that is in two runs. The other marks of the line are kept.
func TestSerialize_RunsThatAMergeLeaves(t *testing.T) {
	for _, src := range []string{"a\\-\\`**ab**-b", "a **b** c", "**a***b*", "a`bc`d", "a\\*b", "x[a](b.md)**c**", "a **b** `cd` e", "**a `bc`** d"} {
		doc := MarkdownFlavor{}.Parse(src)
		want := MarkdownFlavor{}.Serialize(doc)
		para := doc.Children()[0]
		for i := len(para.Children()); i >= 0; i-- {
			for _, mark := range []string{"", "code", "bold"} {
				run := NewTextRunNode("")
				if mark != "" {
					run.SetAttr(mark, true)
				}
				para.InsertChildAt(i, run)
			}
		}
		for i, n := range slices.Clone(para.Children()) {
			if text := n.Text(); isCodeRun(n) && len(text) == 2 {
				para.InsertChildAt(i+1, cloneTextRunWithText(n, text[1:]))
				n.SetText(text[:1])
			}
		}
		if got := (MarkdownFlavor{}).Serialize(doc); got != want {
			t.Errorf("%q in more runs is written %q, want %q", src, got, want)
		}
	}
}
