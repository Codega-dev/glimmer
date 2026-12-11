package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// withStepperTheme installs a clean theme and restores the prior one after. The
// Stepper's node/connector geometry now comes from package consts resolved via
// theme.Space (24dp / 2dp at the default 4dp grid), not tokens. (An internal
// containers test can't import themes — that package imports )
func withStepperTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// buildStepper returns a Stepper with n steps, optionally giving each a content
// leaf so the content-stack paths are exercised.
func buildStepper(id string, n int, withContent bool) *Stepper {
	s := NewStepper(id)
	for i := 0; i < n; i++ {
		var c core.Widget
		if withContent {
			c = testutil.NewFakeLeaf(fmt.Sprintf("%s_c%d", id, i), 220, 60)
		}
		s.AddStep(fmt.Sprintf("Step %d", i+1), c)
	}
	return s
}

// layoutToNatural measures the stepper loosely and lays it out at its natural
// size, which guarantees its children fit (bounds-containment holds).
func layoutToNatural(s *Stepper) {
	sz := s.Measure(render.Constraints{MaxW: 640, MaxH: 4000})
	if sz.W < 1 {
		sz.W = 1
	}
	if sz.H < 1 {
		sz.H = 1
	}
	s.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
}

func TestStepperInvariantNodeCountEqualsPages(t *testing.T) {
	withStepperTheme(t)
	s := buildStepper("s", 4, true)
	if got := s.Stack().Count(); got != len(s.nodes) {
		t.Fatalf("len(nodes)=%d, stack.Count()=%d — must stay equal", len(s.nodes), got)
	}
	if s.ActiveStep() != 0 {
		t.Fatalf("first added step should be active, got %d", s.ActiveStep())
	}
	s.SetActiveStep(3)
	s.Reset()
	if s.ActiveStep() != 0 {
		t.Fatalf("Reset should return to step 0, got %d", s.ActiveStep())
	}
	if got := s.Stack().Count(); got != len(s.nodes) {
		t.Fatalf("invariant broken after Reset: len(nodes)=%d stack.Count()=%d", len(s.nodes), got)
	}
}

func TestStepperNavigationAndSignal(t *testing.T) {
	withStepperTheme(t)
	s := buildStepper("s", 3, false)

	var fired []int
	s.SubscribeStepChanged(func(i int) { fired = append(fired, i) })

	s.Next() // 0 -> 1
	s.Next() // 1 -> 2
	s.Next() // clamp at 2 (no-op)
	s.Back() // 2 -> 1
	if s.ActiveStep() != 1 {
		t.Fatalf("ActiveStep=%d, want 1", s.ActiveStep())
	}
	s.SetActiveStep(1)  // already active → no-op
	s.SetActiveStep(99) // out of range → no-op
	s.SetActiveStep(0)  // 1 -> 0

	want := []int{1, 2, 1, 0}
	if fmt.Sprint(fired) != fmt.Sprint(want) {
		t.Fatalf("StepChanged sequence = %v, want %v", fired, want)
	}
}

func TestStepperLinearReachability(t *testing.T) {
	withStepperTheme(t)
	s := buildStepper("s", 3, false)

	// Linear, fresh: no step is a live click target (active isn't clickable,
	// nothing is completed yet).
	for i, n := range s.nodes {
		if n.onActivate != nil {
			t.Fatalf("linear step %d should be inert before completion", i)
		}
	}

	// Complete step 0 and advance: the completed prior step becomes clickable
	// (click to go back); the active and un-reached steps stay inert.
	s.SetStepCompleted(0, true)
	s.Next()
	if s.nodes[0].onActivate == nil {
		t.Fatal("completed prior step should be clickable in linear mode")
	}
	if s.nodes[1].onActivate != nil {
		t.Fatal("active step should not be a click target")
	}
	if s.nodes[2].onActivate != nil {
		t.Fatal("un-reached step should be inert in linear mode")
	}

	// Non-linear: every enabled step is clickable.
	s.SetNonLinear(true)
	for i, n := range s.nodes {
		if n.onActivate == nil {
			t.Fatalf("non-linear step %d should be clickable", i)
		}
	}

	// A disabled step is never clickable, even non-linear.
	s.SetStepDisabled(2, true)
	if s.nodes[2].onActivate != nil {
		t.Fatal("disabled step must not be clickable")
	}
}

