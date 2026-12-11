package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonGroup_ReclickActiveStaysPressed pins the 1-hot contract a menu
// toolbar needs: exactly one destination pressed at all times once anything
// was. Clicking the already-active member must not un-press it - the member
// toggles its own checked state on the raw click before the group's
// exclusive set runs, so without a heal the rail ends up with active=N but
// nothing painted pressed while the mode is still N.
func TestButtonGroup_ReclickActiveStaysPressed(t *testing.T) {
	bg := NewButtonGroup("tb", theme.ButtonFilled)
	bg.AddButton("a", "A")
	bg.AddButton("b", "B")
	bg.AddButton("c", "C")

	checked := func() []bool {
		return []bool{bg.Button(0).Checked(), bg.Button(1).Checked(), bg.Button(2).Checked()}
	}
	wantOnly := func(idx int) {
		t.Helper()
		got := checked()
		for i, c := range got {
			if c != (i == idx) {
				t.Fatalf("checked=%v, want exactly member %d pressed", got, idx)
			}
		}
	}

	bg.Button(0).TriggerClick()
	wantOnly(0)
	bg.Button(2).TriggerClick()
	wantOnly(2)
	bg.Button(2).TriggerClick()
	wantOnly(2)
	if bg.Active() != 2 {
		t.Fatalf("Active=%d after re-click, want 2", bg.Active())
	}
}

// TestButtonGroup_AllowNoneReclickClears pins the multi-state switch rest
// state: with AllowNone, re-clicking the active destination clears the rail
// to -1 (publishing -1) instead of healing the press.
func TestButtonGroup_AllowNoneReclickClears(t *testing.T) {
	bg := NewButtonGroup("sw", theme.ButtonOutlined)
	bg.AllowNone = true
	bg.AddButton("off", "Off")
	bg.AddButton("on", "On")

	var published []int
	bg.SubscribeChanged(func(idx int) { published = append(published, idx) })

	bg.Button(1).TriggerClick()
	if bg.Active() != 1 || !bg.Button(1).Checked() || bg.Button(0).Checked() {
		t.Fatalf("after On click: Active=%d checked=%v/%v, want 1 true/false",
			bg.Active(), bg.Button(0).Checked(), bg.Button(1).Checked())
	}
	bg.Button(1).TriggerClick()
	if bg.Active() != -1 || bg.Button(0).Checked() || bg.Button(1).Checked() {
		t.Fatalf("after re-click: Active=%d checked=%v/%v, want -1 false/false",
			bg.Active(), bg.Button(0).Checked(), bg.Button(1).Checked())
	}
	if len(published) != 2 || published[0] != 1 || published[1] != -1 {
		t.Fatalf("published=%v, want [1 -1]", published)
	}
	bg.Select(0)
	if bg.Active() != 0 {
		t.Fatalf("Active=%d after Select(0), want 0", bg.Active())
	}
	bg.Deselect()
	if bg.Active() != -1 {
		t.Fatalf("Active=%d after Deselect, want -1", bg.Active())
	}
}

// TestButtonGroup_SwitchVariantApplies pins the Switch builtin's behavior
// half: Outlined with AllowNone off, so 2+ destinations behave as a
// multi-state switch that starts on its first option. (The look half —
// Switch — is pinned in buttongroup_switch_test.go alongside Segmented.)
func TestButtonGroup_SwitchVariantApplies(t *testing.T) {
	bg := NewButtonGroup("swv", theme.ButtonFilled)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Switch"); err != nil {
		t.Fatalf("ApplyVariant Switch: %v", err)
	}
	if bg.AllowNone {
		t.Fatalf("Switch variant left AllowNone=true, want false")
	}
	if bg.Variant != theme.ButtonOutlined {
		t.Fatalf("Switch variant Variant=%v, want Outlined", bg.Variant)
	}
}

// TestNewSwitchGroup_PresetShape pins the code-built switch: a rail with the
// given destinations starting on its first option, bool helpers mapping
// onto the Off/On pair.
func TestNewSwitchGroup_PresetShape(t *testing.T) {
	bg := NewSwitchGroup("sw", "Off", "On")
	if bg.AllowNone {
		t.Fatalf("NewSwitchGroup left AllowNone=true, want false")
	}
	if bg.DestinationCount() != 2 {
		t.Fatalf("DestinationCount=%d, want 2", bg.DestinationCount())
	}
	if bg.Active() != 0 {
		t.Fatalf("Active=%d at rest, want 0", bg.Active())
	}
	bg.SetSwitchOn(true)
	if bg.Active() != 1 || !bg.SwitchOn() {
		t.Fatalf("after SetSwitchOn(true): Active=%d, want 1", bg.Active())
	}
	bg.SetSwitchOn(false)
	if bg.Active() != 0 || bg.SwitchOn() {
		t.Fatalf("after SetSwitchOn(false): Active=%d, want 0", bg.Active())
	}
}

// TestButtonGroup_SelectIsIdempotent pins the gesture/programmatic split:
// re-clicking the active destination clears an AllowNone rail, but
// re-selecting it via Select (row deliveries, form reloads) is a no-op
// that heals the press and publishes nothing.
func TestButtonGroup_SelectIsIdempotent(t *testing.T) {
	bg := NewSwitchGroup("sw", "Off", "On")
	bg.AllowNone = true
	var published []int
	bg.SubscribeChanged(func(idx int) { published = append(published, idx) })
	bg.SetSwitchOn(true)
	bg.SetSwitchOn(true)
	if bg.Active() != 1 || !bg.SwitchOn() {
		t.Fatalf("after SetSwitchOn(true)x2: Active=%d, want 1 (no toggle-off)", bg.Active())
	}
	if len(published) != 1 || published[0] != 1 {
		t.Fatalf("published=%v, want exactly [1]", published)
	}
	// The gesture path still clears: a click is selectButton, not Select.
	bg.Button(1).TriggerClick()
	if bg.Active() != -1 {
		t.Fatalf("after re-click: Active=%d, want -1", bg.Active())
	}
}

// TestButtonGroup_AllowNoneRemoveChildKeepsNone pins the rest-state invariant
// across membership edits: removing a button from a rail resting at none must
// not resurrect a selection (Active() stays -1 with nothing checked).
func TestButtonGroup_AllowNoneRemoveChildKeepsNone(t *testing.T) {
	bg := NewSwitchGroup("sw", "Off", "On", "Auto")
	bg.AllowNone = true
	bg.Select(2)
	bg.Deselect()
	bg.RemoveChild(bg.Button(0))
	if bg.Active() != -1 {
		t.Fatalf("Active=%d after removing a member at rest, want -1", bg.Active())
	}
	for i := 0; i < bg.Len(); i++ {
		if b := bg.Button(i); b != nil && b.Checked() {
			t.Fatalf("member %d checked after removal at rest, want all unchecked", i)
		}
	}
}
