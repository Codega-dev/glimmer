package glimmer_test

import (
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"

	// The packages that register catalog widgets. The registry is only as
	// complete as this list (same list as variant_conformance_test.go).
	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/slides"
	_ "github.com/ricochet2200/glimmer/slides/slideedit"
	_ "github.com/ricochet2200/glimmer/uml"
)

// TestCatalogSignalsConformance requires every catalog Signals entry to name
// a Subscribe method that exists: a designer wire turns SignalEntry{Name: "X"}
// into generated Go calling widget.SubscribeX(...), so a phantom name is a
// compile error in generated code. It also pins the neighboring names the
// emitter relies on: every Outputs Subscribe/Accessor must be a real method,
// and every Methods entry must exist with a matching parameter count.
func TestCatalogSignalsConformance(t *testing.T) {
	if problems := catalogSignalProblems(catalog.All()); len(problems) > 0 {
		t.Errorf("catalog signal mismatch:\n%s", strings.Join(problems, "\n"))
	}
}

// catalogSignalProblems checks every widget's Signals, Outputs and Methods
// entries against the methods its New factory builds. It constructs each
// widget with w.New, so a unit test can prove the rule fires on a synthetic
// widget without touching the registry.
func catalogSignalProblems(ws []catalog.Widget) []string {
	var out []string
	for _, w := range ws {
		if w.New == nil {
			continue
		}
		inst := w.New("x")
		if inst == nil {
			continue
		}
		v := reflect.ValueOf(inst)
		if !v.IsValid() {
			continue
		}
		if v.Kind() == reflect.Ptr && v.IsNil() {
			continue
		}
		for _, s := range w.Signals {
			name := "Subscribe" + s.Name
			if !v.MethodByName(name).IsValid() {
				out = append(out, w.Name+`: signal "`+s.Name+`" has no method `+name)
			}
		}
		for _, o := range w.Outputs {
			if o.Subscribe != "" && !v.MethodByName(o.Subscribe).IsValid() {
				out = append(out, w.Name+`: output "`+o.Field+`" subscribe "`+o.Subscribe+`" is not a method`)
			}
			if o.Accessor != "" && !v.MethodByName(o.Accessor).IsValid() {
				out = append(out, w.Name+`: output "`+o.Field+`" accessor "`+o.Accessor+`" is not a method`)
			}
		}
		for _, m := range w.Methods {
			mv := v.MethodByName(m.Name)
			if !mv.IsValid() {
				out = append(out, w.Name+`: method "`+m.Name+`" has no method `+m.Name)
				continue
			}
			if got := mv.Type().NumIn(); got != len(m.ParamTypes) {
				out = append(out, w.Name+`: method "`+m.Name+`" takes `+strconv.Itoa(got)+` parameters, catalog lists `+strconv.Itoa(len(m.ParamTypes)))
			}
		}
	}
	sort.Strings(out)
	return out
}

// catalogSignalBadStub has none of the methods the bad synthetic widget
// advertises except Do (with the wrong parameter count). It embeds a
// BaseWidget so it satisfies core.Widget for the catalog New factory.
type catalogSignalBadStub struct {
	*core.BaseWidget
}

func (s *catalogSignalBadStub) Do(v string) {}

// catalogSignalGoodStub implements everything its synthetic widget advertises.
type catalogSignalGoodStub struct {
	*core.BaseWidget
}

func (s *catalogSignalGoodStub) SubscribeFoo(fn func(string)) func() { return func() {} }

func (s *catalogSignalGoodStub) GetFoo() string { return "" }

func (s *catalogSignalGoodStub) Do(v string) {}

func TestCatalogSignalProblemsFires(t *testing.T) {
	bad := catalog.Widget{
		Name: "Bad",
		New:  func(id string) core.Widget { return &catalogSignalBadStub{BaseWidget: core.NewBaseWidget(id)} },
		Signals: []catalog.SignalEntry{
			{Name: "Foo", ParamType: "string"},
		},
		Outputs: []catalog.BindOutput{
			{Field: "f", Type: "string", Accessor: "MissingAccessor"},
		},
		Methods: []catalog.MethodEntry{
			{Name: "Do", ParamTypes: []string{"string", "string"}},
		},
	}
	got := catalogSignalProblems([]catalog.Widget{bad})
	if len(got) != 3 {
		t.Fatalf("bad widget: got %d problems %q, want exactly 3", len(got), got)
	}
	want := []string{
		`Bad: signal "Foo" has no method SubscribeFoo`,
		`Bad: output "f" accessor "MissingAccessor" is not a method`,
		`Bad: method "Do" takes 1 parameters, catalog lists 2`,
	}
	for _, w := range want {
		found := false
		for _, g := range got {
			if g == w {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("bad widget: missing problem %q in %q", w, got)
		}
	}

	good := catalog.Widget{
		Name: "Good",
		New:  func(id string) core.Widget { return &catalogSignalGoodStub{BaseWidget: core.NewBaseWidget(id)} },
		Signals: []catalog.SignalEntry{
			{Name: "Foo", ParamType: "string"},
		},
		Outputs: []catalog.BindOutput{
			{Field: "f", Type: "string", Accessor: "GetFoo", Subscribe: "SubscribeFoo"},
		},
		Methods: []catalog.MethodEntry{
			{Name: "Do", ParamTypes: []string{"string"}},
		},
	}
	if got := catalogSignalProblems([]catalog.Widget{good}); len(got) != 0 {
		t.Errorf("good widget: got problems %q, want none", got)
	}
}
