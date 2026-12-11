package inputs

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func bugTableTree(t *testing.T, w int, rows ...string) *Tree {
	t.Helper()
	tt := NewTree("bugs")
	tt.SetColumns([]TreeColumn{
		{Title: "Name"},
		{Title: "Description"},
		{Title: "Severity"},
	})
	items := make([]Row, 0, len(rows))
	for i, desc := range rows {
		items = append(items, Row{
			Key:   RowKey("row" + strconv.Itoa(i)),
			Label: "conformance: raw-color",
			Texts: []string{"conformance: raw-color", desc, "blocking"},
		})
	}
	tt.HideRoot = true
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: 400})
	return tt
}

const longDesc = "The conformance rule `raw-color` reports a violation: " +
	"pages/wiki.glimmer.go:40 — raw color literal color.RGBA{R: 0x..} — pull from " +
	"theme.Active().Tokens.* or a per-widget Style table (CLAUDE.md §5)"

func TestTree_ColumnNeverNarrowerThanItsHeaderTitle(t *testing.T) {
	tt := bugTableTree(t, 640, longDesc, longDesc)
	widths := tt.columnWidths()
	pad := tt.cellPad()
	for col, c := range tt.Columns() {
		titleW := render.MeasureUITextWidth(c.Title)
		if widths[col] < titleW+2*pad {
			t.Errorf("column %d (%q) resolved to %d, too narrow for its title (%d + padding) — header clips",
				col, c.Title, widths[col], titleW)
		}
	}
}

func TestTree_HeaderTitleFloorSurvivesASqueeze(t *testing.T) {
	tt := bugTableTree(t, 260, longDesc)
	widths := tt.columnWidths()
	pad := tt.cellPad()
	for col, c := range tt.Columns() {
		if min := render.MeasureUITextWidth(c.Title) + 2*pad; widths[col] < min {
			t.Errorf("squeezed column %d (%q) = %d, below its title floor %d", col, c.Title, widths[col], min)
		}
	}
}

func TestTree_HeaderFloorIgnoredWhenNoHeaderIsDrawn(t *testing.T) {
	tt := NewTree("list")
	tt.SetColumns([]TreeColumn{{Title: "A Very Long Column Title Indeed"}})
	tt.SuppressHeader = true
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "x", Label: "x"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 100})
	if got := tt.headerMinWidth(0); got != 0 {
		t.Errorf("headerMinWidth with SuppressHeader = %d, want 0", got)
	}
}

func assertRowSpacing(t *testing.T, tt *Tree, when string) {
	t.Helper()
	for row := range tt.visible {
		allotted := tt.rowYOf(row+1) - tt.rowYOf(row)
		if h := tt.rowHOf(row); allotted < h {
			t.Errorf("%s: row %d is allotted %dpx but measures %dpx — the row below "+
				"starts inside it and clips its wrapped text", when, row, allotted, h)
		}
	}
}

func TestTree_RowSpacingSurvivesAColumnResize(t *testing.T) {
	tt := bugTableTree(t, 900, longDesc, longDesc)
	assertRowSpacing(t, tt, "at the initial width")

	tt.Layout(render.Rect{X: 0, Y: 0, W: 360, H: 400})
	assertRowSpacing(t, tt, "after narrowing")

	tt.Layout(render.Rect{X: 0, Y: 0, W: 900, H: 400})
	assertRowSpacing(t, tt, "after widening back")
}

func TestTree_RowHeightsGrowWhenColumnsNarrow(t *testing.T) {
	tt := bugTableTree(t, 900, longDesc, longDesc)
	wide := tt.rowHOf(0)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 360, H: 400})
	if narrow := tt.rowHOf(0); narrow <= wide {
		t.Errorf("row height did not grow when the column narrowed: %d -> %d", wide, narrow)
	}

	tt.Layout(render.Rect{X: 0, Y: 0, W: 900, H: 400})
	if got := tt.rowHOf(0); got != wide {
		t.Errorf("row height did not return to %d when the column widened again: got %d", wide, got)
	}
}

func TestTree_RowHeightFitsTheWrappedCell(t *testing.T) {
	for _, w := range []int{1000, 640, 420, 300} {
		tt := bugTableTree(t, w, longDesc)
		widths := tt.columnWidths()
		cell := tt.cellFor(tt.visible[0], 1)
		if cell == nil {
			t.Fatal("no description cell")
		}
		innerW := widths[1] - 2*tt.cellPad()
		want := cell.Measure(render.Constraints{MaxW: innerW, MaxH: 4096}).H
		if got := tt.rowYOf(1) - tt.rowYOf(0); got < want {
			t.Errorf("width %d: row allotted %d < wrapped cell height %d — text clipped vertically",
				w, got, want)
		}
	}
}

