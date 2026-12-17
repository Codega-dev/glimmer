package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
)

// gridText serializes g the way the document writer does, so a test compares
// whole lines rather than snapshot internals.
func gridText(g gridSnapshot) string {
	var b strings.Builder
	serializeGFMTable(g, &b)
	return b.String()
}

// cell makes the plain/md pair a grid literal needs for one cell's text.
func cell(text string) gridCell {
	return gridCell{plain: text, md: encodeCellEdit(text)}
}

// structureGrid is the grid the structure tests edit: headers a and b, one
// center- and one right-aligned column, body rows (1, 2) and (3, 4).
func structureGrid() gridSnapshot {
	return gridSnapshot{
		headers: []gridCell{cell("a"), cell("b")},
		rows: [][]gridCell{
			{cell("1"), cell("2")},
			{cell("3"), cell("4")},
		},
		aligns: []inputs.ColumnAlign{inputs.ColumnAlignCenter, inputs.ColumnAlignRight},
	}
}

func TestGridInsertColumn_AlignmentMoves(t *testing.T) {
	// Insert at 1: the new column takes the Auto slot, so center and right
	// move outward with their cells.
	//	| a | Column 3 | b |
	//	| :---: | --- | ---: |
	//	| 1 |  | 2 |
	//	| 3 |  | 4 |
	at1 := gridSnapshot{
		headers: []gridCell{cell("a"), cell("Column 3"), cell("b")},
		rows: [][]gridCell{
			{cell("1"), {}, cell("2")},
			{cell("3"), {}, cell("4")},
		},
		aligns: []inputs.ColumnAlign{inputs.ColumnAlignCenter, inputs.ColumnAlignAuto, inputs.ColumnAlignRight},
	}
	got := gridInsertColumn(structureGrid(), 1)
	if want := gridText(at1); gridText(got) != want {
		t.Errorf("insert at 1:\n got %q\nwant %q", gridText(got), want)
	}

	// Insert at 0: Column 3 leads, its --- leads.
	//	| Column 3 | a | b |
	//	| --- | :---: | ---: |
	//	|  | 1 | 2 |
	//	|  | 3 | 4 |
	at0 := gridSnapshot{
		headers: []gridCell{cell("Column 3"), cell("a"), cell("b")},
		rows: [][]gridCell{
			{{}, cell("1"), cell("2")},
			{{}, cell("3"), cell("4")},
		},
		aligns: []inputs.ColumnAlign{inputs.ColumnAlignAuto, inputs.ColumnAlignCenter, inputs.ColumnAlignRight},
	}
	got = gridInsertColumn(structureGrid(), 0)
	if want := gridText(at0); gridText(got) != want {
		t.Errorf("insert at 0:\n got %q\nwant %q", gridText(got), want)
	}
}

func TestGridDeleteColumn(t *testing.T) {
	// Deleting column 0 leaves b and its right alignment:
	//	| b |
	//	| ---: |
	//	| 2 |
	//	| 4 |
	want := gridSnapshot{
		headers: []gridCell{cell("b")},
		rows: [][]gridCell{
			{cell("2")},
			{cell("4")},
		},
		aligns: []inputs.ColumnAlign{inputs.ColumnAlignRight},
	}
	got, ok := gridDeleteColumn(structureGrid(), 0)
	if !ok {
		t.Fatal("delete column 0: ok = false, want true")
	}
	if gridText(got) != gridText(want) {
		t.Errorf("delete column 0:\n got %q\nwant %q", gridText(got), gridText(want))
	}

	// A one-column grid cannot lose its only column: the caller removes the
	// whole table instead.
	one := gridSnapshot{
		headers: []gridCell{cell("a")},
		rows:    [][]gridCell{{cell("1")}},
		aligns:  []inputs.ColumnAlign{inputs.ColumnAlignCenter},
	}
	if _, ok := gridDeleteColumn(one, 0); ok {
		t.Error("one-column grid: ok = true, want false")
	}
}

func TestGridInsertRow(t *testing.T) {
	blank := []gridCell{{}, {}}
	cases := []struct {
		name string
		at   int
		rows [][]gridCell
	}{
		{"at 0", 0, [][]gridCell{blank, {cell("1"), cell("2")}, {cell("3"), cell("4")}}},
		{"at 1", 1, [][]gridCell{{cell("1"), cell("2")}, blank, {cell("3"), cell("4")}}},
		{"at 2", 2, [][]gridCell{{cell("1"), cell("2")}, {cell("3"), cell("4")}, blank}},
		{"at 9 clamps to append", 9, [][]gridCell{{cell("1"), cell("2")}, {cell("3"), cell("4")}, blank}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := gridSnapshot{
				headers: []gridCell{cell("a"), cell("b")},
				rows:    tc.rows,
				aligns:  []inputs.ColumnAlign{inputs.ColumnAlignCenter, inputs.ColumnAlignRight},
			}
			got := gridInsertRow(structureGrid(), tc.at)
			if gridText(got) != gridText(want) {
				t.Errorf("insert row:\n got %q\nwant %q", gridText(got), gridText(want))
			}
		})
	}
}

