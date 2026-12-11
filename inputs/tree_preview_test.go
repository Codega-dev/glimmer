package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestTreePreview_PopulatesColumnedTree(t *testing.T) {
	tr := NewTree("t")
	tr.SetColumns([]TreeColumn{
		{Title: "Field", ValueKind: "string"},
		{Title: "Done", ValueKind: "bool"},
	})

	// Drive through the Previewable seam the harness uses.
	core.PreviewTree(tr)

	rows := tr.VisibleNodes()
	if len(rows) != previewRowCount {
		t.Fatalf("Preview should add %d rows, got %d", previewRowCount, len(rows))
	}
	for i, row := range rows {
		if len(row.Cells) != 2 {
			t.Errorf("row %d: got %d cells, want 2", i, len(row.Cells))
		}
	}
	// The bool column's first cell reads type-appropriately, not a raw title.
	if got := previewSample(TreeColumn{ValueKind: "bool"}, 0); got != "Yes" {
		t.Errorf("bool sample row 0: got %q, want Yes", got)
	}
}

func TestTreePreview_Idempotent(t *testing.T) {
	tr := NewTree("t")
	tr.SetColumns([]TreeColumn{{Title: "Field", ValueKind: "string"}})

	core.PreviewTree(tr)
	first := len(tr.VisibleNodes())
	core.PreviewTree(tr)
	if got := len(tr.VisibleNodes()); got != first {
		t.Errorf("Preview not idempotent: %d rows after second call, want %d", got, first)
	}
}

func TestTreePreview_NoColumnsNoOp(t *testing.T) {
	tr := NewTree("t")
	tr.SetColumns(nil) // a genuine columnless (pure hierarchy) tree
	core.PreviewTree(tr)
	if got := len(tr.VisibleNodes()); got != 0 {
		t.Errorf("columnless Tree must be left untouched, got %d rows", got)
	}
}

func TestTreePreview_DatalessColumnPreviewsEmpty(t *testing.T) {
	tr := NewTree("t")
	tr.SetColumns([]TreeColumn{{Title: "Key"}, {Sizing: ColumnFixed, Width: 44}})

	core.PreviewTree(tr)

	rows := tr.VisibleNodes()
	if len(rows) != previewRowCount {
		t.Fatalf("Preview should add %d rows, got %d", previewRowCount, len(rows))
	}
	// Column 0's text lives in TreeNode.Label; Texts[0] is not the first
	// column's text by Tree convention, so read Label for it.
	if got := rows[0].Label; got != "Key 1" {
		t.Errorf("row 0 Label: got %q, want %q", got, "Key 1")
	}
	if got := rows[0].Texts[1]; got != "" {
		t.Errorf("row 0 second column: got %q, want empty", got)
	}
	if len(rows[0].Cells) != 2 {
		t.Errorf("row 0: got %d cells, want 2", len(rows[0].Cells))
	}
	for i, row := range rows {
		if got := row.Texts[1]; got != "" {
			t.Errorf("row %d: second column previews %q, want empty", i, got)
		}
	}
}

func TestPreviewSample_Fallbacks(t *testing.T) {
	tests := []struct {
		name string
		col  TreeColumn
		want string
	}{
		{"data-less column", TreeColumn{}, ""},
		{"data-less sized column", TreeColumn{Sizing: ColumnFixed, Width: 44}, ""},
		{"titled column", TreeColumn{Title: "Key"}, "Key 1"},
		{"untitled column with Field", TreeColumn{Field: "name"}, "Sample 1"},
		{"column with CellTemplate", TreeColumn{CellTemplate: &CellTemplate{Widget: "Button"}}, "Sample 1"},
		{"bool ValueKind", TreeColumn{ValueKind: "bool"}, "Yes"},
		{"number ValueKind", TreeColumn{ValueKind: "number"}, "10"},
		{"ValueIcons column", TreeColumn{ValueIcons: []ValueIcon{{Value: "open"}}}, "open"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := previewSample(tc.col, 0); got != tc.want {
				t.Errorf("previewSample row 0: got %q, want %q", got, tc.want)
			}
		})
	}
}
