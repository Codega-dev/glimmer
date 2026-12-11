package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestSubheader_HeightIgnoresColumnZeroWidth pins the subheader height fix:
// a subheader paints as one Title line across the full row (drawRowRange), so
// its height must equal the header strip's (one Title line plus RowPadV) and
// never depend on column 0's width — even for a label that would wrap to many
// lines in a narrow column.
//
// (The plan asks for themes.Light() here, as other Tree tests that need real
// text metrics use it; this file stays in package inputs so it can reach the
// unexported rowHOf, and package inputs cannot import themes — that would
// close an import cycle, since themes blank-imports inputs. Text measurement
// is theme-independent, so the ambient theme still gives real metrics and
// the narrow-column wrap reproduces exactly as described.)
func TestSubheader_HeightIgnoresColumnZeroWidth(t *testing.T) {
	build := func(id string, col0Width int, subLabel string) *Tree {
		tt := NewTree(id)
		tt.HideRoot = true
		tt.SuppressHierarchy = true
		tt.SetColumns([]TreeColumn{
			{Title: "Name", Sizing: ColumnFixed, Width: col0Width},
			{Title: "Status"},
			{Title: "Age", Sizing: ColumnFixed, Width: 80},
		})
		tt.SetSource(&SliceSource[Row]{Items: []Row{
			{Key: "sub", Label: subLabel, Subheader: true},
			{Key: "a", Label: "a"},
			{Key: "b", Label: "b"},
		}, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
		tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 600})
		return tt
	}

	const label = "November 2026 upcoming and overdue"

	narrow := build("sub-h-narrow", 40, label)
	wide := build("sub-h-wide", 200, label)

	if got, want := narrow.rowHOf(0), narrow.headerH(); got != want {
		t.Errorf("narrow col 0: subheader height = %d, want header height %d", got, want)
	}
	if got, want := wide.rowHOf(0), wide.headerH(); got != want {
		t.Errorf("wide col 0: subheader height = %d, want header height %d", got, want)
	}
	if narrow.rowHOf(0) != wide.rowHOf(0) {
		t.Errorf("subheader height depends on column 0 width: %d (col0=40) vs %d (col0=200)",
			narrow.rowHOf(0), wide.rowHOf(0))
	}

	long := build("sub-h-long", 40, strings.Repeat("a ", 100))
	if got, want := long.rowHOf(0), long.headerH(); got != want {
		t.Errorf("200-char label: subheader height = %d, want header height %d", got, want)
	}
}
