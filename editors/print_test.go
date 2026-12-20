package editors

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
)

// printFlavor loads made-up pictures whose address is their size, "100x2000".
func printFlavor() MarkdownFlavor {
	return MarkdownFlavor{HardBreaks: true, OnLoadImage: func(url string) image.Image {
		var w, h int
		if n, _ := fmt.Sscanf(url, "%dx%d", &w, &h); n != 2 {
			return nil
		}
		return image.NewRGBA(image.Rect(0, 0, w, h))
	}}
}

// paperPages lays src out on sheets w×h and returns each sheet's nodes. It
// fails the test for anything that runs off a sheet.
func paperPages(t *testing.T, src string, w, h int) [][]Node {
	t.Helper()
	fl := printFlavor()
	var out [][]Node
	for _, pg := range print.Paginate(PrintBlocks(fl.Parse(src), fl, PrintOptions{Name: "p"}), nil, w, h) {
		var nodes []Node
		for _, it := range pg.Items {
			if it.Overflow {
				t.Errorf("a block is %d tall on a sheet of %d", it.Bounds.H, h)
			}
			if it.Bounds.Y+it.Bounds.H > h {
				t.Errorf("a block ends at %d on a sheet of %d", it.Bounds.Y+it.Bounds.H, h)
			}
			if it.Bounds.W > w {
				t.Errorf("a block is %d wide on a sheet of %d", it.Bounds.W, w)
			}
			nodes = append(nodes, it.Widget.(*printBlock).node)
		}
		out = append(out, nodes)
	}
	return out
}

