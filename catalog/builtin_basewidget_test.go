package catalog

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// hostWidget is a widget that is not a bare BaseWidget: it embeds
// core.BaseWidget, so the BaseWidget entry's Get/Set closures — which go
// through w.Base() — must work on it.
type hostWidget struct {
	core.BaseWidget
}

func TestBaseWidgetCatalogFields(t *testing.T) {
	w, ok := Get("BaseWidget")
	if !ok {
		t.Fatal(`Get("BaseWidget"): not registered`)
	}
	cases := []struct {
		name     string
		goType   string
		setValue any
	}{
		{"Focusable", "bool", true},
		{"Inert", "bool", true},
		{"PrintBreakAfter", "bool", true},
		{"PrintBreakBefore", "bool", true},
		{"Resizable", "bool", true},
		{"Shape", "render.ShapeRole", render.Pill},
		{"SkipTabStop", "bool", true},
		{"StyleRole", "string", "cell-tag"},
	}
	for _, c := range cases {
		spec, ok := w.LookupField(c.name)
		if !ok {
			t.Errorf("LookupField(%q): not found", c.name)
			continue
		}
		if got := fmt.Sprintf("%T", spec.Default); got != c.goType {
			t.Errorf("%s: Default type %s, want %s", c.name, got, c.goType)
		}
		fresh := core.NewBaseWidget("t")
		if got := spec.Get(fresh); !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("%s: Get on a fresh BaseWidget = %#v, want Default %#v", c.name, got, spec.Default)
		}
		spec.Set(fresh, c.setValue)
		if got := spec.Get(fresh); !reflect.DeepEqual(got, c.setValue) {
			t.Errorf("%s: Get after Set(%#v) = %#v, want %#v", c.name, c.setValue, got, c.setValue)
		}
	}

	// Get/Set go through w.Base(): they also work on a widget that is not
	// a bare BaseWidget.
	host := &hostWidget{}
	inert, _ := w.LookupField("Inert")
	inert.Set(host, true)
	if got := inert.Get(host); got != true {
		t.Errorf("hostWidget Inert: Get after Set(true) = %#v, want true", got)
	}
	shape, _ := w.LookupField("Shape")
	shape.Set(host, render.Soft)
	if got := shape.Get(host); got != render.Soft {
		t.Errorf("hostWidget Shape: Get after Set(Soft) = %#v, want Soft", got)
	}
}
