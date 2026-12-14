package graphs

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// graphCatalogFields is every property this task declared in Graph's catalog,
// with the Go type of its Default exactly as a page saves it.
var graphCatalogFields = []struct {
	name   string
	goType string
}{
	{"MaxZoom", "float64"},
	{"MinZoom", "float64"},
	{"Strategy", "graphs.ArrangeStrategy"},
	{"WaypointsEditable", "bool"},
}

// graphCatalogFieldAliases maps a property already in the catalog under
// another name to that existing field. None here: every property above is a
// new field.
var graphCatalogFieldAliases = []struct {
	name     string
	existing string
	value    any
	read     func(*Graph) any
}{}

func TestGraphCatalogFields(t *testing.T) {
	for _, f := range graphCatalogFields {
		spec, ok := catalog.FieldSpecFor("Graph", f.name)
		if !ok {
			t.Errorf("Graph.%s: not a catalog field", f.name)
			continue
		}
		if got := fmt.Sprintf("%T", spec.Default); got != f.goType {
			t.Errorf("Graph.%s: Default is %s, want %s", f.name, got, f.goType)
		}
		if got := spec.Get(NewGraph("p")); !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("Graph.%s: Get(New) = %v, want Default %v", f.name, got, spec.Default)
		}
	}
	for _, a := range graphCatalogFieldAliases {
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