func TestTree_RowSpacingTracksContentEdits(t *testing.T) {
	tt := bugTableTree(t, 500, "short", "short")
	before := tt.rowYOf(1) - tt.rowYOf(0)

	tt.visible[0].Texts[1] = strings.Repeat(longDesc, 2)
	tt.InvalidateColumnCells(1)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 400})

	if after := tt.rowYOf(1) - tt.rowYOf(0); after <= before {
		t.Errorf("row spacing ignored a content edit: %d -> %d", before, after)
	}
	assertRowSpacing(t, tt, "after a content edit")
}

func TestTree_RowSpacingSurvivesARefreshWithoutRelayout(t *testing.T) {
	rows := []string{"short", "short"}
	src := &SliceSource[string]{
		Items: rows,
		Cols:  []TreeColumn{{Title: "Name"}, {Title: "Description"}, {Title: "Severity"}},
		Key:   func(s string) RowKey { return RowKey(s[:5]) },
		Row: func(s string) Row {
			return Row{Key: RowKey(s[:5]), Label: s[:5], Texts: []string{s[:5], s, "blocking"}}
		},
	}
	tt := NewTree("polled")
	tt.SetColumns(src.Cols)
	tt.HideRoot = true
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 520, H: 400})
	assertRowSpacing(t, tt, "before the poll")

	src.Items = []string{"short" + longDesc, "short" + longDesc}
	src.Changes().Publish(Change{Kind: ChangeReload})

	tt.Draw(canvas.NewCPUSurface(520, 400))
	assertRowSpacing(t, tt, "after a poll with no relayout")
}

func assertCellsFitTheirRows(t *testing.T, tt *Tree, when string) {
	t.Helper()
	pad := tt.cellPad()
	for row := range tt.visible {
		for col := range tt.columns {
			cell := tt.cellFor(tt.visible[row], col)
			if cell == nil {
				continue
			}
			laidOut := cell.Bounds()
			if laidOut.W <= 0 {
				continue
			}
			offered := tt.columnRectInRow(col, row).W - 2*pad
			if offered <= 0 {
				continue
			}

			sized := cell.Measure(render.Constraints{MaxW: offered, MaxH: 4096}).H
			painted := cell.Measure(render.Constraints{MaxW: laidOut.W, MaxH: 4096}).H
			if painted > sized {
				t.Errorf("%s: row %d col %d — the row was sized for %dpx (cell measured at its "+
					"column's %dpx) but the cell was laid out %dpx wide, where it needs %dpx; "+
					"the extra line paints outside the row",
					when, row, col, sized, offered, laidOut.W, painted)
			}
			if rowH := tt.rowHOf(row); painted > rowH {
				t.Errorf("%s: row %d col %d — cell laid out %dpx wide needs %dpx of height "+
					"but its row is %dpx", when, row, col, laidOut.W, painted, rowH)
			}
		}
	}
}

func TestTree_WrappedCellFitsTheRowItWasMeasuredFor(t *testing.T) {
	const para = "The conformance rule `raw-color` reports a violation:\n\n" +
		"pages/wiki.glimmer.go:40 — raw color literal color.RGBA{R: 0x..} — pull from " +
		"theme.Active().Tokens.* or a per-widget Style table (CLAUDE.md §5)"
	names := []string{
		"conformance: raw-color at pages/wiki.glimmer.go:40",
		"conformance: hand-drawing at widgets/colorramp.go:644",
		"conformance: raw-color at glimmer/inputs/zzdemo_rawcolor.go:8",
		"page: clipping in pages/configure_data.glimmer.go",
	}
	for _, w := range []int{1260, 900, 700, 560} {
		tt := NewTree("fit")
		tt.SetColumns([]TreeColumn{
			{Title: "Name", Editor: CellEditor{Kind: EditText}},
			{Title: "Description", Editor: CellEditor{Kind: EditText}},
			{Title: "Severity", Editor: CellEditor{Kind: EditText}},
			{Title: "Assignee", Editor: CellEditor{Kind: EditText}},
		})
		tt.SuppressHierarchy = true
		tt.HideRoot = true
		items := make([]Row, 0, len(names))
		for i, n := range names {
			items = append(items, Row{
				Key:   RowKey("row" + strconv.Itoa(i)),
				Label: n,
				Texts: []string{n, para, "blocking", ""},
			})
		}
		tt.SetSource(&SliceSource[Row]{
			Items: items,
			Key:   func(r Row) RowKey { return r.Key },
			Row:   func(r Row) Row { return r },
		})
		tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: 600})

		assertCellsFitTheirRows(t, tt, "at width "+itoaForMsg(w))
		assertRowSpacing(t, tt, "at width "+itoaForMsg(w))
	}
}

