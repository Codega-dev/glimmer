package glimmer_test

import (
	"fmt"
	"image/color"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/datetime"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/slides/slideedit"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"

	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/slides"
	_ "github.com/ricochet2200/glimmer/uml"
)

// TestAccessConformance requires every widget that holds a value to honour
// access. Widgets are sorted by DataShape first:
//
//   - Fed rows (DataShapeRows / DataShapeBoard): step 3 — a writer must not
//     let an insert, update, delete or move reach its source at AccessRead.
//   - Own value (DataShapeNone / DataShapeOptions / DataShapeValue that
//     holds a value of its own): step 2 — gestures change a bind output or
//     fire a change event at AccessWrite and neither at AccessRead.
//   - Everything else, including every Series / Diagram / Schema /
//     Notifications widget: step 4 only — AccessHidden gives no layout
//     space, no hit and no tab stop.
//
// The rule over the registration for "holds a value of its own" is:
//   - DataShape must be None, Options or Value (any collection shape —
//     Rows, Board, Series, Diagram, Schema, Notifications — is never
//     own-value, whatever outputs and features it declares);
//   - it must declare a ReadOnly feature (a value the host can show
//     read-only), or a BindOutput;
//   - a widget with a BindOutput that accepts children and declares none
//     of ReadOnly/Editable/Enabled is a navigation host (AppShell,
//     Stepper): its output names which child page is active, not a value
//     access gates;
//   - Editable and Enabled alone on a widget with no BindOutput and no
//     ReadOnly feature are action affordances (buttons, links, chips),
//     not a held value.
//
// Widgets a person can edit that fall outside this group are covered by
// their own sibling-task tests listed on the rules page.
func TestAccessConformance(t *testing.T) {
	ws := catalog.All()
	if len(ws) == 0 {
		t.Fatal("catalog.All() is empty")
	}
	var writers []string
	var problems []string
	for _, w := range ws {
		switch {
		case w.DataShape == catalog.DataShapeRows || w.DataShape == catalog.DataShapeBoard:
			p, isWriter := accessFedRows(t, w)
			if isWriter {
				writers = append(writers, w.Name)
			}
			if p != "" {
				problems = append(problems, p)
			}
		case accessOwnValue(w):
			problems = append(problems, accessOwnValueProblems(t, w)...)
		}
		problems = append(problems, accessHiddenProblems(t, w)...)
	}
	if len(writers) == 0 {
		problems = append(problems, "no fed-rows widget is a writer; the fed-rows step cannot pass by doing nothing")
	}
	// Tree and Kanban must be writers: they are the canonical row/board
	// writers. If a future change stops them writing, this names it.
	for _, need := range []string{"Tree", "Kanban"} {
		found := false
		for _, n := range writers {
			if n == need {
				found = true
			}
		}
		if !found {
			problems = append(problems, need+" is not a fed-rows writer")
		}
	}
	t.Logf("fed-rows writers: %s", strings.Join(writers, ", "))
	if len(problems) > 0 {
		t.Errorf("access conformance:\n%s", strings.Join(problems, "\n"))
	}
}

// accessOwnValue reports whether w holds a value of its own, by the rule
// over its registration documented on TestAccessConformance.
func accessOwnValue(w catalog.Widget) bool {
	switch w.DataShape {
	case catalog.DataShapeNone, catalog.DataShapeOptions, catalog.DataShapeValue:
	default:
		return false
	}
	if hasFeature(w, "ReadOnly") {
		return true
	}
	if len(w.Outputs) == 0 {
		return false
	}
	// A bind output on a host that accepts children, with no editable or
	// enabled capability, reports navigation state (which child is active),
	// not a value access gates.
	if w.AcceptsChildren && !hasFeature(w, "Editable", "Enabled") {
		return false
	}
	return true
}

func hasFeature(w catalog.Widget, names ...string) bool {
	for _, f := range w.Features {
		for _, n := range names {
			if f.Name == n {
				return true
			}
		}
	}
	return false
}

