package editors

import (
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/render"
	"slices"
	"strings"
	"testing"
)

func TestPrintTableRepeatsItsHeaderAndKeepsItsColumns(t *testing.T) {
	src := "| Name | Remarks |\n| --- | --- |\n"
	for range 12 {
		src += "| one | " + strings.Repeat("words to fill a cell ", 6) + "|\n"
	}
	src += "| tall | " + strings.Repeat("a line of the tall cell<br>", 60) + "end |\n"
	pages := paperPages(t, src, 400, 300)
	if len(pages) < 4 {
		t.Fatalf("sheets = %d, want several", len(pages))
	}
	first := pages[0][0].(*printTable)
	lines := 0
	for i, p := range pages {
		pt := p[0].(*printTable)
		if pt.head == nil {
			t.Errorf("sheet %d has no header", i+1)
		}
		if len(pt.widths) != 2 || pt.widths[0] != first.widths[0] || pt.widths[1] != first.widths[1] {
			t.Errorf("sheet %d's columns are %v, want %v", i+1, pt.widths, first.widths)
		}
		lines += strings.Count(words(pt), "a line of the tall cell")
	}
	if lines != 60 {
		t.Errorf("the tall cell shows %d of its 60 lines", lines)
	}
}

func TestPrintTableCellKeepsMarksLinksAndBreaks(t *testing.T) {
	pages := paperPages(t, "| A |\n| --- |\n| **b**<br>[l](https://example.test) ![i](icon:edit) |\n", 400, 400)
	cell := pages[0][0].(*printTable).rows[0].cells[0]
	if len(cell) != 2 {
		t.Fatalf("cell lines = %d, want 2", len(cell))
	}
	if bold, _ := cell[0].Children()[0].Attr("bold").(bool); !bold {
		t.Error("the bold run lost its mark")
	}
	if url, _ := cell[1].Children()[0].Attr("linkURL").(string); url != "https://example.test" {
		t.Errorf("link = %q", url)
	}
	if _, ok := cell[1].Children()[len(cell[1].Children())-1].(*EmbedNode); !ok {
		t.Error("the icon is not an image")
	}
}

// TestPrintTallRowSplits cuts a row taller than a sheet, beside a short cell
// and beside a picture: every line shows once, under the header each time.
func TestPrintTallRowSplits(t *testing.T) {
	for _, side := range []string{"side", "![p](40x60)", "![p](40x900)"} {
		src := "| A | B |\n| --- | --- |\n| " + side + " | " + strings.Repeat("a tall line<br>", 50) + "end |\n| next | row |\n"
		var all []Node
		pages := paperPages(t, src, 400, 260)
		if len(pages) < 4 {
			t.Errorf("beside %s: sheets = %d, want the row cut over several", side, len(pages))
		}
		for i, p := range pages {
			all = append(all, p...)
			if p[0].(*printTable).head == nil {
				t.Errorf("beside %s: sheet %d has no header", side, i+1)
			}
		}
		if got := words(all...); strings.Count(got, "a tall line") != 50 || !strings.HasSuffix(got, "end next row") {
			t.Errorf("beside %s: the rows read %q", side, got)
		}
	}
}

// TestPrintTableOfOddShapes prints tables an author can write and few expect.
func TestPrintTableOfOddShapes(t *testing.T) {
	const w = 400
	row := func(cell string, n int) string { return "|" + strings.Repeat(" "+cell+" |", n) + "\n" }
	long := strings.TrimSpace(strings.Repeat("words ", 400))
	for name, c := range map[string]struct {
		src, want string
	}{
		"nothing at all":      {row("", 2) + row("---", 2), ""},
		"a header alone":      {row("a", 2) + row("---", 2), ""},
		"empty cells":         {row("a", 2) + row("---", 2) + row("", 2), ""},
		"sixty columns":       {row("h", 60) + row("---", 60) + row("word", 60), strings.TrimSpace(strings.Repeat("word ", 60))},
		"words wider than it": {row("a", 3) + row("---", 3) + row(strings.Repeat("W", 300), 3), strings.TrimSpace(strings.Repeat(strings.Repeat("W", 300)+" ", 3))},
		"a header of a page":  {"| " + long + " | b |\n" + row("---", 2) + "| c | d |\n", long + " b c d"},
	} {
		var all []Node
		for _, p := range paperPages(t, c.src, w, 200) {
			all = append(all, p...)
			widths, sum := p[0].(*printTable).widths, 0
			for _, v := range widths {
				sum += v
				if v < 1 {
					t.Errorf("%s: a column has no width: %v", name, widths)
					break
				}
			}
			if sum != w {
				t.Errorf("%s: the columns are %d wide together, want %d", name, sum, w)
			}
		}
		// A cut cell gives up its text in parts, so only the letters compare.
		letters := func(s string) string {
			b := []byte(strings.ReplaceAll(s, " ", ""))
			slices.Sort(b)
			return string(b)
		}
		if got := words(all...); letters(got) != letters(c.want) {
			t.Errorf("%s: cells read %.120q, want %.120q", name, got, c.want)
		}
	}
}

