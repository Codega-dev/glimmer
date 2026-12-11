package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestBindableInputsResolve verifies the value-sink metadata on Label and
// Badge points at real one-arg setter methods of the declared type, so a
// value-sink binding can write a query result through them.
func TestBindableInputsResolve(t *testing.T) {
	cases := []struct {
		typ     string
		field   string
		setter  string
		argKind reflect.Kind
	}{
		{"Label", "text", "SetText", reflect.String},
		{"Badge", "count", "SetCount", reflect.Int},
	}
	for _, c := range cases {
		w, ok := catalog.Get(c.typ)
		if !ok {
			t.Fatalf("%s not registered", c.typ)
		}
		if len(w.Inputs) != 1 {
			t.Fatalf("%s: got %d inputs, want 1", c.typ, len(w.Inputs))
		}
		in := w.Inputs[0]
		if in.Field != c.field || in.Setter != c.setter {
			t.Errorf("%s input = %+v, want field=%s setter=%s", c.typ, in, c.field, c.setter)
		}
		inst := w.New(c.typ + "1")
		m := reflect.ValueOf(inst).MethodByName(in.Setter)
		if !m.IsValid() {
			t.Errorf("%s: setter %q does not resolve", c.typ, in.Setter)
			continue
		}
		mt := m.Type()
		if mt.NumIn() != 1 || mt.In(0).Kind() != c.argKind {
			t.Errorf("%s: setter %q has signature %v, want one %v arg", c.typ, in.Setter, mt, c.argKind)
		}
	}
}

// TestLabelSetText confirms SetText updates the field (the value-sink path).
func TestLabelSetText(t *testing.T) {
	l := NewLabel("l", "old")
	l.SetText("new")
	if l.Text != "new" {
		t.Errorf("Label.Text after SetText = %q, want new", l.Text)
	}
}

// TestOnUpdateHookRunsEachFrame confirms Label/Badge Update() publishes —
// the per-frame poll a value-sink binding subscribes to.
func TestOnUpdateHookRunsEachFrame(t *testing.T) {
	l := NewLabel("l", "")
	calls := 0
	l.SubscribeUpdate(func() { calls++ })
	l.Update()
	l.Update()
	if calls != 2 {
		t.Errorf("Label.Update fired OnUpdate %d times, want 2", calls)
	}
	// No subscribers is a no-op (no panic).
	NewLabel("l2", "").Update()

	b := NewBadge("b")
	bcalls := 0
	b.SubscribeUpdate(func() { bcalls++ })
	b.Update()
	if bcalls != 1 {
		t.Errorf("Badge.Update fired OnUpdate %d times, want 1", bcalls)
	}
	NewBadge("b2").Update()
}
