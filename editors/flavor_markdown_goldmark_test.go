package editors

import (
	"testing"
)

// gmParse runs the goldmark mapper under test directly.
func gmParse(t *testing.T, src string) *DocNode {
	t.Helper()
	doc, ok := (MarkdownFlavor{}).parseGoldmark(src).(*DocNode)
	if !ok {
		t.Fatalf("parseGoldmark did not return *DocNode")
	}
	return doc
}

// blocks returns the top-level block children of the doc.
func blocks(d *DocNode) []Node { return d.Children() }

func TestGM_SingleParagraph(t *testing.T) {
	d := gmParse(t, "hello world")
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("want 1 block, got %d", len(bs))
	}
	if _, ok := bs[0].(*ParagraphNode); !ok {
		t.Fatalf("want ParagraphNode, got %T", bs[0])
	}
	if got := leafText(bs[0]); got != "hello world" {
		t.Errorf("paragraph text = %q", got)
	}
}

// TestGM_SoftWrapCoalesces is the load-bearing CommonMark difference from
// the old line-parser: a single newline is a soft break WITHIN one
// paragraph, not a paragraph boundary.
func TestGM_SoftWrapCoalesces(t *testing.T) {
	d := gmParse(t, "line one\nline two")
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("soft-wrapped lines should be ONE paragraph, got %d blocks", len(bs))
	}
	// Soft break renders as a space.
	if got := leafText(bs[0]); got != "line one line two" {
		t.Errorf("coalesced text = %q, want \"line one line two\"", got)
	}
}

func TestGM_BlankLineSeparatesParagraphs(t *testing.T) {
	d := gmParse(t, "para one\n\npara two")
	if len(blocks(d)) != 2 {
		t.Fatalf("blank line should split into 2 paragraphs, got %d", len(blocks(d)))
	}
}

func TestGM_Headings(t *testing.T) {
	d := gmParse(t, "# H1\n\n## H2\n\n### H3")
	bs := blocks(d)
	if len(bs) != 3 {
		t.Fatalf("want 3 heading blocks, got %d", len(bs))
	}
	for i, wantLvl := range []int{1, 2, 3} {
		lvl, _ := bs[i].Attr("headerLevel").(int)
		if lvl != wantLvl {
			t.Errorf("block %d headerLevel = %d, want %d", i, lvl, wantLvl)
		}
	}
}

func TestGM_SetextHeading(t *testing.T) {
	// Setext: text underlined with === / --- → the old parser couldn't do
	// this at all.
	d := gmParse(t, "Title\n=====")
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("setext heading should be 1 block, got %d", len(bs))
	}
	if lvl, _ := bs[0].Attr("headerLevel").(int); lvl != 1 {
		t.Errorf("setext === should be H1, got level %d", lvl)
	}
}

func TestGM_EmphasisMarks(t *testing.T) {
	d := gmParse(t, "a **bold** _italic_ `code`")
	leaves := LeavesInOrder(d)
	// Find the bold / italic / code runs by their attrs.
	var sawBold, sawItalic, sawCode bool
	for _, l := range leaves {
		if b, _ := l.Attr("bold").(bool); b && l.Text() == "bold" {
			sawBold = true
		}
		if it, _ := l.Attr("italic").(bool); it && l.Text() == "italic" {
			sawItalic = true
		}
		if c, _ := l.Attr("code").(bool); c && l.Text() == "code" {
			sawCode = true
		}
	}
	if !sawBold || !sawItalic || !sawCode {
		t.Errorf("marks: bold=%v italic=%v code=%v", sawBold, sawItalic, sawCode)
	}
}

func TestGM_NestedEmphasis(t *testing.T) {
	// "b" must carry BOTH bold and italic.
	d := gmParse(t, "**a *b* c**")
	for _, l := range LeavesInOrder(d) {
		if l.Text() == "b" {
			bold, _ := l.Attr("bold").(bool)
			ital, _ := l.Attr("italic").(bool)
			if !bold || !ital {
				t.Errorf("nested run 'b': bold=%v italic=%v, want both true", bold, ital)
			}
			return
		}
	}
	t.Fatalf("did not find the nested 'b' run in %v", LeavesInOrder(d))
}

func TestGM_LinkAndAutolink(t *testing.T) {
	d := gmParse(t, "[text](https://x.com) and <https://y.com>")
	var linkOK, autoOK bool
	for _, l := range LeavesInOrder(d) {
		url, _ := l.Attr("linkURL").(string)
		if l.Text() == "text" && url == "https://x.com" {
			linkOK = true
		}
		if url == "https://y.com" {
			autoOK = true
		}
	}
	if !linkOK {
		t.Error("inline link not mapped")
	}
	if !autoOK {
		t.Error("autolink not mapped")
	}
}

