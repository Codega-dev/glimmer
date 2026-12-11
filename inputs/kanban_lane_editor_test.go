package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// editorBoard is a board with three lanes over a vocabulary of six values:
// "todo" collects a and b, "doing" collects c, "done" its own key; x and y
// are on no lane.
func editorBoard() *Kanban {
	kb := NewKanban("kb")
	kb.SetValues([]KanbanValue{
		{Key: "a", Label: "Alpha"}, {Key: "b", Label: "Beta"}, {Key: "c", Label: "Gamma"},
		{Key: "done", Label: "Done"}, {Key: "x", Label: "Ex"}, {Key: "y", Label: "Why"},
	})
	kb.SetColumns([]KanbanColumn{
		{Key: "todo", Title: "To Do", Values: []data.Key{"a", "b"}},
		{Key: "doing", Title: "Doing", Values: []data.Key{"c"}},
		{Key: "done", Title: "Done"},
	})
	kb.SetCards([]KanbanCard{
		{Key: "1", Column: "a", Title: "One"},
		{Key: "2", Column: "x", Title: "Two"},
		{Key: "3", Column: "b", Title: "Three"},
		{Key: "4", Column: "c", Title: "Four"},
	})
	return kb
}

// chipValues lists the value keys of the chips in col, in order.
func chipValues(e *kanbanLaneEditor, col *kanbanValueColumn) []data.Key {
	var out []data.Key
	for _, ch := range col.values.Children() {
		for k, c := range e.chips {
			if core.Widget(c) == ch {
				out = append(out, k)
			}
		}
	}
	return out
}

func TestKanbanLaneEditorPoolListsUncollected(t *testing.T) {
	kb := editorBoard()
	e := openLanes(kb)
	if e == nil {
		t.Fatal("editor not open")
	}
	if got := chipValues(e, e.pool); !equalKeys(got, []data.Key{"x", "y"}) {
		t.Fatalf("pool = %v, want [x y]", got)
	}
	if got := chipValues(e, e.lanes["todo"]); !equalKeys(got, []data.Key{"a", "b"}) {
		t.Fatalf("todo = %v, want [a b]", got)
	}
	if got := chipValues(e, e.lanes["done"]); !equalKeys(got, []data.Key{"done"}) {
		t.Fatalf("done = %v, want [done]", got)
	}
}

func equalKeys(a, b []data.Key) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// countingLayoutStore is a synchronous layout store that counts its saves.
type countingLayoutStore struct {
	mem   *MemoryKanbanLayoutStore
	saves []KanbanLayout
	err   error
}

func newCountingLayoutStore() *countingLayoutStore {
	return &countingLayoutStore{mem: NewMemoryKanbanLayoutStore()}
}

func (s *countingLayoutStore) Load(done func(KanbanLayout, bool, error)) { s.mem.Load(done) }

func (s *countingLayoutStore) Save(l KanbanLayout, done func(error)) {
	s.saves = append(s.saves, l)
	if s.err != nil {
		done(s.err)
		return
	}
	s.mem.Save(l, done)
}

func widgetMid(w core.Widget) render.Point {
	b := w.Bounds()
	return render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
}