// accessHiddenProblems checks step 4 for one widget: with AccessHidden on
// the widget itself, a vertical layout gives it no space, it is not hit at
// the place it occupied when visible, and it is not in the tab order.
func accessHiddenProblems(t *testing.T, w catalog.Widget) []string {
	t.Helper()
	if w.New == nil {
		return []string{w.Name + ": no constructor"}
	}
	inst := w.New("access-hidden-" + w.Name)
	if inst == nil {
		return []string{w.Name + ": constructor returned nil"}
	}
	// Make the widget focusable so the tab-order check is not trivially
	// satisfied by a widget that never had a tab stop.
	inst.Base().Focusable = true
	host := inputs.NewContainer("access-hidden-host")
	host.SetVariant(theme.ContainerPlain)
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(inst)
	// Find where the visible widget sits and prove a point there hits it
	// (or a descendant), so the hidden hit check is over real space.
	host.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	if inst.Bounds().IsEmpty() {
		inst.Base().SetFixedSize(120, 40)
		host.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	}
	vis := inst.Bounds()
	// The hit point is the centre of the space the visible widget occupied,
	// so the hidden hit check is over real space (a widget with no natural
	// size at all gets the middle of the host).
	hitPoint := render.Point{X: 200, Y: 200}
	if !vis.IsEmpty() {
		hitPoint = render.Point{X: vis.X + vis.W/2, Y: vis.Y + vis.H/2}
	}
	inst.Base().SetAccess(core.AccessHidden)
	// Layout space: a vertical container holding only the hidden widget
	// measures 0 for it (LayoutInputs drops invisible children; the
	// widget's own Measure still reports its natural size, as with
	// SetVisible(false)).
	if sz := host.Measure(render.Constraints{MaxW: 400, MaxH: 400}); sz.W != 0 || sz.H != 0 {
		return []string{fmt.Sprintf("%s: hidden widget takes %dx%d in a vertical layout, want 0x0", w.Name, sz.W, sz.H)}
	}
	host.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	if b := inst.Bounds(); !b.IsEmpty() {
		return []string{fmt.Sprintf("%s: hidden widget laid out at %v, want empty", w.Name, b)}
	}
	// Hit: the point that hit the visible widget must no longer hit it or
	// a descendant.
	if hit := dispatch.HitTest(host, hitPoint); accessIsSelfOrDescendant(hit, inst) {
		return []string{w.Name + ": hidden widget is hit at its would-be centre"}
	}
	if inst.Base().IsVisible() {
		return []string{w.Name + ": hidden widget reports IsVisible"}
	}
	// Tab order through the real dispatcher: a host holding the hidden
	// (focusable) widget and a visible focusable sentinel; Tab must only
	// ever land on the sentinel.
	tabInst := w.New("access-hidden-tab-" + w.Name)
	if tabInst == nil {
		return []string{w.Name + ": constructor returned nil for tab check"}
	}
	tabInst.Base().Focusable = true
	tabInst.Base().SetAccess(core.AccessHidden)
	sentinel := inputs.NewButton("access-hidden-sentinel", "sentinel")
	tabHost := inputs.NewContainer("access-hidden-tab-host")
	tabHost.SetVariant(theme.ContainerPlain)
	tabHost.SetLayout(layout.NewVerticalLayout(0))
	tabHost.AddChild(tabInst)
	tabHost.AddChild(sentinel)
	d, _ := accessGestureEnv(t)
	d.SetFocus(nil)
	sawSentinel := false
	for i := 0; i < 4; i++ {
		d.SimulateKeyDown(tabHost, core.KeyTab, 0)
		f := d.Focused()
		if accessIsSelfOrDescendant(f, tabInst) {
			return []string{w.Name + ": hidden widget is in the tab order"}
		}
		if f == core.Widget(sentinel) {
			sawSentinel = true
		}
	}
	if !sawSentinel {
		return []string{w.Name + ": tab traversal never reached the visible sentinel"}
	}
	return nil
}

// accessIsSelfOrDescendant reports whether node is target or below it.
func accessIsSelfOrDescendant(node, target core.Widget) bool {
	if node == nil || target == nil {
		return false
	}
	for w := node; w != nil; w = w.Parent() {
		if w == target {
			return true
		}
	}
	return false
}

func accessOwnValueProblems(t *testing.T, w catalog.Widget) []string {
	t.Helper()
	// Build the widget through its catalog constructor inside a container,
	// give it a size, and drive gestures through a real dispatcher.
	// The same gesture script runs at AccessWrite and under AccessRead
	// on the container; at write at least one bind output must change or
	// one change event must fire, and at read neither may.
	return accessOwnValueRun(t, w)
}

// accessOwnValueRun drives the own-value gesture script for one widget.
func accessOwnValueRun(t *testing.T, w catalog.Widget) []string {
	t.Helper()
	// The gesture script needs a concrete value to change. Seed the
	// widget with a non-default value where it has one, then run the
	// script. The script is generic: click, type, Enter, Space, drag.
	changedAtWrite := accessOwnValueDrive(t, w, core.AccessWrite)
	changedAtRead := accessOwnValueDrive(t, w, core.AccessRead)
	if !changedAtWrite {
		return []string{w.Name + ": gestures change nothing at AccessWrite (not covered)"}
	}
	if changedAtRead {
		return []string{w.Name + ": gestures change a bind output or fire a change event under AccessRead"}
	}
	return nil
}

