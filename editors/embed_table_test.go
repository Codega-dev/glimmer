package editors

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestTableEmbed_MeasureFillsWidth is the regression for tables opening at a
// cramped fixed width: once the editor sets maxW (the content width), Measure
// reports that full width so the stretch columns divide it, instead of the
// narrow header-legible natural width.
func TestTableEmbed_MeasureFillsWidth(t *testing.T) {
	embed := newTableEmbed(
		[]string{"A", "B"},
		[][]string{{"x", "y"}},
		nil,
	)
	r := embed.Renderer.(*tableEmbedRenderer)

	natural := r.Measure().W // maxW == 0: natural width
	r.maxW = 600
	if got := r.Measure().W; got != 600 {
		t.Errorf("with maxW=600, Measure().W = %d, want 600 (fill the given width)", got)
	}
	if natural >= 600 {
		t.Skip("natural width already >= maxW; widen the test grid to exercise the fill")
	}
}

func TestTableEmbed_RebuildFromAttrs(t *testing.T) {
	embed := newTableEmbed(
		[]string{"Name", "Age"},
		[][]string{{"alice", "30"}, {"bob", "25"}},
		[]inputs.ColumnAlign{inputs.ColumnAlignLeft, inputs.ColumnAlignRight},
	)
	r := embed.Renderer.(*tableEmbedRenderer)

	if got := len(r.table.Columns()); got != 2 {
		t.Fatalf("columns: got %d, want 2", got)
	}
	if r.table.Columns()[0].Title != "Name" || r.table.Columns()[1].Title != "Age" {
		t.Errorf("column titles: got %q/%q, want Name/Age",
			r.table.Columns()[0].Title, r.table.Columns()[1].Title)
	}
	if r.table.Columns()[1].Align != inputs.ColumnAlignRight {
		t.Errorf("column 1 align: got %d, want Right", r.table.Columns()[1].Align)
	}
	if !r.table.GridEdit {
		t.Error("a table embed must always be in GridEdit mode")
	}

	rows := tableRows(r)
	if len(rows) != 2 {
		t.Fatalf("rows: got %d, want 2", len(rows))
	}
	if rows[0].Label != "alice" {
		t.Errorf("row 0 col 0: got %q, want alice", rows[0].Label)
	}
	if got := cellTextAt(rows[0], 1); got != "30" {
		t.Errorf("row 0 col 1: got %q, want 30", got)
	}
	if got := cellTextAt(rows[1], 1); got != "25" {
		t.Errorf("row 1 col 1: got %q, want 25", got)
	}
}

func TestTableEmbed_SnapshotRoundTrip(t *testing.T) {
	headers := []string{"A", "B"}
	rows := [][]string{{"1", "2"}, {"3", "4"}}
	aligns := []inputs.ColumnAlign{inputs.ColumnAlignCenter, inputs.ColumnAlignLeft}

	embed := newTableEmbed(headers, rows, aligns)
	r := embed.Renderer.(*tableEmbedRenderer)
	g := r.snapshot()

	// The snapshot carries each cell's source (md) alongside the display
	// text: newTableEmbed normalised its edit text into sources.
	wantHeaders := []gridCell{{plain: "A", md: "A"}, {plain: "B", md: "B"}}
	wantRows := [][]gridCell{
		{{plain: "1", md: "1"}, {plain: "2", md: "2"}},
		{{plain: "3", md: "3"}, {plain: "4", md: "4"}},
	}
	if !reflect.DeepEqual(g.headers, wantHeaders) {
		t.Errorf("snapshot headers: got %v, want %v", g.headers, wantHeaders)
	}
	if !reflect.DeepEqual(g.rows, wantRows) {
		t.Errorf("snapshot rows: got %v, want %v", g.rows, wantRows)
	}
	if !reflect.DeepEqual(g.aligns, aligns) {
		t.Errorf("snapshot aligns: got %v, want %v", g.aligns, aligns)
	}
}

