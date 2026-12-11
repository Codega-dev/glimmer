package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestTree_CellFitAcrossWidthsAndTextShapes sweeps the cell-fit invariant over
// many text shapes and layout widths. The single-case regression tests pin the
// shapes that were actually reported; this one guards the space around them,
// because whether a wrap lands on a boundary depends on the text and the width
// together — a fix verified against one string proves very little.
//
// Skipped under -short: it builds a few thousand trees. The -short stand-in
// is TestTree_WrappedCellFitsTheRowItWasMeasuredFor, which asserts the same
// assertCellsFitTheirRows invariant over the reported shapes and widths.
func TestTree_CellFitAcrossWidthsAndTextShapes(t *testing.T) {
	if testing.Short() {
		t.Skip("exhaustive cell-fit sweep; -short stand-in TestTree_WrappedCellFitsTheRowItWasMeasuredFor keeps the same assertCellsFitTheirRows assertions")
	}
	words := strings.Fields("The conformance rule raw-color reports a violation pages/wiki.glimmer.go:40 " +
		"literal color.RGBA{R: 0x..} pull from theme.Active().Tokens.* or a per-widget Style table " +
		"CLAUDE.md garnish must not draw render.DrawElevationShadowRounded compose glimmer widgets " +
		"if an affordance needs painting add the widget to glimmer materialized and laid out at 1000x700")

	for seed := 0; seed < 48; seed++ {
		n := 6 + (seed*7)%40
		start := (seed * 13) % (len(words) - 1)
		parts := make([]string, 0, n)
		for i := 0; i < n; i++ {
			parts = append(parts, words[(start+i)%len(words)])
		}
		desc := strings.Join(parts, " ")
		if seed%3 == 0 {
			// Every third shape carries a blank line, like a real two-paragraph
			// description: a hard break makes the widest line narrower than the
			// wrap width, which is where measured and painted widths diverge.
			desc = strings.Join(parts[:n/2], " ") + "\n\n" + strings.Join(parts[n/2:], " ")
		}
		name := strings.Join(parts[:3+seed%5], " ")

		for _, w := range []int{380, 480, 600, 720, 900, 1100, 1260, 1400} {
			tt := NewTree("sweep")
			tt.SetColumns([]TreeColumn{
				{Title: "Name", Editor: CellEditor{Kind: EditText}},
				{Title: "Description", Editor: CellEditor{Kind: EditText}},
				{Title: "Severity", Editor: CellEditor{Kind: EditText}},
				{Title: "Assignee", Editor: CellEditor{Kind: EditText}},
			})
			tt.SuppressHierarchy = true
			tt.HideRoot = true
			tt.SetSource(&SliceSource[Row]{
				Items: []Row{{Key: "row", Label: name, Texts: []string{name, desc, "blocking", "Rick"}}},
				Key:   func(r Row) RowKey { return r.Key },
				Row:   func(r Row) Row { return r },
			})
			tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: 600})
			assertCellsFitTheirRows(t, tt, "sweep seed "+itoaForMsg(seed)+" width "+itoaForMsg(w))
			if t.Failed() {
				t.Fatalf("stopping the sweep at the first failing shape\n  name=%q\n  desc=%q", name, desc)
			}
		}
	}
}