// accessOwnValueDrive builds one instance, seeds it, subscribes to its
// bind outputs' change events, lays it out in a container at the given
// access, and drives the gesture script. It reports whether any bind
// output changed or any change event fired.
func accessOwnValueDrive(t *testing.T, w catalog.Widget, access core.Access) bool {
	t.Helper()
	inst := w.New("access-own-" + w.Name)
	if inst == nil {
		return false
	}
	accessOwnValueSeed(inst)
	// Subscribe to every BindOutput's Subscribe method, counting any
	// firing. Use reflection on the method name.
	changed := false
	for _, o := range w.Outputs {
		if o.Subscribe == "" {
			continue
		}
		accessSubscribeCount(inst, o.Subscribe, &changed)
	}
	// Also subscribe to the Changed signal (SubscribeChanged) when the
	// widget has one but no bind output covers it. Hold-to-record
	// buttons fire RecordStart on press, which is their change event.
	if !hasBindOutput(w) {
		accessSubscribeCount(inst, "SubscribeChanged", &changed)
	}
	accessSubscribeCount(inst, "SubscribeRecordStart", &changed)
	accessSubscribeCount(inst, "SubscribeRecordStop", &changed)
	accessSubscribeCount(inst, "SubscribeRecordCancel", &changed)
	before := accessOutputValues(inst, w)
	host := inputs.NewContainer("access-own-host")
	host.SetVariant(theme.ContainerPlain)
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(inst)
	host.Base().SetAccess(access)
	host.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	// RunGesture lays the host out again at (0,0,400,400), so the
	// widget's bounds are re-derived there. Lay the widget out itself
	// at a fixed size first so the gesture coordinates are stable
	// even for widgets whose natural height is 0 until laid out.
	// A deck editor needs room for its stage above the text field, which is
	// where typing lands in it.
	width, height, leaf := 200, 100, accessFocusableLeaf(inst)
	if ed, ok := inst.(*slideedit.DeckEditor); ok {
		width, height, leaf = 400, 400, ed.TextEditor()
	}
	inst.Base().SetFixedSize(width, height)
	host.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	b := inst.Bounds()
	// Click a focusable descendant when the widget itself is not the
	// input surface (ChipInput, ColorField, …): the entry is where
	// typing lands. Fall back to the widget's top.
	// A focusable descendant that is not a plain Label holds the input
	// surface (ChipInput's entry, NumberInput's inner field); click in
	// its own bounds. Labels are click-focusable chrome (step nodes,
	// step content), not input surfaces — clicking one must not
	// redirect the gesture away from the widget's own geometry.
	if leaf != nil && !leaf.Bounds().IsEmpty() && leaf != inst {
		if _, isLabel := leaf.(*inputs.Label); !isLabel {
			b = leaf.Bounds()
		}
	}
	if b.H > 0 && b.H < 100 {
		b = render.Rect{X: b.X, Y: b.Y, W: b.W, H: b.H}
	}
	if b.W <= 0 || b.H <= 0 {
		b = render.Rect{X: 0, Y: 0, W: 200, H: 100}
	}
	cx, cy := b.X+10, b.Y+b.H/2
	d, si := accessGestureEnv(t)
	steps := []testutil.Step{
		{Kind: testutil.GestureMove, X: cx, Y: cy},
		{Kind: testutil.GesturePress, X: cx, Y: cy, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: cx, Y: cy, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureType, Text: "12"},
		{Kind: testutil.GestureType, Text: "9"},
		{Kind: testutil.GestureKey, Key: core.KeyEnter},
		{Kind: testutil.GestureKeyUp, Key: core.KeyEnter},
		{Kind: testutil.GestureKey, Key: core.KeySpace},
		{Kind: testutil.GestureKeyUp, Key: core.KeySpace},
		{Kind: testutil.GestureWait, Frames: 1},
		{Kind: testutil.GestureKey, Key: core.KeyArrowDown},
		{Kind: testutil.GestureKeyUp, Key: core.KeyArrowDown},
		{Kind: testutil.GestureWait, Frames: 1},
		{Kind: testutil.GestureKey, Key: core.KeyArrowDown},
		{Kind: testutil.GestureKeyUp, Key: core.KeyArrowDown},
		{Kind: testutil.GestureWait, Frames: 1},
		{Kind: testutil.GestureKey, Key: core.KeyEnter},
		{Kind: testutil.GestureKeyUp, Key: core.KeyEnter},
		{Kind: testutil.GesturePress, X: b.X + 2, Y: cy, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureMove, X: b.X + b.W - 2, Y: cy},
		{Kind: testutil.GestureRelease, X: b.X + b.W - 2, Y: cy, Button: core.MouseButtonLeft},
		{Kind: testutil.GesturePress, X: cx, Y: b.Y + min(30, b.H-1), Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: cx, Y: b.Y + min(30, b.H-1), Button: core.MouseButtonLeft},
		{Kind: testutil.GesturePress, X: b.X + b.W/2, Y: b.Y + b.H/2, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: b.X + b.W/2, Y: b.Y + b.H/2, Button: core.MouseButtonLeft},
		{Kind: testutil.GesturePress, X: b.X + (3*b.W)/4, Y: b.Y + 12, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: b.X + (3*b.W)/4, Y: b.Y + 12, Button: core.MouseButtonLeft},
		{Kind: testutil.GesturePress, X: b.X + b.W/4, Y: b.Y + (2*b.H)/3, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: b.X + b.W/4, Y: b.Y + (2*b.H)/3, Button: core.MouseButtonLeft},
	}
	for _, p := range testutil.RunGesture(t, host, 400, 400, testutil.Gesture{Steps: steps}, nil, d, si) {
		t.Logf("%s gesture problem: %s", w.Name, p)
	}
	after := accessOutputValues(inst, w)
	if changed {
		return true
	}
	for i := range before {
		if !reflect.DeepEqual(before[i], after[i]) {
			return true
		}
	}
	return false
}

