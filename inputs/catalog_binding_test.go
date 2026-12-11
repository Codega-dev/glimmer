package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestBindableOutputsResolve verifies the value-output metadata on the input
// widgets points at real accessor + subscribe methods of the right shape, so
// gowrite can emit reflection-free typed reads/subscriptions.
func TestBindableOutputsResolve(t *testing.T) {
	cases := []struct {
		typ      string
		field    string
		accessor string
		sub      string
		eventArg string // unqualified callback param type, "" = nullary
		kind     reflect.Kind
	}{
		{"ComboBox", "value", "Value", "SubscribeChanged", "ComboChangeEvent", reflect.String},
		{"TextInput", "value", "Text", "SubscribeChanged", "string", reflect.String},
		{"ButtonGroup", "checked", "SwitchOn", "SubscribeChanged", "int", reflect.Bool},
	}
	for _, c := range cases {
		w, ok := catalog.Get(c.typ)
		if !ok {
			t.Fatalf("%s not registered", c.typ)
		}
		if len(w.Outputs) != 1 {
			t.Fatalf("%s: got %d outputs, want 1", c.typ, len(w.Outputs))
		}
		out := w.Outputs[0]
		if out.Field != c.field || out.Accessor != c.accessor || out.Subscribe != c.sub || out.EventArg != c.eventArg {
			t.Errorf("%s output = %+v, want field=%s accessor=%s sub=%s event=%s",
				c.typ, out, c.field, c.accessor, c.sub, c.eventArg)
		}
		inst := w.New(c.typ + "1")
		if m := reflect.ValueOf(inst).MethodByName(out.Accessor); !m.IsValid() {
			t.Errorf("%s: accessor %q does not resolve", c.typ, out.Accessor)
		} else if mt := m.Type(); mt.NumIn() != 0 || mt.NumOut() != 1 || mt.Out(0).Kind() != c.kind {
			t.Errorf("%s: accessor %q has signature %v, want func() %s", c.typ, out.Accessor, mt, c.kind)
		}
		// Subscribe takes a typed callback (single arg per EventArg, or
		// nullary) and returns an unsubscribe func.
		m := reflect.ValueOf(inst).MethodByName(out.Subscribe)
		if !m.IsValid() {
			t.Errorf("%s: subscribe %q does not resolve", c.typ, out.Subscribe)
			continue
		}
		mt := m.Type()
		if mt.NumIn() != 1 || mt.In(0).Kind() != reflect.Func || mt.NumOut() != 1 {
			t.Errorf("%s: subscribe %q has signature %v, want one func arg returning func()", c.typ, out.Subscribe, mt)
		}
	}
}