// TestPrintShareWidth checks the sum and the floor over many tables.
func TestPrintShareWidth(t *testing.T) {
	for seed := range 2000 {
		n, w := seed%7+1, 200+seed%300
		ask, word := make([]int, n), make([]int, n)
		for c := range n {
			word[c] = 1 + (seed*(c+3)*31)%(w/n)
			ask[c] = word[c] + (seed*(c+5)*17)%500
		}
		sum := 0
		for c, got := range shareWidth(w, ask, word) {
			sum += got
			if got < word[c] {
				t.Fatalf("w %d, ask %v, word %v: column %d gets %d", w, ask, word, c, got)
			}
		}
		if sum != w {
			t.Fatalf("w %d, ask %v, word %v: the columns add up to %d", w, ask, word, sum)
		}
	}
}

// pictureWidth is the widest picture in column c of the table's rows, as drawn.
func pictureWidth(pt *printTable, c int) int {
	w := 0
	pt.eachCell(c, func(cell printCell) {
		for _, l := range cell {
			for _, leaf := range l.Children() {
				if eb, ok := leaf.(*EmbedNode); ok {
					w = max(w, eb.Renderer.Measure().W)
				}
			}
		}
	})
	return w
}

// TestPrintTableImageColumn gives a column that holds only pictures the width
// of its widest picture, or of its heading's longest word when that is wider,
// and no more, whatever the other columns ask, and keeps it on every sheet.
func TestPrintTableImageColumn(t *testing.T) {
	text := strings.Repeat("a good deal of words to share a table with ", 3)
	for name, head := range map[string]string{"short heading": "S", "long heading": "Illustration"} {
		src := "| " + head + " | Meaning | Notes |\n| --- | --- | --- |\n"
		for i, pic := range []string{"30x20", "52x40", "20x20", "40x30", "30x30", "52x10"} {
			src += "| ![p](" + pic + ") | " + text + " | " + text[:20+i] + " |\n"
		}
		const w = 500
		if name == "short heading" { // a table with room to spare: the picture column keeps its size
			short := "| S | Meaning |\n| --- | --- |\n| ![p](30x20) | a few words |\n| ![p](40x30) | more |\n"
			pt := paperPages(t, short, w, 400)[0][0].(*printTable)
			if want := pictureWidth(pt, 0) + 2*pt.padX() + 1; pt.widths[0] != want {
				t.Errorf("spare room: the picture column is %d wide, want %d", pt.widths[0], want)
			}
		}
		pages := paperPages(t, src, w, 200)
		if len(pages) < 2 {
			t.Fatalf("%s: sheets = %d, want the table over several", name, len(pages))
		}
		first := pages[0][0].(*printTable)
		want := pictureWidth(first, 0)
		if head != "S" {
			ctx := &RenderCtx{MaxW: 1 << 30, Flavor: printFlavor(), Print: true}
			word := 0
			for _, l := range first.head.cells[0] {
				runes, widths := l.(*ParagraphNode).paragraphRuneWidths(ctx)
				for i := range runes {
					word += widths[i]
				}
			}
			want = max(want, word)
		}
		want += 2*first.padX() + 1
		for i, p := range pages {
			got := p[0].(*printTable).widths
			if got[0] != want {
				t.Errorf("%s: sheet %d: the picture column is %d wide, want %d (columns %v)", name, i+1, got[0], want, got)
			}
		}
	}
}

