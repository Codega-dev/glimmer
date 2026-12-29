package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestComboClearableDefaultPerVariant verifies the MUI-parity default: editable
// variants are clearable, plain Select is not, both set via SetComboVariant.
func TestComboClearableDefaultPerVariant(t *testing.T) {
	c := NewComboBox("c", []string{"a", "b"})
	if c.Clearable {
		t.Error("Select should default Clearable=false")
	}
	c.SetComboVariant(ComboAutocomplete)
	if !c.Clearable {
		t.Error("Autocomplete should default Clearable=true")
	}
	c.SetComboVariant(ComboFreeSolo)
	if !c.Clearable {
		t.Error("FreeSolo should default Clearable=true")
	}
	c.SetComboVariant(ComboSelect)
	if c.Clearable {
		t.Error("Select should default Clearable=false")
	}
}

// TestComboClearSelectionResetsAndFires verifies the clear path: it empties the
// selection, blanks the trigger, and fires Changed with an empty event.
func TestComboClearSelectionResetsAndFires(t *testing.T) {
	c := NewComboBox("c", []string{"Alpha", "Beta"})
	c.SetComboVariant(ComboAutocomplete) // editable + clearable
	var got []ComboChangeEvent
	c.SubscribeChanged(func(ev ComboChangeEvent) { got = append(got, ev) })

	c.SetSelected(1, true)
	if !c.hasSelection() {
		t.Fatal("expected a selection after SetSelected")
	}
	if c.Trigger().Text() != "Beta" {
		t.Fatalf("trigger after SetSelected = %q, want Beta", c.Trigger().Text())
	}

	c.ClearSelection()
	if c.hasSelection() {
		t.Error("expected no selection after ClearSelection")
	}
	if c.Selected != -1 {
		t.Errorf("Selected = %d, want -1", c.Selected)
	}
	if c.Trigger().Text() != "" {
		t.Errorf("trigger after clear = %q, want empty", c.Trigger().Text())
	}
	if len(got) != 1 || got[0].Value != "" || got[0].Index != -1 {
		t.Errorf("expected one empty Changed event, got %+v", got)
	}
}

// TestComboClearSelectionNoopWhenEmpty verifies clearing an empty combo does
// nothing (no spurious Changed).
func TestComboClearSelectionNoopWhenEmpty(t *testing.T) {
	c := NewComboBox("c", []string{"a"})
	c.Clearable = true
	c.ClearSelection() // fresh Select defaults to index 0; this clears it
	fired := 0
	c.SubscribeChanged(func(ComboChangeEvent) { fired++ })
	c.ClearSelection() // now empty — must be a no-op
	if fired != 0 {
		t.Errorf("ClearSelection on an empty combo should not fire Changed (fired %d)", fired)
	}
}

// TestComboTrailingClearClick verifies a mouse-down on the ✕ region of the
// trailing adornment clears the selection and marks the event handled (so it
// doesn't fall through to open/close). The adornment owns this click because it
// is the deepest widget under the ✕.
func TestComboTrailingClearClick(t *testing.T) {
	c := NewComboBox("c", []string{"Alpha", "Beta"})
	c.SetComboVariant(ComboAutocomplete) // editable + Clearable
	c.SetSelected(1, true)
	if !c.hasSelection() {
		t.Fatal("expected a selection before clicking clear")
	}
	// Lay out the adornment so clearRect is valid.
	c.trailingAdorn.Layout(render.Rect{X: 100, Y: 0, W: 2*comboChevronSize() + comboClearGap(), H: comboChevronSize()})
	cr := c.trailingAdorn.clearRect()
	if cr.W == 0 {
		t.Fatal("clearRect is empty — Clearable not set?")
	}

	ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: cr.X + cr.W/2, Y: cr.Y + cr.H/2}}
	c.trailingAdorn.OnMouseDown(ev)

	if !ev.Handled {
		t.Error("clear click should be handled")
	}
	if c.hasSelection() {
		t.Error("selection should be cleared after clicking the ✕")
	}
}

// TestComboTrailingReservesClearSlot verifies a Clearable combo widens its
// trailing adornment to reserve the ✕ slot (so toggling a selection never
// relayouts the field).
func TestComboTrailingReservesClearSlot(t *testing.T) {
	c := NewComboBox("c", []string{"a"})
	base := c.trailingAdorn.Measure(render.Constraints{}).W
	c.Clearable = true
	withClear := c.trailingAdorn.Measure(render.Constraints{}).W
	if withClear <= base {
		t.Errorf("Clearable should widen the trailing adornment: %d -> %d", base, withClear)
	}
}
