package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestDialogActionsGroup_Shape(t *testing.T) {
	var cancelClicks, okClicks int
	bg := NewDialogActionsGroup("dlg", "Cancel", "OK",
		func() { cancelClicks++ }, func() { okClicks++ })

	if bg.Len() != 3 {
		t.Fatalf("Len: got %d, want 3 (cancel + spacer + ok)", bg.Len())
	}
	if !bg.IsSpacer(1) {
		t.Fatalf("IsSpacer(1) should be true — the spacer sits between the pair")
	}
	if !bg.IsAction(0) || !bg.IsAction(2) {
		t.Fatalf("both entries should be actions (IsAction 0=%v 2=%v)", bg.IsAction(0), bg.IsAction(2))
	}
	if bg.IsDestination(0) || bg.IsDestination(2) {
		t.Fatalf("dialog entries must not be destinations (no selection, no stack page)")
	}
	if bg.Active() != -1 {
		t.Fatalf("Active: got %d, want -1 (actions never select)", bg.Active())
	}
	if bg.Gap != dialogActionsGap() || bg.Gap <= 0 {
		t.Fatalf("Gap: got %d, want dialogActionsGap() > 0 (disconnected actions)", bg.Gap)
	}
	if bg.Vertical {
		t.Fatalf("DialogActions should be horizontal")
	}
	if got := bg.Button(0).Variant; got != theme.ButtonText {
		t.Errorf("cancel Variant: got %v, want ButtonText", got)
	}
	if got := bg.Button(2).Variant; got != theme.ButtonFilled {
		t.Errorf("confirm Variant: got %v, want ButtonFilled", got)
	}

	bg.Button(0).TriggerClick()
	bg.Button(2).TriggerClick()
	if cancelClicks != 1 || okClicks != 1 {
		t.Errorf("callbacks: cancel=%d ok=%d, want 1/1", cancelClicks, okClicks)
	}
	if bg.Active() != -1 {
		t.Errorf("Active after clicks: got %d, want -1", bg.Active())
	}
	if bg.Button(2).Checked() {
		t.Errorf("confirm action should never be checked")
	}
}

func TestDialogActionsGroup_SpacerPinsConfirm(t *testing.T) {
	bg := NewDialogActionsGroup("dlg", "Cancel", "OK", nil, nil)
	bg.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 48})
	cancel, ok := bg.Button(0), bg.Button(2)
	if cancel.Bounds().X != 0 {
		t.Errorf("cancel X: got %d, want 0", cancel.Bounds().X)
	}
	if got := ok.Bounds().Right(); got != 400 {
		t.Errorf("confirm Right: got %d, want 400 (spacer pins it to the trailing edge)", got)
	}
	if eb := bg.EntryBounds(1); eb.W <= 0 {
		t.Errorf("spacer EntryBounds width: got %d, want > 0", eb.W)
	}
}

func TestToolbarGroup_Shape(t *testing.T) {
	bg := NewToolbarGroup("tb", false)
	if bg.Vertical {
		t.Fatal("horizontal Toolbar should not be vertical")
	}
	bgv := NewToolbarGroup("tbv", true)
	if !bgv.Vertical {
		t.Fatal("vertical Toolbar should be vertical")
	}
	for _, g := range []*ButtonGroup{bg, bgv} {
		if g.Variant != theme.ButtonText {
			t.Errorf("Toolbar Variant: got %v, want ButtonText", g.Variant)
		}
		if g.Gap != 0 {
			t.Errorf("Toolbar Gap: got %d, want 0 (flush connected rail)", g.Gap)
		}
		if g.Size() != theme.ButtonSizeSmall {
			t.Errorf("Toolbar size: got %v, want Small", g.Size())
		}
	}
}

func TestToolbarGroup_CatalogVariant(t *testing.T) {
	// The ButtonGroup "Toolbar" variant was removed: a ButtonGroup
	// renders only Button children, so a mixed toolbar (combos, number
	// inputs, nested groups) is an inputs.Toolbar. Applying the retired
	// name must fail loudly rather than land on some other shape; the
	// code-built rail (NewToolbarGroup, pinned by TestToolbarGroup_Shape)
	// is unaffected.
	bg := NewButtonGroup("bg", theme.ButtonFilled)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Toolbar"); err == nil {
		t.Fatal("ApplyVariant Toolbar succeeded, want an unknown-variant error (the variant was removed)")
	}
}