func hasBindOutput(w catalog.Widget) bool { return len(w.Outputs) > 0 }

func accessSubscribeCount(inst core.Widget, method string, changed *bool) {
	v := reflect.ValueOf(inst)
	m := v.MethodByName(method)
	if !m.IsValid() {
		return
	}
	// The Subscribe methods take a func with one parameter (any type)
	// or none. Build a func of the right type via reflection.
	mt := m.Type()
	if mt.NumIn() != 1 {
		return
	}
	fnType := mt.In(0)
	if fnType.Kind() != reflect.Func {
		return
	}
	fn := reflect.MakeFunc(fnType, func(args []reflect.Value) []reflect.Value {
		*changed = true
		return nil
	})
	m.Call([]reflect.Value{fn})
}

func accessOutputValues(inst core.Widget, w catalog.Widget) []any {
	var out []any
	v := reflect.ValueOf(inst)
	for _, o := range w.Outputs {
		if o.Accessor == "" {
			continue
		}
		m := v.MethodByName(o.Accessor)
		if !m.IsValid() {
			continue
		}
		if m.Type().NumOut() != 1 {
			continue
		}
		out = append(out, m.Call(nil)[0].Interface())
	}
	return out
}

// accessFocusableLeaf returns the first focusable descendant in tree
// order, or nil.
func accessFocusableLeaf(w core.Widget) core.Widget {
	for _, ch := range w.Children() {
		if ch.Base().Focusable {
			return ch
		}
		if leaf := accessFocusableLeaf(ch); leaf != nil {
			return leaf
		}
	}
	return nil
}

// accessOwnValueSeed gives the widget a non-default value where it has
// one, so a gesture that changes it is visible. Seeding is by type
// switch on the concrete widget; widgets without a seed rely on the
// gesture alone.
func accessOwnValueSeed(inst core.Widget) {
	switch v := inst.(type) {
	case *inputs.TextInput:
		v.SetText("seed")
	case *inputs.NumberInput:
		v.SetValue(1)
	case *inputs.Slider:
		v.Min, v.Max = 0, 100
		v.SetValue(10)
	case *inputs.Checkbox:
		v.SetOptions([]string{"A", "B"})
	case *inputs.RadioButton:
		v.SetOptions([]string{"A", "B"})
		v.SetValue("B")
	case *inputs.ComboBox:
		v.SetOptions([]string{"one", "two", "three"})
	case *inputs.FontPicker:
		v.SetOptions([]string{"Geist", "Roboto Serif", "Geist Mono"})
		v.SetSelected(1, true)
	case *inputs.IconDropdown:
		v.AddOption(inputs.IconDropdownOption{Label: "one"})
		v.AddOption(inputs.IconDropdownOption{Label: "two"})
		v.SetValue("two")
	case *inputs.ColorField:
		v.SetColor(color.RGBA{R: 16, G: 32, B: 48, A: 255})
	case *inputs.SpaceField:
		v.SetSpaceValue(theme.SpaceValue{Units: 3})
	case *inputs.ChipInput:
		v.SetValues([]string{"seed"})
	case *inputs.SelectableList:
		v.SetOptions([]string{"A", "B"})
	case *datetime.DateField:
		v.SetValue(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC))
	case *datetime.TimeField:
		v.SetValue(time.Date(2026, time.January, 1, 11, 15, 0, 0, time.UTC))
	case *datetime.DateTimeField:
		v.SetValue(time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC))
	case *datetime.DateRangePicker:
		v.WithMode(datetime.Desktop)
		v.SetValue(datetime.Range{
			Start: time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.June, 2, 0, 0, 0, 0, time.UTC),
		})
	case *datetime.DateTimeRangePicker:
		v.SetValue(datetime.Range{
			Start: time.Date(2026, time.May, 28, 9, 30, 0, 0, time.UTC),
			End:   time.Date(2026, time.June, 2, 17, 15, 0, 0, time.UTC),
		})
	case *slideedit.DeckEditor:
		v.SetSource("---\ntitle: One\n---\n\n---\ntitle: First\n---\n\n# First\n")
	case *inputs.AppShell:
		v.AddPage("One", "", inputs.NewLabel("app-one", "One"))
		v.AddPage("Two", "", inputs.NewLabel("app-two", "Two"))
	case *inputs.ButtonGroup:
		v.AddButton("bg-a", "A")
		v.AddButton("bg-b", "B")
	case *inputs.Stepper:
		v.SetNonLinear(true)
		v.AddStep("One", inputs.NewLabel("step-one", "One"))
		v.AddStep("Two", inputs.NewLabel("step-two", "Two"))
	}
}

func accessGestureEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	d.AttachPopupLayer(popup.NewLayer())
	return d, si
}