func TestGM_ImageEmbed(t *testing.T) {
	d := gmParse(t, "![alt text](pic.png)")
	for _, l := range LeavesInOrder(d) {
		if eb, ok := l.(*EmbedNode); ok && eb.Kind() == "image" {
			if url, _ := eb.Attr("url").(string); url != "pic.png" {
				t.Errorf("image url = %q", url)
			}
			if alt, _ := eb.Attr("alt").(string); alt != "alt text" {
				t.Errorf("image alt = %q", alt)
			}
			return
		}
	}
	t.Fatalf("no image embed produced")
}

func TestGM_FencedCodeBlock(t *testing.T) {
	d := gmParse(t, "```go\nx := 1\ny := 2\n```")
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("want 1 block, got %d", len(bs))
	}
	cb, ok := bs[0].(*CodeBlockNode)
	if !ok {
		t.Fatalf("want CodeBlockNode, got %T", bs[0])
	}
	if cb.Info() != "go" {
		t.Errorf("info = %q, want go", cb.Info())
	}
	if cb.CodeText() != "x := 1\ny := 2" {
		t.Errorf("code = %q", cb.CodeText())
	}
}

func TestGM_NestedBulletList(t *testing.T) {
	d := gmParse(t, "- outer\n    - inner")
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("want 1 top block (the list), got %d", len(bs))
	}
	list, ok := bs[0].(*ListNode)
	if !ok {
		t.Fatalf("want ListNode, got %T", bs[0])
	}
	if list.Ordered() {
		t.Error("bullet list mis-flagged ordered")
	}
	if len(list.Children()) != 1 {
		t.Fatalf("outer list should have 1 item, got %d", len(list.Children()))
	}
	outerItem := list.Children()[0].(*ListItemNode)
	// The item holds a paragraph ("outer") plus a nested ListNode ("inner").
	var foundNested bool
	for _, ch := range outerItem.Children() {
		if _, ok := ch.(*ListNode); ok {
			foundNested = true
		}
	}
	if !foundNested {
		t.Errorf("nested list not found under the outer item; children: %v", outerItem.Children())
	}
	// Both texts reachable in order.
	leaves := LeavesInOrder(list)
	if len(leaves) < 2 || leaves[0].Text() != "outer" || leaves[1].Text() != "inner" {
		t.Errorf("leaf order = %v, want outer,inner", leafTexts(leaves))
	}
}

func TestGM_OrderedListStart(t *testing.T) {
	d := gmParse(t, "3. three\n4. four")
	list := blocks(d)[0].(*ListNode)
	if !list.Ordered() {
		t.Error("ordered list mis-flagged bullet")
	}
	if list.Start() != 3 {
		t.Errorf("start = %d, want 3", list.Start())
	}
	if len(list.Children()) != 2 {
		t.Errorf("want 2 items, got %d", len(list.Children()))
	}
}

func TestGM_TaskList(t *testing.T) {
	d := gmParse(t, "- [ ] todo\n- [x] done")
	list := blocks(d)[0].(*ListNode)
	items := list.Children()
	if len(items) != 2 {
		t.Fatalf("want 2 task items, got %d", len(items))
	}
	if got := items[0].(*ListItemNode).Task(); got != "unchecked" {
		t.Errorf("item 0 task = %q, want unchecked", got)
	}
	if got := items[1].(*ListItemNode).Task(); got != "checked" {
		t.Errorf("item 1 task = %q, want checked", got)
	}
}

func TestGM_NestedBlockquote(t *testing.T) {
	d := gmParse(t, "> outer\n> > inner")
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("want 1 blockquote block, got %d", len(bs))
	}
	outer, ok := bs[0].(*ContainerNode)
	if !ok || outer.ChromeKind() != "blockquote" {
		t.Fatalf("want blockquote container, got %T", bs[0])
	}
	// Somewhere inside there must be a nested blockquote container.
	var nested bool
	var walk func(n Node)
	walk = func(n Node) {
		for _, ch := range n.Children() {
			if c, ok := ch.(*ContainerNode); ok && c.ChromeKind() == "blockquote" {
				nested = true
			}
			walk(ch)
		}
	}
	walk(outer)
	if !nested {
		t.Error("nested blockquote not produced")
	}
}

func TestGM_Strikethrough(t *testing.T) {
	d := gmParse(t, "~~gone~~")
	for _, l := range LeavesInOrder(d) {
		if l.Text() == "gone" {
			if s, _ := l.Attr("strike").(bool); !s {
				t.Error("strikethrough mark not set")
			}
			return
		}
	}
	t.Fatalf("strikethrough run not found")
}

