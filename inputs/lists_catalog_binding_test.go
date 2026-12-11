package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestTreeFamilyBindableOutput verifies every Tree-family widget advertises
// the selectedRow, selectedCount, activatedRow, and actionRow outputs and
// that the accessor/subscribe method names each declares resolve to real
// methods of the right shape — the property gowrite emission relies on
// (catalog metadata → reflection-free typed calls).
func TestTreeFamilyBindableOutput(t *testing.T) {
	// Tree is now the single Tree-family entry (Table/List are Variants of it).
	for _, typ := range []string{"Tree"} {
		w, ok := catalog.Get(typ)
		if !ok {
			t.Fatalf("%s not registered", typ)
		}
		if len(w.Outputs) != 4 {
			t.Fatalf("%s: got %d outputs, want 4", typ, len(w.Outputs))
		}
		byField := map[string]catalog.BindOutput{}
		for _, o := range w.Outputs {
			byField[o.Field] = o
		}
		inst := w.New(typ + "1")

		sel, ok := byField["selectedRow"]
		if !ok || sel.Type != "string" {
			t.Fatalf("%s missing selectedRow/string output: %+v", typ, w.Outputs)
		}
		assertNullaryStringAccessor(t, inst, sel.Accessor)
		// The subscribe delivers the selected *TreeNode (the binding reads the
		// value via the accessor and ignores the payload).
		assertNodeSubscribe(t, inst, sel.Subscribe)
		if sel.EventArg != "*TreeNode" {
			t.Errorf("%s selectedRow EventArg = %q, want %q", typ, sel.EventArg, "*TreeNode")
		}

		act, ok := byField["activatedRow"]
		if !ok || act.Type != "string" {
			t.Fatalf("%s missing activatedRow/string output: %+v", typ, w.Outputs)
		}
		assertNullaryStringAccessor(t, inst, act.Accessor)
		assertRowActivatedSubscribe(t, inst, act.Subscribe)
		if act.EventArg != "RowActivated" {
			t.Errorf("%s activatedRow EventArg = %q, want %q", typ, act.EventArg, "RowActivated")
		}

		action, ok := byField["actionRow"]
		if !ok || action.Type != "string" {
			t.Fatalf("%s missing actionRow/string output: %+v", typ, w.Outputs)
		}
		assertNullaryStringAccessor(t, inst, action.Accessor)
		assertRowActionSubscribe(t, inst, action.Subscribe)
		if action.EventArg != "RowActionEvent" {
			t.Errorf("%s actionRow EventArg = %q, want %q", typ, action.EventArg, "RowActionEvent")
		}

		count, ok := byField["selectedCount"]
		if !ok || count.Type != "int" {
			t.Fatalf("%s missing selectedCount/int output: %+v", typ, w.Outputs)
		}
		assertNullaryIntAccessor(t, inst, count.Accessor)
		assertIntSubscribe(t, inst, count.Subscribe)
		if count.EventArg != "int" {
			t.Errorf("%s selectedCount EventArg = %q, want %q", typ, count.EventArg, "int")
		}
	}
}

// assertNullaryIntAccessor checks that w has a method `name() int`.
func assertNullaryIntAccessor(t *testing.T, w any, name string) {
	t.Helper()
	m := reflect.ValueOf(w).MethodByName(name)
	if !m.IsValid() {
		t.Fatalf("accessor %q not found on %T", name, w)
	}
	mt := m.Type()
	if mt.NumIn() != 0 || mt.NumOut() != 1 || mt.Out(0).Kind() != reflect.Int {
		t.Errorf("accessor %q has signature %v, want func() int", name, mt)
	}
}

// assertIntSubscribe checks that w has a method `name(func(int)) func()` —
// the selection-count subscribe delivers the new selection size.
func assertIntSubscribe(t *testing.T, w any, name string) {
	t.Helper()
	m := reflect.ValueOf(w).MethodByName(name)
	if !m.IsValid() {
		t.Fatalf("subscribe %q not found on %T", name, w)
	}
	mt := m.Type()
	cb := mt.In(0)
	if mt.NumIn() != 1 || cb.Kind() != reflect.Func || mt.NumOut() != 1 || mt.Out(0).Kind() != reflect.Func {
		t.Fatalf("subscribe %q has signature %v, want func(func(int)) func()", name, mt)
	}
	if cb.NumIn() != 1 || cb.In(0).Kind() != reflect.Int {
		t.Errorf("subscribe %q callback = %v, want func(int)", name, cb)
	}
}