// ── Fed rows (step 3) ─────────────────────────────────────────────────────

// accessFedRows drives the fed-rows gesture script for one widget. It
// returns (problem, isWriter). A writer is a widget for which at least
// one insert, update, delete or move reached the recorder at write.
// Non-writers are logged by name and do not fail.
//
// Which write path a widget gets is decided by the capabilities its
// instance offers (a row mutator setter/field, a move-source setter, a
// SetSource contract), never by the widget's name: a new fed-rows widget
// reaches the same recorder wiring and gesture script automatically.
func accessFedRows(t *testing.T, w catalog.Widget) (string, bool) {
	t.Helper()
	inst := w.New("access-fed-probe-" + w.Name)
	if inst == nil {
		return w.Name + ": constructor returned nil", false
	}
	if _, ok := inst.(interface {
		SetSource(inputs.DataSource)
		SetMutator(inputs.RowMutator)
		RowCenterY(int) (int, bool)
		SelectedRowKey() string
	}); ok {
		return accessTreeFedRows(t, w)
	}
	if _, ok := inst.(interface {
		SetSource(inputs.KanbanSource)
		SetMoveSource(inputs.KanbanMoveSource)
		SelectedCardKey() string
	}); ok {
		return accessKanbanFedRows(t, w)
	}
	return accessGenericFedRows(t, w)
}

// accessGenericRowSource is an in-memory data.PagedSource[data.Row] for
// fed-rows widgets that take the generic paged row contract.
type accessGenericRowSource struct {
	changes core.Publisher[data.Change[data.Row]]
	rows    []data.Row
}

func (s *accessGenericRowSource) Changes() *core.Publisher[data.Change[data.Row]] {
	return &s.changes
}
func (s *accessGenericRowSource) Page(_ data.Key, offset, limit int, done func(data.Page[data.Row], error)) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(s.rows) {
		offset = len(s.rows)
	}
	end := len(s.rows)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(data.Page[data.Row]{Items: append([]data.Row(nil), s.rows[offset:end]...), Total: len(s.rows)}, nil)
}

// accessAttachWriteRecorders installs the test's recorders on every write
// path the instance offers, by capability: any Set* method taking an
// interface the recorder implements, or any exported field assignable
// from it. Returns which paths were found.
func accessAttachWriteRecorders(inst core.Widget) (mut *accessRecordingMutator, move *accessKanbanMoveRecorder, hasMut, hasMove bool) {
	mut = &accessRecordingMutator{}
	move = &accessKanbanMoveRecorder{}
	rv := reflect.ValueOf(inst)
	if !rv.IsValid() || rv.Kind() != reflect.Pointer {
		return mut, move, false, false
	}
	rt := rv.Type()
	for i := 0; i < rt.NumMethod(); i++ {
		m := rv.Method(i)
		mt := m.Type()
		if mt.NumIn() != 1 || mt.In(0).Kind() != reflect.Interface {
			continue
		}
		pt := mt.In(0)
		if reflect.TypeOf(mut).Implements(pt) {
			m.Call([]reflect.Value{reflect.ValueOf(mut)})
			hasMut = true
		}
		if reflect.TypeOf(move).Implements(pt) {
			m.Call([]reflect.Value{reflect.ValueOf(move)})
			hasMove = true
		}
	}
	ev := rv.Elem()
	if ev.IsValid() && ev.Kind() == reflect.Struct {
		et := ev.Type()
		for i := 0; i < ev.NumField(); i++ {
			f := ev.Field(i)
			if !f.CanSet() || f.Kind() != reflect.Interface {
				continue
			}
			ft := et.Field(i).Type
			if reflect.TypeOf(mut).Implements(ft) {
				f.Set(reflect.ValueOf(mut))
				hasMut = true
			}
			if reflect.TypeOf(move).Implements(ft) {
				f.Set(reflect.ValueOf(move))
				hasMove = true
			}
		}
	}
	return mut, move, hasMut, hasMove
}