func TestGM_ThematicBreak(t *testing.T) {
	d := gmParse(t, "a\n\n---\n\nb")
	var sawHR bool
	for _, b := range blocks(d) {
		if _, ok := b.(*ThematicBreakNode); ok {
			sawHR = true
		}
	}
	if !sawHR {
		t.Errorf("thematic break not produced; blocks: %v", blockTypes(blocks(d)))
	}
}

func TestGM_Table(t *testing.T) {
	src := "| Name | Age |\n|:---|---:|\n| alice | 30 |\n| bob | 25 |"
	d := gmParse(t, src)
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("want 1 table block, got %d", len(bs))
	}
	// The table is a paragraph holding a table embed.
	var tbl *EmbedNode
	for _, l := range LeavesInOrder(bs[0]) {
		if eb, ok := l.(*EmbedNode); ok && eb.Kind() == "table" {
			tbl = eb
		}
	}
	if tbl == nil {
		t.Fatalf("no table embed produced")
	}
}

func TestGM_EmptyDoc(t *testing.T) {
	d := gmParse(t, "")
	if len(blocks(d)) != 1 {
		t.Fatalf("empty doc should still have 1 (empty) paragraph, got %d", len(blocks(d)))
	}
	if _, ok := blocks(d)[0].(*ParagraphNode); !ok {
		t.Errorf("empty-doc block should be a paragraph, got %T", blocks(d)[0])
	}
}

// ── helpers ────────────────────────────────────────────────────────────

func leafText(block Node) string {
	out := ""
	for _, l := range LeavesInOrder(block) {
		if _, isEmbed := l.(*EmbedNode); isEmbed {
			continue
		}
		out += l.Text()
	}
	return out
}

func leafTexts(leaves []Node) []string {
	out := make([]string, len(leaves))
	for i, l := range leaves {
		out[i] = l.Text()
	}
	return out
}

func blockTypes(bs []Node) []string {
	out := make([]string, len(bs))
	for i, b := range bs {
		out[i] = b.Type()
	}
	return out
}

// TestGM_DocumentedNormalizations pins the two lossy normalizations the
// corpus gate deliberately accepts (for now): hard breaks collapse to a
// space (single-paragraph model has no break position) and reference-style
// links lose their definition form (goldmark drops definitions from the
// AST, so there is nothing to preserve). Link text and destinations always
// survive; both outputs are stable fixed points.
func TestGM_DocumentedNormalizations(t *testing.T) {
	assertRoundTrip(t, "foo  \nbar", "foo bar")
	assertStable(t, "foo bar")
	assertRoundTrip(t, "[text][ref]\n\n[ref]: https://x.test", "[text](https://x.test)")
	assertStable(t, "[text](https://x.test)")
}