// assertRowActionSubscribe checks that w has a method
// `name(func(RowActionEvent)) func()` — the action subscribe delivers the
// clicked action button's column + row payload.
func assertRowActionSubscribe(t *testing.T, w any, name string) {
	t.Helper()
	m := reflect.ValueOf(w).MethodByName(name)
	if !m.IsValid() {
		t.Fatalf("subscribe %q not found on %T", name, w)
	}
	mt := m.Type()
	cb := mt.In(0)
	if mt.NumIn() != 1 || cb.Kind() != reflect.Func || mt.NumOut() != 1 || mt.Out(0).Kind() != reflect.Func {
		t.Fatalf("subscribe %q has signature %v, want func(func(RowActionEvent)) func()", name, mt)
	}
	if cb.NumIn() != 1 || cb.In(0) != reflect.TypeOf(RowActionEvent{}) {
		t.Errorf("subscribe %q callback = %v, want func(RowActionEvent)", name, cb)
	}
}

// assertRowActivatedSubscribe checks that w has a method
// `name(func(RowActivated)) func()` — the activation subscribe delivers the
// activated row's payload.
func assertRowActivatedSubscribe(t *testing.T, w any, name string) {
	t.Helper()
	m := reflect.ValueOf(w).MethodByName(name)
	if !m.IsValid() {
		t.Fatalf("subscribe %q not found on %T", name, w)
	}
	mt := m.Type()
	cb := mt.In(0)
	if mt.NumIn() != 1 || cb.Kind() != reflect.Func || mt.NumOut() != 1 || mt.Out(0).Kind() != reflect.Func {
		t.Fatalf("subscribe %q has signature %v, want func(func(RowActivated)) func()", name, mt)
	}
	if cb.NumIn() != 1 || cb.In(0) != reflect.TypeOf(RowActivated{}) {
		t.Errorf("subscribe %q callback = %v, want func(RowActivated)", name, cb)
	}
}

// assertNullaryStringAccessor checks that w has a method `name() string`.
func assertNullaryStringAccessor(t *testing.T, w any, name string) {
	t.Helper()
	m := reflect.ValueOf(w).MethodByName(name)
	if !m.IsValid() {
		t.Fatalf("accessor %q not found on %T", name, w)
	}
	mt := m.Type()
	if mt.NumIn() != 0 || mt.NumOut() != 1 || mt.Out(0).Kind() != reflect.String {
		t.Errorf("accessor %q has signature %v, want func() string", name, mt)
	}
}

// assertNodeSubscribe checks that w has a method `name(func(*TreeNode)) func()`
// — the selection subscribe delivers the new selected node.
func assertNodeSubscribe(t *testing.T, w any, name string) {
	t.Helper()
	m := reflect.ValueOf(w).MethodByName(name)
	if !m.IsValid() {
		t.Fatalf("subscribe %q not found on %T", name, w)
	}
	mt := m.Type()
	cb := mt.In(0)
	if mt.NumIn() != 1 || cb.Kind() != reflect.Func || mt.NumOut() != 1 || mt.Out(0).Kind() != reflect.Func {
		t.Fatalf("subscribe %q has signature %v, want func(func(*TreeNode)) func()", name, mt)
	}
	if cb.NumIn() != 1 || cb.In(0) != reflect.TypeOf((*TreeNode)(nil)) {
		t.Errorf("subscribe %q callback = %v, want func(*TreeNode)", name, cb)
	}
}

// TestActivateFiresCallbackAndSignal verifies the single activation choke
// point drives the OnNodeActivate callback, the typed Activated publisher, and
// the ActivatedRowKey accessor together — in source mode the payload's Key is
// the row's DataSource key, and in static mode it is "" (no source) while the
// callback and signal still fire with the node's snapshot.
func TestActivateFiresCallbackAndSignal(t *testing.T) {
	// Source mode: Key threads through from the DataSource.
	tt := NewTree("t")
	src := &SliceSource[string]{
		Items: []string{"a", "b"},
		Cols:  []TreeColumn{{Title: "Name"}},
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s, Texts: []string{s}} },
	}
	tt.SetSource(src)
	tt.Update() // page in the rows

	var target *TreeNode
	for _, n := range tt.visible {
		if tt.RowKeyOf(n) == "b" {
			target = n
			break
		}
	}
	if target == nil {
		t.Fatal("row b did not page in")
	}

	var got RowActivated
	fired := 0
	tt.SubscribeActivated(func(ev RowActivated) { got = ev; fired++ })

	tt.activate(target)

	if fired != 1 {
		t.Fatalf("Activated fired %d times, want 1", fired)
	}
	if got.Key != "b" {
		t.Errorf("RowActivated.Key = %q, want b", got.Key)
	}
	if got.Node != target {
		t.Errorf("RowActivated.Node = %v, want the activated node", got.Node)
	}
	if tt.ActivatedRowKey() != "b" {
		t.Errorf("ActivatedRowKey() = %q, want b", tt.ActivatedRowKey())
	}

	// Static mode: no source, so Key is "" but the event still carries the
	// node's Label snapshot and the callback/signal still fire.
	st := NewTree("s")
	root := &TreeNode{Label: "root", Children: []*TreeNode{{Label: "leaf"}}}
	// pins the static activation event shape
	// (Key "" + Label snapshot); goes away with the static engine.
	st.SetRoot(root)
	var sfired int
	var sgot RowActivated
	st.SubscribeActivated(func(ev RowActivated) { sgot = ev; sfired++ })
	st.activate(root.Children[0])
	if sfired != 1 {
		t.Fatalf("static Activated fired %d times, want 1", sfired)
	}
	if sgot.Key != "" {
		t.Errorf("static RowActivated.Key = %q, want \"\"", sgot.Key)
	}
	if sgot.Label != "leaf" {
		t.Errorf("static RowActivated.Label = %q, want leaf", sgot.Label)
	}
	if st.ActivatedRowKey() != "" {
		t.Errorf("static ActivatedRowKey() = %q, want \"\"", st.ActivatedRowKey())
	}
}

