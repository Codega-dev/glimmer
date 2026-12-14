package graphs

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestGraphCatalogFields(t *testing.T) {
	fields := []struct {
		widget, name, goType string
	}{
		{"Graph", "MaxZoom", "float64"},
		{"Graph", "MinZoom", "float64"},
		{"Graph", "Strategy", "graphs.ArrangeStrategy"},
		{"Graph", "WaypointsEditable", "bool"},
	}
	// aliases lists a property already in the catalog under another name,
	// with a value and the Go accessor that reads it. None here: every
	// property above is a new field.
	aliases := []struct {
		name, existing string
		value          any
		read           func(*Graph) any
	}{}

	for _, f := range fields {
		spec, ok := catalog.FieldSpecFor(f.widget, f.name)
		if !ok {
			t.Errorf("%s.%s: not a catalog field", f.widget, f.name)
			continue
		}
		if got := fmt.Sprintf("%T", spec.Default); got != f.goType {
			t.Errorf("%s.%s: Default is %s, want %s", f.widget, f.name, got, f.goType)
		}
		if got := spec.Get(NewGraph("p")); !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("%s.%s: Get(New) = %v, want Default %v", f.widget, f.name, got, spec.Default)
		}
	}
	for _, a := range aliases {
		spec, ok := catalog.FieldSpecFor("Graph", a.existing)
		if !ok {
			t.Errorf("Graph.%s: alias names %s, which is not a catalog field", a.name, a.existing)
			continue
		}
		w := NewGraph("p")
		spec.Set(w, a.value)
		if got := a.read(w); !reflect.DeepEqual(got, a.value) {
			t.Errorf("Graph.%s: after %s.Set(%v) the accessor reads %v", a.name, a.existing, a.value, got)
		}
	}
}
