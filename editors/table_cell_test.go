package editors

import (
	"image"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// cellAt is the cell of a table as the person sees it.
func (p *person) cellAt(row, col int) *tableCell {
	p.t.Helper()
	r := p.tableAt(0)
	at := p.middle(r.table.CellRect(row, col))
	for _, w := range r.table.Children() {
		if c, ok := w.(*tableCell); ok && c.col == col && c.Bounds().Y <= at.Y && at.Y < c.Bounds().Bottom() {
			return c
		}
	}
	p.t.Fatalf("no cell at row %d, column %d", row, col)
	return nil
}

// linkIn is the middle of the n-th link drawn in a cell.
func (p *person) linkIn(c *tableCell, n int) render.Point {
	p.t.Helper()
	if n >= len(c.links) {
		p.t.Fatalf("the cell %q draws %d links", c.src, len(c.links))
	}
	r := c.links[n].rect
	return p.middle(render.Rect{X: c.Bounds().X + r.X, Y: c.Bounds().Y + r.Y, W: r.W, H: r.H})
}

const mooringTable = `| Berth | Rule |
| --- | --- |
| **North** | Ask the [office](office.md) *first* |
| ` + "`south`" + ` | [One](one.md) or [two](two.md) |
| Plain | words |`

// TestTableCellDrawsItsMarks — **invariant:** a cell on screen draws the inline
// content of its source, and a plain cell stays a Label.
func TestTableCellDrawsItsMarks(t *testing.T) {
	for src, want := range map[string]string{
		"**bold** word":            "bold/b| word",
		"*it* ~~gone~~":            "it/i| |gone/s",
		"`a*b`":                    "a*b/c",
		"[**x** y](p.md)":          "x/bl| y/l",
		"https://a.example.com":    "https://a.example.com/l",
		"one<br>**two**":           "one\ntwo/b",
		"R&amp;D":                  "R|&|D",
		"![Crew](icon:groups) two": "￼| two",
		"plain":                    "",
		`2 \* 3`:                   "",
		"one<br>two":               "",
		"12:30 <u>x</u>":           "",
		"":                         "",
	} {
		r := newTableEmbedRenderer()
		r.flavor = MarkdownFlavor{}
		var got []string
		for _, l := range r.cellLines(src) {
			var runs []string
			for _, leaf := range l.Children() {
				a, marks := textAttrFromNode(leaf), ""
				for mark, on := range map[string]bool{"b": a.Bold, "i": a.Italic, "s": a.Strikethrough, "c": isCodeRun(leaf)} {
					if on {
						marks += mark
					}
				}
				if linkOf(leaf) != "" {
					marks += "l"
				}
				if marks != "" {
					marks = "/" + marks
				}
				runs = append(runs, leaf.Text()+marks)
			}
			got = append(got, strings.Join(runs, "|"))
		}
		if g := strings.Join(got, "\n"); g != want {
			t.Errorf("%q draws %q, want %q", src, g, want)
		}
	}
}

// TestTableCellLinksOpen — **invariant:** a link in a cell opens as one in the
// text does: a reader's click or Enter, a writer's Primary+click or
// Primary+Enter, and a writer's click only moves the cursor.
func TestTableCellLinksOpen(t *testing.T) {
	p, opened := cardReader(t, mooringTable, 600, core.AccessRead)
	expect := func(what string, want ...string) {
		t.Helper()
		if got := strings.Join(*opened, " "); got != strings.Join(want, " ") {
			t.Errorf("%s opened %q, want %q", what, got, want)
		}
		*opened = nil
	}
	p.click(p.linkIn(p.cellAt(1, 1), 1), 1)
	expect("a reader's click", "two.md")
	p.click(p.middle(p.cellAt(2, 1).Bounds()), 1)
	expect("a click on words")

	p.tableAt(0).table.SetCellCursor(0, 1)
	p.press(1, core.KeyEnter)
	expect("a reader's Enter", "office.md")
	p.press(1, core.KeyArrowDown)
	p.press(1, core.KeyEnter)
	expect("Enter on a cell with two links")
	m := p.tableAt(0).linkMenu
	if m == nil || !m.IsOpen() || len(m.Items) != 2 || m.Items[0].Label != "One" || m.Items[1].Label != "two" {
		t.Fatalf("Enter on a cell with two links shows %+v, want a menu of both", m)
	}
	m.Items[1].OnClick()
	expect("the menu", "two.md")

	p, opened = cardReader(t, mooringTable, 600, core.AccessWrite)
	at := p.linkIn(p.cellAt(0, 1), 0)
	p.click(at, 1)
	expect("a writer's click")
	if row, col := p.tableAt(0).table.CellCursor(); row != 0 || col != 1 {
		t.Errorf("a writer's click put the cursor at %d, %d", row, col)
	}
	p.in.SetKey(core.KeyControl, true)
	p.frame()
	p.press(1, core.KeyEnter)
	expect("a writer's Primary+Enter", "office.md")
	p.click(at, 1)
	expect("a writer's Primary+click", "office.md")
}

// TestTableCellEditsItsSource — **invariant:** a drawn cell is edited as its
// source, as before: an edit left as it was changes nothing, and what is typed
// is drawn when it is done.
func TestTableCellEditsItsSource(t *testing.T) {
	p := readMarkdown(t, mooringTable, 600, 400)
	at := p.middle(p.cellAt(0, 0).Bounds())
	p.click(at, 2)
	c := p.cellAt(0, 0)
	if !c.IsEditing() || c.EditValue() != "**North**" {
		t.Fatalf("a double click edits %q (%v), want the source", c.EditValue(), c.IsEditing())
	}
	p.press(1, core.KeyEnter)
	p.source(mooringTable)

	p.click(at, 2)
	p.write("*East* side")
	p.press(1, core.KeyEscape)
	p.source(mooringTable)

	p.click(at, 2)
	p.write("*East* side")
	p.press(1, core.KeyEnter)
	p.source(strings.Replace(mooringTable, "**North**", "*East* side", 1))
	if l := p.cellAt(0, 0).lines(); len(l) != 1 || !textAttrFromNode(l[0].Children()[0]).Italic {
		t.Error("the cell does not draw what was typed")
	}
	p.click(at, 2)
	p.write("plain")
	p.press(1, core.KeyEnter)
	if c := p.cellAt(0, 0); c.drawn || !c.Selectable {
		t.Error("a cell that lost its marks is not a selectable Label again")
	}
	p.click(at, 2)
	p.write("*East* side")
	p.press(1, core.KeyEnter)

	p.press(1, core.KeyArrowRight)
	p.press(1, core.KeyBackspace)
	p.source(strings.NewReplacer("**North**", "*East* side", "Ask the [office](office.md) *first*", "").Replace(mooringTable))
	if got := p.cellAt(0, 1).Text; got != "" {
		t.Errorf("the emptied cell shows %q", got)
	}
}

// TestTableRowFitsWhatItShows — **invariant:** a row is as high as its cells
// need, drawn or edited, and what follows the table moves with it.
func TestTableRowFitsWhatItShows(t *testing.T) {
	long := "[here](https://harbour.example.com/" + strings.Repeat("quay/", 60) + ")"
	p := readMarkdown(t, "| A | B |\n| --- | --- |\n| "+long+" | b |\n\nAfter.\n", 500, 600)
	r := p.tableAt(0)
	flat, below := r.table.CellRect(0, 0).H, p.place("￼\nAfter").Y
	p.click(p.middle(p.cellAt(0, 0).Bounds()), 2)
	p.frame()
	if h := r.table.CellRect(0, 0).H; h < flat+3*render.BasicTextHeight {
		t.Errorf("the row is %d high while its long source is edited, %d before", h, flat)
	}
	if y := p.place("￼\nAfter").Y; y <= below {
		t.Errorf("the text after the table stays at %d", y)
	}
	p.press(1, core.KeyEscape)
	p.frame()
	if h := r.table.CellRect(0, 0).H; h != flat {
		t.Errorf("the row is %d high after the edit, want %d", h, flat)
	}
}

// TestTableCellPictureFits — **invariant:** a picture in a cell is no wider
// than its column and inside its row, in every window.
func TestTableCellPictureFits(t *testing.T) {
	widths := []int{900, 500, 300}
	if testing.Short() {
		widths = tableCellPictureShortWidths
	}
	src := "| Plan | Words |\n| --- | --- |\n| ![Plan](big.png) | " + strings.Repeat("some words ", 20) + " |\n| ![](small.png) | x |\n"
	for _, w := range widths {
		e := NewEditorFromSource("e", src, MarkdownFlavor{OnLoadImage: func(url string) image.Image {
			if url == "big.png" {
				return image.NewRGBA(image.Rect(0, 0, 1000, 500))
			}
			return image.NewRGBA(image.Rect(0, 0, 40, 20))
		}})
		p := newPerson(t, e, w, 600)
		r := p.tableAt(0)
		for row, natural := range []int{1000, 40} {
			c, cell := p.cellAt(row, 0), r.table.CellRect(row, 0)
			c.rows() // fits the picture to the cell, as drawing it does
			img := c.lines()[0].Children()[0].(*EmbedNode).Renderer.Measure()
			if img.W > c.Bounds().W || img.H > c.Bounds().H || c.Bounds().Right() > cell.Right() || c.Bounds().Bottom() > cell.Bottom() {
				t.Errorf("window %d, row %d: the picture is %v in a cell at %v of %v", w, row, img, c.Bounds(), cell)
			}
			if img.W > natural || img.W < min(natural, 40) || img.H != max(1, img.W/2) {
				t.Errorf("window %d, row %d: the picture is %v", w, row, img)
			}
		}
	}
}

// TestTabLeavesATable — **invariant:** a reader's Tab goes on past a table.
func TestTabLeavesATable(t *testing.T) {
	p, opened := cardReader(t, mooringTable+"\n\n![Tides](https://tides.example.com/today)\n", 600, core.AccessRead)
	p.press(2, core.KeyTab)
	p.press(1, core.KeyEnter)
	if got := strings.Join(*opened, " "); got != "https://tides.example.com/today" {
		t.Errorf("Tab, Tab and Enter opened %q, want the card after the table", got)
	}
}

// TestTableCellSelects — **invariant:** a reader selects and copies a part of a
// drawn cell with the pointer, as in a plain one.
func TestTableCellSelects(t *testing.T) {
	src := "| Rule |\n| --- |\n| Ask the **office** first, " + strings.Repeat("then moor ", 20) + "<br>*Last* line |\n"
	p, _ := cardReader(t, src, 400, core.AccessRead)
	c := p.cellAt(0, 0)
	at := func(text string) render.Point {
		i := strings.Index(string(cellRunes(c.lines())), text)
		for _, row := range c.rows() {
			if k := i - row.first; k >= 0 && k < len(row.xs)-1 {
				return render.Point{X: c.Bounds().X + row.xs[k] + 1, Y: c.Bounds().Y + row.y + row.h/2}
			}
		}
		t.Fatalf("no %q in the cell", text)
		return render.Point{}
	}
	p.drag(at("the off"), at("ice first"))
	p.press(1, core.KeyControl, core.KeyC)
	p.copied("the off")
	p.drag(at("st line"), at("ne"))
	p.press(1, core.KeyControl, core.KeyC)
	p.copied("st li")
	p.press(1, core.KeyControl, core.KeyA)
	p.press(1, core.KeyControl, core.KeyC)
	p.copied("Ask the office first, " + strings.Repeat("then moor ", 19) + "then moor\nLast line")
}

// TestCaretAtAFullLine — **invariant:** where a line is just full, the caret
// is on the line of the text typed last.
func TestCaretAtAFullLine(t *testing.T) {
	step := 1
	if testing.Short() {
		step = caretFullLineStepShort
	}
	check := func(w int) {
		p := readMarkdown(t, "Moor", w, 200)
		p.press(1, core.KeyEnd)
		last := p.e.pointForPosition(p.e.Selection.Focus)
		for _, r := range " the ship at" + " the quay " {
			p.write(string(r))
			at := p.e.pointForPosition(p.e.Selection.Focus)
			if r != ' ' && at.X <= p.e.themedStyle().Padding.Left {
				t.Fatalf("window %d: the caret is at %v after %q, %v before", w, at, r, last)
			}
			if at.Y < last.Y {
				t.Fatalf("window %d: the caret went up from %v to %v", w, last, at)
			}
			last = at
		}
	}
	for w := 200; w < 239; w += step {
		check(w)
	}
	check(239)
}

// TestBlankCellIsACell — **invariant:** a cell with nothing to see in it is
// one line high and is clicked, edited and left as any other.
func TestBlankCellIsACell(t *testing.T) {
	const page = "| A | B |\n| --- | --- |\n| %s | b |\n| a | b |\n\nAfter"
	for _, cell := range []string{"<br>", "<br/>", "<br><br>", "&nbsp;", "&#32;", "` `", "<br>&nbsp;<br>", "**&nbsp;**"} {
		src := strings.Replace(page, "%s", cell, 1)
		widths := []int{500, 60, 1}
		if testing.Short() {
			widths = blankCellShortWidths
		}
		for _, w := range widths {
			p := readMarkdown(t, src, w, 300)
			if r := p.tableAt(0).table; r.CellRect(0, 0).H != r.CellRect(1, 0).H {
				t.Errorf("window %d: the row with %q is %d high, the one below %d", w, cell, r.CellRect(0, 0).H, r.CellRect(1, 0).H)
			}
		}
		p := readMarkdown(t, src, 500, 300)
		at := p.middle(p.tableAt(0).table.CellRect(0, 0))
		p.click(at, 2)
		if c := p.cellAt(0, 0); !c.IsEditing() {
			t.Fatalf("a double click does not edit the cell %q", cell)
		}
		p.press(1, core.KeyEnter)
		p.source(src)
		p.click(at, 2)
		p.write("moored")
		p.press(1, core.KeyEnter)
		p.source(strings.Replace(page, "%s", "moored", 1))
		p.click(at, 2)
		p.write(strings.ReplaceAll(cell, "<br>", "\n"))
		p.press(1, core.KeyEnter)
		p.frame()
	}
}

// TestCaretAfterATab — **invariant:** the caret after a tab at the end of a
// full line is not before the tab.
func TestCaretAfterATab(t *testing.T) {
	step := 1
	if testing.Short() {
		step = caretTabStepShort
	}
	check := func(w int) {
		p := readMarkdown(t, "Moor the ship", w, 200)
		p.press(1, primary, core.KeyEnd)
		before := p.e.pointForPosition(p.e.Selection.Focus)
		p.e.InsertText(p.e.Selection.Focus, "\t")
		p.press(1, primary, core.KeyEnd)
		if after := p.e.pointForPosition(p.e.Selection.Focus); after.Y < before.Y || after.Y == before.Y && after.X < before.X {
			t.Fatalf("window %d: the caret is at %v before the tab and at %v after it", w, before, after)
		}
	}
	for w := 60; w < 259; w += step {
		check(w)
	}
	check(259)
}
