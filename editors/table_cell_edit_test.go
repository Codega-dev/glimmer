package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// cellTableSrc is the default table for the cell-edit tests: row 0 carries
// marks in column 0 and a <br> line in column 1.
const cellTableSrc = "| A | B |\n| --- | --- |\n| **keep** | `x`<br>y |"

// cellTable sets up an editor around a parsed table exactly as
// TestTableEmbed_UndoRestoresCellMarks does, with OnCommit wired so
// Source() reflects commits.
func cellTable(t *testing.T, src string) (*Editor, *tableEmbedRenderer) {
	t.Helper()
	e := NewEditor("e", MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.SetEditable(true)
	doc := MarkdownFlavor{}.Parse(src)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Draw(core.NewOffscreenSurface(600, 400))
	_ = e.Children() // wires OnCommit + lays out the table
	eb, ok := doc.Children()[0].Children()[0].(*EmbedNode)
	if !ok {
		t.Fatalf("source parsed without a table embed: %q", src)
	}
	r, ok := eb.Renderer.(*tableEmbedRenderer)
	if !ok {
		t.Fatalf("embed renderer is %T, want *tableEmbedRenderer", eb.Renderer)
	}
	return e, r
}

// reparsedGrid re-parses the editor's source and returns the header and row
// cells the re-parse yields.
func reparsedGrid(t *testing.T, e *Editor) ([]TableCell, [][]TableCell) {
	t.Helper()
	doc := MarkdownFlavor{}.Parse(e.Source())
	eb, ok := doc.Children()[0].Children()[0].(*EmbedNode)
	if !ok {
		t.Fatalf("re-parsed source has no table embed: %q", e.Source())
	}
	headers, rows := TableGridOf(eb)
	return headers, rows
}

// fakeClipboard is an in-memory clipboard.ClipboardAPI for paste tests.
type fakeClipboard struct {
	text string
}

func (f *fakeClipboard) Get() (string, error) { return f.text, nil }
func (f *fakeClipboard) Set(s string) error   { f.text = s; return nil }

// installClipboard installs a fake clipboard holding text and restores the
// stub when the test ends.
func installClipboard(t *testing.T, text string) {
	t.Helper()
	clipboard.SetClipboardAPI(&fakeClipboard{text: text})
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
}

func TestTableCell_UntouchedCellsRoundTripByteIdentical(t *testing.T) {
	cases := []string{
		"a<br>b",
		"a<br />b",
		"a<br/>b",
		"a<BR>b",
		"a  <br>b",
		"a<br><br>b",
		"<br>a",
		"a<br>",
		`<span class="material-icons">x</span>`,
		`![](x.png "width=30")`,
		`a\|b`,
		"`a<br>b`",
		"**a<br>b**",
	}
	for _, c := range cases {
		src := "| A | B |\n| --- | --- |\n| k | " + c + " |"
		e, _ := cellTable(t, src)
		if got := e.Source(); got != src {
			t.Errorf("cell %q did not round-trip:\n got:  %q\n want: %q", c, got, src)
		}
	}
}

func TestTableCell_RealRowRoundTrips(t *testing.T) {
	src := "| Feature | Image | Description |\n" +
		"| --- | --- | --- |\n" +
		`| Set priority | <span class="material-icons">arrow_upward</span> | Click to change the priority of the selected cases. The priority options are:<br>- *Frozen*<br>- *Stat*<br>- *Rush*<br>- *None* |`
	e, _ := cellTable(t, src)
	if got := e.Source(); got != src {
		t.Errorf("real row did not round-trip:\n got:  %q\n want: %q", got, src)
	}
}

func TestTableCell_UnchangedEditKeepsSource(t *testing.T) {
	e, r := cellTable(t, cellTableSrc)
	node := r.table.VisibleNodes()[0]
	src := r.sources[r.table.RowKeyOf(node)][1]
	before := e.Source()
	r.table.Mutator.UpdateCell(node, 1, cellEditValue(src))
	if got := e.Source(); got != before {
		t.Errorf("unchanged edit changed Source():\n got:  %q\n want: %q", got, before)
	}
}

// The Label cell seeds its edit buffer from the cell's source edit text,
// so an unchanged Enter commit on a marked cell writes the source back
// unchanged instead of the plain display text.
func TestTableCell_UnchangedLabelCommitKeepsSource(t *testing.T) {
	e, r := cellTable(t, cellTableSrc)
	r.table.SetCellCursor(0, 0)
	r.table.BeginCellEdit()
	r.table.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if got := e.Source(); got != cellTableSrc {
		t.Errorf("unchanged label commit changed Source():\n got:  %q\n want: %q", got, cellTableSrc)
	}
	_, rows := reparsedGrid(t, e)
	if rows[0][0].MD != "**keep**" {
		t.Errorf("row 0 col 0 source after label commit: %q, want **keep**", rows[0][0].MD)
	}
}

func TestTableCell_PipeAndNewlineStayInOneCell(t *testing.T) {
	e, r := cellTable(t, cellTableSrc)
	commitCell(r, 0, 1, "x | y")
	if got := e.Source(); !strings.Contains(got, `x \| y`) {
		t.Errorf("committed pipe: Source() = %q, want it to hold `x \\| y`", got)
	}
	headers, rows := reparsedGrid(t, e)
	if len(headers) != 2 || len(rows[0]) != 2 {
		t.Fatalf("committed pipe re-parsed to %d headers / %d cells, want 2 / 2", len(headers), len(rows[0]))
	}
	node := r.table.VisibleNodes()[0]
	r.table.Mutator.UpdateCell(node, 1, "l1\nl2")
	if got := e.Source(); !strings.Contains(got, "l1<br>l2") {
		t.Errorf("committed newline: Source() = %q, want it to hold `l1<br>l2`", got)
	}
	headers, rows = reparsedGrid(t, e)
	if len(headers) != 2 || len(rows[0]) != 2 {
		t.Fatalf("committed newline re-parsed to %d headers / %d cells, want 2 / 2", len(headers), len(rows[0]))
	}
}

func TestTableCell_PasteIsEncoded(t *testing.T) {
	e, r := cellTable(t, cellTableSrc)
	installClipboard(t, "p|q")
	r.table.SetCellCursor(0, 1)
	r.table.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
	if got := e.Source(); !strings.Contains(got, `p\|q`) {
		t.Errorf("paste: Source() = %q, want it to hold `p\\|q`", got)
	}
	headers, rows := reparsedGrid(t, e)
	if len(headers) != 2 || len(rows[0]) != 2 {
		t.Fatalf("paste re-parsed to %d headers / %d cells, want 2 / 2", len(headers), len(rows[0]))
	}
}

func TestTableCell_UnchangedPasteShowsDisplayText(t *testing.T) {
	e, r := cellTable(t, cellTableSrc)
	installClipboard(t, "**keep**")
	before := e.Source()
	r.table.SetCellCursor(0, 0)
	r.table.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
	if got := e.Source(); got != before {
		t.Errorf("unchanged paste changed Source():\n got:  %q\n want: %q", got, before)
	}
	e.Undo()
	if got := e.Source(); got != before {
		t.Errorf("undo after unchanged paste changed Source():\n got:  %q\n want: %q", got, before)
	}
	if r.src.Items[0].Label != "keep" || r.src.Items[0].Texts[0] != "keep" {
		t.Errorf("row after unchanged paste: Label %q Texts[0] %q, want keep / keep",
			r.src.Items[0].Label, r.src.Items[0].Texts[0])
	}
}

func TestTableCell_AppendRowAndColumnKeepSources(t *testing.T) {
	e, r := cellTable(t, cellTableSrc)
	r.appendRow()
	r.appendColumn()
	headers, rows := reparsedGrid(t, e)
	if len(headers) != 3 || len(rows) != 2 {
		t.Fatalf("after append: %d headers / %d rows, want 3 / 2", len(headers), len(rows))
	}
	if headers[0].MD != "A" || headers[1].MD != "B" {
		t.Errorf("headers after append: %+v, want sources A / B", headers[:2])
	}
	if rows[0][0].MD != "**keep**" || rows[0][1].MD != "`x`<br>y" {
		t.Errorf("row 0 after append: %+v, want sources **keep** / `x`<br>y", rows[0][:2])
	}
	for i, c := range rows[1] {
		if c.MD != "" || c.Plain != "" {
			t.Errorf("new row cell %d: %+v, want empty", i, c)
		}
	}
	if rows[0][2].MD != "" || rows[0][2].Plain != "" {
		t.Errorf("new column cell: %+v, want empty", rows[0][2])
	}
	if headers[2].Plain != "Column 3" {
		t.Errorf("new column title: %q, want Column 3", headers[2].Plain)
	}
}