func TestGridDeleteRow(t *testing.T) {
	// Deleting row 0 leaves (3, 4):
	//	| a | b |
	//	| :---: | ---: |
	//	| 3 | 4 |
	keep := gridSnapshot{
		headers: []gridCell{cell("a"), cell("b")},
		rows:    [][]gridCell{{cell("3"), cell("4")}},
		aligns:  []inputs.ColumnAlign{inputs.ColumnAlignCenter, inputs.ColumnAlignRight},
	}
	got, ok := gridDeleteRow(structureGrid(), 0)
	if !ok {
		t.Fatal("delete row 0: ok = false, want true")
	}
	if gridText(got) != gridText(keep) {
		t.Errorf("delete row 0:\n got %q\nwant %q", gridText(got), gridText(keep))
	}

	// Deleting both body rows leaves a header-only table, and each delete
	// still reports true.
	headerOnly := gridSnapshot{
		headers: []gridCell{cell("a"), cell("b")},
		aligns:  []inputs.ColumnAlign{inputs.ColumnAlignCenter, inputs.ColumnAlignRight},
	}
	got, ok = gridDeleteRow(structureGrid(), 0)
	if !ok {
		t.Fatal("first delete: ok = false, want true")
	}
	got, ok = gridDeleteRow(got, 0)
	if !ok {
		t.Fatal("second delete: ok = false, want true")
	}
	if gridText(got) != gridText(headerOnly) {
		t.Errorf("delete both rows:\n got %q\nwant %q", gridText(got), gridText(headerOnly))
	}

	// row -1 promotes the first body row to the header (its cells unchanged):
	//	| 1 | 2 |
	//	| --- | ---: |
	//	| 3 | 4 |
	promoted := gridSnapshot{
		headers: []gridCell{cell("1"), cell("2")},
		rows:    [][]gridCell{{cell("3"), cell("4")}},
		aligns:  []inputs.ColumnAlign{inputs.ColumnAlignCenter, inputs.ColumnAlignRight},
	}
	got, ok = gridDeleteRow(structureGrid(), -1)
	if !ok {
		t.Fatal("promote header: ok = false, want true")
	}
	if gridText(got) != gridText(promoted) {
		t.Errorf("promote header:\n got %q\nwant %q", gridText(got), gridText(promoted))
	}

	// row -1 on a header-only grid: the caller removes the table.
	if _, ok := gridDeleteRow(headerOnly, -1); ok {
		t.Error("header-only grid: ok = true, want false")
	}
}

func TestGridStructure_DoesNotMutateInput(t *testing.T) {
	// A short aligns slice on purpose: padding the input's aligns in place
	// would show up as a length change the serialized text cannot (Auto and
	// a missing alignment both write "---").
	g := gridSnapshot{
		headers: []gridCell{cell("a"), cell("b")},
		rows: [][]gridCell{
			{cell("1"), cell("2")},
			{cell("3"), cell("4")},
		},
		aligns: []inputs.ColumnAlign{inputs.ColumnAlignCenter},
	}
	before := gridText(g)
	gridInsertRow(g, 1)
	gridInsertColumn(g, 0)
	gridDeleteRow(g, -1)
	gridDeleteColumn(g, 1)
	if after := gridText(g); after != before {
		t.Errorf("input grid text changed:\n got %q\nwant %q", after, before)
	}
	if len(g.aligns) != 1 {
		t.Errorf("len(g.aligns) = %d, want 1 (padding must not grow the input)", len(g.aligns))
	}
	if len(g.rows) != 2 || len(g.rows[0]) != 2 || len(g.rows[1]) != 2 {
		t.Errorf("input rows changed shape: %d rows of %d/%d cells", len(g.rows), len(g.rows[0]), len(g.rows[1]))
	}
	if g.headers[0].md != "a" || g.headers[1].md != "b" || g.rows[0][0].md != "1" || g.rows[1][1].md != "4" {
		t.Errorf("input cells changed: %q", gridText(g))
	}

	// The delete paths must not mutate the rows they hand out either.
	g2 := structureGrid()
	deleted, ok := gridDeleteRow(g2, 0)
	if !ok {
		t.Fatal("delete row 0: ok = false, want true")
	}
	deleted.headers[0] = cell("z")
	if g2.headers[0].md != "a" {
		t.Errorf("returned header aliases the input: g2.headers[0] = %q", g2.headers[0].md)
	}
}