func TestButtonGroup_RefreshConnectedStylesReseatsCorners(t *testing.T) {
	bg := NewToolbarGroup("tb", false)
	bg.AddActionButton("a", "A", nil)
	bg.AddActionButton("b", "B", nil)
	// Fixed Soft corners: theme-independent radius so the test reads
	// corner placement, not the active theme's shape token. Refresh after
	// the shape change — like orientEdgeGroups does after flipping
	// Vertical — so snapshots rebuild from the new geometry.
	bg.Button(0).SetShape(render.Soft)
	bg.Button(1).SetShape(render.Soft)
	bg.RefreshConnectedStyles()
	bg.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 48})
	// Horizontal: first button rounds the left corners only.
	if tl, _, bl, _ := cornerRadiiOf(bg.Button(0)); tl == 0 || bl == 0 {
		t.Fatalf("horizontal first button corners TL=%d BL=%d, want rounded left", tl, bl)
	}
	if _, tr, _, br := cornerRadiiOf(bg.Button(0)); tr != 0 || br != 0 {
		t.Fatalf("horizontal first button corners TR=%d BR=%d, want square right", tr, br)
	}
	// Flip to vertical without touching members: corners must re-seat
	// (top rounded, bottom square) once refreshed — setting the field
	// alone leaves horizontal rounding on a vertical rail.
	bg.Vertical = true
	bg.RefreshConnectedStyles()
	if tl, tr, _, _ := cornerRadiiOf(bg.Button(0)); tl == 0 || tr == 0 {
		t.Errorf("vertical first button corners TL=%d TR=%d, want rounded top", tl, tr)
	}
	if _, _, bl, br := cornerRadiiOf(bg.Button(0)); bl != 0 || br != 0 {
		t.Errorf("vertical first button corners BL=%d BR=%d, want square bottom", bl, br)
	}
}

// cornerRadiiOf reads a member's snapshot corner rounding (zero when the
// group is disconnected or the style is unset).
func cornerRadiiOf(b *Button) (tl, tr, bl, br int) {
	if b == nil || b.NormalStyle == nil {
		return 0, 0, 0, 0
	}
	return b.NormalStyle.BorderRadiusTL, b.NormalStyle.BorderRadiusTR,
		b.NormalStyle.BorderRadiusBL, b.NormalStyle.BorderRadiusBR
}

func TestButtonGroup_MultiToggleChecksIndependently(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonText)
	bg.MultiToggle = true
	a := bg.AddButton("a", "A")
	b := bg.AddButton("b", "B")
	if a.Checked() || b.Checked() {
		t.Fatal("toggles start unchecked")
	}
	a.TriggerClick()
	if !a.Checked() || b.Checked() {
		t.Errorf("after A click: A=%v B=%v, want true/false", a.Checked(), b.Checked())
	}
	if bg.Active() != -1 {
		t.Errorf("Active = %d, want -1 (no single selection in multitoggle mode)", bg.Active())
	}
	b.TriggerClick()
	if !a.Checked() || !b.Checked() {
		t.Errorf("after B click: A=%v B=%v, want true/true", a.Checked(), b.Checked())
	}
	a.TriggerClick()
	if a.Checked() || !b.Checked() {
		t.Errorf("after A click again: A=%v B=%v, want false/true", a.Checked(), b.Checked())
	}
}

func TestStackedActionsGroup_Vertical(t *testing.T) {
	bg := NewStackedActionsGroup("dlg", "Cancel", "OK", nil, nil)
	if !bg.Vertical {
		t.Fatalf("StackedActions should be vertical")
	}
	if bg.Len() != 3 || !bg.IsSpacer(1) {
		t.Fatalf("Len=%d IsSpacer(1)=%v, want 3/true", bg.Len(), bg.IsSpacer(1))
	}
	if got := bg.Button(0).Variant; got != theme.ButtonText {
		t.Errorf("cancel Variant: got %v, want ButtonText", got)
	}
	if got := bg.Button(2).Variant; got != theme.ButtonFilled {
		t.Errorf("confirm Variant: got %v, want ButtonFilled", got)
	}
	bg.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})
	if got := bg.Button(2).Bounds().Bottom(); got != 400 {
		t.Errorf("confirm Bottom: got %d, want 400 (spacer pins it to the bottom edge)", got)
	}
}

