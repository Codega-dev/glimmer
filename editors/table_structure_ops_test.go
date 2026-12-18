package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// canonTable is the comparison form for table sources: parse and
// re-serialize, so pipe spacing and alignment-marker spelling never matter —
// only the grid they describe does.
func canonTable(s string) string {
	return MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(s))
}

// opsSrc is the shared test grid: two columns (the second center-aligned)
// and two body rows.
const opsSrc = "| a | b |\n| --- | :---: |\n| 1 | 2 |\n| 3 | 4 |"

func TestTableOps_InsertRows(t *testing.T) {
	cases := []struct {
		name     string
		row, col int
		below    bool
		want     string
		wantCur  [2]int
	}{
		{"below a body row", 0, 1, true,
			"| a | b |\n| --- | :---: |\n| 1 | 2 |\n|  |  |\n| 3 | 4 |", [2]int{1, 1}},
		{"above a body row", 0, 0, false,
			"| a | b |\n| --- | :---: |\n|  |  |\n| 1 | 2 |\n| 3 | 4 |", [2]int{0, 0}},
		{"below the header", -1, 0, true,
			"| a | b |\n| --- | :---: |\n|  |  |\n| 1 | 2 |\n| 3 | 4 |", [2]int{0, 0}},
		{"above the header changes nothing", -1, 0, false, opsSrc, [2]int{-1, -1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, r := cellTable(t, opsSrc)
			r.insertRow(tc.row, tc.col, tc.below)
			if got, want := canonTable(e.Source()), canonTable(tc.want); got != want {
				t.Errorf("source after insertRow: got %q, want %q", got, want)
			}
			row, col := r.table.CellCursor()
			if [2]int{row, col} != tc.wantCur {
				t.Errorf("cursor after insertRow: (%d, %d), want %v", row, col, tc.wantCur)
			}
		})
	}
}

func TestTableOps_InsertColumnsMoveAlignment(t *testing.T) {
	e, r := cellTable(t, opsSrc)
	r.insertColumn(0, 0, true)
	want := "| a | Column 3 | b |\n| --- | --- | :---: |\n| 1 |  | 2 |\n| 3 |  | 4 |"
	if got := canonTable(e.Source()); got != canonTable(want) {
		t.Errorf("source after insertColumn: got %q, want %q", got, canonTable(want))
	}
	row, col := r.table.CellCursor()
	if row != 0 || col != 1 {
		t.Errorf("cursor after insertColumn: (%d, %d), want (0, 1)", row, col)
	}
}

func TestTableOps_DeleteRowAndHeader(t *testing.T) {
	e, r := cellTable(t, opsSrc)
	r.deleteRow(0, 0)
	want := "| a | b |\n| --- | :---: |\n| 3 | 4 |"
	if got := canonTable(e.Source()); got != canonTable(want) {
		t.Errorf("source after deleteRow: got %q, want %q", got, canonTable(want))
	}
	if row, col := r.table.CellCursor(); row != 0 || col != 0 {
		t.Errorf("cursor after deleteRow: (%d, %d), want (0, 0)", row, col)
	}

	e2, r2 := cellTable(t, opsSrc)
	r2.deleteRow(-1, 0)
	wantHeader := "| 1 | 2 |\n| --- | :---: |\n| 3 | 4 |"
	if got := canonTable(e2.Source()); got != canonTable(wantHeader) {
		t.Errorf("source after header delete: got %q, want %q", got, canonTable(wantHeader))
	}
	if row, col := r2.table.CellCursor(); row != 0 || col != 0 {
		t.Errorf("cursor after header delete: (%d, %d), want (0, 0)", row, col)
	}
}

func TestTableOps_DeleteColumn(t *testing.T) {
	e, r := cellTable(t, opsSrc)
	r.deleteColumn(0, 1)
	want := "| a |\n| --- |\n| 1 |\n| 3 |"
	if got := canonTable(e.Source()); got != canonTable(want) {
		t.Errorf("source after deleteColumn: got %q, want %q", got, canonTable(want))
	}
	if row, col := r.table.CellCursor(); row != 0 || col != 0 {
		t.Errorf("cursor after deleteColumn: (%d, %d), want (0, 0)", row, col)
	}
}

