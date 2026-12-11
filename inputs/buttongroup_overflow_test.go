package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonGroup_ActionPressed fires on action clicks (and only those): the
// event names the entry so one wire can serve the whole bar.
func TestButtonGroup_ActionPressed(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonText)
	var calls int
	bg.AddButton("dst", "Dest")
	acted := 0
	var got ButtonActionEvent
	bg.SubscribeActionPressed(func(ev ButtonActionEvent) { acted++; got = ev })
	bg.AddActionButton("del", "Delete", func() { calls++ })

	bg.Button(1).TriggerClick()
	if calls != 1 {
		t.Fatalf("action onClick fired %d times, want 1", calls)
	}
	if acted != 1 {
		t.Fatalf("ActionPressed fired %d times, want 1", acted)
	}
	if got.ID != "del" || got.Label != "Delete" || got.Index != 1 {
		t.Errorf("ActionPressed = %+v, want {Index:1 ID:del Label:Delete}", got)
	}

	bg.Button(0).TriggerClick() // destination: Changed, not ActionPressed
	if acted != 1 {
		t.Errorf("destination click published ActionPressed (%d total), want only actions to fire it", acted)
	}
}

// overflowGroup builds a 3-action horizontal group for the collapse tests.
func overflowGroup() *ButtonGroup {
	bg := NewButtonGroup("bg", theme.ButtonText)
	bg.Gap = 0
	bg.CollapseToMenu = true
	bg.AddActionButton("a", "Alpha", func() {})
	bg.AddActionButton("b", "Beta", func() {})
	bg.AddActionButton("c", "Gamma", func() {})
	return bg
}

// TestButtonGroup_NoCollapseWhenRoomy pins the default: everything visible,
// no ⋮, menu items empty.
func TestButtonGroup_NoCollapseWhenRoomy(t *testing.T) {
	bg := overflowGroup()
	bg.Layout(render.Rect{X: 0, Y: 0, W: 2000, H: 32})

	if bg.IsOverflowing() {
		t.Error("a roomy group must not overflow")
	}
	if bg.OverflowCount() != 0 {
		t.Errorf("OverflowCount = %d, want 0", bg.OverflowCount())
	}
	if len(bg.Children()) != 3 {
		t.Errorf("Children = %d, want the 3 buttons and no ⋮", len(bg.Children()))
	}
	if len(bg.overflowMenuItems()) != 0 {
		t.Errorf("overflow menu has %d items with nothing folded", len(bg.overflowMenuItems()))
	}
}

// TestButtonGroup_CollapsesTailWhenNarrow folds the tail into the ⋮ menu:
// the head stays laid out, folded entries leave Children, and the menu
// mirrors them in order.
func TestButtonGroup_CollapsesTailWhenNarrow(t *testing.T) {
	bg := overflowGroup()
	nat := bg.Measure(render.Constraints{})
	if nat.W <= 0 {
		t.Fatalf("natural width = %d, want > 0", nat.W)
	}
	// Grant room for the head entry plus the ⋮ reservation but not for two
	// entries plus ⋮, so exactly the head stays whole and the tail folds.
	// Whole-button collapsing folds the head too when even head + ⋮ does
	// not fit, so half the natural width is no longer the right scenario.
	w0 := bg.Button(0).Measure(render.Constraints{MaxH: nat.H}).W
	w1 := bg.Button(1).Measure(render.Constraints{MaxH: nat.H}).W
	avail := w0 + bg.overflowSize().W + 1
	if avail >= w0+w1+bg.overflowSize().W {
		avail = w0 + bg.overflowSize().W
	}
	bg.Layout(render.Rect{X: 0, Y: 0, W: avail, H: nat.H})

	if !bg.IsOverflowing() {
		t.Fatal("a group granted half its natural width must overflow")
	}
	if bg.OverflowCount() == 0 {
		t.Fatal("OverflowCount = 0 while overflowing")
	}
	// The head entry keeps its slot; folded entries are gone from Children
	// and the ⋮ button stands last.
	kids := bg.Children()
	if len(kids) == 0 {
		t.Fatal("collapse left no children (want head entries + ⋮)")
	}
	last := kids[len(kids)-1]
	if last != bg.overflowBtn {
		t.Error("the ⋮ button is not the last child while overflowing")
	}
	if got := len(kids) - 1 + bg.OverflowCount(); got != 3 {
		t.Errorf("visible %d + folded %d = %d, want all 3 entries accounted for",
			len(kids)-1, bg.OverflowCount(), got)
	}
	items := bg.overflowMenuItems()
	if len(items) != bg.OverflowCount() {
		t.Fatalf("menu has %d items for %d folded entries", len(items), bg.OverflowCount())
	}
	if items[0].Label != "Beta" && items[0].Label != "Gamma" {
		t.Errorf("first folded item = %q, want the tail in rail order", items[0].Label)
	}
}