func TestDecodeGrid_PadsRaggedRows(t *testing.T) {
	// A 3-column header with rows of differing lengths — decodeGrid must
	// pad every row to the column count so rebuildFromAttrs is index-safe.
	m := map[string]any{
		"headers": []any{"A", "B", "C"},
		"rows":    []any{[]any{"1"}, []any{"1", "2", "3"}, []any{}},
	}
	g := decodeGrid(m)
	for i, row := range g.rows {
		if len(row) != 3 {
			t.Errorf("row %d: len=%d, want 3 (padded) — %v", i, len(row), row)
		}
	}
}

func TestDecodeGrid_PreMarksAttrDecodesAsPlain(t *testing.T) {
	// Attrs written before cell markdown existed carry bare strings and no
	// "cellMarkdown" section: normalizeCell turns each cell's plain text
	// into its source, so md decodes equal to the plain text, and the
	// serializer writes the source.
	m := map[string]any{
		"headers":   []any{"A"},
		"rows":      []any{[]any{"1"}},
		"colAligns": []any{0},
	}
	g := decodeGrid(m)
	if len(g.headers) != 1 || g.headers[0].plain != "A" || g.headers[0].md != "A" {
		t.Fatalf("headers: %+v", g.headers)
	}
	if len(g.rows) != 1 || g.rows[0][0].plain != "1" || g.rows[0][0].md != "1" {
		t.Fatalf("rows: %+v", g.rows)
	}
	var b strings.Builder
	serializeGFMTable(g, &b)
	if got, want := b.String(), "| A |\n| --- |\n| 1 |"; got != want {
		t.Fatalf("serialize: got %q want %q", got, want)
	}
}