func TestTableOps_LastRowAndColumnRemoveTable(t *testing.T) {
	// A header-only table has no body row to delete and one column: both
	// removals leave one empty paragraph holding the caret.
	for _, tc := range []struct {
		name string
		op   func(r *tableEmbedRenderer)
	}{
		{"deleteRow of the header", func(r *tableEmbedRenderer) { r.deleteRow(-1, 0) }},
		{"deleteColumn of the only column", func(r *tableEmbedRenderer) { r.deleteColumn(-1, 0) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, r := cellTable(t, "| a |\n| --- |")
			tc.op(r)
			if len(e.Doc.Children()) != 1 {
				t.Fatalf("doc after removal: %d blocks, want 1", len(e.Doc.Children()))
			}
			para := e.Doc.Children()[0]
			if para.Type() != "paragraph" || len(para.Children()) != 1 || para.Children()[0].Text() != "" {
				t.Fatalf("leftover block: type %q, %d children", para.Type(), len(para.Children()))
			}
			if e.Selection.Focus.NodeID != para.Children()[0].NodeID() || e.Selection.Focus.Offset != 0 {
				t.Errorf("caret after removal: %+v, want the empty paragraph's start", e.Selection.Focus)
			}
		})
	}

	// With blocks around the table the removal lands the caret in the
	// following block; cellTable reads the first block, so build the
	// editor the way it does.
	e := NewEditor("e", MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.SetEditable(true)
	doc := MarkdownFlavor{}.Parse("x\n\n| a |\n| --- |\n\ny")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Draw(core.NewOffscreenSurface(600, 400))
	_ = e.Children()
	r := tableEmbedOf(doc.Children()[1])
	r.deleteTable()
	if got := canonTable(e.Source()); got != canonTable("x\n\ny") {
		t.Errorf("source after deleteTable: got %q, want %q", got, canonTable("x\n\ny"))
	}
	yPara := e.Doc.Children()[1]
	if e.Selection.Focus.NodeID != yPara.Children()[0].NodeID() || e.Selection.Focus.Offset != 0 {
		t.Errorf("caret after deleteTable: %+v, want the start of y", e.Selection.Focus)
	}
}

func TestTableOps_EachIsOneUndo(t *testing.T) {
	cases := []struct {
		name string
		src  string
		op   func(r *tableEmbedRenderer)
	}{
		{"insert row", opsSrc, func(r *tableEmbedRenderer) { r.insertRow(0, 1, true) }},
		{"insert column", opsSrc, func(r *tableEmbedRenderer) { r.insertColumn(0, 0, true) }},
		{"delete row", opsSrc, func(r *tableEmbedRenderer) { r.deleteRow(0, 0) }},
		{"delete header", opsSrc, func(r *tableEmbedRenderer) { r.deleteRow(-1, 0) }},
		{"delete column", opsSrc, func(r *tableEmbedRenderer) { r.deleteColumn(0, 1) }},
		{"delete table", "| a |\n| --- |", func(r *tableEmbedRenderer) { r.deleteTable() }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, r := cellTable(t, tc.src)
			before := canonTable(e.Source())
			tc.op(r)
			if !e.Undo() {
				t.Fatal("undo reported nothing to undo")
			}
			if got := canonTable(e.Source()); got != before {
				t.Errorf("source after undo: got %q, want %q", got, before)
			}
		})
	}
}

func TestTableOps_ReadOnlyRemovesNothing(t *testing.T) {
	e := NewEditor("e", MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.SetEditable(false)
	doc := MarkdownFlavor{}.Parse(opsSrc)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Draw(core.NewOffscreenSurface(600, 400))
	_ = e.Children()
	eb, ok := doc.Children()[0].Children()[0].(*EmbedNode)
	if !ok {
		t.Fatalf("source parsed without a table embed: %q", opsSrc)
	}
	r, ok := eb.Renderer.(*tableEmbedRenderer)
	if !ok {
		t.Fatalf("embed renderer is %T, want *tableEmbedRenderer", eb.Renderer)
	}
	r.deleteTable()
	if got := canonTable(e.Source()); got != canonTable(opsSrc) {
		t.Errorf("read-only deleteTable changed the source: got %q, want %q", got, canonTable(opsSrc))
	}
}