func TestStepperInDesignerMakesEveryStepClickable(t *testing.T) {
	withStepperTheme(t)
	s := buildStepper("s", 3, false) // linear, nothing completed → all inert

	for i, n := range s.nodes {
		if n.onActivate != nil {
			t.Fatalf("pre-designer linear step %d should be inert", i)
		}
	}

	s.SetInDesigner(true)
	for i, n := range s.nodes {
		if n.onActivate == nil {
			t.Fatalf("designer step %d should be clickable so its content is editable", i)
		}
	}

	// Activating a step (what a step-node click does) advances the Stepper so
	// its stacked content shows.
	s.nodes[2].onActivate()
	if s.ActiveStep() != 2 {
		t.Fatalf("after activating step 2, ActiveStep=%d, want 2", s.ActiveStep())
	}
	if s.Active() != 2 {
		t.Fatalf("Active() alias = %d, want 2", s.Active())
	}
}

func TestStepperContentSyncsActivePage(t *testing.T) {
	withStepperTheme(t)
	s := buildStepper("s", 3, true)
	layoutToNatural(s)

	s.SetActiveStep(2)
	if s.Stack().Active != 2 {
		t.Fatalf("content stack Active=%d, want 2", s.Stack().Active)
	}
	if p := s.Stack().ActivePage(); p == nil || p.ID() != "s_c2" {
		t.Fatalf("active page = %v, want s_c2", p)
	}
}

func TestStepperBoundsContainment(t *testing.T) {
	withStepperTheme(t)
	cases := []struct {
		name        string
		orientation StepperOrientation
		alt         bool
		content     bool
	}{
		{"horizontal", StepperHorizontal, false, false},
		{"horizontal-alt-label", StepperHorizontal, true, false},
		{"horizontal-content", StepperHorizontal, false, true},
		{"vertical", StepperVertical, false, false},
		{"vertical-content", StepperVertical, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := buildStepper("s", 3, tc.content)
			s.SetOrientation(tc.orientation)
			s.SetAlternativeLabel(tc.alt)
			// Give an optional caption + error to exercise the taller node paths.
			s.SetStepOptional(1, "Optional")
			s.SetStepErrorText(2, "Something went wrong")
			layoutToNatural(s)
			testutil.AssertBoundsContainment(t, s)
		})
	}
}

func TestStepperConnectorsOrderedByIndicator(t *testing.T) {
	withStepperTheme(t)

	s := buildStepper("s", 3, false)
	layoutToNatural(s)
	// Horizontal: indicators march left-to-right without overlap, leaving a
	// gap for each connector.
	for i := 0; i+1 < len(s.nodes); i++ {
		a := s.nodes[i].indicator.Bounds()
		b := s.nodes[i+1].indicator.Bounds()
		if b.X < a.Right() {
			t.Fatalf("horizontal indicator %d (right=%d) overlaps %d (x=%d)", i, a.Right(), i+1, b.X)
		}
	}

	s.SetOrientation(StepperVertical)
	layoutToNatural(s)
	for i := 0; i+1 < len(s.nodes); i++ {
		a := s.nodes[i].indicator.Bounds()
		b := s.nodes[i+1].indicator.Bounds()
		if b.Y < a.Bottom() {
			t.Fatalf("vertical indicator %d (bottom=%d) overlaps %d (y=%d)", i, a.Bottom(), i+1, b.Y)
		}
	}
}