func TestTableEmbed_UndoRestoresCellMarks(t *testing.T) {
	// A cell commit replaces the cell's source with the edit text; undo
	// swaps the attr back and rebuildFromAttrs restores the parsed
	// source, so the marks come back.
	e := NewEditor("e", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	doc := MarkdownFlavor{}.Parse("| A |\n| --- |\n| **keep** |")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Draw(core.NewOffscreenSurface(600, 400))

	eb := doc.Children()[0].Children()[0].(*EmbedNode)
	r := eb.Renderer.(*tableEmbedRenderer)
	_ = e.Children()

	commitCell(r, 0, 0, "changed")
	if got := e.Source(); got != "| A |\n| --- |\n| changed |" {
		t.Fatalf("after commit: %q", got)
	}
	e.Undo()
	if got := e.Source(); got != "| A |\n| --- |\n| **keep** |" {
		t.Fatalf("after undo: %q, want marks restored", got)
	}
}

func TestTableEmbed_PaintIsNoOp(t *testing.T) {
	// Paint must not panic and must not draw — the inputs.Tree renders
	// itself as a dispatcher child. We can only assert it does not panic.
	embed := newTableEmbed([]string{"A"}, [][]string{{"1"}}, nil)
	r := embed.Renderer.(*tableEmbedRenderer)
	img := core.NewOffscreenSurface(100, 100)
	r.Paint(img, render.Point{X: 0, Y: 0})
}

func TestTableEmbed_EnterFromEdge(t *testing.T) {
	embed := newTableEmbed([]string{"A", "B"}, [][]string{{"1", "2"}, {"3", "4"}}, nil)
	r := embed.Renderer.(*tableEmbedRenderer)
	r.table.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	var got EmbedEdge
	fired := false
	r.SetExitHandler(func(e EmbedEdge) { got, fired = e, true })

	// Entering from the bottom lands on the last row: walking down exits
	// the grid through the bottom edge.
	r.EnterFromEdge(EmbedEdgeBottom)
	r.table.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	if !fired || got != EmbedEdgeBottom {
		t.Errorf("after EnterFromEdge(Bottom)+Down: fired=%v edge=%d, want true/Bottom", fired, got)
	}

	// Entering from the top lands on the first row: walking up exits
	// through the top edge.
	fired = false
	r.EnterFromEdge(EmbedEdgeTop)
	r.table.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if !fired || got != EmbedEdgeTop {
		t.Errorf("after EnterFromEdge(Top)+Up: fired=%v edge=%d, want true/Top", fired, got)
	}
}

func TestTableEmbed_ExitHandlerBridge(t *testing.T) {
	// SetExitHandler installs a callback bridged onto the table's
	// OnGridExit; a lists-side GridEdge must arrive as the editor's
	// EmbedEdge.
	embed := newTableEmbed([]string{"A"}, [][]string{{"1"}}, nil)
	r := embed.Renderer.(*tableEmbedRenderer)

	var got EmbedEdge
	fired := false
	r.SetExitHandler(func(e EmbedEdge) { got, fired = e, true })

	// ArrowDown past the last row walks the cell cursor off the grid,
	// publishing the exit the bridge converts.
	r.table.SetCellCursor(len(tableRows(r))-1, 0)
	r.table.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	if !fired || got != EmbedEdgeBottom {
		t.Errorf("exit bridge: fired=%v edge=%d, want true/EmbedEdgeBottom", fired, got)
	}
}

// editorWithTableEmbed builds an editor whose document is a single
// table-embed paragraph, laid out and drawn so embedBounds is populated.
func editorWithTableEmbed(t *testing.T, editable bool) (*Editor, *EmbedNode) {
	t.Helper()
	e := NewEditor("e", PlainTextFlavor{})
	e.SetEditable(editable)
	doc := NewDocNode()
	p := NewParagraphNode()
	embed := newTableEmbed([]string{"A", "B"}, [][]string{{"1", "2"}}, nil)
	p.AppendChild(embed)
	doc.AppendChild(p)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	img := core.NewOffscreenSurface(600, 400)
	e.Draw(img)
	return e, embed
}

func TestTableEmbed_ExposedInChildrenEditMode(t *testing.T) {
	e, embed := editorWithTableEmbed(t, true)
	defer e.Close()
	r := embed.Renderer.(*tableEmbedRenderer)

	found := false
	for _, w := range e.Children() {
		if w == core.Widget(r.table) {
			found = true
		}
	}
	if !found {
		t.Fatal("Children() in edit mode should expose the table widget")
	}
}

func TestTableEmbed_ChildrenLaysOutTableBounds(t *testing.T) {
	// Children() lays the table widget out at the embed's painted bounds,
	// not just sets bounds — the table's own bounds must be non-zero.
	e, embed := editorWithTableEmbed(t, true)
	defer e.Close()
	r := embed.Renderer.(*tableEmbedRenderer)

	_ = e.Children()
	b := r.table.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("table widget bounds after Children(): %+v, want non-zero", b)
	}
}

// commitCell drives a real type-to-edit + Enter commit of text into cell
// (row,col) of a table embed's widget, going through the same public
// OnTextInput / OnKeyDown seams the dispatcher routes input through.
func commitCell(r *tableEmbedRenderer, row, col int, text string) {
	r.table.SetCellCursor(row, col)
	for _, ch := range text {
		r.table.OnTextInput(ch)
	}
	r.table.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
}

// gridCellText reads cell (row,col) plain text out of an embed's durable
// "grid" attr.
func gridCellText(embed *EmbedNode, row, col int) string {
	m, _ := embed.Attr(tableGridAttr).(map[string]any)
	g := decodeGrid(m)
	if row < len(g.rows) && col < len(g.rows[row]) {
		return g.rows[row][col].plain
	}
	return ""
}

// tableRows returns the table's live data rows in order. The grid is flat
// and fully paged, so VisibleNodes is exactly the row list — the sourced
// spelling of the old Root().Children walk.
func tableRows(r *tableEmbedRenderer) []*inputs.TreeNode {
	return r.table.VisibleNodes()
}