// accessFeedGeneric feeds an in-memory slice source through whichever
// SetSource contract the instance declares, and returns a snapshot of the
// source's item labels.
func accessFeedGeneric(inst core.Widget) func() []string {
	cols := []inputs.TreeColumn{
		{Title: "Name", Field: "name", Editor: inputs.CellEditor{Kind: inputs.EditText}, Sortable: true},
	}
	if s, ok := inst.(interface{ SetSource(inputs.DataSource) }); ok {
		if c, ok := inst.(interface{ SetColumns([]inputs.TreeColumn) }); ok {
			c.SetColumns(cols)
		}
		src := &inputs.SliceSource[accessTreeItem]{
			Items: []accessTreeItem{{Name: "alpha"}, {Name: "beta"}},
			Cols:  cols,
			Key:   func(it accessTreeItem) inputs.RowKey { return inputs.RowKey(it.Name) },
			Row: func(it accessTreeItem) inputs.Row {
				return inputs.Row{Key: inputs.RowKey(it.Name), Label: it.Name, Texts: []string{it.Name}, Record: map[string]any{"name": it.Name}}
			},
			SetField: func(it *accessTreeItem, field, text string) error {
				if field == "name" {
					it.Name = text
				}
				return nil
			},
		}
		s.SetSource(src)
		return func() []string {
			out := make([]string, 0, len(src.Items))
			for _, it := range src.Items {
				out = append(out, it.Name)
			}
			return out
		}
	}
	if s, ok := inst.(interface{ SetSource(inputs.KanbanSource) }); ok {
		if c, ok := inst.(interface{ SetColumns([]inputs.KanbanColumn) }); ok {
			c.SetColumns([]inputs.KanbanColumn{
				{Key: "todo", Title: "To Do"},
				{Key: "doing", Title: "Doing"},
				{Key: "done", Title: "Done"},
			})
		}
		src := inputs.NewKanbanSliceSource(
			inputs.KanbanCard{Key: "a", Column: "todo", Title: "First"},
			inputs.KanbanCard{Key: "b", Column: "todo", Title: "Second"},
			inputs.KanbanCard{Key: "c", Column: "doing", Title: "Third"},
		)
		s.SetSource(src)
		return func() []string {
			var out []string
			src.Page("", 0, 0, func(p data.Page[inputs.KanbanCard], _ error) {
				for _, c := range p.Items {
					out = append(out, string(c.Key)+":"+string(c.Column)+":"+c.Title)
				}
			})
			return out
		}
	}
	if s, ok := inst.(interface {
		SetSource(data.PagedSource[data.Row], inputs.ItemTemplate)
	}); ok {
		src := &accessGenericRowSource{rows: []data.Row{
			{Key: "alpha", Label: "alpha", Texts: []string{"alpha"}},
			{Key: "beta", Label: "beta", Texts: []string{"beta"}},
		}}
		s.SetSource(src, func() (core.Widget, func(data.Row)) {
			lbl := inputs.NewLabel("access-generic-row", "")
			return lbl, func(r data.Row) { lbl.SetText(r.Label) }
		})
		return func() []string {
			out := make([]string, 0, len(src.rows))
			for _, r := range src.rows {
				out = append(out, r.Label)
			}
			return out
		}
	}
	return func() []string { return nil }
}

// accessGenericFedRows is the behaviour-driven path for a fed-rows widget
// that is neither tree-shaped nor board-shaped: feed it a slice source,
// attach recorders to every write path it exposes, drive the gestures at
// write and read, and classify it by what actually reached a recorder.
func accessGenericFedRows(t *testing.T, w catalog.Widget) (string, bool) {
	t.Helper()
	run := func(access core.Access) (mut *accessRecordingMutator, move *accessKanbanMoveRecorder, before, after []string) {
		inst := w.New("access-fed-" + w.Name)
		mut, move, hasMut, hasMove := accessAttachWriteRecorders(inst)
		snapshot := accessFeedGeneric(inst)
		before = snapshot()
		host := inputs.NewContainer("access-fed-host")
		host.SetLayout(layout.NewVerticalLayout(0))
		host.AddChild(inst)
		host.Base().SetAccess(access)
		host.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
		if hasMut || hasMove {
			accessGenericFedRowsDrive(t, host, inst)
		}
		return mut, move, before, snapshot()
	}
	mutW, moveW, _, _ := run(core.AccessWrite)
	writesAtWrite := 0
	if mutW != nil {
		writesAtWrite += mutW.inserts + mutW.updates + mutW.deletes
	}
	if moveW != nil {
		writesAtWrite += moveW.moves
	}
	if writesAtWrite == 0 {
		t.Logf("fed-rows non-writer: %s (nothing reached a write recorder at AccessWrite)", w.Name)
		return "", false
	}
	mutR, moveR, beforeR, afterR := run(core.AccessRead)
	writesAtRead := 0
	if mutR != nil {
		writesAtRead += mutR.inserts + mutR.updates + mutR.deletes
	}
	if moveR != nil {
		writesAtRead += moveR.moves
	}
	if writesAtRead > 0 {
		return fmt.Sprintf("%s: %d write(s) reached the recorder under AccessRead", w.Name, writesAtRead), true
	}
	if !reflect.DeepEqual(beforeR, afterR) {
		return fmt.Sprintf("%s: source items changed under AccessRead (%v -> %v)", w.Name, beforeR, afterR), true
	}
	return "", true
}