// words is a node's text with single spaces.
func words(nodes ...Node) string {
	var b strings.Builder
	for _, n := range nodes {
		if pt, ok := n.(*printTable); ok {
			for _, row := range pt.rows {
				for _, cell := range row.cells {
					b.WriteString(words(cell...) + " ")
				}
			}
			continue
		}
		b.WriteString(blockSourceText(n) + " ")
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func TestPrintParagraphSplitsWithoutLosingALine(t *testing.T) {
	text := strings.TrimSpace(strings.Repeat("several short words that wrap ", 60))
	pages := paperPages(t, text, 300, 160)
	if len(pages) < 3 {
		t.Fatalf("sheets = %d, want the paragraph split over at least 3", len(pages))
	}
	var all []Node
	for i, p := range pages {
		all = append(all, p...)
		ctx := &RenderCtx{MaxW: 300, Flavor: MarkdownFlavor{}, Print: true}
		if n := len(p[0].(*ParagraphNode).wrappedLines(ctx)); n < minLines {
			t.Errorf("sheet %d holds %d line(s) of the paragraph, want at least %d", i+1, n, minLines)
		}
	}
	if got := words(all...); got != text {
		t.Errorf("the split text differs from the source:\n%s", got)
	}
}

func TestPrintHeadingStaysWithWhatFollows(t *testing.T) {
	src := strings.Repeat("filler line\n\n", 9) + "## Heading\n\nText under it.\n"
	for h := 120; h < 400; h += 7 {
		for _, p := range paperPages(t, src, 300, h) {
			if lvl, _ := p[len(p)-1].Attr("headerLevel").(int); lvl > 0 {
				t.Fatalf("on sheets %d tall a heading ends a sheet", h)
			}
		}
	}
}

func TestPrintListNumbersGoOnAndASplitItemHasOneMarker(t *testing.T) {
	src := ""
	for range 8 {
		src += "1. " + strings.Repeat("item text that wraps ", 12) + "\n"
	}
	next := 1
	for i, p := range paperPages(t, src, 300, 170) {
		l := p[0].(*ListNode)
		for j, it := range l.Children() {
			if cont, _ := it.Attr(continuedAttr).(bool); cont {
				if j != 0 {
					t.Errorf("sheet %d: only a sheet's first item can continue one", i+1)
				}
				continue
			}
			if got := l.Start() + j; got != next {
				t.Errorf("sheet %d: item %d is numbered %d", i+1, next, got)
			}
			next++
		}
	}
	if next != 9 {
		t.Errorf("markers = %d, want 8", next-1)
	}
}

func TestPrintLeavesTheDocumentAlone(t *testing.T) {
	fl := MarkdownFlavor{HardBreaks: true}
	src := "# T\n\none\\\ntwo\n\n- a\n- b\n\n| x |\n| --- |\n| y |\n"
	doc := fl.Parse(src)
	want := fl.Serialize(doc)
	for _, b := range PrintBlocks(doc, fl, PrintOptions{Name: "p"}) {
		b.Measure(render.Constraints{MaxW: 300})
		b.(print.Splitter).SplitPrint(300, 20)
	}
	if got := fl.Serialize(doc); got != want {
		t.Errorf("printing changed the document:\n%s\nwant\n%s", got, want)
	}
	if !strings.Contains(want, "one\\\ntwo") {
		t.Errorf("a hard break is not written back as a backslash:\n%s", want)
	}
}

// linesIn counts the lines of the paragraph a cut leaves at one end of n: the
// last one at the foot of a sheet, or the first at its head.
func linesIn(n Node, last bool, ctx *RenderCtx) (lines int, text string) {
	in, _ := insideOf(n, ctx)
	if p, ok := n.(*ParagraphNode); ok {
		return len(p.wrappedLines(ctx)), blockSourceText(p)
	}
	kids := n.Children()
	if len(kids) == 0 {
		return 0, ""
	}
	if last {
		return linesIn(kids[len(kids)-1], last, in)
	}
	return linesIn(kids[0], last, in)
}

// TestPrintLeavesNoLineAlone cuts paragraphs, in the open, in a nested list and
// in a quote, on sheets of many heights: a part of one holds two lines or more.
func TestPrintLeavesNoLineAlone(t *testing.T) {
	const w = 300
	var paras []string // every word differs, so a part shows where it was cut
	for p := range 5 {
		var b strings.Builder
		for i := range 70 {
			fmt.Fprintf(&b, "word%d%02d ", p, i)
		}
		paras = append(paras, strings.TrimSpace(b.String()))
	}
	src := fmt.Sprintf("%s\n\n- one\n  1. %s\n  2. %s\n\n> %s\n>\n> %s\n", paras[0], paras[1], paras[2], paras[3], paras[4])
	ends := func(text string) bool {
		return text == "one" || slices.ContainsFunc(paras, func(p string) bool { return strings.HasSuffix(p, text) })
	}
	ctx := &RenderCtx{MaxW: w, Flavor: printFlavor(), Print: true}
	cuts := 0
	for h := 100; h < 420; h += 9 {
		pages := paperPages(t, src, w, h)
		for i, p := range pages[:len(pages)-1] {
			foot, text := linesIn(p[len(p)-1], true, ctx)
			if ends(text) { // the sheet ends between two paragraphs
				continue
			}
			head, _ := linesIn(pages[i+1][0], false, ctx)
			cuts++
			if foot < minLines || head < minLines {
				t.Errorf("sheets of %d: a paragraph is cut into %d lines at the foot of sheet %d and %d at the head of the next", h, foot, i+1, head)
			}
		}
	}
	if cuts < 20 {
		t.Errorf("only %d paragraphs were cut, too few to show anything", cuts)
	}
}

// TestPrintHeadingStaysWithAnything puts a heading, and a run of two, above
// every kind of block at every height on the sheet.
func TestPrintHeadingStaysWithAnything(t *testing.T) {
	for name, next := range map[string]string{
		"picture":       "![p](100x150)",
		"tall picture":  "![p](100x2000)",
		"table":         "| a | b |\n| --- | --- |\n| " + strings.Repeat("words ", 40) + " | b |\n| c | d |\n",
		"picture table": "| a |\n| --- |\n| ![p](100x2000) |\n",
		"list":          "- " + strings.Repeat("words ", 60),
		"code":          "```\na\nb\nc\nd\ne\nf\n```",
		"quote":         "> " + strings.Repeat("words ", 60),
		"a lead":        "**Steps**\n\n1. one\n2. two\n",
	} {
		for _, heads := range []string{"# One\n\n", "# One\n\n## Two\n\n"} {
			for fill := range 14 {
				for i, p := range paperPages(t, strings.Repeat("filler\n\n", fill)+heads+next, 300, 220) {
					if lvl, _ := p[len(p)-1].Attr("headerLevel").(int); lvl > 0 {
						t.Errorf("%s after %d lines: a heading ends sheet %d", name, fill, i+1)
					}
				}
			}
		}
	}
}

// TestPrintShrinksWhatIsTallerThanASheet finds the picture on the sheets,
// wherever it stood, within one sheet and in its own proportions.
func TestPrintShrinksWhatIsTallerThanASheet(t *testing.T) {
	const w, h = 300, 200
	for name, src := range map[string]string{
		"alone":            "![p](100x2000)",
		"under a heading":  "# Title\n\n![p](100x2000)",
		"in a list":        "- text\n\n  ![p](100x2000)",
		"in a nested list": "- a\n  - b\n\n    ![p](100x2000)",
		"in a quote":       "> ![p](100x2000)",
		"in a cell":        "| a | b |\n| --- | --- |\n| ![p](100x2000) | text |\n| c | d |\n",
		"in a header cell": "| ![p](100x2000) | b |\n| --- | --- |\n| c | d |\n",
		"three in a line":  "![p](100x150) ![p](100x150) ![p](100x150)",
		"too wide as well": "![p](3000x9000)",
	} {
		var all []Node
		for _, p := range paperPages(t, src, w, h) {
			all = append(all, p...)
		}
		pictures := 0
		var find func(Node)
		find = func(n Node) {
			switch v := n.(type) {
			case *scaledNode:
				find(v.node)
			case *printTable:
				for _, r := range v.allRows() {
					for _, cell := range r.cells {
						for _, l := range cell {
							find(l)
						}
					}
				}
			case *EmbedNode:
				pictures++
				if sz := v.Renderer.Measure(); sz.H > h || sz.W > w || sz.H < h/4 {
					t.Errorf("%s: the picture is %v on sheets of %d by %d", name, sz, w, h)
				}
			default:
				for _, ch := range n.Children() {
					find(ch)
				}
			}
		}
		for _, n := range all {
			find(n)
		}
		if want := strings.Count(src, "!["); pictures != want {
			t.Errorf("%s: pictures = %d, want %d", name, pictures, want)
		}
	}
}

// slabFence is a fence whose widget is a red block, 100 by 900.
type slabFence struct{ widget *slabWidget }

func (f slabFence) Kind() string                       { return "slab" }
func (f slabFence) Body() string                       { return "" }
func (f slabFence) Paint(canvas.Surface, render.Point) {}
func (f slabFence) Widget() core.Widget                { return f.widget }
func (f slabFence) Measure() render.Size               { return render.Size{W: 100, H: 900} }

type slabWidget struct{ *core.BaseWidget }

func (s *slabWidget) Draw(c canvas.Surface) {
	b := s.Bounds()
	c.FillRect(image.Rect(b.X, b.Y, b.Right(), b.Bottom()), color.RGBA{R: 255, A: 255})
}

// TestPrintDrawsATallDiagramInAListSmaller prints a diagram, taller than a
// sheet, inside a list, and looks for it on the paper. The same diagram on
// screen must not move or change its width.
func TestPrintDrawsATallDiagramInAListSmaller(t *testing.T) {
	RegisterFenceEmbed("slab", func(string, string, FenceEmbedHost) FenceEmbed {
		return slabFence{&slabWidget{core.NewBaseWidget("slab")}}
	})
	t.Cleanup(func() { RegisterFenceEmbed("slab", nil) })
	const w, h = 300, 200
	fl := printFlavor()
	doc := fl.Parse("- ```slab\n  ```\n")
	var shown *fenceEmbedRenderer
	walkNodes(doc, func(n Node) bool {
		if fer := fenceEmbedOf(n); fer != nil {
			shown = fer
		}
		return true
	})
	onScreen := render.Rect{X: 7, Y: 8, W: 90, H: 80}
	shown.Widget().Layout(onScreen)

	pages := print.Paginate(PrintBlocks(doc, fl, PrintOptions{}), nil, w, h)
	if len(pages) != 1 {
		t.Fatalf("sheets = %d, want 1", len(pages))
	}
	print.LayoutPage(pages[0], 0, 0)
	s := canvas.NewCPUSurface(w, h)
	print.DrawPage(s, pages[0])
	red := 0
	for y := range h {
		if c := s.Image().RGBAAt(themedListIndent()+3, y); c.R > 200 && c.A > 200 {
			red++
		}
	}
	if red < h*9/10 {
		t.Errorf("the diagram covers %d of the sheet's %d rows", red, h)
	}
	if shown.maxW != 0 || shown.Widget().Bounds() != onScreen {
		t.Errorf("the diagram on screen is now at %v and %d wide", shown.Widget().Bounds(), shown.maxW)
	}
}

// TestPrintOfNothing prints documents with nothing to show.
func TestPrintOfNothing(t *testing.T) {
	fl := printFlavor()
	for _, src := range []string{"", "\n\n", "\\\n", "&nbsp;\n\n\u200b\n", "#\n"} {
		doc := fl.Parse(src)
		if got := PrintBlocks(doc, fl, PrintOptions{Name: "p", OutlineLevel: 1}); len(got) != 0 {
			t.Errorf("%q prints %d blocks, want none", src, len(got))
		}
		if got := PrintOutline(doc, "p"); len(got) != 0 {
			t.Errorf("%q has outline %v, want none", src, got)
		}
	}
}

// TestPrintNamesEveryHeading checks that each heading a link can reach, one in
// a quote too, is a place, and that titles read as they print.
func TestPrintNamesEveryHeading(t *testing.T) {
	fl := printFlavor()
	doc := fl.Parse("# A \\*b\\* &amp; c\n\n> ## Quoted\n\n- text\n\n  ## In a list\n\n## Same\n\n## Same\n")
	var places []string
	for _, b := range PrintBlocks(doc, fl, PrintOptions{Name: "p", OutlineLevel: 1}) {
		places = append(places, b.(print.Anchored).PrintAnchors()...)
	}
	for _, want := range []string{"p", "p#quoted", "p#in-a-list", "p#same", "p#same-1"} {
		if !slices.Contains(places, want) {
			t.Errorf("no block is the place %q; places are %q", want, places)
		}
	}
	outline := PrintOutline(doc, "p")
	if len(outline) != 3 || outline[0].Title != "A *b* & c" {
		t.Fatalf("outline = %+v, want the three top-level headings, the first titled as it prints", outline)
	}
	for _, e := range outline {
		if !slices.Contains(places, e.Place) {
			t.Errorf("the outline goes to %q, which no block declares", e.Place)
		}
	}
}

// TestPrintAtAnotherWidthStartsFromTheSource measures a block at two widths:
// making it ready twice would read one escape as two.
func TestPrintAtAnotherWidthStartsFromTheSource(t *testing.T) {
	fl := printFlavor()
	b := PrintBlocks(fl.Parse("a &amp;lt; \\\\* b\n\n"), fl, PrintOptions{})[0].(*printBlock)
	b.Measure(render.Constraints{MaxW: 300})
	first := blockSourceText(b.node)
	b.Measure(render.Constraints{MaxW: 200})
	if got := blockSourceText(b.node); got != first || !strings.Contains(got, "&lt;") {
		t.Errorf("text = %q at the second width, %q at the first", got, first)
	}
}

// TestHostPictureWinsOverAThemeIcon: an application that has its own icons
// behind the same addresses keeps them.
func TestHostPictureWinsOverAThemeIcon(t *testing.T) {
	own := image.NewRGBA(image.Rect(0, 0, 33, 21))
	r := &imageEmbedRenderer{url: "icon:edit", loader: func(string) image.Image { return own }}
	if got := r.Measure(); got != (render.Size{W: 33, H: 21}) {
		t.Errorf("size = %v, want the host's picture", got)
	}
	r = &imageEmbedRenderer{url: "icon:edit", loader: func(string) image.Image { return nil }}
	if got := r.Measure(); got != (render.Size{W: iconEdge(), H: iconEdge()}) {
		t.Errorf("size = %v, want the theme's glyph", got)
	}
}

// TestPrintItemTextComesWithItsNestedList cuts a list where an item's own text
// would end a sheet and its nested list start the next: the item moves, or at
// least the first nested item stays with its text.
func TestPrintItemTextComesWithItsNestedList(t *testing.T) {
	for _, h := range []int{110, 130, 150, 170, 190, 210} {
		src := "- first\n- second\n- the intro of an item\n  - ![p](40x90)\n  - nested two\n- last\n"
		pages := paperPages(t, src, 400, h)
		for i, p := range pages {
			got := words(p...)
			if strings.Contains(got, "intro of an item") && !hasImage(p) {
				t.Errorf("sheet height %d, sheet %d: the item's text is apart from its first nested item: %q", h, i+1, got)
			}
		}
	}
}

// hasImage reports whether any of nodes holds a picture.
func hasImage(nodes []Node) bool {
	found := false
	for _, n := range nodes {
		walkNodes(n, func(in Node) bool {
			if _, ok := in.(*EmbedNode); ok {
				found = true
			}
			return !in.IsLeaf()
		})
	}
	return found
}