func TestTableEmbed_CellCommitCreatesOp(t *testing.T) {
	e, embed := editorWithTableEmbed(t, true)
	defer e.Close()
	r := embed.Renderer.(*tableEmbedRenderer)
	_ = e.Children() // wires OnCommit + lays out the table

	before := len(e.OpLog.History())
	commitCell(r, 0, 0, "X")

	if got := len(e.OpLog.History()); got != before+1 {
		t.Fatalf("cell commit: OpLog grew to %d, want %d (one OpSetAttr)", got, before+1)
	}
	if got := gridCellText(embed, 0, 0); got != "X" {
		t.Errorf("after commit: grid attr cell (0,0) = %q, want X", got)
	}
}

func TestTableEmbed_CellCommitUndoRedo(t *testing.T) {
	e, embed := editorWithTableEmbed(t, true)
	defer e.Close()
	r := embed.Renderer.(*tableEmbedRenderer)
	_ = e.Children()

	commitCell(r, 0, 0, "X")

	e.Undo()
	if got := gridCellText(embed, 0, 0); got != "1" {
		t.Errorf("after undo: grid attr cell (0,0) = %q, want 1", got)
	}
	if got := cellTextAt(tableRows(r)[0], 0); got != "1" {
		t.Errorf("after undo: table widget cell (0,0) = %q, want 1 (rebuilt from attr)", got)
	}

	e.Redo()
	if got := gridCellText(embed, 0, 0); got != "X" {
		t.Errorf("after redo: grid attr cell (0,0) = %q, want X", got)
	}
	if got := cellTextAt(tableRows(r)[0], 0); got != "X" {
		t.Errorf("after redo: table widget cell (0,0) = %q, want X (rebuilt from attr)", got)
	}
}

func TestTableEmbed_AddRowAffordance(t *testing.T) {
	e, embed := editorWithTableEmbed(t, true)
	defer e.Close()
	r := embed.Renderer.(*tableEmbedRenderer)
	_ = e.Children() // wires OnCommit

	if !r.table.HasDesignerAdd() {
		t.Fatal("a table embed should have the + Add row affordance enabled")
	}
	rowsBefore := len(tableRows(r))
	opsBefore := len(e.OpLog.History())

	r.appendRow()

	if got := len(tableRows(r)); got != rowsBefore+1 {
		t.Errorf("designer add: table rows = %d, want %d", got, rowsBefore+1)
	}
	if got := len(e.OpLog.History()); got != opsBefore+1 {
		t.Errorf("designer add should commit one op: history = %d, want %d", got, opsBefore+1)
	}
}

func TestTableEmbed_AddColumnAffordance(t *testing.T) {
	e, embed := editorWithTableEmbed(t, true)
	defer e.Close()
	r := embed.Renderer.(*tableEmbedRenderer)
	_ = e.Children()

	colsBefore := len(r.table.Columns())

	r.appendColumn()

	if got := len(r.table.Columns()); got != colsBefore+1 {
		t.Errorf("designer add-column: table columns = %d, want %d", got, colsBefore+1)
	}
	for i, row := range tableRows(r) {
		if len(row.Texts) < colsBefore+1 {
			t.Errorf("row %d Texts not extended for the new column: len=%d", i, len(row.Texts))
		}
	}
	g := decodeGrid(embed.Attr(tableGridAttr).(map[string]any))
	if len(g.headers) != colsBefore+1 {
		t.Errorf("new column not persisted to grid attr: headers = %d, want %d",
			len(g.headers), colsBefore+1)
	}
}

func TestTableEmbed_ArrowDownOffBottomExitsToNewParagraph(t *testing.T) {
	// editorWithTableEmbed builds a doc whose only block is the table — so
	// arrowing off the bottom must create a paragraph to land in. This
	// exercises the exit handler wired by Children() (a click into the
	// table never goes through focusEmbed).
	e, embed := editorWithTableEmbed(t, true)
	defer e.Close()
	r := embed.Renderer.(*tableEmbedRenderer)
	_ = e.Children() // wires the exit handler

	blocksBefore := len(e.Doc.Children())
	r.table.SetCellCursor(0, 0)
	r.table.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown}) // off the last row

	if got := len(e.Doc.Children()); got != blocksBefore+1 {
		t.Fatalf("arrowing off the table bottom should append a paragraph: %d blocks, want %d",
			got, blocksBefore+1)
	}
	if last := e.Doc.Children()[len(e.Doc.Children())-1]; last.Type() != "paragraph" {
		t.Errorf("appended block type = %q, want paragraph", last.Type())
	}
}

