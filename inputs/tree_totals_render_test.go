package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

var totalsRenderRect = render.Rect{X: 0, Y: 0, W: 480, H: 260}

// totalsRenderTree is an Item / Qty / Amount table whose first row's Amount
// reads "1240.00" and whose Amount total reads the same string, so the body
// cell and the totals cell render one text in regular and bold weight.
func totalsRenderTree() *inputs.Tree {
	tt := inputs.NewTree("totals-render")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.CellTruncate = inputs.TruncateEllipsis
	tt.ShowTotals = true
	tt.SetColumns([]inputs.TreeColumn{
		{Title: "Item", Field: "item"},
		{Title: "Qty", Field: "qty", Sizing: inputs.ColumnContent, Aggregate: inputs.AggregateSum},
		{Title: "Amount", Field: "amount", Sizing: inputs.ColumnContent, Aggregate: inputs.AggregateSum},
	})
	rows := []inputs.Row{
		{Key: "a", Label: "Standing desk", Record: map[string]any{"item": "Standing desk", "qty": 1, "amount": "1240.00"}},
		{Key: "b", Label: "Sample", Record: map[string]any{"item": "Sample", "qty": 0, "amount": "0.00"}},
	}
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: rows,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	tt.Layout(totalsRenderRect)
	return tt
}

// totalsChanDiff is the largest per-channel difference between a and b.
func totalsChanDiff(a, b color.RGBA) int {
	d := 0
	for _, p := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
		v := int(p[0]) - int(p[1])
		if v < 0 {
			v = -v
		}
		if v > d {
			d = v
		}
	}
	return d
}

// totalsInk counts the pixels of r in img that stand clearly off bg: the
// glyph coverage of the text drawn there.
func totalsInk(img *image.RGBA, r image.Rectangle, bg color.RGBA) int {
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if totalsChanDiff(img.RGBAAt(x, y), bg) > 96 {
				n++
			}
		}
	}
	return n
}

// TestTotalsRender checks the totals band on the CPU canvas in both themes:
// its fill is SurfaceLow, the pixel row at its top is the OutlineVariant
// rule, and its value is bold — the same string covers more pixels in the
// band than in the body cell above it.
func TestTotalsRender(t *testing.T) {
	for _, tc := range []struct {
		name string
		th   *theme.Theme
	}{{"light", themes.Light()}, {"dark", themes.Dark()}} {
		t.Run(tc.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(tc.th)
			t.Cleanup(func() { theme.SetTheme(prev) })
			tok := theme.Active().Tokens

			tt := totalsRenderTree()
			s := canvas.NewCPUSurface(totalsRenderRect.Right()+8, totalsRenderRect.Bottom()+8)
			tt.Draw(s)
			img := s.Image()

			b := tt.Bounds()
			rowH := tt.RowHeightPx()
			bandY := b.Bottom() - rowH
			widths := tt.ColumnWidths()
			qtyX := b.X + widths[0]
			amountX := qtyX + widths[1]

			// The fill, sampled in the Item cell right of the caption.
			fillAt := img.RGBAAt(qtyX-4, bandY+rowH/2)
			if d := totalsChanDiff(fillAt, tok.SurfaceLow); d > 1 {
				t.Fatalf("band fill = %v, want SurfaceLow %v (±1, off by %d)", fillAt, tok.SurfaceLow, d)
			}
			ruleAt := img.RGBAAt(qtyX-4, bandY)
			if d := totalsChanDiff(ruleAt, tok.OutlineVariant); d > 2 {
				t.Fatalf("band top rule = %v, want OutlineVariant %v (±2, off by %d)", ruleAt, tok.OutlineVariant, d)
			}
			// One pixel under the rule is the fill again: the rule is 1px.
			if under := img.RGBAAt(qtyX-4, bandY+1); totalsChanDiff(under, tok.SurfaceLow) > 1 {
				t.Fatalf("pixel under the rule = %v, want SurfaceLow %v (a 1px rule)", under, tok.SurfaceLow)
			}

			// "1240.00" in the first body row's Amount cell and in the band.
			cy, ok := tt.RowCenterY(0)
			if !ok {
				t.Fatal("row 0 has no centre")
			}
			bodyCell := image.Rect(amountX+1, cy-rowH/2+1, amountX+widths[2]-1, cy+rowH/2-1)
			bandCell := image.Rect(amountX+1, bandY+2, amountX+widths[2]-1, b.Bottom()-2)
			bodyBg := img.RGBAAt(bodyCell.Min.X+1, bodyCell.Min.Y+1)
			bodyInk := totalsInk(img, bodyCell, bodyBg)
			bandInk := totalsInk(img, bandCell, tok.SurfaceLow)
			if bodyInk == 0 {
				t.Fatal("no text found in the body's Amount cell")
			}
			if bandInk*10 < bodyInk*11 {
				t.Fatalf("band value ink %d vs body ink %d for the same string: want the bold total at least 10%% heavier", bandInk, bodyInk)
			}
		})
	}
}
