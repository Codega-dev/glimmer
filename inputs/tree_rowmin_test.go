package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestTree_ComboBoxRowFloorsOnWidgetMin is the vertical mirror of
// TestTree_CheckboxColumnFloorsOnWidgetMin: a dense row (small RowH) must not
// crush a control cell below the height the widget needs to render whole. A
// ComboBox trigger is a full form field, so its row floors on the trigger's
// intrinsic min height (Hints.Min.H); a text-only row stays free to sit in the
// dense RowH. Regression for the inspector's enum rows (Stepper / Text align)
// clipping their value text when squeezed into a 28dp property row.
func TestTree_ComboBoxRowFloorsOnWidgetMin(t *testing.T) {
	tt := NewTree("rowfloor")
	tt.SetColumns([]TreeColumn{{Title: "Field"}, {Title: "Value"}})
	// Zero vertical padding so the widget floor, not the row padding, decides
	// the height.
	tt.RowPadV = 0

	// A control-like cell that declares a tall intrinsic min (a real ComboBox
	// trigger does the same via its constructor; we pin an explicit value so the
	// test is deterministic regardless of the headless font's line height).
	const tallMin = 40
	tall := NewLabel("v-tall", "Outlined")
	tall.SetMinSize(0, tallMin)
	// Cells ride the rows through the source: the identity Row func serves
	// the same widget pointers on every page, so per-row cell identity —
	// what this test's floor reports key off — is stable sourced too.
	tt.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "Stepper", Label: "Stepper", Cells: []core.Widget{NewLabel("n-enum", "Stepper"), tall}},
		{Key: "Digits", Label: "Digits", Cells: []core.Widget{NewLabel("n-digits", "Digits"), NewLabel("v-digits", "3")}},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})

	if tallMin <= tt.RowHeightPx() {
		t.Fatalf("test needs the cell min (%d) above the baseline row (%d)", tallMin, tt.RowHeightPx())
	}

	rows := tt.VisibleNodes()
	tallIdx, textIdx := -1, -1
	for i, n := range rows {
		switch n.Label {
		case "Stepper":
			tallIdx = i
		case "Digits":
			textIdx = i
		}
	}
	if tallIdx < 0 || textIdx < 0 {
		t.Fatalf("rows not visible: tallIdx=%d textIdx=%d", tallIdx, textIdx)
	}

	// The row grows to at least the control cell's min height — never crushed.
	if got := tt.rowHOf(tallIdx); got < tallMin {
		t.Errorf("control-cell row height = %d, want >= %d (widget min); the row "+
			"crushed the control", got, tallMin)
	}
	// The text-only row stays at the baseline: a Label doesn't force it taller.
	if got := tt.rowHOf(textIdx); got != tt.RowHeightPx() {
		t.Errorf("text row height = %d, want %d (baseline); a soft text cell should "+
			"not inflate the row", got, tt.RowHeightPx())
	}
}
