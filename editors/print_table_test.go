package editors

import (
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