func itoaForMsg(v int) string {
	if v == 0 {
		return "0"
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	return string(b)
}

func TestTree_ControlCellDoesNotStripTextOfItsPadding(t *testing.T) {
	const desc = "The conformance rule `raw-color` reports a violation: " +
		"pages/wiki.glimmer.go:40 — raw color literal, pull from theme tokens."
	build := func(withControl bool) (*Tree, *TreeNode) {
		tt := NewTree("pad")
		tt.SetColumns([]TreeColumn{{Title: "Description"}, {Title: "Assignee"}})
		tt.HideRoot = true
		var cells []core.Widget
		if withControl {
			cells = []core.Widget{nil, NewComboBox("cb", []string{"Rick", "Sam"})}
		}
		tt.SetSource(&SliceSource[Row]{
			Items: []Row{{Key: "a", Label: "a", Texts: []string{desc, "Rick"}, Cells: cells}},
			Key:   func(r Row) RowKey { return r.Key },
			Row:   func(r Row) Row { return r },
		})
		tt.Layout(render.Rect{X: 0, Y: 0, W: 420, H: 300})
		return tt, selNode(t, tt, "a")
	}

	plain, plainNode := build(false)
	withCtrl, ctrlNode := build(true)

	textH, ctrlH := withCtrl.rowCellHeights(ctrlNode)
	if ctrlH <= 0 {
		t.Fatalf("the ComboBox cell was not classified as a control (ctrlH=%d); "+
			"this test cannot exercise the path it exists for", ctrlH)
	}
	pad := withCtrl.rowPadPx()
	if pad <= 0 {
		t.Fatalf("rowPadPx = %d, want the themed row padding", pad)
	}

	if got, want := withCtrl.rowBoxH(ctrlNode), textH+pad; got < want {
		t.Errorf("row with a control = %dpx, want >= %dpx (text %d + padding %d); "+
			"the control stripped the text of its margin and the descenders sit on the row edge",
			got, want, textH, pad)
	}
	if got, want := withCtrl.rowHOf(0), plain.rowHOf(0); got != want {
		t.Errorf("adding a control column changed the row height from %d to %d; "+
			"the text in it needs the same room either way", want, got)
	}
	_ = plainNode
}

func TestTree_ControlOnlyRowStaysTightToItsControl(t *testing.T) {
	tt := NewTree("ctrlonly")
	tt.SetColumns([]TreeColumn{{Title: "Enabled"}})
	tt.HideRoot = true
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "ctrl", Label: "", Cells: []core.Widget{NewCheckbox("cb", nil)}}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})
	node := selNode(t, tt, "ctrl")

	textH, ctrlH := tt.rowCellHeights(node)
	if textH != 0 {
		t.Fatalf("expected a control-only row, got textH=%d", textH)
	}
	if got := tt.rowBoxH(node); got > ctrlH && got > tt.textLineH() {
		t.Errorf("control-only row = %dpx, want the control's own %dpx with no added margin", got, ctrlH)
	}
}

func TestTree_EditableRowMeasuresTheCellItActuallyDraws(t *testing.T) {

	const desc = "The conformance rule `raw-color` reports a violation: " +
		"pages/wiki.glimmer.go:40 — raw color literal, pull from theme tokens " +
		"or a per-widget Style table so the whole theme stays editable, and " +
		"every colour a widget paints with comes from a token or its variant."

	tt := NewTree("editable")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Editor: CellEditor{Kind: EditText}},
		{Title: "Description", Editor: CellEditor{Kind: EditText}},
		{Title: "Assignee", Editor: CellEditor{Kind: EditText}},
	})
	tt.HideRoot = true
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{
			Key: "bug", Label: "bug", Texts: []string{"bug", desc, "Rick"},
			Cells: []core.Widget{nil, NewLabel("d", desc), NewComboBox("cb", []string{"Rick", "Sam"})},
		}},
		Key: func(r Row) RowKey { return r.Key },
		Row: func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 520, H: 400})
	node := selNode(t, tt, "bug")

	drawn := tt.cellFor(node, 1)
	if drawn == node.Cells[1] {
		t.Fatal("an Editable tree used the supplied cell; this test guards the path where it does not")
	}
	assertCellsFitTheirRows(t, tt, "editable tree with supplied cells")
	assertRowSpacing(t, tt, "editable tree with supplied cells")

	need := drawn.Measure(render.Constraints{MaxW: drawn.Bounds().W, MaxH: 4096}).H
	if got := tt.rowHOf(0); got < need+tt.rowPadPx() {
		t.Errorf("row = %dpx, want >= %dpx (drawn cell %d + padding %d); the row was "+
			"sized from a widget that is never painted", got, need+tt.rowPadPx(), need, tt.rowPadPx())
	}
}