func TestKanbanLaneEditorDragValueFromPoolToLane(t *testing.T) {
	kb := editorBoard()
	store := newCountingLayoutStore()
	kb.SetLayoutStore(store)
	e := newKanbanLaneEditor("ed", kb)
	const w, h = 1400, 600
	_ = e.Measure(render.Constraints{MaxW: w, MaxH: h})
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	chip := e.chips["x"]
	doing := e.lanes["doing"]
	from, to := widgetMid(chip), widgetMid(doing)

	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	ctrl := dnd.NewController()
	d.AttachDragLayer(ctrl)

	active, sawHovered := 0, false
	problems := testutil.RunGesture(t, e, w, h, testutil.DragGesture(from, to, 8), func(testutil.Frame) {
		testutil.AssertDragVisible(t, ctrl)
		e.Update()
		if !ctrl.Active() {
			return
		}
		active++
		if e.pool.Armed() {
			t.Errorf("frame %d: the origin pool is armed", active)
		}
		for key, col := range e.lanes {
			if !col.Armed() {
				t.Errorf("frame %d: lane %q is not armed", active, key)
			}
		}
		cx, cy := si.CursorPosition()
		for key, col := range e.lanes {
			over := col.Bounds().ContainsPoint(render.Point{X: cx, Y: cy})
			if col.Hovered() && !over {
				t.Errorf("frame %d: lane %q hovered, the cursor is not over it", active, key)
			}
			if col == doing && col.Hovered() {
				sawHovered = true
			}
		}
	}, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	if active == 0 {
		t.Fatal("no frame went active: the press never armed a drag")
	}
	if !sawHovered {
		t.Error("the lane under the cursor never reported hovered")
	}
	e.Update()
	for key, col := range e.lanes {
		if col.Armed() || col.Hovered() {
			t.Errorf("after the drop lane %q is still armed or hovered", key)
		}
	}
	if got := kb.ColumnCards("doing"); len(got) != 2 || got[0].Key != "2" || got[1].Key != "4" {
		t.Fatalf("doing shows %v, want cards 2 and 4 in card order", got)
	}
	if len(store.saves) != 1 {
		t.Fatalf("store saw %d saves, want 1", len(store.saves))
	}
	if got := chipValues(e, doing); !equalKeys(got, []data.Key{"c", "x"}) {
		t.Fatalf("doing chips = %v, want [c x]", got)
	}
	if got := chipValues(e, e.pool); !equalKeys(got, []data.Key{"y"}) {
		t.Fatalf("pool = %v, want [y]", got)
	}
}

func laneKeys(kb *Kanban) []data.Key {
	var out []data.Key
	for _, c := range kb.Columns() {
		out = append(out, c.Key)
	}
	return out
}

func TestKanbanLaneEditorAddRemoveMove(t *testing.T) {
	kb := editorBoard()
	store := newCountingLayoutStore()
	kb.SetLayoutStore(store)
	e := openLanes(kb)

	// Move left and Move right are hidden where they cannot act.
	if e.lanes["todo"].left.IsVisible() || !e.lanes["todo"].right.IsVisible() {
		t.Fatal("first lane: Move left must be hidden and Move right shown")
	}
	if !e.lanes["done"].left.IsVisible() || e.lanes["done"].right.IsVisible() {
		t.Fatal("last lane: Move left must be shown and Move right hidden")
	}
	if !e.lanes["doing"].left.IsVisible() || !e.lanes["doing"].right.IsVisible() {
		t.Fatal("middle lane: both moves must show")
	}
	if e.pool.title.IsVisible() || e.pool.limit.IsVisible() || e.pool.remove.IsVisible() {
		t.Fatal("the pool shows lane controls")
	}

	e.lanes["doing"].right.TriggerClick()
	if got := laneKeys(kb); !reflect.DeepEqual(got, []data.Key{"todo", "done", "doing"}) {
		t.Fatalf("after Move right lanes = %v", got)
	}
	if e.lanes["doing"].right.IsVisible() || !e.lanes["done"].right.IsVisible() {
		t.Fatal("move buttons did not follow the new order")
	}
	e.lanes["doing"].left.TriggerClick()
	if got := laneKeys(kb); !reflect.DeepEqual(got, []data.Key{"todo", "doing", "done"}) {
		t.Fatalf("after Move left lanes = %v", got)
	}

	e.add.TriggerClick()
	cols := kb.Columns()
	added := cols[len(cols)-1]
	if len(cols) != 4 || added.Title != "New lane" || added.Values == nil || len(added.Values) != 0 {
		t.Fatalf("after Add lane the last lane = %#v", added)
	}
	for _, c := range cols[:3] {
		if c.Key == added.Key {
			t.Fatalf("added lane key %q is not unique", added.Key)
		}
	}
	if e.lanes[added.Key] == nil {
		t.Fatal("the editor has no column for the added lane")
	}

	e.lanes["todo"].remove.TriggerClick()
	if got := laneKeys(kb); !reflect.DeepEqual(got, []data.Key{"doing", "done", added.Key}) {
		t.Fatalf("after Remove lanes = %v", got)
	}
	if got := chipValues(e, e.pool); !equalKeys(got, []data.Key{"a", "b", "x", "y"}) {
		t.Fatalf("after Remove the pool = %v, want [a b x y]", got)
	}
	if len(kb.ColumnCards("doing")) != 1 {
		t.Fatal("removing todo moved its cards")
	}
	if len(store.saves) != 4 {
		t.Fatalf("store saw %d saves for 4 edits", len(store.saves))
	}

	kb.settings.done.TriggerClick()
	if kb.settingsPop != nil {
		t.Fatal("Done did not close Board settings")
	}
}

func TestKanbanLaneEditorValueNotInVocabulary(t *testing.T) {
	kb := editorBoard()
	kb.SetColumns([]KanbanColumn{{Key: "odd", Title: "Odd", Values: []data.Key{"zz", "a"}}})
	e := openLanes(kb)
	if got := chipValues(e, e.lanes["odd"]); !equalKeys(got, []data.Key{"zz", "a"}) {
		t.Fatalf("odd shows %v, want [zz a]", got)
	}
	if e.chips["zz"].Text != "zz" || e.chips["a"].Text != "Alpha" {
		t.Fatalf("chip texts = %q, %q; want the key for an unknown value and the label otherwise", e.chips["zz"].Text, e.chips["a"].Text)
	}
}

// editorGesture lays e out at w×h and runs steps through a real dispatcher,
// returning it so the caller can read focus.
func editorGesture(t *testing.T, e *kanbanLaneEditor, w, h int, steps ...testutil.Step) *dispatch.Dispatcher {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	for _, p := range testutil.RunGesture(t, e, w, h, testutil.Gesture{Steps: steps}, nil, d, si) {
		t.Error(p)
	}
	return d
}

func clickSteps(p render.Point) []testutil.Step {
	return []testutil.Step{
		{Kind: testutil.GestureMove, X: p.X, Y: p.Y},
		{Kind: testutil.GesturePress, X: p.X, Y: p.Y},
		{Kind: testutil.GestureRelease, X: p.X, Y: p.Y},
	}
}

func TestKanbanLaneEditorTitleAndLimitTyping(t *testing.T) {
	kb := editorBoard()
	store := newCountingLayoutStore()
	kb.SetLayoutStore(store)
	e := openLanes(kb)
	const w, h = 1400, 600
	_ = e.Measure(render.Constraints{MaxW: w, MaxH: h})
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	col := e.lanes["doing"]
	title, limit := col.title, col.limit

	steps := clickSteps(widgetMid(title))
	steps = append(steps, testutil.Step{Kind: testutil.GestureKey, Key: core.KeyEnd}, testutil.Step{Kind: testutil.GestureKeyUp, Key: core.KeyEnd})
	steps = append(steps, testutil.Step{Kind: testutil.GestureType, Text: "ish"})
	d := editorGesture(t, e, w, h, steps...)
	if got := title.Text(); got != "Doingish" {
		t.Fatalf("title field = %q, want Doingish", got)
	}
	if got := kb.laneByKey["doing"].title.Text; got != "Doingish" {
		t.Fatalf("board lane header = %q, want the typed title", got)
	}
	if d.Focused() != core.Widget(title) {
		t.Fatalf("focus moved off the title field to %v", d.Focused())
	}
	if e.lanes["doing"] != col || col.title != title {
		t.Fatal("typing rebuilt the lane column")
	}
	if len(store.saves) != 3 {
		t.Fatalf("store saw %d saves for 3 keystrokes", len(store.saves))
	}

	steps = clickSteps(widgetMid(limit.Input()))
	steps = append(steps, testutil.Step{Kind: testutil.GestureType, Text: "4"})
	d = editorGesture(t, e, w, h, steps...)
	if got := kb.Columns()[1].WipLimit; got != 4 {
		t.Fatalf("WIP limit = %d, want 4", got)
	}
	if got := kb.laneByKey["doing"].count.Text; got != "1 / 4" {
		t.Fatalf("board count chip = %q, want 1 / 4", got)
	}
	if d.Focused() != core.Widget(limit.Input()) {
		t.Fatalf("focus moved off the limit field to %v", d.Focused())
	}
	if limit.Input().Text() != "4" {
		t.Fatalf("limit field = %q, want 4", limit.Input().Text())
	}
}

func TestKanbanLaneEditorEscCloses(t *testing.T) {
	kb := editorBoard()
	kb.OpenSettings()
	ev := &core.KeyEvent{Key: core.KeyEscape}
	kb.settings.OnKeyDown(ev)
	if kb.settingsPop != nil || !ev.Handled {
		t.Fatal("Esc in the editor did not close it")
	}
	kb.OpenSettings()
	kb.handleKey(&core.KeyEvent{Key: core.KeyEscape})
	if kb.settingsPop != nil {
		t.Fatal("Esc on the board did not close the editor")
	}
}

func TestKanbanLaneEditorSizedToBoard(t *testing.T) {
	kb := editorBoard()
	kb.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 300})
	kb.OpenSettings()
	sz := kb.settings.Measure(render.Constraints{})
	if sz.W > 500 || sz.H > 300 {
		t.Fatalf("editor measures %v on a 500×300 board", sz)
	}
}

