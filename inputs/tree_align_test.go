package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestEffectiveAlignAutoByColumn(t *testing.T) {
	if ColumnAlign(0) != ColumnAlignAuto {
		t.Fatalf("ColumnAlign(0) = %v, want ColumnAlignAuto", ColumnAlign(0))
	}
	tmpl := &CellTemplate{}
	for _, tc := range []struct {
		name string
		col  TreeColumn
		want ColumnAlign
	}{
		{"zero", TreeColumn{}, ColumnAlignLeft},
		{"celltype number", TreeColumn{CellType: "number"}, ColumnAlignRight},
		{"celltype NumberInput", TreeColumn{CellType: "NumberInput"}, ColumnAlignRight},
		{"valuekind number", TreeColumn{ValueKind: "number"}, ColumnAlignRight},
		{"valuekind currency", TreeColumn{ValueKind: "currency"}, ColumnAlignRight},
		{"label valuekind number", TreeColumn{CellType: "Label", ValueKind: "number"}, ColumnAlignRight},
		{"edit number", TreeColumn{Editor: CellEditor{Kind: EditNumber}}, ColumnAlignRight},
		{"explicit left wins", TreeColumn{CellType: "number", Align: ColumnAlignLeft}, ColumnAlignLeft},
		{"explicit center wins", TreeColumn{CellType: "number", Align: ColumnAlignCenter}, ColumnAlignCenter},
		{"template", TreeColumn{ValueKind: "number", CellTemplate: tmpl}, ColumnAlignLeft},
		{"value icons", TreeColumn{ValueKind: "number", ValueIcons: []ValueIcon{{}}}, ColumnAlignLeft},
		{"text parts", TreeColumn{ValueKind: "number", TextParts: []TextPart{{}}}, ColumnAlignLeft},
		{"slider", TreeColumn{CellType: "Slider", ValueKind: "number"}, ColumnAlignLeft},
		{"string", TreeColumn{ValueKind: "string"}, ColumnAlignLeft},
	} {
		got := tc.col.EffectiveAlign()
		if got != tc.want {
			t.Errorf("%s: EffectiveAlign = %v, want %v", tc.name, got, tc.want)
		}
		if got == ColumnAlignAuto {
			t.Errorf("%s: EffectiveAlign returned Auto", tc.name)
		}
	}
}

// alignTree is a flat static table whose Qty column is a "number" column
// with Align left at its zero value (Auto).
func alignTree() (*Tree, *TreeNode) {
	tt := NewTree("align")
	tt.SetColumns([]TreeColumn{
		{Title: "Item", Field: "item"},
		{Title: "Qty", Field: "qty", CellType: "number", Sortable: true, Aggregate: AggregateSum},
	})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowTotals = true
	row := &TreeNode{Label: "Chair", Record: map[string]any{"item": "Chair", "qty": 2}}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		row,
		{Label: "Desk", Record: map[string]any{"item": "Desk", "qty": 15}},
	}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	return tt, row
}

// colRight returns column col's right edge in the header strip.
func colRight(tt *Tree, col int) int {
	widths := tt.columnWidths()
	return tt.columnLeftW(widths, col) + widths[col]
}

func TestAutoNumberColumnRightAligns(t *testing.T) {
	gridTheme(t)
	tt, row := alignTree()
	want := colRight(tt, 1) - tt.cellPad()

	cell := tt.cellFor(row, 1)
	if cell == nil {
		t.Fatal("no body cell for the Qty column")
	}
	b := cell.Bounds()
	if got := b.X + b.W; got != want {
		t.Errorf("body cell right edge = %d, want column right - cellPad = %d", got, want)
	}

	tt.Layout(tt.Bounds())
	lbl := tt.totals.cells[1]
	if lbl == nil {
		t.Fatal("no totals label for the Qty column")
	}
	if lbl.Text != "17" {
		t.Errorf("totals text = %q, want 17", lbl.Text)
	}
	lb := lbl.Bounds()
	if got := lb.X + lb.W; got != want {
		t.Errorf("totals right edge = %d, want %d (flush with the body)", got, want)
	}

	// The header title ends at the same x: the hit rect's right edge is the
	// title's right edge for a right-aligned column.
	hit := tt.sortHitRect(1)
	if got := hit.X + hit.W; got != want {
		t.Errorf("header title right edge = %d, want %d", got, want)
	}
}

func TestRightAlignedSortCaretIsPaintedAndClickable(t *testing.T) {
	prev := theme.Active()
	primary := color.RGBA{R: 0xd0, G: 0x20, B: 0x40, A: 0xff}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary:          primary,
		OnSurface:        color.RGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff},
		Surface:          color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
	}, Icons: material.Set})
	t.Cleanup(func() { theme.SetTheme(prev) })

	tt, _ := alignTree()
	tt.SortColumn = 1
	tt.SortDir = SortAsc
	tt.Layout(tt.Bounds())

	hit := tt.sortHitRect(1)
	title := measureSubheaderText("Qty")
	titleX := hit.X + hit.W - title
	widths := tt.columnWidths()
	colX := tt.columnLeftW(widths, 1)
	if hit.X < colX {
		t.Errorf("sort hit rect starts at %d, left of the column at %d", hit.X, colX)
	}

	s := canvas.NewCPUSurface(tt.Bounds().W, tt.Bounds().H)
	tt.Draw(s)
	img := s.Image()
	minX, maxX := -1, -1
	for y := hit.Y; y < hit.Y+hit.H; y++ {
		for x := colX; x < colX+widths[1]; x++ {
			c := img.RGBAAt(x, y)
			if c.R > 0x90 && c.G < 0x60 && c.B < 0x80 && c.R > c.B {
				if minX < 0 || x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if minX < 0 {
		t.Fatal("no Primary caret pixels painted in the sorted Qty column header")
	}
	if maxX >= titleX {
		t.Errorf("caret pixels reach x=%d; want them left of the title at %d", maxX, titleX)
	}
	if minX < hit.X || maxX >= hit.X+hit.W {
		t.Errorf("caret pixels span [%d,%d], outside the sort hit rect [%d,%d)", minX, maxX, hit.X, hit.X+hit.W)
	}
	if titleX < hit.X || titleX+title > hit.X+hit.W {
		t.Errorf("title [%d,%d) is not inside the sort hit rect [%d,%d)", titleX, titleX+title, hit.X, hit.X+hit.W)
	}
}

func TestColumnMenuTicksEffectiveAlign(t *testing.T) {
	gridTheme(t)
	tt, _ := alignTree()
	tt.ShowColumnAlign = true
	ticked := map[string]bool{}
	for _, it := range tt.buildColumnMenuItems(1) {
		if it.IconName == theme.IconCheck {
			ticked[it.Label] = true
		}
	}
	if !ticked["Align right"] || ticked["Align left"] || ticked["Align center"] {
		t.Errorf("ticked items = %v, want only Align right for an Auto number column", ticked)
	}
	if tt.Columns()[1].Align != ColumnAlignAuto {
		t.Errorf("building the menu changed Align to %v", tt.Columns()[1].Align)
	}
}
