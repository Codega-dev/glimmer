package inputs

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// Every signal the Tree's catalog entry names has its Subscribe method, taking a function
// of the payload it names: a wire is compiled as exactly that call.
func TestTreeSignalsHaveTheirSubscribe(t *testing.T) {
	tree, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("no Tree in the catalog")
	}
	names := map[string]bool{}
	for _, s := range tree.Signals {
		names[s.Name] = true
		m, ok := reflect.TypeFor[*Tree]().MethodByName("Subscribe" + s.Name)
		if !ok {
			t.Errorf("%s: no Subscribe%s", s.Name, s.Name)
			continue
		}
		got := ""
		if fn := m.Type.In(1); fn.NumIn() == 1 {
			got = strings.ReplaceAll(fn.In(0).String(), "inputs.", "")
		}
		if got != s.ParamType {
			t.Errorf("%s: the catalog says %q, the method %q", s.Name, s.ParamType, got)
		}
	}
	for _, name := range []string{"NodeToggle", "RowMoved", "CellEdited", "RowDrop", "RowMenu"} {
		if !names[name] {
			t.Errorf("the catalog has no %s", name)
		}
	}
}