// TestPrintTableSpaces prints runs of spaces in a cell as one, as markdown
// reads them, and starts no wrapped line with a space.
func TestPrintTableSpaces(t *testing.T) {
	src := "| A  |  B |\n| --- | --- |\n" +
		"| one    two   three     four five  six   seven eight nine ten eleven twelve | **bold**  and   *more*   `code`   text |\n"
	pages := paperPages(t, src, 300, 400)
	pt := pages[0][0].(*printTable)
	for r, row := range append([]*printRow{pt.head}, pt.rows...) {
		for c, cell := range row.cells {
			for _, l := range cell {
				text := blockSourceText(l)
				if strings.Contains(text, "  ") || strings.HasPrefix(text, " ") || strings.HasSuffix(text, " ") {
					t.Errorf("row %d cell %d prints %q", r, c, text)
				}
				ctx := withMaxW(&RenderCtx{Flavor: printFlavor(), Print: true}, pt.widths[c]-2*pt.padX())
				for i, line := range l.(*ParagraphNode).wrappedLines(ctx) {
					if got := string([]rune(text)[line.RuneStart:line.RuneEnd]); strings.HasPrefix(got, " ") {
						t.Errorf("row %d cell %d line %d starts with a space: %q", r, c, i, got)
					}
				}
			}
		}
	}
	if got := words(pt); got != "one two three four five six seven eight nine ten eleven twelve bold and more code text" {
		t.Errorf("the table reads %q", got)
	}
}

// TestPrintTableSparseColumn keeps a column whose few cells hold a sentence
// from being squeezed to a few words a line by the long text beside it, and
// still lets a column of short labels shrink to what it needs.
func TestPrintTableSparseColumn(t *testing.T) {
	const w = 1000
	long := strings.Repeat("a good deal of running text in the wide column ", 8)
	src := "| Rule | Description |\n| --- | --- |\n"
	for i := range 6 {
		src += "| " + long + " | " + [...]string{"", "Devices are classified as class C if they are intended to be used:", "", "", "", ""}[i] + " |\n"
	}
	pt := paperPages(t, src, w, 2000)[0][0].(*printTable)
	// At go-text/typesetting v0.3.0 the sparse column keeps its floor (12 ems).
	// At v0.3.5 the long text beside it sets about 4% wider, holding the floor
	// would make the table more than printColumnMinCost taller, and the column
	// gives way by the rule that constant states: the widths are exactly these
	// (internal/typesetting).
	if exact := typesetting.Pick(map[string][]int{"v0.3.0": nil, "v0.3.5": {849, 151}}); exact != nil {
		if !slices.Equal(pt.widths, exact) {
			t.Errorf("the columns are %v of %d, want exactly %v", pt.widths, w, exact)
		}
	} else if got, want := pt.widths[1], int(render.BaseEm()*editorDocScale()*printCellScale*printColumnMinEms); got < want {
		t.Errorf("the sparse column is %d of %d wide, want %d at least (columns %v)", got, w, want, pt.widths)
	}

	labels := "| Id | Remarks |\n| --- | --- |\n"
	for range 6 {
		labels += "| a1 | " + long + " |\n"
	}
	pt = paperPages(t, labels, w, 2000)[0][0].(*printTable)
	if pt.widths[0] > w/5 {
		t.Errorf("a column of short labels is %d wide of %d (columns %v)", pt.widths[0], w, pt.widths)
	}
}

// TestPrintTableMinimumDoesNotSqueezeTheTexts: the least width of a column of short
// names gives way when keeping it would make the long texts beside it taller.
func TestPrintTableMinimumDoesNotSqueezeTheTexts(t *testing.T) {
	text := strings.Repeat("indicates the need for the user to consult it ", 8)
	src := "| Title | Description | Standard |\n| --- | --- | --- |\n"
	for range 6 {
		src += "| Authorized representative in the community | " + text + " | " + text + " |\n"
	}
	pt := paperPages(t, src, 620, 6000)[0][0].(*printTable)
	if pt.widths[0]*2 > pt.widths[1] {
		t.Errorf("columns %v: the short names take the room of the texts", pt.widths)
	}
}
