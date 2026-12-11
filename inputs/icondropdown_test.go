package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// TestIconDropdown_PickSelectsAndFires pins the detour contract: picking
// a menu row adopts it as the selection (re-pointing the trigger icon)
// and publishes once.
func TestIconDropdown_PickSelectsAndFires(t *testing.T) {
	d := NewIconDropdown("d")
	d.AddOption(IconDropdownOption{Icon: theme.IconFormatBold, Label: "Left"})
	d.AddOption(IconDropdownOption{Icon: theme.IconFormatItalic, Label: "Center"})
	var published []int
	d.SubscribeChanged(func(i int) { published = append(published, i) })

	if d.Selected() != 0 {
		t.Fatalf("Selected = %d, want the first option by default", d.Selected())
	}
	// Build the menu rows without showing the overlay, then pick Center.
	d.openMenu()
	if d.menu == nil || len(d.menu.Items) != 2 {
		t.Fatal("menu must mirror the two options")
	}
	d.menu.Items[1].OnClick()
	if d.Selected() != 1 {
		t.Errorf("Selected = %d, want 1 after the pick", d.Selected())
	}
	if len(published) != 1 || published[0] != 1 {
		t.Errorf("published = %v, want exactly [1]", published)
	}
}

// TestIconDropdown_SelectIsSilent pins programmatic selection: Select
// re-points the trigger without publishing.
func TestIconDropdown_SelectIsSilent(t *testing.T) {
	d := NewIconDropdown("d")
	d.AddOption(IconDropdownOption{Icon: theme.IconFormatBold, Label: "Left"})
	d.AddOption(IconDropdownOption{Icon: theme.IconFormatItalic, Label: "Center"})
	published := 0
	d.SubscribeChanged(func(int) { published++ })

	d.Select(1)
	if d.Selected() != 1 {
		t.Errorf("Selected = %d, want 1", d.Selected())
	}
	if published != 0 {
		t.Errorf("Select published %d times; must stay silent", published)
	}
	d.Select(99) // out of range: ignored
	if d.Selected() != 1 {
		t.Errorf("Selected = %d after out-of-range Select, want 1", d.Selected())
	}
}

// TestIconDropdown_ValueSeam pins the data-binding contract: the value
// is the selected option's label (ComboBox parity) — SetValue selects by
// label without publishing, Value reads it back, unknown labels hold.
func TestIconDropdown_ValueSeam(t *testing.T) {
	d := NewIconDropdown("d")
	if got := d.Value(); got != "" {
		t.Errorf("Value = %q with no options, want empty", got)
	}
	d.AddOption(IconDropdownOption{Icon: theme.IconFormatBold, Label: "Bold"})
	d.AddOption(IconDropdownOption{Icon: theme.IconFormatItalic, Label: "Italic"})
	if got := d.Value(); got != "Bold" {
		t.Errorf("Value = %q, want the first option's label", got)
	}
	d.AddOption(IconDropdownOption{Icon: theme.IconCode, Label: "Code"})
	published := 0
	d.SubscribeChanged(func(int) { published++ })
	d.SetValue("Code")
	if got := d.Value(); got != "Code" {
		t.Errorf("Value = %q after SetValue, want Code", got)
	}
	if published != 0 {
		t.Errorf("SetValue published %d times; must stay silent", published)
	}
	d.SetValue("Nope")
	if got := d.Value(); got != "Code" {
		t.Errorf("Value = %q after unknown label, want Code (hold)", got)
	}
}

// TestIconDropdown_EmptyRestsAtNone pins the empty state: no options,
// no selection, and opening the menu is a no-op.
func TestIconDropdown_EmptyRestsAtNone(t *testing.T) {
	d := NewIconDropdown("d")
	if d.Selected() != -1 {
		t.Errorf("Selected = %d, want -1 with no options", d.Selected())
	}
	d.openMenu()
	if d.menu != nil {
		t.Error("no menu should build with no options")
	}
	d.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 32})
	testutil.AssertBoundsContainment(t, d)
}

// TestIconDropdown_TriggerFoundByIDAndOpens pins the .glimmer.go contract:
// Build declares the trigger with a fixed id, wire() resolves it, and
// clicking it still opens the option menu.
func TestIconDropdown_TriggerFoundByIDAndOpens(t *testing.T) {
	d := NewIconDropdown("d")
	d.AddOption(IconDropdownOption{Icon: theme.IconFormatBold, Label: "Left"})
	d.AddOption(IconDropdownOption{Icon: theme.IconFormatItalic, Label: "Center"})

	trigger, ok := core.FindByID(d, "d_trigger").(*Button)
	if !ok || trigger == nil {
		t.Fatal("trigger is not findable by its fixed id after construction")
	}
	if trigger != d.button {
		t.Error("the field and the id-resolved trigger are different widgets")
	}
	if d.menu != nil {
		t.Fatal("menu open before any click")
	}
	trigger.TriggerClick()
	if d.menu == nil || len(d.menu.Items) != 2 {
		t.Fatal("clicking the trigger must open the two-option menu")
	}
}