func TestGM_InlineHTMLIsKeptVerbatim(t *testing.T) {
	s := `a <span class="k">b</span> c`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_InlineHTMLCommentIsKept(t *testing.T) {
	s := `x <!-- c --> y`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_InlineHTMLInsideEmphasisRoundTrips(t *testing.T) {
	s := `**a <kbd>x</kbd> c**`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_InlineHTMLAtEmphasisStartRoundTrips(t *testing.T) {
	s := `**<kbd>x</kbd> c**`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_InlineHTMLAtEmphasisEndRoundTrips(t *testing.T) {
	s := `**a <kbd>x</kbd>**`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_InlineHTMLAloneInEmphasisRoundTrips(t *testing.T) {
	s := `**<kbd>x</kbd>**`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_InlineHTMLInImageAltIsKept(t *testing.T) {
	s := `![<b>x</b>](u.png)`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_MultiLineInlineHTMLInListIsKept(t *testing.T) {
	s := "- <span\n  class=\"k\">x</span>"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_IconSpanIsKept(t *testing.T) {
	s := `Click <span class="material-icons">arrow_upward</span> to raise it.`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_InlineHTMLInTableCellIsKept(t *testing.T) {
	s := "| h |\n| --- |\n| x<br>y |"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_BrOutsideTableIsOpaque(t *testing.T) {
	s := `a<br>b`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
	d := gmParse(t, s)
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("want 1 block, got %d", len(bs))
	}
	para, ok := bs[0].(*ParagraphNode)
	if !ok {
		t.Fatalf("want ParagraphNode, got %T", bs[0])
	}
	leaves := LeavesInOrder(para)
	if len(leaves) != 3 {
		t.Fatalf("want 3 leaves, got %d", len(leaves))
	}
	tr0, ok0 := leaves[0].(*TextRunNode)
	if !ok0 || tr0.Text() != "a" {
		t.Errorf("leaf 0 = %T %q", leaves[0], leaves[0].Text())
	}
	eb, ok1 := leaves[1].(*EmbedNode)
	if !ok1 || eb.Kind() != "raw" {
		t.Errorf("leaf 1 = %T", leaves[1])
	} else {
		if got, _ := eb.Attr(rawDataAttr).(string); got != "<br>" {
			t.Errorf("raw data = %q", got)
		}
	}
	tr2, ok2 := leaves[2].(*TextRunNode)
	if !ok2 || tr2.Text() != "b" {
		t.Errorf("leaf 2 = %T %q", leaves[2], leaves[2].Text())
	}
}

func TestGM_InlineHTMLOnlyParagraphIsNotAtomic(t *testing.T) {
	s := `<b></b><i></i>`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
	d := gmParse(t, s)
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("want 1 block, got %d", len(bs))
	}
	para, ok := bs[0].(*ParagraphNode)
	if !ok {
		t.Fatalf("want ParagraphNode, got %T", bs[0])
	}
	leaves := LeavesInOrder(para)
	if len(leaves) == 0 {
		t.Fatal("no leaves")
	}
	if _, ok := leaves[0].(*TextRunNode); !ok {
		t.Errorf("first leaf not TextRunNode: %T", leaves[0])
	}
	if _, ok := leaves[len(leaves)-1].(*TextRunNode); !ok {
		t.Errorf("last leaf not TextRunNode: %T", leaves[len(leaves)-1])
	}
	if blockIsAtomic(para) {
		t.Error("paragraph should not be atomic")
	}
}

func TestGM_InlineHTMLOnlyListItemIsNotAtomic(t *testing.T) {
	s := `- <b></b>`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
	d := gmParse(t, s)
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("want 1 block, got %d", len(bs))
	}
	list, ok := bs[0].(*ListNode)
	if !ok {
		t.Fatalf("want ListNode, got %T", bs[0])
	}
	if len(list.Children()) == 0 {
		t.Fatal("no items")
	}
	item := list.Children()[0].(*ListItemNode)
	var para *ParagraphNode
	for _, c := range item.Children() {
		if p, ok := c.(*ParagraphNode); ok {
			para = p
			break
		}
	}
	if para == nil {
		t.Fatal("no paragraph in item")
	}
	if blockIsAtomic(para) {
		t.Error("item paragraph should not be atomic")
	}
}

func TestGM_HTMLBlockStaysAtomic(t *testing.T) {
	s := "<div>\nx\n</div>"
	assertRoundTrip(t, s, s)
	assertStable(t, s)
	d := gmParse(t, s)
	bs := blocks(d)
	if len(bs) != 1 {
		t.Fatalf("want 1 block, got %d", len(bs))
	}
	para, ok := bs[0].(*ParagraphNode)
	if !ok {
		t.Fatalf("want ParagraphNode, got %T", bs[0])
	}
	if !blockIsAtomic(para) {
		t.Error("html block paragraph should be atomic")
	}
}

func TestGM_EmailAutolinkKeepsMailto(t *testing.T) {
	s := `<a@b.test>`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
	var found bool
	for _, l := range LeavesInOrder(gmParse(t, s)) {
		if url, _ := l.Attr("linkURL").(string); url == "mailto:a@b.test" && l.Text() == "a@b.test" {
			found = true
		}
	}
	if !found {
		t.Error("email autolink run not stamped with mailto:a@b.test")
	}
}

func TestGM_BareEmailKeepsMailto(t *testing.T) {
	assertRoundTrip(t, "mail a@b.test now", "mail <a@b.test> now")
	assertStable(t, "mail <a@b.test> now")
}

func TestGM_WwwAutolinkKeepsItsText(t *testing.T) {
	assertRoundTrip(t, "www.x.test", "[www.x.test](http://www.x.test)")
	assertStable(t, "[www.x.test](http://www.x.test)")
}

func TestGM_BareURLBeforeParenKeepsText(t *testing.T) {
	src := `seen here (https://x.test/v). Next`
	want := `seen here (<https://x.test/v)>. Next`
	assertRoundTrip(t, src, want)
	assertStable(t, want)
	if got, orig := leafText(gmParse(t, want)), leafText(gmParse(t, src)); got != orig {
		t.Errorf("re-parsed plain text = %q, want %q", got, orig)
	}
}

func TestGM_SameTextLinkBecomesAngle(t *testing.T) {
	assertRoundTrip(t, "[https://x.test](https://x.test)", "<https://x.test>")
	assertStable(t, "<https://x.test>")
}

func TestGM_RelativeSameTextLinkStaysBracketed(t *testing.T) {
	for _, s := range []string{"[page](page)", "[x.png](x.png)"} {
		assertRoundTrip(t, s, s)
		assertStable(t, s)
	}
}

func TestGM_TitledSameTextLinkStaysBracketed(t *testing.T) {
	s := `[https://x.test](https://x.test "T")`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}

func TestGM_ExplicitLinkWithOtherTextUnchanged(t *testing.T) {
	s := `[docs](https://x.test)`
	assertRoundTrip(t, s, s)
	assertStable(t, s)
}
