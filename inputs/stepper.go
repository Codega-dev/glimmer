package inputs

import (
	"fmt"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// StepperOrientation selects the axis a Stepper lays its steps along.
//
//   - StepperHorizontal (default): a left-to-right row of numbered nodes
//     joined by horizontal connectors, MUI's default Stepper. Optional
//     content renders in a pane below the row.
//   - StepperVertical: a top-to-bottom rail down the left edge with the
//     active step's content filling the pane to its right (the TabView
//     vertical split), so every step shares one full-height content area
//     instead of expanding inline between step names.
type StepperOrientation int

const (
	StepperHorizontal StepperOrientation = iota
	StepperVertical
)

// StepperVariant is an alias for StepperOrientation, kept so the Stepper
// family has its own Variant vocabulary while sharing the single axis scale
// (Horizontal / Vertical): an identical type, so Stepper* names keep
// compiling wherever they are used today (host pages, scenes, schema).
// Fronted by the Variant()/
// SetVariant() pair below over the Orientation field — a Variant *field*
// would collide with the method and duplicate the live axis. AlternativeLabel
// stays separate: it is a horizontal-only sub-layout (MUI alternativeLabel),
// not an axis.
type StepperVariant = StepperOrientation

// Step geometry in SpacingBase grid units (was Tokens.StepIndicatorSize /
// StepConnectorThickness); resolved to pixels via theme.Space at draw time.
const (
	stepIndicatorUnits = 6   // 24dp step node circle diameter
	stepConnectorUnits = 0.5 // 2dp connector line thickness
)

// Stepper is an ordered progress indicator: a sequence of numbered nodes
// joined by connectors, each in one of several states (active / completed /
// error / disabled / optional). It mirrors MUI's Stepper
// (https://mui.com/material-ui/react-stepper/): Horizontal or Vertical
// orientation, an AlternativeLabel layout (label under the icon), and Linear
// (sequential, un-reached steps inert) vs NonLinear (every step clickable)
// navigation.
//
// It is a sibling of [TabView], built from the same substrate: an optional
// [StackedWidget] holds per-step content (one page per step; nil for a
// header-only progress rail), and step selection cross-wires to it. The step
// nodes compose Avatar (the numbered/checked circle) and Label
// (title + optional caption) rather than repainting either.
//
// Variants shipped (registered in variants_builtin_containers.go, mirroring the
// shapes MUI's Stepper page is built around): Horizontal (the default rail,
// labels beside the icons), Vertical (rail down the left edge, content in the
// right pane TabView-style), AlternativeLabel (horizontal, labels centred
// beneath the icons) and NonLinear (every step reachable in any order,
// orientation left free). Each is the Orientation / AlternativeLabel /
// NonLinear fields fixed to a named combination, with no style half — and each
// declares the fields it leaves for the host to set, so a Vertical stepper
// stops offering AlternativeLabel, which it ignores. Per-step state is set
// through SetStepCompleted / SetStepError / SetStepDisabled / SetStepOptional /
// SetStepIcon.
//
// **invariant:** activeStep is in [0, len(nodes)-1] whenever nodes is
// non-empty; len(nodes) == stack.Count() == len(stepKeys) at all times —
// AddStep appends one node, one content page (possibly nil), and one key
// (possibly "") atomically.
type Stepper struct {
	*core.BaseWidget

	nodes []*stepNode
	stack *StackedWidget

	// stepKeys parallels nodes: an optional caller-assigned key per step
	// (a workflow state id when the rail fronts a ticket workflow, else
	// ""). Empty means unkeyed — positional addressing still applies.
	stepKeys []string

	activeStep int

	// completedThrough remembers the CompletedThrough field value (a 1-based
	// step count). Steps appended at index i are completed iff i < n. When
	// the rail has at least n steps, CompletedThrough() reports the number of
	// leading completed steps instead, so later manual calls are reflected.
	completedThrough int

	// stepSource, when set via SetSource, drives step membership (one step
	// per row: label from row.Label, key from row.Key). See
	// stepper_source.go. Do not assign directly.
	stepSource StepSource
	stepUnsub  func()
	stepRows   []data.Row
	fetch      data.FetchState
	dataTick   int
	dataErr    *DataError

	// Orientation lays the steps horizontally (default) or vertically.
	Orientation StepperOrientation
	// AlternativeLabel places each step's label beneath its icon rather than
	// beside it. Horizontal only (ignored when Vertical). MUI alternativeLabel.
	AlternativeLabel bool
	// NonLinear makes every step clickable regardless of completion (MUI
	// nonLinear). Linear (the default) leaves un-reached steps inert and only
	// lets the user jump back to a completed step.
	NonLinear bool

	// RailWidth is the extent of the left rail when Orientation is Vertical.
	// Ignored in horizontal mode. Mirrors TabView.RailWidth so the vertical
	// split converges on one shape: rail left, content filling the right pane.
	// Default 160.
	RailWidth int

	// InDesigner, when true, makes every step a live click target regardless of
	// the linear / NonLinear reachability rules, so a WYSIWYG host can
	// navigate to any step and edit its content. It neither changes the authored
	// NonLinear value nor persists — set it via SetInDesigner.
	InDesigner bool

	// withContent is true once any non-nil content page has been added, so the
	// horizontal layout reserves a content pane below the rail.
	withContent bool

	// hostLayout, when set by a widget that composes this Stepper as part of
	// its own layout (TabView's step rail), replaces the self-relayout every
	// live setter performs: the host re-lays the rail inside its own viewport
	// (scroll offset, clipped bounds) instead of the Stepper re-laying itself
	// at whatever bounds it last held.
	hostLayout func()

	stepChanged core.Publisher[int]

	// statesStale is set by the theme hook and cleared by refreshStates.
	// **invariant:** while it is set, the nodes' resolved visuals belong to
	// the previous theme and must not be read without flushStates; Measure,
	// Layout and Draw flush first.
	statesStale bool

	autoMin render.Size
	// autoMin is the Hints.Min this stepper set for itself last (the horizontal
	// rail's intrinsic minimum), so an owner's own SetMinSize is never
	// overwritten.
}

// NewStepper constructs an empty horizontal, linear Stepper. Add steps with
// AddStep. The first step added becomes active.
func NewStepper(id string) *Stepper {
	s := &Stepper{BaseWidget: core.NewBaseWidget(id), RailWidth: 160}
	s.SetSelf(s)
	// Fill the available width so connectors stretch; hug content vertically —
	// a header-only rail shouldn't grab a tall parent's leftover height.
	s.SetStretch(1, 0)

	s.stack = NewStackedWidget(id + "_content")
	s.stack.SetParent(s)

	s.AddUnmountCancel(theme.SubscribeThemeChange(func() {
		// Deferred to the next Measure / Layout / Draw; a detached stepper
		// stays O(1) per theme switch.
		if s.statesStale {
			return
		}
		s.statesStale = true
		s.Repaint()
	}))
	return s
}

// SubscribeStepChanged registers fn to run whenever the active step changes.
// Returns a handle that unsubscribes fn when called.
func (s *Stepper) SubscribeStepChanged(fn func(int)) func() {
	return s.stepChanged.Subscribe(fn)
}

// AddStep appends a step labelled label with an optional content widget (pass
// nil for a header-only rail). The first step added becomes active.
func (s *Stepper) AddStep(label string, content core.Widget) {
	idx := len(s.nodes)
	n := newStepNode(fmt.Sprintf("%s_step_%d", s.ID(), idx), idx)
	n.primary.SetText(label)
	n.SetParent(s)
	s.nodes = append(s.nodes, n)
	s.stepKeys = append(s.stepKeys, "")

	// A remembered CompletedThrough value ticks steps appended later.
	n.completed = len(s.nodes)-1 < s.completedThrough

	// One page per step keeps node index == page index, so the invariant
	// len(nodes) == stack.Count() holds and Select(i) drives the right page.
	s.stack.AddPage(content)
	if content != nil {
		s.withContent = true
	}
	if idx == 0 {
		s.activeStep = 0
	}
	s.refreshStates()
	s.Repaint()
}

// AddChild forwards to AddStep with an auto-generated label so drag-drop
// tooling that calls the generic core.Widget.AddChild produces a working step
// (mirrors TabView.AddChild).
func (s *Stepper) AddChild(w core.Widget) {
	s.AddStep(fmt.Sprintf("Step %d", len(s.nodes)+1), w)
}

// InsertStep inserts a step labelled label at idx, shifting the steps after it
// along. idx is clamped to [0, Count()]. The displayed number of every step is
// its position, re-derived by refreshStates, so the rail renumbers itself.
func (s *Stepper) InsertStep(idx int, label string, content core.Widget) {
	if idx < 0 {
		idx = 0
	}
	if idx >= len(s.nodes) {
		s.AddStep(label, content)
		return
	}
	n := newStepNode(fmt.Sprintf("%s_step_%d", s.ID(), len(s.nodes)), idx)
	n.primary.SetText(label)
	n.SetParent(s)
	s.nodes = append(s.nodes, nil)
	copy(s.nodes[idx+1:], s.nodes[idx:])
	s.nodes[idx] = n
	s.stepKeys = append(s.stepKeys, "")
	copy(s.stepKeys[idx+1:], s.stepKeys[idx:])
	s.stepKeys[idx] = ""

	// A remembered CompletedThrough value ticks steps inserted later.
	n.completed = idx < s.completedThrough

	// One page per step, inserted at the same slot: the invariant
	// len(nodes) == stack.Count() is what makes Select(i) drive the right page.
	s.stack.InsertPage(idx, content)
	if content != nil {
		s.withContent = true
	}
	if idx <= s.activeStep && len(s.nodes) > 1 {
		s.activeStep++
	}
	s.refreshStates()
	s.Repaint()
}

// InsertChild inserts w as the step at index with an auto-generated label, the
// indexed counterpart of AddChild. Overriding it is what keeps the child out of
// BaseWidget's own list, which a Stepper never lays out or draws.
func (s *Stepper) InsertChild(w core.Widget, index int) {
	s.InsertStep(index, fmt.Sprintf("Step %d", index+1), w)
}

// HonorsChildIndex reports true: steps are an ordered rail addressed by
// position. Satisfies [core.ChildHost].
func (s *Stepper) HonorsChildIndex() bool { return true }

// RemoveChild removes the step whose content page is w. No-op if w is not a
// step's content (mirrors TabView.RemoveChild).
func (s *Stepper) RemoveChild(w core.Widget) {
	if w == nil {
		return
	}
	for i, p := range s.stack.Pages() {
		if p == w {
			s.RemoveStep(i)
			return
		}
	}
}

// RemoveStep drops the step at idx and its content page, keeping node index and
// page index aligned. The active step is clamped to the new range. No-op if idx
// is out of range.
func (s *Stepper) RemoveStep(idx int) {
	if idx < 0 || idx >= len(s.nodes) {
		return
	}
	n := s.nodes[idx]
	core.FireUnmount(n)
	n.SetParent(nil)
	s.nodes = append(s.nodes[:idx], s.nodes[idx+1:]...)
	s.stepKeys = append(s.stepKeys[:idx], s.stepKeys[idx+1:]...)
	s.stack.RemovePage(idx)

	s.withContent = false
	for _, p := range s.stack.Pages() {
		if p != nil {
			s.withContent = true
			break
		}
	}
	if s.activeStep >= len(s.nodes) {
		s.activeStep = len(s.nodes) - 1
	}
	if s.activeStep < 0 {
		s.activeStep = 0
	}
	s.refreshStates()
	s.Repaint()
}

// moveStep relocates the step at from to index to, carrying its node (and so
// its completed / error / disabled / caption / icon state), key and content
// page; the active step follows its node. to is the step's final index,
// clamped to the step range. Source sync converges order through it, and a
// composing host (TabView's step rail) calls it when the destination it
// mirrors is reordered.
func (s *Stepper) moveStep(from, to int) {
	n := len(s.nodes)
	if from < 0 || from >= n {
		return
	}
	to = max(0, min(to, n-1))
	if from == to {
		return
	}
	active := s.nodes[s.activeStep]
	// The page slice is spliced in place rather than through RemovePage /
	// InsertPage: a moved page is the same live page, so it must not be
	// unmounted on the way.
	node, key, page := s.nodes[from], s.stepKeys[from], s.stack.pages[from]
	s.nodes = append(s.nodes[:from], s.nodes[from+1:]...)
	s.stepKeys = append(s.stepKeys[:from], s.stepKeys[from+1:]...)
	s.stack.pages = append(s.stack.pages[:from], s.stack.pages[from+1:]...)
	s.nodes = append(s.nodes[:to], append([]*stepNode{node}, s.nodes[to:]...)...)
	s.stepKeys = append(s.stepKeys[:to], append([]string{key}, s.stepKeys[to:]...)...)
	s.stack.pages = append(s.stack.pages[:to], append([]core.Widget{page}, s.stack.pages[to:]...)...)
	for i, nd := range s.nodes {
		if nd == active {
			s.activeStep = i
		}
	}
	s.stack.Active = s.activeStep
	s.refreshStates()
	s.relayout()
	s.Repaint()
}

// Count returns the number of steps.
func (s *Stepper) Count() int { return len(s.nodes) }

// ActiveStep returns the index of the current step.
func (s *Stepper) ActiveStep() int { return s.activeStep }

// Active is a generic alias for ActiveStep, mirroring TabView.Active — the
// the host canvas uses the `interface{ Active() int }` shape to hide inactive
// step content and preserve the shown step across a live-widget rebuild.
func (s *Stepper) Active() int { return s.activeStep }

// SetInDesigner toggles host navigation mode (see InDesigner) and
// re-derives per-step clickability so every step becomes reachable at once.
func (s *Stepper) SetInDesigner(on bool) {
	s.InDesigner = on
	s.refreshStates()
}

// Stack exposes the underlying content StackedWidget.
func (s *Stepper) Stack() *StackedWidget { return s.stack }

// SetActiveStep activates the step at idx (no-op if out of range or already
// active), syncing the content page and firing StepChanged.
func (s *Stepper) SetActiveStep(idx int) {
	if idx < 0 || idx >= len(s.nodes) || idx == s.activeStep {
		return
	}
	s.activeStep = idx
	s.stack.Select(idx)
	s.refreshStates()
	s.relayout()
	s.stepChanged.Publish(idx)
	s.Repaint()
}

// Next advances to the following step; Back returns to the previous one. Both
// clamp at the ends via SetActiveStep.
func (s *Stepper) Next() { s.SetActiveStep(s.activeStep + 1) }
func (s *Stepper) Back() { s.SetActiveStep(s.activeStep - 1) }

// Reset clears every step's completed/error state and returns to the first
// step.
func (s *Stepper) Reset() {
	for _, n := range s.nodes {
		n.completed = false
		n.hasError = false
	}
	s.completedThrough = 0
	if len(s.nodes) > 0 && s.activeStep != 0 {
		s.stack.Select(0)
	}
	s.activeStep = 0
	s.refreshStates()
	s.relayout()
	s.stepChanged.Publish(0)
	s.Repaint()
}

// Workflow-keyed addressing is how a stepper behaves when bound to a
// workflow-backed record: the caller pins one opaque key per step (normally
// the workflow state id), then navigates and marks progress by key instead
// of by position. A split needs one button per outgoing edge because Next
// only walks rail order — a branch is a key jump via SetActiveKey.
//
// Edit/preview falls out of the existing structure: the stack shows only the
// active page (inactive pages are inert, not merely hidden) and linear mode
// leaves unreached steps inert on the rail, so the active step is the only
// editable one by construction while every other step is a rail preview.

// SetStepKey pins key to step idx. No-op on an out-of-range idx. An empty key
// clears the slot back to unkeyed.
func (s *Stepper) SetStepKey(idx int, key string) {
	if idx < 0 || idx >= len(s.nodes) {
		return
	}
	s.stepKeys[idx] = key
}

// StepKey returns step idx's key, or "" when idx is out of range or unkeyed.
func (s *Stepper) StepKey(idx int) string {
	if idx < 0 || idx >= len(s.stepKeys) {
		return ""
	}
	return s.stepKeys[idx]
}

// IndexOfStepKey returns the first step carrying key, or -1 when no step does.
// An empty key never matches — unkeyed steps are position-addressed only.
func (s *Stepper) IndexOfStepKey(key string) int {
	if key == "" {
		return -1
	}
	for i, k := range s.stepKeys {
		if k == key {
			return i
		}
	}
	return -1
}

// ActiveKey returns the active step's key, or "" when it is unkeyed.
func (s *Stepper) ActiveKey() string { return s.StepKey(s.activeStep) }

// SetActiveKey activates the step carrying key. It reports false and moves
// nothing when no step carries key — a branch to an unbuilt state is a
// caller bug, not a clamp-to-nearest.
func (s *Stepper) SetActiveKey(key string) bool {
	idx := s.IndexOfStepKey(key)
	if idx < 0 {
		return false
	}
	s.SetActiveStep(idx)
	return true
}

// MarkCompletedThrough marks every step up to and including idx done and clears
// every step after it, so the rail reads as progress reached through idx.
// No-op on an out-of-range idx. It does not move the active step — pair with
// SetActiveStep, or use SyncWorkflowState for the standard
// (prior done, current glowing) rail look.
func (s *Stepper) MarkCompletedThrough(idx int) {
	if idx < 0 || idx >= len(s.nodes) {
		return
	}
	for i := range s.nodes {
		n := s.node(i)
		if n == nil {
			continue
		}
		done := i <= idx
		if n.completed != done {
			n.completed = done
		}
	}
	s.completedThrough = idx + 1
	s.refreshStates()
	s.Repaint()
}

// SetCompletedThrough ticks steps 1 through n (indices 0..n-1) as completed
// and clears every later step. n <= 0 clears every step. It does not move the
// active step. Unlike MarkCompletedThrough (0-based index), n is a 1-based
// step count. The value is remembered, so steps appended afterwards are
// completed iff their index is less than n.
func (s *Stepper) SetCompletedThrough(n int) {
	if n < 0 {
		n = 0
	}
	s.completedThrough = n
	for i := range s.nodes {
		nd := s.node(i)
		if nd == nil {
			continue
		}
		nd.completed = i < n
	}
	s.refreshStates()
	s.Repaint()
}

// CompletedThrough reports the remembered value while the rail has fewer than
// n steps; once it has at least n steps it reports the number of leading
// completed steps, so a later MarkCompletedThrough, SetStepCompleted,
// SyncWorkflowState or Reset is reflected.
func (s *Stepper) CompletedThrough() int {
	n := s.completedThrough
	if n < 0 {
		n = 0
	}
	if len(s.nodes) < n {
		return n
	}
	count := 0
	for i := range s.nodes {
		nd := s.node(i)
		if nd == nil || !nd.completed {
			break
		}
		count++
	}
	return count
}

// SyncWorkflowState points the rail at the step carrying activeKey and marks
// every step before it completed. Steps after it are cleared, never disabled
// here — reachability is the caller's policy (linear locks the future,
// branching leaves candidate targets reachable via their own buttons). It
// reports false and moves nothing when no step carries activeKey.
func (s *Stepper) SyncWorkflowState(activeKey string) bool {
	idx := s.IndexOfStepKey(activeKey)
	if idx < 0 {
		return false
	}
	s.activeStep = idx
	s.stack.Select(idx)
	for i := range s.nodes {
		n := s.node(i)
		if n == nil {
			continue
		}
		n.completed = i < idx
		if i > idx {
			n.hasError = false
		}
	}
	s.completedThrough = idx
	s.refreshStates()
	s.relayout()
	s.stepChanged.Publish(idx)
	s.Repaint()
	return true
}

// SetOrientation / SetAlternativeLabel / SetNonLinear are the live setters the
// host's field editors write through; they re-derive state and relayout so
// a change is visible immediately.
func (s *Stepper) SetOrientation(o StepperOrientation) {
	s.Orientation = o
	s.refreshStates()
	s.relayout()
}

// Variant returns the step axis (Horizontal / Vertical) under the
// framework's Variant name. Delegates to the Orientation field — the single
// source of truth the five layout/paint sites branch on.
func (s *Stepper) Variant() StepperVariant { return s.Orientation }

// SetVariant switches the step axis under the framework's Variant name.
// Delegates to SetOrientation, so states re-derive and the rail relayouts
// exactly as they do for Orientation callers (including the host).
func (s *Stepper) SetVariant(v StepperVariant) { s.SetOrientation(v) }

func (s *Stepper) SetAlternativeLabel(on bool) {
	s.AlternativeLabel = on
	s.refreshStates()
	s.relayout()
}

func (s *Stepper) SetNonLinear(on bool) {
	s.NonLinear = on
	s.refreshStates()
}

// SetStepLabel renames step idx. No-op on an out-of-range idx. The label also
// rides in AddStep; this is the live-rename path a host wires.
func (s *Stepper) SetStepLabel(idx int, label string) {
	if n := s.node(idx); n != nil {
		n.primary.SetText(label)
		s.relayout()
		s.Repaint()
	}
}

// StepLabel returns step idx's primary label, or "" if out of range.
func (s *Stepper) StepLabel(idx int) string {
	if n := s.node(idx); n != nil {
		return n.primary.Text
	}
	return ""
}

// SetStepCompleted marks step idx done (a check node). SetStepError toggles the
// error state (an error node + Error-toned label). SetStepDisabled makes a step
// inert and dimmed. SetStepOptional shows a caption under the label ("Optional"
// or any helper text). SetStepIcon overrides the node glyph with a Material
// Symbols name (completed/error still win). All no-op on an out-of-range idx.
func (s *Stepper) SetStepCompleted(idx int, done bool) {
	if n := s.node(idx); n != nil {
		n.completed = done
		// Keep the remembered CompletedThrough value aligned with the
		// leading completed run, so later calls win for future steps too.
		n := 0
		for i := range s.nodes {
			if nd := s.node(i); nd != nil && nd.completed {
				n++
			} else {
				break
			}
		}
		s.completedThrough = n
		s.refreshStates()
		s.Repaint()
	}
}

func (s *Stepper) SetStepError(idx int, on bool) {
	if n := s.node(idx); n != nil {
		n.hasError = on
		s.refreshStates()
		s.Repaint()
	}
}

// SetStepErrorText sets (and shows, in the Error tone) the caption message for
// step idx and marks it errored. Pass "" to clear the message; the error flag
// is left to SetStepError.
func (s *Stepper) SetStepErrorText(idx int, text string) {
	if n := s.node(idx); n != nil {
		n.errorText = text
		if text != "" {
			n.hasError = true
		}
		s.refreshStates()
		s.relayout()
	}
}

func (s *Stepper) SetStepDisabled(idx int, disabled bool) {
	if n := s.node(idx); n != nil {
		n.disabled = disabled
		s.refreshStates()
		s.Repaint()
	}
}

func (s *Stepper) SetStepOptional(idx int, text string) {
	if n := s.node(idx); n != nil {
		n.optionalText = text
		s.refreshStates()
		s.relayout()
	}
}

func (s *Stepper) SetStepIcon(idx int, iconName string) {
	if n := s.node(idx); n != nil {
		n.customIcon = iconName
		s.refreshStates()
		s.Repaint()
	}
}

func (s *Stepper) node(idx int) *stepNode {
	if idx < 0 || idx >= len(s.nodes) {
		return nil
	}
	return s.nodes[idx]
}

// flushStates re-derives the node states when a theme change left them stale.
func (s *Stepper) flushStates() {
	if s.statesStale {
		s.refreshStates()
	}
}

// refreshStates re-derives each node's active flag, layout mode, clickability
// (per linear/non-linear rules) and re-resolves its visual.
func (s *Stepper) refreshStates() {
	s.statesStale = false
	vertical := s.Orientation == StepperVertical
	for i, n := range s.nodes {
		n.index = i
		n.active = i == s.activeStep
		n.vertical = vertical
		n.alternativeLabel = s.AlternativeLabel && !vertical

		clickable := false
		switch {
		case s.InDesigner:
			// Designer: every step is navigable so its content can be edited,
			// regardless of the linear / disabled runtime rules.
			clickable = true
		case n.disabled:
			clickable = false
		case s.NonLinear:
			clickable = true
		default:
			// Linear: only a completed prior step is reachable (click to go
			// back). Future, un-reached steps stay inert — that's the
			// "no dead controls" disabled affordance, not a live no-op.
			clickable = n.completed && !n.active
		}
		if clickable {
			idx := i
			n.onActivate = func() { s.SetActiveStep(idx) }
		} else {
			n.onActivate = nil
		}
		n.refreshVisual()
	}
}

func (s *Stepper) relayout() {
	if s.hostLayout != nil {
		s.hostLayout()
		return
	}
	if b := s.Bounds(); !b.IsEmpty() {
		s.Layout(b)
	}
}

// Children exposes the step nodes and the content stack so the dispatcher
// routes hover/click to them. Overriding Children obliges overriding Draw
// (below), which paints connectors and then the children.
func (s *Stepper) Children() []core.Widget {
	out := make([]core.Widget, 0, len(s.nodes)+1)
	for _, n := range s.nodes {
		out = append(out, n)
	}
	out = append(out, s.stack)
	if s.failedData() {
		out = append(out, s.dataErrorFor().IconWidget())
	}
	return out
}

// AllChildren returns the nodes and the stack plus the failed widget
// once built, whether or not it shows now.
func (s *Stepper) AllChildren() []core.Widget {
	out := s.Children()
	if s.dataErr == nil {
		return out
	}
	for _, w := range out {
		if w == core.Widget(s.dataErr) {
			return out
		}
	}
	return append(append([]core.Widget(nil), out...), core.Widget(s.dataErr))
}

func (s *Stepper) Measure(c render.Constraints) render.Size {
	s.flushStates()
	tok := theme.Active().Tokens
	if len(s.nodes) == 0 {
		if s.waitingData() || s.failedData() {
			h := 80
			if c.MaxH > 0 && h > c.MaxH {
				h = c.MaxH
			}
			return s.ClampToHints(render.Size{W: c.MaxW, H: h}, c)
		}
		s.syncMin(render.Size{})
		return s.ClampToHints(render.Size{}, c)
	}
	s.syncNodeModes()
	nodeC := render.Constraints{MaxW: c.MaxW, MaxH: c.MaxH}
	if s.Orientation == StepperVertical {
		return s.measureVertical(c, tok, nodeC)
	}
	return s.measureHorizontal(c, tok, nodeC)
}

func (s *Stepper) measureHorizontal(c render.Constraints, tok theme.Tokens, nodeC render.Constraints) render.Size {
	connMin := tok.Space(6)
	totalW, maxH := 0, 0
	for i, n := range s.nodes {
		sz := n.Measure(nodeC)
		totalW += sz.W
		if i < len(s.nodes)-1 {
			totalW += connMin
		}
		if sz.H > maxH {
			maxH = sz.H
		}
	}
	natural := render.Size{W: totalW, H: maxH}
	if s.withContent {
		cs := s.stack.Measure(render.Constraints{MaxW: c.MaxW, MaxH: c.MaxH})
		if cs.W > natural.W {
			natural.W = cs.W
		}
		natural.H += tok.Space(3) + cs.H
	}
	// The automatic minimum is the rail's intrinsic size, measured
	// unconstrained so a tight incoming constraint cannot shrink it below
	// what layout needs: the nodes' natural widths plus the connector gap
	// layoutHorizontal enforces, so a caller given only the minimum still
	// contains every node. Height is the tallest node, plus Space(3) when
	// withContent is set and only the content stack's declared minimum —
	// never its natural height, which layoutHorizontal fits under the
	// header instead of flooring on.
	minW, minH := 0, 0
	for i, n := range s.nodes {
		sz := n.Measure(render.Constraints{})
		minW += sz.W
		if i < len(s.nodes)-1 {
			minW += connMin
		}
		if sz.H > minH {
			minH = sz.H
		}
	}
	minSize := render.Size{W: minW, H: minH}
	if s.withContent {
		minSize.H += tok.Space(3) + s.stack.Hints.Min.H
	}
	s.syncMin(minSize)
	return s.ClampToHints(natural, c)
}

// syncMin keeps the intrinsic minimum at the horizontal rail's size, unless
// an owner set its own (a Hints.Min this stepper did not write). A zero size
// clears the automatic minimum, so an empty stepper or a vertical one keeps
// no minimum of its own.
func (s *Stepper) syncMin(m render.Size) {
	if s.Hints.Min == (render.Size{}) || s.Hints.Min == s.autoMin {
		s.Hints.Min = m
		s.autoMin = m
	}
}

func (s *Stepper) effectiveRailWidth() int {
	if s.RailWidth > 0 {
		return s.RailWidth
	}
	return 160
}

func (s *Stepper) measureVertical(c render.Constraints, tok theme.Tokens, nodeC render.Constraints) render.Size {
	// Vertical layout clamps the rail to the given width, so the horizontal
	// rail's minimum does not apply.
	s.syncMin(render.Size{})
	connGap := tok.Space(4)
	railW := s.effectiveRailWidth()
	totalH := 0
	for i, n := range s.nodes {
		sz := n.Measure(render.Constraints{MaxW: railW, MaxH: nodeC.MaxH})
		totalH += sz.H
		if i < len(s.nodes)-1 {
			totalH += connGap
		}
	}
	// Content fills the right pane (TabView vertical split): every step shares
	// one full-height area instead of expanding inline between step names.
	stackW := c.MaxW - railW
	if stackW < 0 {
		stackW = 0
	}
	cs := s.stack.Measure(render.Constraints{MaxW: stackW, MaxH: c.MaxH})
	natural := render.Size{W: railW + cs.W, H: totalH}
	if cs.H > natural.H {
		natural.H = cs.H
	}
	return s.ClampToHints(natural, c)
}

func (s *Stepper) Layout(r render.Rect) {
	s.flushStates()
	s.SetBounds(r)
	s.layoutDataError()
	tok := theme.Active().Tokens
	if len(s.nodes) == 0 {
		s.stack.Layout(render.Rect{X: r.X, Y: r.Y, W: 0, H: 0})
		return
	}
	s.syncNodeModes()
	if s.Orientation == StepperVertical {
		s.layoutVertical(r, tok)
		return
	}
	s.layoutHorizontal(r, tok)
}

// syncNodeModes pushes the orientation / alternative-label choice into each
// node so direct field assignment (not just the setters) is honoured at
// measure and layout time.
func (s *Stepper) syncNodeModes() {
	vertical := s.Orientation == StepperVertical
	for _, n := range s.nodes {
		n.vertical = vertical
		n.alternativeLabel = s.AlternativeLabel && !vertical
	}
}

func (s *Stepper) layoutHorizontal(r render.Rect, tok theme.Tokens) {
	n := len(s.nodes)
	nodeC := render.Constraints{MaxW: r.W, MaxH: r.H}
	widths := make([]int, n)
	sumW, headerH := 0, 0
	for i, nd := range s.nodes {
		sz := nd.Measure(nodeC)
		widths[i] = sz.W
		sumW += sz.W
		if sz.H > headerH {
			headerH = sz.H
		}
	}
	gap := 0
	if n > 1 {
		leftover := r.W - sumW
		if minGap := (n - 1) * tok.Space(6); leftover < minGap {
			leftover = minGap
		}
		gap = leftover / (n - 1)
	}
	x := r.X
	for i, nd := range s.nodes {
		nd.Layout(render.Rect{X: x, Y: r.Y, W: widths[i], H: headerH})
		x += widths[i]
		if i < n-1 {
			x += gap
		}
	}
	if s.withContent {
		cy := r.Y + headerH + tok.Space(3)
		ch := r.Bottom() - cy
		if ch < 0 {
			ch = 0
		}
		s.stack.Layout(render.Rect{X: r.X, Y: cy, W: r.W, H: ch})
		return
	}
	s.stack.Layout(render.Rect{X: r.X, Y: r.Y + headerH, W: 0, H: 0})
}

func (s *Stepper) layoutVertical(r render.Rect, tok theme.Tokens) {
	// Rail-right split (TabView vertical shape): the step rail owns a fixed
	// left column and the content stack fills the pane to its right at full
	// height. The container is never nested between step names, so every step
	// shares one content area that fills the available space.
	railW := s.effectiveRailWidth()
	if railW > r.W {
		railW = r.W
	}
	connGap := tok.Space(4)
	y := r.Y
	for i, nd := range s.nodes {
		h := nd.Measure(render.Constraints{MaxW: railW, MaxH: r.H}).H
		nd.Layout(render.Rect{X: r.X, Y: y, W: railW, H: h})
		y += h
		if i < len(s.nodes)-1 {
			y += connGap
		}
	}
	stackW := r.W - railW
	if stackW < 0 {
		stackW = 0
	}
	s.stack.Layout(render.Rect{X: r.X + railW, Y: r.Y, W: stackW, H: r.H})
}

func (s *Stepper) Draw(surf canvas.Surface) {
	if s.waitingData() {
		s.drawDataWaiting(surf)
		return
	}
	if s.failedData() {
		s.drawDataError(surf)
		return
	}
	s.flushStates()
	s.drawConnectors(surf)
	core.DrawChildrenClipped(surf, s.Bounds(), s.Children())
}

// drawConnectors paints the line between each pair of adjacent step indicators,
// using their laid-out bounds so the line tracks the indicator centres in every
// layout mode. A connector is Primary once its preceding step is completed
// (the path is "done"), else OutlineVariant — the same quiet tone as an
// upcoming step's dot, so the not-yet-traveled rail reads as one continuous
// track. Connectors are drawn *under* the step nodes. AlternativeLabel and
// vertical connectors run centre-to-centre so the indicators paint over the
// ends; the default label-beside layout instead clears each label box and the
// next indicator by Space(2), keeping the line out from under the glow bloom.
func (s *Stepper) drawConnectors(surf canvas.Surface) {
	tok := theme.Active().Tokens
	th := tok.Space(stepConnectorUnits)
	for i := 0; i+1 < len(s.nodes); i++ {
		a := s.nodes[i].indicator.Bounds()
		b := s.nodes[i+1].indicator.Bounds()
		if a.IsEmpty() || b.IsEmpty() {
			continue
		}
		col := tok.OutlineVariant
		if s.nodes[i].completed {
			col = tok.Primary
		}
		if s.Orientation == StepperVertical {
			y0, y1 := a.Y+a.H/2, b.Y+b.H/2
			if y1 <= y0 {
				continue
			}
			x := a.X + a.W/2 - th/2
			render.DrawRoundedFilled(surf, render.Rect{X: x, Y: y0, W: th, H: y1 - y0}, 0, col)
			continue
		}
		// AlternativeLabel centres labels under the icons, so the connector runs
		// icon-centre to icon-centre (the dots paint over its ends). The default
		// label-beside layout puts the label to the icon's right, so there the
		// line starts after this step's box plus a clearance and ends before
		// the next indicator plus a clearance, keeping it out from under the
		// translucent glow bloom.
		x0, x1 := a.X+a.W/2, b.X+b.W/2
		if !s.AlternativeLabel {
			gap := tok.Space(2)
			x0 = s.nodes[i].Bounds().Right() + gap
			x1 = b.X - gap
		}
		if x1 <= x0 {
			continue
		}
		y := a.Y + a.H/2 - th/2
		render.DrawRoundedFilled(surf, render.Rect{X: x0, Y: y, W: x1 - x0, H: th}, 0, col)
	}
}

// ── stepNode: the per-step header composite ─────────────────────────────────

// stepMark selects how a step's indicator paints. A markDisc step draws through
// its Avatar child (a tonal disc + check / error glyph); markGlow and
// markFaint hide the Avatar and let stepNode.Draw paint a dot instead — a live
// Primary "you are here" glow for the active step, a quiet dot for one ahead.
type stepMark int

const (
	markDisc stepMark = iota
	markGlow
	markFaint
)

// stepNode composes the circular indicator (Avatar) and the label
// column (a primary Label plus an optional caption) for one step. It is
// unexported, so the conformance gate does not require an invariant on it; its
// children are Inert so the whole node is a single hover/click target.
type stepNode struct {
	*core.BaseWidget

	indicator *Avatar
	primary   *Label
	caption   *Label

	index int
	mark  stepMark

	// State (owned by the parent Stepper, set through its SetStep* methods).
	completed    bool
	active       bool
	hasError     bool
	disabled     bool
	optionalText string
	errorText    string
	customIcon   string

	// Layout mode, pushed down by the Stepper.
	vertical         bool
	alternativeLabel bool

	// onActivate is set by the Stepper when the step is reachable; nil leaves
	// the node inert to clicks. hovered drives the state-layer overlay.
	onActivate func()
	hovered    bool
}

func newStepNode(id string, index int) *stepNode {
	n := &stepNode{BaseWidget: core.NewBaseWidget(id), index: index}
	n.SetSelf(n)

	sz := theme.Active().Tokens.Space(stepIndicatorUnits)
	// Label starts empty; refreshVisual sets the glyph (check / error) for the
	// disc states and hides the Avatar entirely for the dot states.
	ind := NewAvatar(id+"_ind", "")
	ind.Variant = AvatarCircular
	ind.Size = sz
	ind.SetMinSize(sz, sz)
	ind.Inert = true

	pri := NewLabel(id+"_label", "")
	pri.Typography = theme.UITextStyleBody
	pri.Inert = true

	capLbl := NewLabel(id+"_caption", "")
	capLbl.Typography = theme.UITextStyleCaption
	capLbl.SetVisible(false)
	capLbl.Inert = true

	n.indicator, n.primary, n.caption = ind, pri, capLbl
	n.AddChild(ind)
	n.AddChild(pri)
	n.AddChild(capLbl)

	n.OnHover = func(ev *core.HoverEvent) {
		if n.onActivate == nil {
			return
		}
		n.hovered = ev.Entered
		n.RepaintSelf()
	}
	n.OnMouseDown = func(ev *core.MouseEvent) {
		if n.onActivate == nil || ev.Button != core.MouseButtonLeft {
			return
		}
		n.onActivate()
		ev.Handled = true
	}
	n.refreshVisual()
	return n
}

// refreshVisual resolves the indicator (disc fill + glyph, or a dot) and the
// label colours from the node's state. All colours come from theme tokens.
//
// Disc states paint through the Avatar child; the active and upcoming steps hide
// it and draw a dot in Draw. Precedence is error → disabled → completed → active
// → upcoming, so a disabled step reads as glimmer's grey "unavailable" tone even
// when it is also completed.
func (n *stepNode) refreshVisual() {
	tok := theme.Active().Tokens

	switch {
	case n.hasError, n.disabled, n.completed:
		n.mark = markDisc
	case n.active:
		n.mark = markGlow
	default:
		n.mark = markFaint
	}
	n.indicator.SetVisible(n.mark == markDisc)

	if n.mark == markDisc {
		var bg, fg color.RGBA
		switch {
		case n.hasError:
			bg, fg = tok.Error, tok.OnError
			n.indicator.Icon, n.indicator.Label = theme.IconError, ""
		case n.disabled:
			// Grey "unavailable" tone: an on-surface wash at the disabled
			// container opacity, so the disc reads like every other disabled
			// control. A completed-but-disabled step keeps its check
			// (dimmed); a custom glyph shows if one was set; else the disc
			// still paints as a quiet tonal disc so the step stays
			// identifiable — it is never hidden.
			bg, fg = render.WithOpacity(tok.OnSurface, render.DisabledContainerOpacity), render.DisabledContent(tok.OnSurface)
			switch {
			case n.completed:
				n.indicator.Icon, n.indicator.Label = theme.IconCheck, ""
			default:
				n.indicator.Icon, n.indicator.Label = n.customIcon, ""
			}
		case n.completed:
			// A completed step reads in solid Primary with a check — clearly done;
			// the active step's glow keeps the eye without a separate tonal fill.
			bg, fg = tok.Primary, tok.OnPrimary
			n.indicator.Icon, n.indicator.Label = theme.IconCheck, ""
		}
		n.indicator.SetStyle(&render.Style{BackgroundColor: &bg, TextColor: &fg})
	}

	// Primary label colour by state: the active step pops in Primary, a
	// completed step sits in full-contrast OnSurface, an upcoming step recedes.
	var primaryCol color.RGBA
	switch {
	case n.hasError:
		primaryCol = tok.Error
	case n.disabled:
		primaryCol = render.DisabledContent(tok.OnSurface)
	case n.active:
		primaryCol = tok.Primary
	case n.completed:
		primaryCol = tok.OnSurface
	default:
		primaryCol = tok.OnSurfaceVariant
	}
	n.primary.SetTextColor(primaryCol)

	// Caption: error message (Error tone) wins over optional helper text.
	capText, capCol := n.optionalText, tok.OnSurfaceVariant
	if n.hasError && n.errorText != "" {
		capText, capCol = n.errorText, tok.Error
	}
	if capText == "" {
		n.caption.SetVisible(false)
		n.caption.SetText("")
	} else {
		n.caption.SetText(capText)
		n.caption.SetTextColor(capCol)
		n.caption.SetVisible(true)
	}
	n.RepaintSelf()
}

func (n *stepNode) indicatorPx() int {
	sz := theme.Active().Tokens.Space(stepIndicatorUnits)
	return sz
}

// labelColumnSize measures the primary + optional caption stacked block.
func (n *stepNode) labelColumnSize(maxW int) render.Size {
	c := render.Constraints{MaxW: maxW}
	ps := n.primary.Measure(c)
	w, h := ps.W, ps.H
	if n.caption.IsVisible() {
		cs := n.caption.Measure(c)
		if cs.W > w {
			w = cs.W
		}
		h += cs.H
	}
	return render.Size{W: w, H: h}
}

func (n *stepNode) Measure(c render.Constraints) render.Size {
	tok := theme.Active().Tokens
	sz := n.indicatorPx()
	gap := tok.Space(2)
	lbl := n.labelColumnSize(c.MaxW)

	var natural render.Size
	if n.alternativeLabel {
		w := sz
		if lbl.W > w {
			w = lbl.W
		}
		h := sz
		if lbl.H > 0 {
			h = sz + gap + lbl.H
		}
		natural = render.Size{W: w, H: h}
	} else {
		w := sz + gap + lbl.W
		h := sz
		if lbl.H > h {
			h = lbl.H
		}
		natural = render.Size{W: w, H: h}
	}
	return n.ClampToHints(natural, c)
}

func (n *stepNode) Layout(r render.Rect) {
	n.SetBounds(r)
	tok := theme.Active().Tokens
	sz := n.indicatorPx()
	gap := tok.Space(2)

	if n.alternativeLabel {
		n.primary.Align = TextAlignCenter
		n.caption.Align = TextAlignCenter
		indX := r.X + (r.W-sz)/2
		n.indicator.Layout(render.Rect{X: indX, Y: r.Y, W: sz, H: sz})
		n.layoutLabelColumn(r.X, r.Y+sz+gap, r.W)
		return
	}

	n.primary.Align = TextAlignLeft
	n.caption.Align = TextAlignLeft
	indY := r.Y + (r.H-sz)/2
	if indY < r.Y {
		indY = r.Y
	}
	n.indicator.Layout(render.Rect{X: r.X, Y: indY, W: sz, H: sz})
	lx := r.X + sz + gap
	lw := r.W - sz - gap
	if lw < 0 {
		lw = 0
	}
	colH := n.labelColumnSize(lw).H
	top := r.Y + (r.H-colH)/2
	if top < r.Y {
		top = r.Y
	}
	n.layoutLabelColumn(lx, top, lw)
}

// layoutLabelColumn positions the primary label (and caption, when visible)
// stacked from (x, y) within width w.
func (n *stepNode) layoutLabelColumn(x, y, w int) {
	ps := n.primary.Measure(render.Constraints{MaxW: w})
	n.primary.Layout(render.Rect{X: x, Y: y, W: w, H: ps.H})
	if n.caption.IsVisible() {
		cs := n.caption.Measure(render.Constraints{MaxW: w})
		n.caption.Layout(render.Rect{X: x, Y: y + ps.H, W: w, H: cs.H})
	} else {
		n.caption.Layout(render.Rect{X: x, Y: y + ps.H, W: 0, H: 0})
	}
}

func (n *stepNode) Draw(s canvas.Surface) {
	if n.onActivate != nil && n.hovered {
		b := n.Bounds()
		overlay := render.WithOpacity(theme.Active().Tokens.OnSurface, render.StateHoverOpacity)
		rad := theme.ShapeRadius(render.ShapeInherit, b.W, b.H)
		render.DrawRoundedFilled(s, b, rad, overlay)
	}
	core.DrawChildrenClipped(s, n.Bounds(), n.Children())
	n.drawMark(s)
}

// drawMark paints the indicator marks the Avatar disc doesn't: the active step's
// live Primary "glow" dot (a solid dot on a soft Primary wash) and an upcoming
// step's small faint dot. It is a no-op for disc states, which the visible
// Avatar child paints. Radii derive from the indicator size and connector
// thickness, and the wash stays within the cell so nothing overhangs the edge.
func (n *stepNode) drawMark(s canvas.Surface) {
	if n.mark == markDisc {
		return
	}
	ib := n.indicator.Bounds()
	if ib.IsEmpty() {
		return
	}
	tok := theme.Active().Tokens
	th := tok.Space(stepConnectorUnits)
	cx := float64(ib.X) + float64(ib.W)/2
	cy := float64(ib.Y) + float64(ib.H)/2
	cellR := float64(ib.W) / 2
	dot := func(r float64, col color.RGBA) {
		if r < float64(th) {
			r = float64(th)
		}
		render.DrawFilledCircle(s, cx, cy, r, col)
	}

	// The dot core is the same size for the active and upcoming states; only the
	// colour and the active step's bloom set them apart.
	solidR := cellR - float64(th)*3
	switch n.mark {
	case markGlow:
		// The "you are here" pulse: a solid Primary dot inside a soft Primary
		// bloom that fills the cell (same footprint as a done disc). Stacking
		// translucent washes from the rim inward to the dot builds a fading halo
		// — strong tint hugging the dot, faint at the edge — not one flat ring.
		wash := render.WithOpacity(tok.Primary, render.SoftContainerOpacity)
		for r := cellR; r > solidR; r -= float64(th) {
			dot(r, wash)
		}
		dot(solidR, tok.Primary)
	case markFaint:
		// The same dot in the quiet OutlineVariant tone: the step is still ahead.
		dot(solidR, tok.OutlineVariant)
	}
}