// accessGenericFedRowsDrive runs the fed-rows gesture script (double click
// and typing on a cell, Enter, Delete, drag across the widget) over the
// host.
func accessGenericFedRowsDrive(t *testing.T, host core.Widget, inst core.Widget) {
	t.Helper()
	b := inst.Bounds()
	if b.W <= 0 || b.H <= 0 {
		b = render.Rect{X: 0, Y: 0, W: 400, H: 300}
	}
	x := b.X + 20
	y0 := b.Y + 40
	if y0 >= b.Y+b.H {
		y0 = b.Y + b.H/2
	}
	y1 := b.Y + b.H - 20
	if y1 <= y0 {
		y1 = b.Y + b.H/2
	}
	d, si := accessGestureEnv(t)
	steps := []testutil.Step{
		{Kind: testutil.GestureMove, X: x, Y: y0},
		{Kind: testutil.GesturePress, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GesturePress, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureType, Text: "x"},
		{Kind: testutil.GestureKey, Key: core.KeyEnter},
		{Kind: testutil.GestureKeyUp, Key: core.KeyEnter},
		{Kind: testutil.GestureKey, Key: core.KeyDelete},
		{Kind: testutil.GestureKeyUp, Key: core.KeyDelete},
		{Kind: testutil.GesturePress, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureMove, X: x, Y: y1},
		{Kind: testutil.GestureRelease, X: x, Y: y1, Button: core.MouseButtonLeft},
	}
	for _, p := range testutil.RunGesture(t, host, 400, 300, testutil.Gesture{Steps: steps}, nil, d, si) {
		t.Logf("fed-rows gesture problem: %s", p)
	}
}

// accessRecordingMutator records every write the Tree routes through a
// RowMutator.
type accessRecordingMutator struct {
	inserts, updates, deletes int
}

func (m *accessRecordingMutator) InsertRow([]string, func(bool)) { m.inserts++ }
func (m *accessRecordingMutator) UpdateCell(_ *inputs.TreeNode, _ int, _ string) {
	m.updates++
}
func (m *accessRecordingMutator) DeleteRow(*inputs.TreeNode) { m.deletes++ }

// accessTreeSource is a SliceSource over a few rows with editable
// columns and a SetField that records writes.
type accessTreeItem struct {
	Name string
}

func accessTreeFedRows(t *testing.T, w catalog.Widget) (string, bool) {
	t.Helper()
	run := func(access core.Access) (mut *accessRecordingMutator, src *inputs.SliceSource[accessTreeItem], selBefore, selAfter string) {
		tt := w.New("access-tree-" + w.Name).(*inputs.Tree)
		mut = &accessRecordingMutator{}
		tt.Mutator = mut
		tt.SetColumns([]inputs.TreeColumn{
			{Title: "Name", Field: "name", Editor: inputs.CellEditor{Kind: inputs.EditText}, Sortable: true},
		})
		src = &inputs.SliceSource[accessTreeItem]{
			Items: []accessTreeItem{{Name: "alpha"}, {Name: "beta"}},
			Cols: []inputs.TreeColumn{
				{Title: "Name", Field: "name", Editor: inputs.CellEditor{Kind: inputs.EditText}, Sortable: true},
			},
			Key: func(it accessTreeItem) inputs.RowKey { return inputs.RowKey(it.Name) },
			Row: func(it accessTreeItem) inputs.Row {
				return inputs.Row{Key: inputs.RowKey(it.Name), Label: it.Name, Texts: []string{it.Name}, Record: map[string]any{"name": it.Name}}
			},
			SetField: func(it *accessTreeItem, field, text string) error {
				if field == "name" {
					it.Name = text
				}
				return nil
			},
		}
		tt.SetSource(src)
		tt.Deletable = true
		tt.Insertable = true
		tt.RowReorder = inputs.RowReorderFlat
		host := inputs.NewContainer("access-tree-host")
		host.SetLayout(layout.NewVerticalLayout(0))
		host.AddChild(tt)
		host.Base().SetAccess(access)
		host.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
		tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
		selBefore = tt.SelectedRowKey()
		accessTreeDrive(t, tt)
		selAfter = tt.SelectedRowKey()
		return mut, src, selBefore, selAfter
	}
	mutW, srcW, _, _ := run(core.AccessWrite)
	writesAtWrite := mutW.inserts + mutW.updates + mutW.deletes
	mutR, srcR, selBeforeR, selAfterR := run(core.AccessRead)
	if mutR.inserts+mutR.updates+mutR.deletes > 0 {
		return fmt.Sprintf("%s: %d write(s) reached the mutator under AccessRead", w.Name, mutR.inserts+mutR.updates+mutR.deletes), writesAtWrite > 0
	}
	// Source items unchanged at read.
	for i := range srcR.Items {
		if srcR.Items[i].Name != srcW.Items[i].Name {
			return fmt.Sprintf("%s: source item %d changed under AccessRead", w.Name, i), writesAtWrite > 0
		}
	}
	// Selection still changes at read (step 3, acceptance 5): selection
	// is not a data change, so a read Tree must still select a row.
	if selBeforeR == selAfterR {
		return fmt.Sprintf("%s: selection did not change under AccessRead (selection stays free at read)", w.Name), writesAtWrite > 0
	}
	return "", writesAtWrite > 0
}