func ageBoard() (*Kanban, *ageScopedSource) {
	kb := editorBoard()
	kb.SetColumns([]KanbanColumn{
		{Key: "todo", Title: "To Do", MaxAgeDays: 7, Values: []data.Key{"a", "b"}},
		{Key: "doing", Title: "Doing", Values: []data.Key{"c"}},
		{Key: "done", Title: "Done", MaxAgeDays: 14},
	})
	src := &ageScopedSource{KanbanSliceSource: NewKanbanSliceSource()}
	kb.SetSource(src)
	return kb, src
}

func TestKanbanLaneEditorAgeFieldVisibility(t *testing.T) {
	// No source: the days field is hidden on every lane and on the pool.
	kb := editorBoard()
	e := openLanes(kb)
	for key, col := range e.lanes {
		if col.age.IsVisible() {
			t.Fatalf("lane %q shows the days field with no source", key)
		}
	}
	if e.pool.age.IsVisible() {
		t.Fatal("the pool shows the days field with no source")
	}

	// A plain slice source is not age-scoped either.
	kb = editorBoard()
	kb.SetSource(NewKanbanSliceSource())
	e = openLanes(kb)
	for key, col := range e.lanes {
		if col.age.IsVisible() {
			t.Fatalf("lane %q shows the days field with a plain source", key)
		}
	}
	if e.pool.age.IsVisible() {
		t.Fatal("the pool shows the days field with a plain source")
	}

	// An age-scoped source: shown on each lane, never on the pool.
	kb, _ = ageBoard()
	e = openLanes(kb)
	for key, col := range e.lanes {
		if !col.age.IsVisible() {
			t.Fatalf("lane %q hides the days field with an age-scoped source", key)
		}
	}
	if e.pool.age.IsVisible() {
		t.Fatal("the pool shows the days field with an age-scoped source")
	}
	if got := e.lanes["todo"].age.Input().Text(); got != "7" {
		t.Fatalf("todo days field = %q, want 7", got)
	}
	if got := e.lanes["doing"].age.Input().Text(); got != "" {
		t.Fatalf("doing days field = %q, want blank for no cap", got)
	}
}

