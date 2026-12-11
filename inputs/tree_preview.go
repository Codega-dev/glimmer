package inputs

import (
	"fmt"
	"strconv"

	"github.com/ricochet2200/glimmer/core"
)

// previewRowCount is how many placeholder rows Preview synthesizes — enough to
// show the Tree's populated shape (row height, column widths, overflow) without
// dominating a design-time canvas.
const previewRowCount = 3

// Preview fills an unpopulated, columned Tree with a few placeholder rows so
// the host and the validation harness see its bound shape rather than an
// empty frame. It reads the column schema (ValueKind) to make each cell's
// sample text type-appropriate. No-op once the Tree already holds rows, and
// no-op with no columns — so a plain hierarchy Tree the author populates
// itself is left untouched. A column that names no data previews as an empty
// cell. Rows publish through a throwaway SliceSource:
// preview content is data like any other, and a later real binding replaces
// it wholesale via SetSource.
//
// This is the Previewable seam (core.PreviewTree drives it); NewTable and
// NewList return *Tree, so all three widgets get it from this one method.
func (tt *Tree) Preview() {
	if tt.source != nil {
		// A bound tree's rows arrive from its binding (possibly still in
		// flight); seeding preview content would mask real data behind
		// placeholders. Preview runs on unbound host trees only.
		return
	}
	if len(tt.VisibleNodes()) > 0 {
		return
	}
	if len(tt.columns) == 0 {
		return
	}
	items := make([]Row, 0, previewRowCount)
	for i := 0; i < previewRowCount; i++ {
		cells := make([]core.Widget, len(tt.columns))
		texts := make([]string, len(tt.columns))
		rec := map[string]any{}
		for j, c := range tt.columns {
			s := previewSample(c, i)
			cells[j] = NewLabel(fmt.Sprintf("%s-preview-%d-%d", tt.ID(), i, j), s)
			texts[j] = s
			if c.Field != "" {
				rec[c.Field] = s
			}
		}
		items = append(items, Row{
			Key:    RowKey("preview#" + strconv.Itoa(i)),
			Label:  previewSample(tt.columns[0], i),
			Texts:  texts,
			Record: rec,
			Cells:  cells,
		})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
}

// previewSample returns type-appropriate placeholder text for one cell, keyed
// off the column's declared ValueKind so a bool column reads Yes/No, a number
// reads a number, and so on. A column with ValueIcons cycles through the
// entries' Values, so a data-less designer Tree shows the icons it is set up
// with. Fallback order: the column title ("<Title> <n>"), then "Sample <n>"
// for an untitled column that still names data (a Field, a ValueKind, a
// CellTemplate or ValueIcons), then "" for a column that names no data —
// an action column the page fills.
func previewSample(c TreeColumn, row int) string {
	if len(c.ValueIcons) > 0 {
		n := len(c.ValueIcons)
		// A chip column with fewer than three entries also previews an
		// unmapped value, so the neutral chip is visible on the canvas.
		if c.ValueStyle == ValueStyleChip && n < 3 {
			if i := row % (n + 1); i < n {
				return c.ValueIcons[i].Value
			}
			return "other"
		}
		return c.ValueIcons[row%n].Value
	}
	// ValueIcons is empty here, so a column with no Title, Field, ValueKind
	// or CellTemplate names no data: there is nothing to sample — it is an
	// action column the page fills.
	if c.Title == "" && c.Field == "" && c.ValueKind == "" && c.CellTemplate == nil {
		return ""
	}
	switch c.ValueKind {
	case "bool":
		if row%2 == 0 {
			return "Yes"
		}
		return "No"
	case "number":
		return fmt.Sprintf("%d", (row+1)*10)
	case "enum":
		return fmt.Sprintf("Option %c", 'A'+row)
	default:
		if c.Title != "" {
			return fmt.Sprintf("%s %d", c.Title, row+1)
		}
		return fmt.Sprintf("Sample %d", row+1)
	}
}