func accessTreeDrive(t *testing.T, tt *inputs.Tree) {
	t.Helper()
	// Drive a double click and typing on a cell, Enter, Delete, and a
	// drag of a row onto another. Use the dispatcher gesture script.
	b := tt.Bounds()
	if b.W <= 0 || b.H <= 0 {
		b = render.Rect{X: 0, Y: 0, W: 400, H: 300}
	}
	y0, ok0 := tt.RowCenterY(0)
	y1, ok1 := tt.RowCenterY(1)
	if !ok0 || !ok1 {
		return
	}
	x := b.X + 20
	d, si := accessGestureEnv(t)
	steps := []testutil.Step{
		{Kind: testutil.GestureMove, X: x, Y: y0},
		{Kind: testutil.GesturePress, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GesturePress, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureType, Text: "x"},
		{Kind: testutil.GestureKey, Key: core.KeyEnter},
		{Kind: testutil.GestureKeyUp, Key: core.KeyEnter},
		{Kind: testutil.GestureKey, Key: core.KeyDelete},
		{Kind: testutil.GestureKeyUp, Key: core.KeyDelete},
		{Kind: testutil.GesturePress, X: x, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureMove, X: x, Y: y1},
		{Kind: testutil.GestureRelease, X: x, Y: y1, Button: core.MouseButtonLeft},
	}
	for _, p := range testutil.RunGesture(t, tt, 400, 300, testutil.Gesture{Steps: steps}, nil, d, si) {
		t.Logf("tree gesture problem: %s", p)
	}
}

// accessKanbanMoveRecorder records MoveCard calls.
type accessKanbanMoveRecorder struct {
	moves int
}

func (r *accessKanbanMoveRecorder) MoveCard(_ data.Key, _ inputs.KanbanMoveTarget, _ int, done func(bool)) {
	r.moves++
	done(true)
}

func accessKanbanFedRows(t *testing.T, w catalog.Widget) (string, bool) {
	t.Helper()
	run := func(access core.Access) (rec *accessKanbanMoveRecorder, selBefore, selAfter string) {
		kb := w.New("access-kanban").(*inputs.Kanban)
		rec = &accessKanbanMoveRecorder{}
		kb.SetMoveSource(rec)
		kb.SetColumns([]inputs.KanbanColumn{
			{Key: "todo", Title: "To Do"},
			{Key: "doing", Title: "Doing"},
			{Key: "done", Title: "Done"},
		})
		kb.SetSource(inputs.NewKanbanSliceSource(
			inputs.KanbanCard{Key: "a", Column: "todo", Title: "First"},
			inputs.KanbanCard{Key: "b", Column: "todo", Title: "Second"},
			inputs.KanbanCard{Key: "c", Column: "doing", Title: "Third"},
		))
		host := inputs.NewContainer("access-kanban-host")
		host.SetLayout(layout.NewVerticalLayout(0))
		host.AddChild(kb)
		host.Base().SetAccess(access)
		host.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
		kb.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
		selBefore = kb.SelectedCardKey()
		accessKanbanDrive(t, kb)
		selAfter = kb.SelectedCardKey()
		return rec, selBefore, selAfter
	}
	recW, _, _ := run(core.AccessWrite)
	isWriter := recW.moves > 0
	if !isWriter {
		t.Logf("Kanban: gesture script produced no MoveCard at AccessWrite")
	}
	recR, selBeforeR, selAfterR := run(core.AccessRead)
	if recR.moves > 0 {
		return fmt.Sprintf("Kanban: %d move(s) reached the move source under AccessRead", recR.moves), isWriter
	}
	// Selection still changes at read (acceptance 5): selection is not
	// a data change, so a read Kanban must still select a card.
	if selBeforeR == selAfterR {
		return "Kanban: selection did not change under AccessRead (selection stays free at read)", isWriter
	}
	return "", isWriter
}

func accessKanbanDrive(t *testing.T, kb *inputs.Kanban) {
	t.Helper()
	// Click a card to select it, double click to activate, then drag a
	// card onto another lane. Find a tile centre from the board's
	// children.
	// Use a point in the first lane area: the board lays lanes
	// horizontally; click near the top-left of the board.
	b := kb.Bounds()
	if b.W <= 0 || b.H <= 0 {
		b = render.Rect{X: 0, Y: 0, W: 600, H: 400}
	}
	x0, y0 := b.X+40, b.Y+80
	d, si := accessGestureEnv(t)
	steps := []testutil.Step{
		{Kind: testutil.GestureMove, X: x0, Y: y0},
		{Kind: testutil.GesturePress, X: x0, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: x0, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GesturePress, X: x0, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: x0, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureKey, Key: core.KeyEnter},
		{Kind: testutil.GestureKeyUp, Key: core.KeyEnter},
		{Kind: testutil.GestureKey, Key: core.KeyDelete},
		{Kind: testutil.GestureKeyUp, Key: core.KeyDelete},
		{Kind: testutil.GesturePress, X: x0, Y: y0, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureMove, X: b.X + 300, Y: y0},
		{Kind: testutil.GestureRelease, X: b.X + 300, Y: y0, Button: core.MouseButtonLeft},
	}
	for _, p := range testutil.RunGesture(t, kb, 600, 400, testutil.Gesture{Steps: steps}, nil, d, si) {
		t.Logf("kanban gesture problem: %s", p)
	}
}