// TestStepper_VerticalContentNeverPushesLaterStepsOffTheWidget is the
// regression for the page-clipping finding on configure_data: a vertical
// stepper laid its active step's content out at the content's NATURAL height,
// so a content taller than the room left walked every step below it past the
// stepper's own bottom edge. DrawChildrenClipped then culled them, and the
// page silently lost the only way to navigate the wizard.
//
// The containment assertion is the general one — nothing may leave its parent —
// because the specific symptom (three step rows at y > 700 in a 700px stepper)
// is just one shape of that violation.
func TestStepper_VerticalContentNeverPushesLaterStepsOffTheWidget(t *testing.T) {
	withStepperTheme(t)

	s := NewStepper("wizard")
	s.SetOrientation(StepperVertical)
	for i := 0; i < 4; i++ {
		// The first step's content is far taller than the box it will be given,
		// which is exactly the configure_data shape.
		h := 60
		if i == 0 {
			h = 2000
		}
		s.AddStep(fmt.Sprintf("Step %d", i+1), testutil.NewFakeLeaf(fmt.Sprintf("body%d", i), 300, h))
	}
	s.SetActiveStep(0)

	const boxW, boxH = 1000, 700
	s.Measure(render.Constraints{MaxW: boxW, MaxH: boxH})
	s.Layout(render.Rect{X: 0, Y: 0, W: boxW, H: boxH})

	testutil.AssertBoundsContainment(t, s)

	// And say the specific thing too, so a failure names the defect rather than
	// only its category: every step must remain on the widget.
	for i, nd := range s.nodes {
		b := nd.Bounds()
		if b.Y+b.H > boxH {
			t.Errorf("step %d ends at y=%d, past the stepper's %dpx bottom — it is culled at draw time and unreachable",
				i, b.Y+b.H, boxH)
		}
	}
}

// A vertical stepper shares one full-height content pane to the right of the
// rail (TabView split): the active step's content fills the pane, it is never
// squeezed inline between step names.
func TestStepper_VerticalContentKeepsItsNaturalHeightWhenItFits(t *testing.T) {
	withStepperTheme(t)

	s := NewStepper("wizard")
	s.SetOrientation(StepperVertical)
	s.AddStep("One", testutil.NewFakeLeaf("body0", 200, 80))
	s.AddStep("Two", testutil.NewFakeLeaf("body1", 200, 80))
	s.SetActiveStep(0)

	s.Measure(render.Constraints{MaxW: 600, MaxH: 900})
	s.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 900})

	if h := s.stack.Bounds().H; h != 900 {
		t.Errorf("content laid out %dpx tall, want full right-pane height 900", h)
	}
	if x := s.stack.Bounds().X; x != s.effectiveRailWidth() {
		t.Errorf("content starts at x=%d, want right of the %dpx rail", x, s.effectiveRailWidth())
	}
	testutil.AssertBoundsContainment(t, s)
}

// TestStepper_VerticalStarvedContentStaysAlive is the regression for a
// compressed vertical stepper collapsing its active page to zero height: with
// twelve steps the rail alone needs more room than a short box offers, so the
// leftover budget (avail) hits zero and the clamp laid the content out at 0px
// - an unreachable surface (no hit-testing, no drop target) under a rail that
// still shows. The content keeps at least one rail row; below-fold steps were
// already overflowing once avail hit zero, so the floor trades more of the
// same cull-at-draw overflow for an active step that stays editable. (Deliberately
// no AssertBoundsContainment here: the starved regime overflows by definition,
// unlike the roomy NeverPushes case above.)
func TestStepper_VerticalStarvedContentStaysAlive(t *testing.T) {
	withStepperTheme(t)

	s := NewStepper("wizard")
	s.SetOrientation(StepperVertical)
	for i := 0; i < 12; i++ {
		s.AddStep(fmt.Sprintf("Step %d", i+1),
			testutil.NewFakeLeaf(fmt.Sprintf("body%d", i), 300, 60))
	}
	s.SetActiveStep(0)

	nat := s.Measure(render.Constraints{MaxW: 1000, MaxH: 4000})
	// Less than the rail alone needs: the leftover content budget is zero.
	s.Layout(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H / 2})

	page := s.Stack().ActivePage()
	if page == nil {
		t.Fatal("starved stepper has no active page")
	}
	h := page.Bounds().H
	if h <= 0 {
		t.Fatalf("starved active content laid out %dpx tall - the step is a dead surface", h)
	}
	if rowH := s.nodes[0].Bounds().H; h < rowH {
		t.Errorf("starved active content is %dpx tall, want at least one rail row (%d)", h, rowH)
	}
}