func TestTableEmbed_EnterInLastRowDoesNotExit(t *testing.T) {
	// Enter commits and steps down, but on the last row it must NOT eject
	// the caret from the table — no stray trailing paragraph.
	e, embed := editorWithTableEmbed(t, true)
	defer e.Close()
	r := embed.Renderer.(*tableEmbedRenderer)
	_ = e.Children()

	blocksBefore := len(e.Doc.Children())
	commitCell(r, 0, 0, "X") // type + Enter on the only (last) row

	if got := len(e.Doc.Children()); got != blocksBefore {
		t.Errorf("Enter-commit in the last row leaked a block: %d, want %d", got, blocksBefore)
	}
}

func TestTableEmbed_TypingAfterTrailingTableCreatesParagraph(t *testing.T) {
	// A click in the empty space below a trailing table resolves the caret
	// onto the embed node itself. Typing there must not be a no-op — it
	// redirects into a fresh paragraph after the table.
	e, embed := editorWithTableEmbed(t, true) // table is the only/last block
	defer e.Close()

	blocksBefore := len(e.Doc.Children())
	e.Selection = collapsedAt(embed.NodeID(), 1) // caret "after" the embed
	e.InsertText(e.Selection.Focus, "hi")

	if got := len(e.Doc.Children()); got != blocksBefore+1 {
		t.Fatalf("typing past the table should append a paragraph: %d blocks, want %d",
			got, blocksBefore+1)
	}
	leaf := e.Doc.Children()[blocksBefore].Children()[0]
	if leaf.Text() != "hi" {
		t.Errorf("typed text landed as %q, want %q", leaf.Text(), "hi")
	}
	if e.Selection.Focus.NodeID != leaf.NodeID() {
		t.Error("caret should follow the text into the new paragraph")
	}
}

func TestTableEmbed_TypingOnEmbedUsesExistingBlockAfter(t *testing.T) {
	// When a paragraph already follows the table, typing with the caret on
	// the embed redirects into that paragraph rather than making a new one.
	e := NewEditor("e", PlainTextFlavor{})
	defer e.Close()
	e.SetEditable(true)
	doc := NewDocNode()
	p := NewParagraphNode()
	embed := newTableEmbed([]string{"A"}, [][]string{{"1"}}, nil)
	p.AppendChild(embed)
	after := paraText("x")
	doc.AppendChild(p)
	doc.AppendChild(after)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}

	blocksBefore := len(doc.Children())
	e.Selection = collapsedAt(embed.NodeID(), 1)
	e.InsertText(e.Selection.Focus, "y")

	if got := len(e.Doc.Children()); got != blocksBefore {
		t.Fatalf("an existing block after the table should be reused: %d blocks, want %d",
			got, blocksBefore)
	}
	if got := after.Children()[0].Text(); got != "yx" {
		t.Errorf("text went to %q, want %q", got, "yx")
	}
}

func TestTableEmbed_CommitDoesNotRebuildTable(t *testing.T) {
	// A table's own cell-commit must not trigger syncEmbedRenderers to
	// rebuild it — the pointer identity of the row nodes survives because
	// gridEqual short-circuits the rebuild.
	e, embed := editorWithTableEmbed(t, true)
	defer e.Close()
	r := embed.Renderer.(*tableEmbedRenderer)
	_ = e.Children()

	rowBefore := tableRows(r)[0]
	commitCell(r, 0, 0, "X")
	if tableRows(r)[0] != rowBefore {
		t.Error("a self-commit should not rebuild the table (row node identity changed)")
	}
}
