package charts

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// chartCatalogFields is every property this task declared in Chart's catalog,
// with the Go type of its Default exactly as a page saves it.
var chartCatalogFields = []struct {
	name   string
	goType string
}{
	{"AxisGapMult", "float64"},
	{"LinThresh", "float64"},
	{"Y2Scale", "charts.ScaleKind"},
	{"YMax", "float64"},
	{"YMin", "float64"},
}

// chartCatalogFieldAliases maps a property already in the catalog under
// another name to that existing field. None here: every property above is a
// new field.
var chartCatalogFieldAliases = []struct {
	name     string
	existing string
	value    any
	read     func(*Chart) any
}{}

// chartCatalogNaN names the fields whose Default is NaN: deep-equal can never
// match a NaN (NaN != NaN), so the constructor check requires both sides NaN
// instead. NaN means "fit the data" for the axis pins.
var chartCatalogNaN = map[string]bool{"YMin": true, "YMax": true}

func TestChartCatalogFields(t *testing.T) {
	for _, f := range chartCatalogFields {
		spec, ok := catalog.FieldSpecFor("Chart", f.name)
		if !ok {
			t.Errorf("Chart.%s: not a catalog field", f.name)
			continue
		}
		if got := fmt.Sprintf("%T", spec.Default); got != f.goType {
			t.Errorf("Chart.%s: Default is %s, want %s", f.name, got, f.goType)
		}
		got := spec.Get(NewChart("p"))
		if chartCatalogNaN[f.name] {
			v, vok := got.(float64)
			d, dok := spec.Default.(float64)
			if !vok || !dok || !math.IsNaN(v) || !math.IsNaN(d) {
				t.Errorf("Chart.%s: Get(New) = %v, want NaN like Default %v", f.name, got, spec.Default)
			}
			continue
		}
		if !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("Chart.%s: Get(New) = %v, want Default %v", f.name, got, spec.Default)
		}
	}
	for _, a := range chartCatalogFieldAliases {
		spec, ok := catalog.FieldSpecFor("Chart", a.existing)
		if !ok {
			t.Errorf("Chart.%s: alias names %s, which is not a catalog field", a.name, a.existing)
			continue
		}
		w := NewChart("p")
		spec.Set(w, a.value)
		if got := a.read(w); !reflect.DeepEqual(got, a.value) {
			t.Errorf("Chart.%s: after %s.Set(%v) the accessor reads %v", a.name, a.existing, a.value, got)
		}
	}
}
