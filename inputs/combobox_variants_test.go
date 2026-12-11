package inputs_test

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/cmd/widget-shots/comboboxshots"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestComboBoxVariants exercises every ComboBox shot factory from
// cmd/widget-shots/comboboxshots and asserts the widget's observable
// state matches the variant's intent. Mirrors the Tree / NumberInput /
// TextInput layered approach: cheap state assertions in the fast loop,
// visual verification via the widget-shots binary + the
// docs/combobox-verification.md reviewer doc.
func TestComboBoxVariants(t *testing.T) {
	for _, shot := range comboboxshots.All() {
		shot := shot
		t.Run(shot.Name, func(t *testing.T) {
			cb := shot.Make()
			cb.Layout(render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H})
			checkComboBoxVariantState(t, shot.Name, cb)
		})
	}
}

func checkComboBoxVariantState(t *testing.T, name string, cb *inputs.ComboBox) {
	t.Helper()
	switch name {
	case "combobox-closed-default":
		if cb.Expanded() {
			t.Errorf("Expanded: want false (closed)")
		}
		if cb.Selected != 0 {
			t.Errorf("Selected: want 0, got %d", cb.Selected)
		}
		if cb.Multiple {
			t.Errorf("Multiple: want false")
		}
		if len(cb.Options()) != 3 {
			t.Errorf("Options: want 3, got %d", len(cb.Options()))
		}
		if cb.Trigger().Label() == "" {
			t.Errorf("Trigger().Label: want non-empty (floating label)")
		}
		if cb.Trigger().HelperText() == "" {
			t.Errorf("Trigger().HelperText: want non-empty")
		}

	case "combobox-closed-selected":
		if cb.Selected != 2 {
			t.Errorf("Selected: want 2, got %d", cb.Selected)
		}
		if cb.Expanded() {
			t.Errorf("Expanded: want false")
		}

	case "combobox-closed-empty-selection":
		if cb.Selected != -1 {
			t.Errorf("Selected: want -1, got %d", cb.Selected)
		}
		if len(cb.Selection()) != 0 {
			t.Errorf("Selection(): want empty, got %v", cb.Selection())
		}

	case "combobox-open":
		if !cb.Expanded() {
			t.Errorf("Expanded: want true")
		}
		if cb.Selected != 0 {
			t.Errorf("Selected: want 0, got %d", cb.Selected)
		}

	case "combobox-open-selected":
		if !cb.Expanded() {
			t.Errorf("Expanded: want true")
		}
		if cb.Selected != 1 {
			t.Errorf("Selected: want 1, got %d", cb.Selected)
		}

	case "combobox-multi-closed-empty":
		if !cb.Multiple {
			t.Errorf("Multiple: want true")
		}
		if len(cb.Selection()) != 0 {
			t.Errorf("Selection(): want empty, got %v", cb.Selection())
		}
		if cb.Trigger().Label() == "" {
			t.Errorf("Trigger().Label: want non-empty (label sits in value area when empty)")
		}

	case "combobox-multi-closed-several":
		if !cb.Multiple {
			t.Errorf("Multiple: want true")
		}
		sel := cb.Selection()
		if len(sel) != 3 || sel[0] != 0 || sel[1] != 1 || sel[2] != 2 {
			t.Errorf("Selection(): want [0 1 2], got %v", sel)
		}

	case "combobox-multi-open":
		if !cb.Multiple {
			t.Errorf("Multiple: want true")
		}
		if !cb.Expanded() {
			t.Errorf("Expanded: want true")
		}
		sel := cb.Selection()
		if len(sel) != 2 || sel[0] != 0 || sel[1] != 2 {
			t.Errorf("Selection(): want [0 2], got %v", sel)
		}

	case "combobox-multi-open-all":
		if !cb.Multiple || !cb.Expanded() {
			t.Errorf("want Multiple+Expanded")
		}
		if len(cb.Selection()) != len(cb.Options()) {
			t.Errorf("Selection(): want all %d picked, got %v", len(cb.Options()), cb.Selection())
		}

	case "combobox-chip-icon":
		if len(cb.Chips) != 1 {
			t.Fatalf("Chips: want len 1, got %d", len(cb.Chips))
		}
		if cb.Chips[0].IconName == "" {
			t.Errorf("Chips[0].IconName: want non-empty")
		}
		if cb.Chips[0].Text != "" {
			t.Errorf("Chips[0].Text: want empty, got %q", cb.Chips[0].Text)
		}

	case "combobox-chip-text":
		if !cb.Multiple {
			t.Errorf("Multiple: want true (chip-text is the selection-as-chips variant)")
		}
		if !cb.ChipDisplay {
			t.Errorf("ChipDisplay: want true")
		}
		if len(cb.Selection()) < 2 {
			t.Errorf("Selection(): want at least 2 picks so multiple chips render, got %v", cb.Selection())
		}

	case "combobox-chip-icon-text":
		if len(cb.Chips) != 1 {
			t.Fatalf("Chips: want len 1, got %d", len(cb.Chips))
		}
		if cb.Chips[0].IconName == "" || cb.Chips[0].Text == "" {
			t.Errorf("Chips[0]: want both IconName and Text set, got %+v", cb.Chips[0])
		}

	case "combobox-sorted-default":
		if !cb.SortOptions {
			t.Errorf("SortOptions: want true (the shipped default)")
		}
		if !cb.Expanded() {
			t.Errorf("Expanded: want true")
		}
		// Sorting is display-only: the option list stays as supplied, so
		// Selected=0 is still "Walnut" even though it lists last.
		if got := strings.Join(cb.Options(), ","); got != "Walnut,Almond,Pecan" {
			t.Errorf("Options: want the supplied order, got %q", got)
		}
		if cb.Value() != "Walnut" {
			t.Errorf("Value: want Walnut (option 0), got %q", cb.Value())
		}

	case "combobox-sort-off":
		if cb.SortOptions {
			t.Errorf("SortOptions: want false (this shot is the opt-out)")
		}
		if !cb.Expanded() {
			t.Errorf("Expanded: want true")
		}
		if got := strings.Join(cb.Options(), ","); got != "Low,Medium,High" {
			t.Errorf("Options: want the supplied severity order, got %q", got)
		}

	case "combobox-grouped-closed":
		if cb.GroupBy == nil {
			t.Errorf("GroupBy: want non-nil")
		}
		if cb.Expanded() {
			t.Errorf("Expanded: want false")
		}

	case "combobox-grouped-open":
		if cb.GroupBy == nil {
			t.Errorf("GroupBy: want non-nil")
		}
		if !cb.Expanded() {
			t.Errorf("Expanded: want true")
		}
		// Group A: apple+apricot, group B: banana+blueberry.
		seen := map[string]int{}
		for i, opt := range cb.Options() {
			seen[cb.GroupBy(i, opt)]++
		}
		if seen["A"] != 2 || seen["B"] != 2 {
			t.Errorf("group counts: want A=2 B=2, got %v", seen)
		}

	case "combobox-render-value":
		if cb.RenderValue == nil {
			t.Errorf("RenderValue: want non-nil")
		}
		if got := cb.RenderValue(cb.Selection()); !strings.Contains(got, "selected") {
			t.Errorf("RenderValue output: want 'N selected' style, got %q", got)
		}

	case "combobox-variant-filled":
		if cb.Trigger().Variant() != theme.TextInputFilled {
			t.Errorf("Trigger().Variant: want Filled")
		}

	case "combobox-variant-outlined":
		if cb.Trigger().Variant() != theme.TextInputOutlined {
			t.Errorf("Trigger().Variant: want Outlined")
		}

	case "combobox-label-placeholder":
		if cb.Trigger().Variant() != theme.TextInputOutlined {
			t.Errorf("Trigger().Variant: want Outlined (the default)")
		}
		if cb.Trigger().Label() == "" || cb.Trigger().Placeholder() == "" {
			t.Errorf("want both Label and Placeholder set (the overlap-repro variant)")
		}
		if cb.Selected != -1 {
			t.Errorf("Selected: want -1 (nothing selected, placeholder visible), got %d", cb.Selected)
		}

	case "combobox-size-small":
		if cb.Trigger().Size() != theme.TextInputSizeSmall {
			t.Errorf("Trigger().Size: want Small")
		}

	case "combobox-small-label-value":
		// The Small-label overlap repro: dense field, floated label, and a
		// real value must coexist. Pixel-level non-overlap is asserted in the
		// inputs package (TestTextInput_SmallFilledLabelReservesFloatRoom); here we
		// pin the config that triggers it.
		if cb.Trigger().Variant() != theme.TextInputOutlined {
			t.Errorf("Trigger().Variant: want Outlined (the default)")
		}
		if cb.Trigger().Size() != theme.TextInputSizeSmall {
			t.Errorf("Trigger().Size: want Small")
		}
		if cb.Trigger().Label() == "" {
			t.Errorf("Trigger().Label: want non-empty (label must float clear of the value)")
		}
		if cb.Selected < 0 {
			t.Errorf("Selected: want a real selection so the value paints, got %d", cb.Selected)
		}

	case "combobox-disabled":
		if cb.Trigger().Enabled {
			t.Errorf("Trigger().Enabled: want false (disabled)")
		}

	case "combobox-readonly":
		if !cb.Trigger().ReadOnly {
			t.Errorf("Trigger().ReadOnly: want true")
		}
		if !cb.Trigger().Enabled {
			t.Errorf("Trigger().Enabled: want true (ReadOnly keeps chrome enabled)")
		}

	case "combobox-error":
		if !cb.Trigger().Error() {
			t.Errorf("Trigger().Error: want true")
		}
		if cb.Trigger().ErrorText() == "" {
			t.Errorf("Trigger().ErrorText: want non-empty")
		}

	case "combobox-required":
		if !cb.Trigger().Required {
			t.Errorf("Trigger().Required: want true")
		}
		if cb.Trigger().Label() == "" {
			t.Errorf("Trigger().Label: want non-empty (asterisk attaches to label)")
		}

	case "combobox-focused-empty":
		if cb.Expanded() {
			t.Errorf("Expanded: want false (focused but not open)")
		}
		if cb.Selected != -1 {
			t.Errorf("Selected: want -1 (empty), got %d", cb.Selected)
		}
		if !cb.Trigger().IsFocused() {
			t.Errorf("Trigger().IsFocused: want true (driven by shot factory)")
		}

	case "combobox-open-scrolling":
		if !cb.Expanded() {
			t.Errorf("Expanded: want true")
		}
		if len(cb.Options()) < 20 {
			t.Errorf("Options: want a long list (>=20), got %d", len(cb.Options()))
		}

	case "combobox-empty":
		if len(cb.Options()) != 0 {
			t.Errorf("Options: want empty, got %d entries", len(cb.Options()))
		}
		if len(cb.Selection()) != 0 {
			t.Errorf("Selection(): want empty on empty Options, got %v", cb.Selection())
		}

	default:
		t.Fatalf("no state check defined for shot %q — add one when introducing a new variant", name)
	}
}