// TestStepper_WorkflowKeys pins the keyed-addressing contract: keys parallel
// steps across add/insert/remove, unknown keys never move the rail, and sync
// marks prior steps done with the current glowing.
func TestStepper_WorkflowKeys(t *testing.T) {
	s := NewStepper("wf")
	s.AddStep("Detected", nil)
	s.AddStep("Confirmed", nil)
	s.AddStep("Fixed", nil)

	s.SetStepKey(0, "detected")
	s.SetStepKey(1, "confirmed")
	s.SetStepKey(2, "fixed")

	if got := s.IndexOfStepKey("confirmed"); got != 1 {
		t.Fatalf("IndexOfStepKey(confirmed) = %d, want 1", got)
	}
	if got := s.IndexOfStepKey("missing"); got != -1 {
		t.Fatalf("IndexOfStepKey(missing) = %d, want -1", got)
	}
	if got := s.IndexOfStepKey(""); got != -1 {
		t.Fatalf("IndexOfStepKey(\"\") = %d, want -1 (unkeyed never matches)", got)
	}

	if !s.SyncWorkflowState("confirmed") {
		t.Fatal("SyncWorkflowState(confirmed) reported false, want true")
	}
	if got := s.ActiveStep(); got != 1 {
		t.Fatalf("ActiveStep = %d, want 1", got)
	}
	if got := s.ActiveKey(); got != "confirmed" {
		t.Fatalf("ActiveKey = %q, want confirmed", got)
	}

	s.InsertStep(1, "Triaged", nil)
	s.SetStepKey(1, "triaged")
	if got := s.IndexOfStepKey("confirmed"); got != 2 {
		t.Fatalf("after insert: IndexOfStepKey(confirmed) = %d, want 2", got)
	}
	if got := s.StepKey(1); got != "triaged" {
		t.Fatalf("StepKey(1) = %q, want triaged", got)
	}

	s.RemoveStep(1)
	if got := s.IndexOfStepKey("confirmed"); got != 1 {
		t.Fatalf("after remove: IndexOfStepKey(confirmed) = %d, want 1", got)
	}
	if len(s.stepKeys) != s.Count() {
		t.Fatalf("len(stepKeys) = %d, Count = %d: parallel slice drifted", len(s.stepKeys), s.Count())
	}

	before := s.ActiveStep()
	if s.SyncWorkflowState("missing") {
		t.Fatal("SyncWorkflowState(missing) reported true, want false")
	}
	if got := s.ActiveStep(); got != before {
		t.Fatalf("failed sync moved ActiveStep to %d, want %d", got, before)
	}
	if s.SetActiveKey("missing") {
		t.Fatal("SetActiveKey(missing) reported true, want false")
	}
}

// TestStepper_WorkflowBranchJump covers the split case: one button per outgoing
// edge means SetActiveKey jumps forward past the rail order, not Next.
func TestStepper_WorkflowBranchJump(t *testing.T) {
	s := NewStepper("branch")
	s.AddStep("Propose", nil)
	s.AddStep("FastTrack", nil)
	s.AddStep("FullReview", nil)
	s.SetStepKey(0, "propose")
	s.SetStepKey(1, "fast")
	s.SetStepKey(2, "full")

	if !s.SetActiveKey("full") {
		t.Fatal("SetActiveKey(full) reported false, want true")
	}
	if got := s.ActiveStep(); got != 2 {
		t.Fatalf("ActiveStep = %d, want 2 (branch jump, not Next)", got)
	}
}

// TestStepper_ActiveStepBindableOutput keeps the catalog honest: the declared
// activeStep output must resolve to real methods so generated bindings emit
// reflection-free calls.
func TestStepper_ActiveStepBindableOutput(t *testing.T) {
	w, ok := catalog.Get("Stepper")
	if !ok {
		t.Fatal("Stepper is not registered")
	}
	byField := map[string]catalog.BindOutput{}
	for _, o := range w.Outputs {
		byField[o.Field] = o
	}
	out, ok := byField["activeStep"]
	if !ok || out.Type != "int" {
		t.Fatalf("Stepper missing activeStep/int output: %+v", w.Outputs)
	}
	assertNullaryIntAccessor(t, w.New("Stepper1"), out.Accessor)
}