func TestKanbanLaneEditorAgeTyping(t *testing.T) {
	kb, _ := ageBoard()
	store := newCountingLayoutStore()
	kb.SetLayoutStore(store)
	e := openLanes(kb)
	const w, h = 1400, 600
	_ = e.Measure(render.Constraints{MaxW: w, MaxH: h})
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	col := e.lanes["doing"]
	age := col.age

	steps := clickSteps(widgetMid(age.Input()))
	steps = append(steps, testutil.Step{Kind: testutil.GestureType, Text: "4"})
	saves := len(store.saves)
	d := editorGesture(t, e, w, h, steps...)
	if got := kb.Columns()[1].MaxAgeDays; got != 4 {
		t.Fatalf("MaxAgeDays = %d, want 4", got)
	}
	if d.Focused() != core.Widget(age.Input()) {
		t.Fatalf("focus moved off the days field to %v", d.Focused())
	}
	if e.lanes["doing"] != col || col.age != age {
		t.Fatal("typing rebuilt the lane column")
	}
	if len(store.saves) != saves+1 {
		t.Fatalf("store saw %d saves, want %d for one keystroke", len(store.saves), saves+1)
	}
	if got := age.Input().Text(); got != "4" {
		t.Fatalf("days field = %q, want 4", got)
	}
}

func TestKanbanLaneEditorAgeClear(t *testing.T) {
	kb, _ := ageBoard()
	store := newCountingLayoutStore()
	kb.SetLayoutStore(store)
	e := openLanes(kb)
	// Clearing the field sets 0 (no cap), saved once.
	e.lanes["todo"].age.Input().SetText("")
	if got := kb.Columns()[0].MaxAgeDays; got != 0 {
		t.Fatalf("after clearing MaxAgeDays = %d, want 0", got)
	}
	if got := e.lanes["todo"].age.Input().Text(); got != "" {
		t.Fatalf("after clearing days field = %q, want blank", got)
	}
	if len(store.saves) != 1 {
		t.Fatalf("clearing the days field saved %d times, want 1", len(store.saves))
	}
	// The other lanes keep their caps.
	cols := kb.Columns()
	if cols[1].MaxAgeDays != 0 || cols[2].MaxAgeDays != 14 {
		t.Fatalf("caps = %v, want [0 0 14]", []int{cols[0].MaxAgeDays, cols[1].MaxAgeDays, cols[2].MaxAgeDays})
	}
}
