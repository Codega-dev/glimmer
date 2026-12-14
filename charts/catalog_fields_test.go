package charts

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestChartCatalogFields(t *testing.T) {
	fields := []struct {
		widget, name, goType string
	}{
		{"Chart", "AxisGapMult", "float64"},
		{"Chart", "LinThresh", "float64"},
		{"Chart", "Y2Scale", "charts.ScaleKind"},
		{"Chart", "YMax", "float64"},
		{"Chart", "YMin", "float64"},
	}
	// aliases lists a property already in the catalog under another name,
	// with a value and the Go accessor that reads it. None here: every
	// property above is a new field.
	aliases := []struct {
		name, existing string
		value          any
		read           func(*Chart) any
	}{}
	// nanDefaults names the fields whose Default is NaN: deep-equal can never
	// match a NaN (NaN != NaN), so the constructor check requires both sides
	// NaN instead. NaN means "fit the data" for the axis pins.
	nanDefaults := map[string]bool{"YMin": true, "YMax": true}

	for _, f := range fields {
		spec, ok := catalog.FieldSpecFor(f.widget, f.name)
		if !ok {
			t.Errorf("%s.%s: not a catalog field", f.widget, f.name)
			continue
		}
		if got := fmt.Sprintf("%T", spec.Default); got != f.goType {
			t.Errorf("%s.%s: Default is %s, want %s", f.widget, f.name, got, f.goType)
		}
		got := spec.Get(NewChart("p"))
		if nanDefaults[f.name] {
			v, vok := got.(float64)
			d, dok := spec.Default.(float64)
			if !vok || !dok || !math.IsNaN(v) || !math.IsNaN(d) {
				t.Errorf("%s.%s: Get(New) = %v, want NaN like Default %v", f.widget, f.name, got, spec.Default)
			}
			continue
		}
		if !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("%s.%s: Get(New) = %v, want Default %v", f.widget, f.name, got, spec.Default)
		}
	}
	for _, a := range aliases {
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
