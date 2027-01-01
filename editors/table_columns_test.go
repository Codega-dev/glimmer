package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// tableAt is the n-th table of the page.
func (p *person) tableAt(n int) *tableEmbedRenderer {
	p.t.Helper()
	for _, b := range p.e.Doc.Children() {
		if r := tableEmbedOf(b); r != nil {
			if n == 0 {
				return r
			}
			n--
		}
	}
	p.t.Fatal("no such table")
	return nil
}

func (p *person) middle(r render.Rect) render.Point {
	return render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

const berthTable = `| Version | Effective date | Change Control | Description of the change |
| --- | --- | --- | --- |
| 1 | 2021-02-26 | CC-104 | First issue of the harbour rules, with the tide table and the list of berths |
| 2 | 2023-11-02 | CC-221 | Added the inspection of moorings; the responsibilities of the harbourmaster are now in their own section |
`

// shown is the text of a table as it is painted: the title lines, then the
// cells.
func shown(r *tableEmbedRenderer) (titles []core.TextRun, cells []string) {
	titles = r.table.PaintedText()
	for _, node := range r.table.VisibleNodes() {
		for c := range r.table.Columns() {
			if lbl, ok := r.table.CellFor(node, c).(*tableCell); ok {
				cells = append(cells, lbl.Text)
			}
		}
	}
	return titles, cells
}

func TestTableShowsDatesAsWritten(t *testing.T) {
	for _, read := range []bool{false, true} {
		p := readMarkdown(t, "| Day | Tide |\n| --- | --- |\n| 2021-02-26 | 2021-02-26T11:18:03Z |\n", 600, 300)
		if read {
			p.e.SetAccess(core.AccessRead)
			p.frame()
		}
		if _, cells := shown(p.tableAt(0)); strings.Join(cells, " ") != "2021-02-26 2021-02-26T11:18:03Z" {
			t.Errorf("reading %v: the cells show %q", read, cells)
		}
	}
}

func TestTableBreaksNoWord(t *testing.T) {
	t.Cleanup(func() { render.SetUIScale(1) })
	tables := map[string]string{
		"changes": berthTable,
		"terms":   "| Term | Meaning |\n| --- | --- |\n| Berth | A place for a ship |\n| Hydrographic-survey | " + strings.Repeat("a measurement of the depth of the water ", 6) + " |\n",
		"wide":    "| Harbourmaster | Responsibility | Qualification | Certification | Correspondence |\n| --- | --- | --- | --- | --- |\n| a | b | c | d | " + strings.Repeat("words ", 40) + " |\n",
	}
	for name, src := range tables {
		for _, scale := range []float64{1, 2} {
			for _, read := range []bool{false, true} {
				widths := []int{1100, 700, 560, 420, 320}
				if testing.Short() {
					widths = tableBreaksShortWidths
				}
				for _, w := range widths {
					render.SetUIScale(scale)
					p := readMarkdown(t, src, int(float64(w)*scale), 700)
					if read {
						p.e.SetAccess(core.AccessRead)
						p.frame()
					}
					r := p.tableAt(0)
					widths, pad := r.table.ColumnWidths(), 2*r.table.CellPadPx()
					for _, node := range r.table.VisibleNodes() {
						for c, cw := range widths {
							for _, word := range strings.Fields(cellTextAt(node, c)) {
								if ww := render.MeasureUITextWidth(word); ww > cw-pad {
									t.Errorf("%s at %d ×%v: %q is %d wide in a column of %d", name, w, scale, word, ww, cw-pad)
								}
							}
						}
					}
					titles, _ := shown(r)
					var words []string
					for _, line := range titles {
						if line.NaturalW > line.Box.W && r.table.OverflowX != inputs.OverflowAuto {
							t.Errorf("%s at %d ×%v: the title %q is cut off", name, w, scale, line.Text)
						}
						words = append(words, line.Text)
					}
					if r.table.OverflowX != inputs.OverflowAuto {
						if got, want := strings.Join(words, " "), strings.Join(titlesOf(r), " "); got != want {
							t.Errorf("%s at %d ×%v: the header reads %q, want %q", name, w, scale, got, want)
						}
					}
					all := r.table.TotalColumnsWidth()
					if all > r.table.Bounds().W && r.table.OverflowX != inputs.OverflowAuto {
						t.Errorf("%s at %d ×%v: the columns take %d of %d and do not scroll", name, w, scale, all, r.table.Bounds().W)
					}
				}
			}
		}
	}
}

func titlesOf(r *tableEmbedRenderer) (out []string) {
	for _, c := range r.table.Columns() {
		out = append(out, c.Title)
	}
	return out
}

// A table wider than the page scrolls sideways by the wheel and with the cell
// cursor, and lets the wheel through when it turns the page.
func TestWideTableScrollsSideways(t *testing.T) {
	p := readMarkdown(t, "Above\n\n"+berthTable+strings.Repeat("\nBelow\n", 40), 320, 400)
	r := p.tableAt(0)
	if !r.tooWide {
		t.Fatal("the table fits; the test needs one that does not")
	}
	last := func() render.Rect { return r.table.CellRect(0, 3) }
	seen := func(c render.Rect) bool {
		return c.X >= r.table.Bounds().X && c.X < r.table.Bounds().Right()
	}
	if seen(last()) {
		t.Fatal("the last column shows at the start")
	}
	at := p.middle(r.table.CellRect(0, 0))
	p.in.MoveTo(at.X, at.Y)
	p.frame()
	p.in.SetWheel(-20, 0)
	p.frame()
	p.frame()
	if !seen(last()) {
		t.Errorf("after a turn sideways the last column is at %v in %v", last(), r.table.Bounds())
	}
	p.in.SetWheel(20, 0)
	p.frame()
	p.click(p.middle(r.table.CellRect(0, 0)), 1)
	p.press(3, core.KeyArrowRight)
	if !seen(last()) {
		t.Errorf("the cell cursor went to the last column, which is at %v in %v", last(), r.table.Bounds())
	}
	p.press(3, core.KeyArrowLeft)
	if first := r.table.CellRect(0, 0); !seen(first) {
		t.Errorf("the cell cursor went back to the first column, which is at %v", first)
	}
	p.in.SetWheel(0, -2)
	p.frame()
	p.frame()
	if p.e.offsetY == 0 {
		t.Error("the wheel over the table does not turn the page")
	}
}

// A column the user has drawn to a width keeps it; the others share the rest.
func TestTableColumnKeepsItsDrawnWidth(t *testing.T) {
	p := readMarkdown(t, berthTable, 900, 400)
	r := p.tableAt(0)
	head := r.table.CellRect(-1, 0)
	edge := render.Point{X: head.Right() - 1, Y: head.Y + head.H/2}
	p.drag(edge, render.Point{X: edge.X + 60, Y: edge.Y})
	p.frame()
	if got := r.table.CellRect(-1, 0).W; got != head.W+60 {
		t.Errorf("the column is %d wide, want %d", got, head.W+60)
	}
	if all := r.table.TotalColumnsWidth(); all > r.table.Bounds().W {
		t.Errorf("the columns take %d of %d", all, r.table.Bounds().W)
	}
}