// TestButtonGroup_OverflowPickRefiresEntry proves the menu is a detour, not
// a second path: picking a folded row runs the entry's own click (its
// closure and its ActionPressed publish).
func TestButtonGroup_OverflowPickRefiresEntry(t *testing.T) {
	bg := overflowGroup()
	fired := 0
	// Rebuild with an observable tail entry.
	bg2 := NewButtonGroup("bg2", theme.ButtonText)
	bg2.CollapseToMenu = true
	bg2.AddActionButton("a", "Alpha", func() {})
	bg2.AddActionButton("b", "Beta", func() { fired++ })
	var acted []ButtonActionEvent
	bg2.SubscribeActionPressed(func(ev ButtonActionEvent) { acted = append(acted, ev) })
	nat := bg2.Measure(render.Constraints{})
	bg2.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 2, H: nat.H})
	_ = bg
	if !bg2.IsOverflowing() {
		t.Fatal("expected overflow to fold the tail")
	}
	items := bg2.overflowMenuItems()
	if len(items) == 0 {
		t.Fatal("no menu items for the folded tail")
	}
	items[len(items)-1].OnClick() // pick the folded Beta row
	if fired != 1 {
		t.Errorf("menu pick ran the entry closure %d times, want 1", fired)
	}
	if len(acted) != 1 || acted[0].ID != "b" {
		t.Errorf("menu pick published %+v, want one ActionPressed for b", acted)
	}
}

// TestButtonGroup_OverflowButtonInheritsGroupProps pins the ⋮ as a rail
// member: group density, variant, and disabled state all reach it, so it
// never reads as a foreign control.
func TestButtonGroup_OverflowButtonInheritsGroupProps(t *testing.T) {
	bg := overflowGroup()
	bg.SetSize(theme.ButtonSizeSmall)
	bg.SetEnabled(false)
	nat := bg.Measure(render.Constraints{})
	bg.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 2, H: nat.H})
	if !bg.IsOverflowing() {
		t.Fatal("expected overflow to show the ⋮ button")
	}
	if bg.overflowBtn.Size != theme.ButtonSizeSmall {
		t.Errorf("⋮ size = %v, want Small (group density)", bg.overflowBtn.Size)
	}
	if bg.overflowBtn.Enabled {
		t.Error("⋮ must disable with a disabled group")
	}
	bg.SetEnabled(true)
	if !bg.overflowBtn.Enabled {
		t.Error("⋮ must re-enable with the group")
	}
}

// TestButtonGroup_CollapseIsOptIn pins the default: a narrow group without
// CollapseToMenu keeps every child (it overpaints; it never folds).
func TestButtonGroup_CollapseIsOptIn(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonText)
	bg.AddActionButton("a", "Alpha", func() {})
	bg.AddActionButton("b", "Beta", func() {})
	bg.AddActionButton("c", "Gamma", func() {})
	nat := bg.Measure(render.Constraints{})
	bg.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 2, H: nat.H})

	if bg.IsOverflowing() {
		t.Error("CollapseToMenu=false must never fold, however narrow")
	}
	if len(bg.Children()) != 3 {
		t.Errorf("Children = %d, want all 3 buttons", len(bg.Children()))
	}
}

// TestButtonGroup_HiddenEntriesTakeNoSpace pins the visibility contract a
// trailing action bar relies on: a caller-hidden button contributes no
// width and leaves Children.
func TestButtonGroup_HiddenEntriesTakeNoSpace(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonText)
	bg.Gap = 8
	a := bg.AddActionButton("a", "Alpha", func() {})
	b := bg.AddActionButton("b", "Beta", func() {})
	full := bg.Measure(render.Constraints{})
	b.Base().SetVisible(false)
	part := bg.Measure(render.Constraints{})
	if part.W >= full.W {
		t.Errorf("hiding a button kept width %d (full %d)", part.W, full.W)
	}
	for _, k := range bg.Children() {
		if k == b {
			t.Error("a hidden button is still exposed via Children")
		}
	}
	_ = a
}
