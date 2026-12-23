package inputs

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// TestAccordionHasNoDisableGutters pins the removal of the speculative
// DisableGutters field: neither the Accordion catalog entry nor the Go struct
// carries it.
func TestAccordionHasNoDisableGutters(t *testing.T) {
	entry, ok := catalog.Get("Accordion")
	if !ok {
		t.Fatal("Accordion is not registered")
	}
	for _, f := range entry.AllFields() {
		if f.Name == "DisableGutters" {
			t.Errorf("Accordion catalog exposes field %q", f.Name)
		}
	}
	if _, ok := reflect.TypeOf(Accordion{}).FieldByName("DisableGutters"); ok {
		t.Error("Accordion struct still has a DisableGutters field")
	}
}

// accordionFieldSample returns a value of f's type that differs from its
// default. It fails the test for an uncovered type rather than falling back to
// the default, which would make the Set/Get round-trip prove nothing.
func accordionFieldSample(t *testing.T, f catalog.FieldSpec) any {
	t.Helper()
	if len(f.Options) > 0 {
		for _, o := range f.Options {
			if !reflect.DeepEqual(o.Value, f.Default) {
				return o.Value
			}
		}
		t.Fatalf("field %s: no option differs from default %#v", f.Name, f.Default)
	}
	switch d := f.Default.(type) {
	case string:
		return d + "-changed"
	case bool:
		return !d
	case theme.ColorValue:
		return theme.LiteralColor(color.RGBA{R: 1, G: 2, B: 3, A: 255})
	case theme.DimValue:
		return theme.DimValue{Literal: d.Literal + 1}
	default:
		t.Fatalf("field %s: no sample for type %T", f.Name, f.Default)
		return nil
	}
}

// TestAccordionCatalogFieldsRoundTrip checks every catalog field on the
// Accordion entry only: writing a value different from the field's default
// through Set and reading it back through Get returns that value.
func TestAccordionCatalogFieldsRoundTrip(t *testing.T) {
	entry, ok := catalog.Get("Accordion")
	if !ok {
		t.Fatal("Accordion is not registered")
	}
	for _, f := range entry.AllFields() {
		t.Run(f.Name, func(t *testing.T) {
			w := entry.New("acc")
			want := accordionFieldSample(t, f)
			if reflect.DeepEqual(want, f.Default) {
				t.Fatalf("sample %#v equals default %#v", want, f.Default)
			}
			f.Set(w, want)
			if got := f.Get(w); !reflect.DeepEqual(got, want) {
				t.Errorf("Set(%#v), Get = %#v, want %#v", want, got, want)
			}
		})
	}
}