func TestButtonGroup_SetButtonVariantSurvivesRebuild(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonText)
	a := bg.AddActionButton("a", "A", nil)
	b := bg.AddActionButton("b", "B", nil)
	bg.SetButtonVariant(b, theme.ButtonFilled)

	// Every public mutation that triggers a connected-style rebuild must keep
	// the override: later adds, size/disabled/color propagation.
	bg.AddActionButton("c", "C", nil)
	bg.SetSize(theme.ButtonSizeSmall)
	bg.SetEnabled(false)
	bg.SetEnabled(true)
	if got := b.Variant; got != theme.ButtonFilled {
		t.Errorf("override Variant after rebuilds: got %v, want ButtonFilled", got)
	}
	if got := a.Variant; got != theme.ButtonText {
		t.Errorf("plain member Variant after rebuilds: got %v, want ButtonText", got)
	}

	// Removing the overridden button drops its override: the group stays
	// consistent and later members still follow the group variant.
	bg.RemoveButton(bg.IndexOf(b))
	d := bg.AddActionButton("d", "D", nil)
	if got := d.Variant; got != theme.ButtonText {
		t.Errorf("new member Variant: got %v, want ButtonText (stale override leaked)", got)
	}
	if len(bg.variantOverride) != 0 {
		t.Errorf("variantOverride has %d entries after removal, want 0", len(bg.variantOverride))
	}
}

func TestButtonGroup_ActionBarCatalogVariants(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonFilled)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "DialogActions"); err != nil {
		t.Fatalf("ApplyVariant DialogActions: %v", err)
	}
	if bg.Variant != theme.ButtonText || bg.Gap != dialogActionsGap() || bg.Vertical {
		t.Errorf("DialogActions: got Variant=%v Gap=%d Vertical=%v, want Text/%d/false",
			bg.Variant, bg.Gap, bg.Vertical, dialogActionsGap())
	}

	bg2 := NewButtonGroup("bg2", theme.ButtonFilled)
	if err := catalog.ApplyVariant(bg2, "ButtonGroup", "StackedActions"); err != nil {
		t.Fatalf("ApplyVariant StackedActions: %v", err)
	}
	if bg2.Variant != theme.ButtonText || bg2.Gap != dialogActionsGap() || !bg2.Vertical {
		t.Errorf("StackedActions: got Variant=%v Gap=%d Vertical=%v, want Text/%d/true",
			bg2.Variant, bg2.Gap, bg2.Vertical, dialogActionsGap())
	}
}

// TestSaveCancelGroup_FixedLabels pins the save footer: Cancel (Text),
// a spacer, then Save (Filled) — labels fixed, the same order and weights
// as DialogActions, and both entries are actions that fire their callbacks.
func TestSaveCancelGroup_FixedLabels(t *testing.T) {
	installCardTheme(t)
	saved, cancelled := 0, 0
	bg := NewSaveCancelGroup("sc", func() { cancelled++ }, func() { saved++ })
	cancel, ok := core.FindByID(bg, "sc-cancel").(*Button)
	if !ok {
		t.Fatal("no sc-cancel member")
	}
	save, ok := core.FindByID(bg, "sc-confirm").(*Button)
	if !ok {
		t.Fatal("no sc-confirm member")
	}
	if cancel.Label.Text != "Cancel" || save.Label.Text != "Save" {
		t.Errorf("labels = %q / %q, want Cancel / Save", cancel.Label.Text, save.Label.Text)
	}
	if cancel.Variant != theme.ButtonText || save.Variant != theme.ButtonFilled {
		t.Errorf("variants = %v / %v, want Text / Filled", cancel.Variant, save.Variant)
	}
	cancel.TriggerClick()
	save.TriggerClick()
	if cancelled != 1 || saved != 1 {
		t.Errorf("callbacks fired cancel=%d save=%d, want 1 each", cancelled, saved)
	}
}
