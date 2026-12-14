package datetime

import (
	"reflect"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// catalogFieldRow is one datetime catalog field the plan names: the widget
// that declares it, the field's catalog name, and the Go type its Get
// reports on a fresh widget.
type catalogFieldRow struct {
	widget string
	name   string
	goType string
}

// catalogFieldRows lists the 42 fields declared directly; the alias table
// below covers the one Go field saved under a different catalog name.
var catalogFieldRows = []catalogFieldRow{
	{"AnalogClock", "Value", "time.Time"},
	{"AnalogClock", "Views", "[]datetime.ClockView"},
	{"AnalogClock", "MinutesStep", "int"},
	{"AnalogClock", "SecondsStep", "int"},
	{"AnalogClock", "Min", "time.Time"},
	{"AnalogClock", "Max", "time.Time"},
	{"AnalogClock", "DisablePast", "bool"},
	{"AnalogClock", "DisableFuture", "bool"},
	{"Calendar", "Variant", "datetime.CalendarView"},
	{"Calendar", "Views", "[]datetime.CalendarView"},
	{"Calendar", "OpenTo", "datetime.CalendarView"},
	{"Calendar", "Min", "time.Time"},
	{"Calendar", "Max", "time.Time"},
	{"Calendar", "DisablePast", "bool"},
	{"Calendar", "DisableFuture", "bool"},
	{"DateField", "Value", "time.Time"},
	{"DateField", "Constraints", "datetime.Constraints"},
	{"TimeField", "Value", "time.Time"},
	{"TimeField", "Constraints", "datetime.Constraints"},
	{"DateTimeField", "Value", "time.Time"},
	{"DateTimeField", "Constraints", "datetime.Constraints"},
	{"DatePicker", "Value", "time.Time"},
	{"TimePicker", "Value", "time.Time"},
	{"DateTimePicker", "Value", "time.Time"},
	{"DateRangePicker", "Value", "datetime.Range"},
	{"DateRangePicker", "Calendars", "int"},
	{"TimeRangePicker", "Value", "datetime.Range"},
	{"DateTimeRangePicker", "Value", "datetime.Range"},
	{"DigitalClock", "Value", "time.Time"},
	{"DigitalClock", "Min", "time.Time"},
	{"DigitalClock", "Max", "time.Time"},
	{"DigitalClock", "DisablePast", "bool"},
	{"DigitalClock", "DisableFuture", "bool"},
	{"DurationField", "Value", "time.Duration"},
	{"DurationField", "Units", "[]datetime.DurationUnit"},
	{"DurationPicker", "Value", "time.Duration"},
	{"MultiSectionDigitalClock", "Value", "time.Time"},
	{"MultiSectionDigitalClock", "Steps", "datetime.ClockSteps"},
	{"MultiSectionDigitalClock", "Min", "time.Time"},
	{"MultiSectionDigitalClock", "Max", "time.Time"},
	{"MultiSectionDigitalClock", "DisablePast", "bool"},
	{"MultiSectionDigitalClock", "DisableFuture", "bool"},
}

// catalogFieldAlias is a Go field the plan names that the catalog saves
// under a different name: writing the catalog field must leave the Go field
// reading the planned value.
type catalogFieldAlias struct {
	widget string
	name   string // the catalog field the Go field is saved through
	sample any    // value written through the catalog field
	want   any    // what the Go accessor must read back
	read   func(core.Widget) any
}

// catalogFieldAliases covers DigitalClock.Step, which the catalog declares as
// StepMinutes.
var catalogFieldAliases = []catalogFieldAlias{
	{
		widget: "DigitalClock",
		name:   "StepMinutes",
		sample: 15,
		want:   15 * time.Minute,
		read:   func(w core.Widget) any { return w.(*DigitalClock).Step },
	},
}

// TestDatetimeCatalogFields checks every datetime field the plan names: the
// catalog declares it on the named widget, its Get reports the planned Go
// type on a fresh widget and returns the spec's Default, and writing the
// Default back through the spec's Set leaves Get reading it unchanged. The
// alias table checks the Go field saved under a different catalog name, and
// the two tables together must cover exactly 43 distinct fields.
func TestDatetimeCatalogFields(t *testing.T) {
	seen := map[string]bool{}
	for _, row := range catalogFieldRows {
		key := row.widget + "." + row.name
		if seen[key] {
			t.Errorf("%s: listed twice", key)
		}
		seen[key] = true

		entry, ok := catalog.Get(row.widget)
		if !ok {
			t.Errorf("%s: widget not in catalog", key)
			continue
		}
		spec, ok := findCatalogField(entry, row.name)
		if !ok {
			t.Errorf("%s: field not declared", key)
			continue
		}
		fresh := entry.New("f")
		got := spec.Get(fresh)
		if typ := reflect.TypeOf(got); typ == nil || typ.String() != row.goType {
			t.Errorf("%s: Get reports %T, want %s", key, got, row.goType)
		}
		if !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("%s: fresh Get = %v, want Default %v", key, got, spec.Default)
		}
		spec.Set(fresh, spec.Default)
		if after := spec.Get(fresh); !reflect.DeepEqual(after, spec.Default) {
			t.Errorf("%s: Set(Default) then Get = %v, want %v", key, after, spec.Default)
		}
	}
	for _, alias := range catalogFieldAliases {
		key := alias.widget + "." + alias.name
		if seen[key] {
			t.Errorf("%s: also listed as a direct field", key)
		}
		seen[key] = true

		entry, ok := catalog.Get(alias.widget)
		if !ok {
			t.Errorf("%s: widget not in catalog", key)
			continue
		}
		spec, ok := findCatalogField(entry, alias.name)
		if !ok {
			t.Errorf("%s: field not declared", key)
			continue
		}
		fresh := entry.New("f")
		spec.Set(fresh, alias.sample)
		if got := alias.read(fresh); !reflect.DeepEqual(got, alias.want) {
			t.Errorf("%s: Set(%v) then Go field reads %v, want %v", key, alias.sample, got, alias.want)
		}
	}
	if len(seen) != 43 {
		t.Errorf("tables cover %d distinct fields, want 43", len(seen))
	}
}

// findCatalogField returns the named field spec from the widget's Fields or
// Features.
func findCatalogField(entry catalog.Widget, name string) (catalog.FieldSpec, bool) {
	for _, group := range [][]catalog.FieldSpec{entry.Fields, entry.Features} {
		for _, spec := range group {
			if spec.Name == name {
				return spec, true
			}
		}
	}
	return catalog.FieldSpec{}, false
}