// reloadableSource is a SliceSource-like stub that counts Reload calls.
type reloadableSource struct {
	*SliceSource[string]
	reloads int
}

func (r *reloadableSource) Reload() { r.reloads++ }

// TestReloadDelegatesToOnReloadElseSource verifies the data-refresh entry
// point: OnReload wins when set; otherwise Reload() reloads the bound source.
func TestReloadDelegatesToOnReloadElseSource(t *testing.T) {
	tt := NewTree("t")
	src := &reloadableSource{SliceSource: &SliceSource[string]{
		Items: []string{"a"},
		Cols:  []TreeColumn{{Title: "N"}},
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}}
	tt.SetSource(src)

	// Default: Reload() reloads the source.
	tt.Reload()
	if src.reloads != 1 {
		t.Errorf("Reload() should reload the source, got %d", src.reloads)
	}
	// A reload subscriber takes precedence.
	hookCalls := 0
	tt.SubscribeReload(func() { hookCalls++ })
	tt.Reload()
	if hookCalls != 1 {
		t.Errorf("reload subscriber should fire, got %d", hookCalls)
	}
	if src.reloads != 1 {
		t.Errorf("reload subscribed: source must NOT be reloaded, got %d", src.reloads)
	}
}

// TestTreeFamilyExposesReloadMethod confirms Tree/Table advertise the
// wireable Reload() method (so the Signal Connector offers it as a target).
func TestTreeFamilyExposesReloadMethod(t *testing.T) {
	for _, typ := range []string{"Tree"} {
		w, _ := catalog.Get(typ)
		found := false
		for _, m := range w.Methods {
			if m.Name == "Reload" && len(m.ParamTypes) == 0 {
				found = true
			}
		}
		if !found {
			t.Errorf("%s does not expose a nullary Reload() method: %+v", typ, w.Methods)
		}
	}
}

// TestTreeFamilyExposesSelectionSignal confirms the Tree advertises the
// SelectionChanged signal (so the Signal Connector lists it in the connection
// tab — not only the data-binding selectedRow output), that it carries the
// selected *TreeNode, and that the derived SubscribeSelectionChanged method
// exists with the matching shape.
func TestTreeFamilyExposesSelectionSignal(t *testing.T) {
	w, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("Tree not registered")
	}
	var sig *catalog.SignalEntry
	for i := range w.Signals {
		if w.Signals[i].Name == "SelectionChanged" {
			sig = &w.Signals[i]
		}
	}
	if sig == nil {
		t.Fatalf("Tree does not expose a SelectionChanged signal: %+v", w.Signals)
	}
	if got := sig.Params(); len(got) != 1 || got[0] != "*TreeNode" {
		t.Errorf("SelectionChanged params = %v, want [*TreeNode]", got)
	}
	// The connector derives the subscribe method as "Subscribe" + Name.
	assertNodeSubscribe(t, w.New("Tree1"), "Subscribe"+sig.Name)
}

// TestSelectedRowKeyReflectsSelection exercises the accessor itself: with no
// selection it is "", and selecting a row returns that row's source key.
func TestSelectedRowKeyReflectsSelection(t *testing.T) {
	tt := NewTree("t")
	src := &SliceSource[string]{
		Items: []string{"a", "b"},
		Cols:  []TreeColumn{{Title: "Name"}},
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
	tt.SetSource(src)
	tt.Update() // page in the rows

	if got := tt.SelectedRowKey(); got != "" {
		t.Errorf("SelectedRowKey with no selection = %q, want \"\"", got)
	}
	var target *TreeNode
	for _, n := range tt.visible {
		if tt.RowKeyOf(n) == "b" {
			target = n
			break
		}
	}
	if target == nil {
		t.Fatal("row b did not page in")
	}
	tt.Select(target)
	if got := tt.SelectedRowKey(); got != "b" {
		t.Errorf("SelectedRowKey after selecting b = %q, want b", got)
	}
}
