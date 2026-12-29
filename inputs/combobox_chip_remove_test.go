package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// editableMultiCombo is an Autocomplete multi with three values picked — the
// filter editor's "is any of / is none of" value segment.
func editableMultiCombo(t *testing.T) (*ComboBox, *comboChipAdornment) {
	t.Helper()
	chipTestTheme(t)
	cb := NewComboBox("chipremove", []string{"Requirement", "Test", "Bug"})
	cb.SetComboVariant(ComboAutocomplete)
	cb.Multiple = true
	cb.SetValues([]string{"Requirement", "Test", "Bug"})
	adorn := chipAdorn(t, cb)
	if len(adorn.chips) != 3 {
		t.Fatalf("want 3 selection chips, got %d", len(adorn.chips))
	}
	return cb, adorn
}

func centreOf(r render.Rect) render.Point { return render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// relayout re-runs the combo's Measure + Layout at its natural size, as the
// frame after a hover-driven Repaint would.
func relayout(cb *ComboBox) {
	sz := cb.Measure(render.Constraints{})
	cb.Layout(render.Rect{W: sz.W, H: sz.H})
}

// hoverChip moves the pointer onto chip i's body and relayouts.
func hoverChip(cb *ComboBox, adorn *comboChipAdornment, i int) {
	b := adorn.chips[i].Bounds()
	adorn.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: b.X + 2, Y: b.Y + b.H/2}})
	relayout(cb)
}

// TestComboSelectionChipDeleteOnHover verifies no chip reserves a ✕ slot: the
// hovered chip alone grows a ✕ (widening, shifting the chips after it) and
// shrinks back when the pointer leaves.
func TestComboSelectionChipDeleteOnHover(t *testing.T) {
	cb, adorn := editableMultiCombo(t)
	w1 := adorn.chips[1].Bounds().W
	x2 := adorn.chips[2].Bounds().X
	for i, c := range adorn.chips {
		if c.Deletable {
			t.Errorf("chip %d should carry no ✕ until hovered", i)
		}
	}
	hoverChip(cb, adorn, 1)
	for i, c := range adorn.chips {
		if want := i == 1; c.Deletable != want {
			t.Errorf("hovering chip 1: chip %d Deletable = %v, want %v", i, c.Deletable, want)
		}
	}
	if got := adorn.chips[1].Bounds().W; got <= w1 {
		t.Errorf("hovered chip width = %d, want wider than %d (its ✕ takes room)", got, w1)
	}
	if got := adorn.chips[2].Bounds().X; got <= x2 {
		t.Errorf("chip after the hovered one at x=%d, want shifted right of %d", got, x2)
	}
	adorn.OnHover(&core.HoverEvent{Entered: false})
	relayout(cb)
	for i, c := range adorn.chips {
		if c.Deletable {
			t.Errorf("after leaving, chip %d should drop its ✕", i)
		}
	}
	if got := adorn.chips[1].Bounds().W; got != w1 {
		t.Errorf("after leaving, chip 1 width = %d, want it back to %d", got, w1)
	}
	if got := adorn.chips[2].Bounds().X; got != x2 {
		t.Errorf("after leaving, chip 2 at x=%d, want back at %d", got, x2)
	}
}

// TestComboSelectionChipDeleteRemovesOneValue verifies a press on one chip's ✕
// removes only that value and publishes the remaining set.
func TestComboSelectionChipDeleteRemovesOneValue(t *testing.T) {
	cb, adorn := editableMultiCombo(t)
	var got []string
	cb.SubscribeMultiChanged(func(v []string) { got = v })

	hoverChip(cb, adorn, 1)
	x := centreOf(adorn.chips[1].deleteRect())
	adorn.OnMouseMove(&core.MouseMoveEvent{Pos: x})
	if !adorn.chips[1].hotDelete {
		t.Errorf("pointer on chip 1's ✕ should mark it hot")
	}
	down := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: x}
	adorn.OnMouseDown(down)
	if !down.Handled {
		t.Errorf("a press on a chip's ✕ should be handled (not open the list)")
	}
	want := []string{"Requirement", "Bug"}
	if !reflect.DeepEqual(cb.Values(), want) {
		t.Errorf("Values = %v, want %v", cb.Values(), want)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MultiChanged = %v, want %v", got, want)
	}
}

// TestComboSelectionChipBodyPressBubbles verifies a press on a chip's label
// (not its ✕) removes nothing and stays unhandled for the trigger.
func TestComboSelectionChipBodyPressBubbles(t *testing.T) {
	cb, adorn := editableMultiCombo(t)
	b := adorn.chips[0].Bounds()
	down := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: b.X + 2, Y: b.Y + b.H/2}}
	adorn.OnMouseDown(down)
	if down.Handled {
		t.Errorf("a press on a chip body should bubble to the trigger")
	}
	if len(cb.Values()) != 3 {
		t.Errorf("a body press removed a value: %v", cb.Values())
	}
}

// TestComboSelectionChipsDropClearAll verifies a Clearable combo whose chips
// carry the selection reserves no field-wide clear ✕ — the chips remove their
// own values instead.
func TestComboSelectionChipsDropClearAll(t *testing.T) {
	cb, _ := editableMultiCombo(t)
	if !cb.Clearable {
		t.Fatalf("Autocomplete should default Clearable")
	}
	if cb.clearsAll() {
		t.Errorf("chips carry the selection: the clear-all ✕ should not apply")
	}
	if w := cb.trailingAdorn.Measure(render.Constraints{}).W; w != comboChevronSize() {
		t.Errorf("trailing adornment width = %d, want the chevron alone (%d)", w, comboChevronSize())
	}
	if r := cb.trailingAdorn.clearRect(); r.W != 0 {
		t.Errorf("clearRect = %+v, want empty", r)
	}
}

// TestComboSelectionChipsDisabledNotRemovable verifies a disabled combo's
// chips reveal no ✕ and a press where one would be removes nothing.
func TestComboSelectionChipsDisabledNotRemovable(t *testing.T) {
	cb, adorn := editableMultiCombo(t)
	hoverChip(cb, adorn, 0)
	x := centreOf(adorn.chips[0].deleteRect())
	cb.Trigger().SetEnabled(false)
	relayout(cb)
	if adorn.chips[0].Deletable {
		t.Errorf("disabling under the pointer should drop the revealed ✕")
	}
	adorn.OnMouseMove(&core.MouseMoveEvent{Pos: x})
	if adorn.chips[0].Deletable {
		t.Errorf("disabled: hover should not reveal the ✕")
	}
	adorn.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: x})
	if len(cb.Values()) != 3 {
		t.Errorf("disabled: press removed a value: %v", cb.Values())
	}
}
