package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// Plain TabViews keep their button rail: every tab clickable, no step rail
// routed, authored-variant buttons untouched, and the composed Stepper
// defaults to non-linear so turning Stepper on keeps every step reachable.
func TestTabViewStepperDefaultsKeepPlainTabsClickable(t *testing.T) {
	tv := NewTabView("tv")
	if !tv.Steps().NonLinear {
		t.Fatal("a TabView's step rail should default NonLinear=true so its tabs stay all-reachable")
	}
	if tv.Stepper {
		t.Fatal("NewTabView should default Stepper=false")
	}
	tv.Vertical = true
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	for i := 0; i < 2; i++ {
		if btn := tv.HeaderButton(i); btn == nil || !btn.Enabled {
			t.Fatalf("plain tab %d should stay enabled", i)
		}
		if btn := tv.HeaderButton(i); btn != nil && btn.Variant == theme.ButtonStep {
			t.Fatalf("plain tab %d should not wear ButtonStep", i)
		}
	}
	for _, c := range tv.Children() {
		if c == tv.steps {
			t.Fatal("a plain rail must not route events to the hidden step rail")
		}
	}
}

// The step rail is the composed Stepper: one step per destination, the
// step's label following the tab's, the active step following the shown
// page, and a step reached on the rail showing its page.
func TestTabViewStepperComposesStepper(t *testing.T) {
	tv := NewTabView("tv")
	tv.Vertical = true
	tv.SetStepper(true)
	tv.AddTab("One", core.NewBaseWidget("c0"))
	spacer := tv.AddSpacer()
	tv.AddTab("Two", core.NewBaseWidget("c1"))
	tv.AddTab("Three", core.NewBaseWidget("c2"))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})

	st := tv.Steps()
	if got := st.Count(); got != 3 {
		t.Fatalf("step rail holds %d steps, want 3 (spacers have no step)", got)
	}
	routed := false
	for _, c := range tv.Children() {
		if c == st {
			routed = true
		}
	}
	if !routed {
		t.Fatal("the stepper rail must route events to the composed Stepper")
	}

	tv.SetTabLabel(spacer+1, "Second")
	if got := st.StepLabel(1); got != "Second" {
		t.Fatalf("step label did not follow SetTabLabel: %q", got)
	}

	tv.Select(spacer + 2)
	if got := st.ActiveStep(); got != 2 {
		t.Fatalf("active step = %d after selecting the third tab, want 2", got)
	}

	st.SetActiveStep(0)
	if got := tv.Active(); got != 0 {
		t.Fatalf("reaching step 0 on the rail should show tab 0, Active = %d", got)
	}
	if got := tv.Stack().Active; got != 0 {
		t.Fatalf("reaching step 0 should show page 0, stack active = %d", got)
	}

	tv.RemoveTab(0)
	if got := st.Count(); got != 2 {
		t.Fatalf("removing a tab should remove its step, have %d", got)
	}
	if got := st.StepLabel(0); got != "Second" {
		t.Fatalf("step 0 after removal = %q, want Second", got)
	}
}

// Linear gating is the Stepper's: only completed priors are reachable on
// the rail, NonLinear leaves every step live, disabled wins over both.
func TestTabViewStepperLinearGating(t *testing.T) {
	tv := NewTabView("tv")
	tv.Vertical = true
	tv.SetStepper(true)
	tv.Steps().SetNonLinear(false)
	tv.AddTab("One", core.NewBaseWidget("c0"))
	tv.AddTab("Two", core.NewBaseWidget("c1"))
	tv.AddTab("Three", core.NewBaseWidget("c2"))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})

	st := tv.Steps()
	reachable := func(i int) bool { return st.node(i).onActivate != nil }
	if reachable(0) || reachable(1) || reachable(2) {
		t.Fatal("linear rail with nothing completed should leave every step inert")
	}

	st.SetStepCompleted(0, true)
	tv.Select(1)
	if !reachable(0) {
		t.Error("completed prior step should be reachable in linear mode")
	}
	if reachable(1) || reachable(2) {
		t.Error("the active and un-reached steps should be inert in linear mode")
	}

	st.SetNonLinear(true)
	for i := 0; i < 3; i++ {
		if !reachable(i) {
			t.Fatalf("non-linear step %d should be reachable", i)
		}
	}
	st.SetStepDisabled(2, true)
	if reachable(2) {
		t.Fatal("disabled step must not be reachable, even non-linear")
	}
}

// The stepper rail shares the vertical split: steps take the rail column,
// header buttons mirror their step's row, and content fills the right pane.
func TestTabViewStepperRailFillsRightPane(t *testing.T) {
	tv := NewTabView("tv")
	tv.Vertical = true
	tv.SetStepper(true)
	tv.AddTab("Planning", testutil.NewFakeLeaf("c0", 220, 60))
	tv.AddTab("Mining", testutil.NewFakeLeaf("c1", 220, 60))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 900})

	railW := tv.effectiveRailWidth()
	if got := tv.Steps().StepLabel(0); got != "Planning" {
		t.Fatalf("step rail should keep authored casing, got %q", got)
	}
	for i := 0; i < 2; i++ {
		nb := tv.Steps().node(i).Bounds()
		if nb.IsEmpty() || nb.X < 0 || nb.Right() > railW {
			t.Fatalf("step %d row %+v should sit inside the rail column (width %d)", i, nb, railW)
		}
		if got := tv.HeaderButton(i).Bounds(); got != nb {
			t.Fatalf("header button %d bounds %+v should mirror its step row %+v", i, got, nb)
		}
	}
	sb := tv.Stack().Bounds()
	if sb.X != railW || sb.W != 600-railW || sb.H != 900 {
		t.Fatalf("step content should fill the right pane, got %+v", sb)
	}
	a, b := tv.Steps().node(0).Bounds(), tv.Steps().node(1).Bounds()
	if b.Y < a.Y+a.H {
		t.Fatalf("step row 0 (bottom=%d) overlaps row 1 (y=%d)", a.Y+a.H, b.Y)
	}
	testutil.AssertBoundsContainment(t, tv)
}

// The Stepper builtin fixes what it decides and leaves rail + content
// chrome to the instance; nothing it ignores is surfaced.
func TestTabViewStepperVariantRegisteredAndApplies(t *testing.T) {
	found := false
	for _, name := range catalog.Variants("TabView") {
		if name == "Stepper" {
			found = true
		}
	}
	if !found {
		t.Fatalf("TabView is missing the Stepper variant (registered: %v)", catalog.Variants("TabView"))
	}
	v, ok := catalog.LookupVariant("TabView", "Stepper")
	if !ok {
		t.Fatal("no Stepper variant to look up")
	}
	tv := NewTabView("s")
	catalog.ApplyVariant(tv, "TabView", "Stepper")
	if !tv.Vertical || !tv.Stepper || tv.Steps().NonLinear {
		t.Fatalf("Stepper variant should fix Vertical+Stepper true, NonLinear false (got %v %v %v)",
			tv.Vertical, tv.Stepper, tv.Steps().NonLinear)
	}
	shown := map[string]bool{}
	for _, f := range v.InspectorFields {
		shown[f] = true
	}
	for _, f := range []string{"NonLinear", "RailWidth"} {
		if !shown[f] {
			t.Errorf("Stepper variant should leave %s for the designer", f)
		}
	}
	for _, f := range []string{"Vertical", "Stepper", "IconOnly", "NavRail", "Emphasis", "Centered", "Variant"} {
		if shown[f] {
			t.Errorf("Stepper variant surfaces %s, which it decides or ignores", f)
		}
	}
}

// Tab keys mirror onto steps, so the Stepper's keyed workflow API drives
// the TabView: a keyed jump shows the keyed page, sync marks prior steps
// done, unknown keys move nothing.
func TestTabViewStepperKeysAndWorkflow(t *testing.T) {
	tv := NewTabView("tv")
	tv.Vertical = true
	tv.SetStepper(true)
	tv.AddTab("Detected", core.NewBaseWidget("c0"))
	tv.AddTab("Confirmed", core.NewBaseWidget("c1"))
	tv.AddTab("Fixed", core.NewBaseWidget("c2"))
	tv.setTabKey(0, "detected")
	tv.setTabKey(1, "confirmed")
	tv.setTabKey(2, "fixed")
	st := tv.Steps()

	if got := st.IndexOfStepKey("confirmed"); got != 1 {
		t.Fatalf("step key mirror: IndexOfStepKey(confirmed) = %d, want 1", got)
	}
	if !st.SetActiveKey("fixed") {
		t.Fatal("SetActiveKey(fixed) reported false, want true")
	}
	if got := tv.Active(); got != 2 {
		t.Fatalf("keyed jump should show tab 2, Active = %d", got)
	}
	if st.SetActiveKey("missing") {
		t.Fatal("SetActiveKey(missing) reported true, want false")
	}
	if got := tv.Active(); got != 2 {
		t.Fatalf("failed key jump moved Active to %d", got)
	}

	st.SetStepError(2, true)
	if !st.SyncWorkflowState("confirmed") {
		t.Fatal("SyncWorkflowState(confirmed) reported false, want true")
	}
	if got := tv.Active(); got != 1 {
		t.Fatalf("SyncWorkflowState should show tab 1, Active = %d", got)
	}
	if !st.node(0).completed || st.node(1).completed {
		t.Fatal("SyncWorkflowState should mark priors done, current glowing")
	}
	if st.node(2).hasError {
		t.Fatal("SyncWorkflowState should clear error on steps after the current one")
	}
}

// Captions and custom icons are the Stepper's and travel with their step
// across a tab reorder; the rail grows to fit a caption.
func TestTabViewStepOptionalTravelsWithItsTab(t *testing.T) {
	tv := NewTabView("tv")
	tv.Vertical = true
	tv.SetStepper(true)
	tv.AddTab("One", core.NewBaseWidget("c0"))
	tv.AddTab("Two", core.NewBaseWidget("c1"))
	tv.AddTab("Three", core.NewBaseWidget("c2"))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	st := tv.Steps()
	plainH := st.node(0).Bounds().H

	st.SetStepOptional(0, "Optional")
	st.SetStepIcon(1, "star")
	if got := st.node(0).Bounds().H; got <= plainH {
		t.Fatalf("a captioned step row should grow (was %d, now %d)", plainH, got)
	}
	if got := tv.HeaderButton(0).Bounds(); got != st.node(0).Bounds() {
		t.Fatalf("header button should follow the regrown step row, got %+v", got)
	}

	tv.moveTab(0, 2) // insert-before semantics: One lands between Two and Three
	if got := st.StepLabel(1); got != "One" {
		t.Fatalf("step One should follow its tab to index 1, got %q", got)
	}
	if got := st.node(1).optionalText; got != "Optional" {
		t.Fatalf("caption did not travel with its step: %q", got)
	}
	if got := st.node(0).customIcon; got != "star" {
		t.Fatalf("custom icon did not travel with its step: %q", got)
	}
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	testutil.AssertBoundsContainment(t, tv)
}
