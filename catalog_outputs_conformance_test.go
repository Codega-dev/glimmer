package glimmer_test

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"

	// The packages that register catalog widgets. The registry is only as
	// complete as this list (same list as catalog_signals_conformance_test.go).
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

// valueInputExemptions names registered inputs/datetime widgets that may
// declare no bindable Output, each with a one-line reason. SelectableList and
// ChipInput carry list values ([]int / []string), not a scalar a condition
// compares; the rest are content or document surfaces, not condition-readable
// values.
var valueInputExemptions = map[string]string{
	"SelectableList": "list values ([]int), not a scalar a condition compares",
	"ChipInput":      "list values ([]string), not a scalar a condition compares",
	"Button":         "action widget; its label text is content, not a condition-readable value",
	"Chip":           "label text is content, not a scalar value a condition compares",
	"Editor":         "document source edited in place, not a scalar a condition compares",
}

// valueInputMissingOutputs lists every widget in ws whose Category is inputs
// or datetime that declares Inputs (a value a binding can write) but no
// Output, unless it is exempt. An exempt widget is never reported here;
// staleness is reported by valueInputExemptionProblems.
func valueInputMissingOutputs(ws []catalog.Widget) []string {
	var out []string
	for _, w := range ws {
		if w.Category != "inputs" && w.Category != "datetime" {
			continue
		}
		if len(w.Inputs) == 0 || len(w.Outputs) > 0 {
			continue
		}
		if _, ok := valueInputExemptions[w.Name]; ok {
			continue
		}
		out = append(out, w.Name+`: declares Inputs but no Outputs and is not exempt — add an Output or an exemption with a reason`)
	}
	return out
}

// valueInputExemptionProblems checks the exemption map against ws: an exempt
// name that now declares Outputs is stale, and an empty reason carries no
// justification. Unknown names (exempt but not registered) are reported by
// TestValueInputsExemptionsAreLive against the live registry.
func valueInputExemptionProblems(ws []catalog.Widget) []string {
	byName := map[string]catalog.Widget{}
	for _, w := range ws {
		byName[w.Name] = w
	}
	var out []string
	for name, reason := range valueInputExemptions {
		if reason == "" {
			out = append(out, `exemption "`+name+`" carries no reason`)
			continue
		}
		w, ok := byName[name]
		if !ok {
			continue
		}
		if len(w.Outputs) > 0 {
			out = append(out, `exemption "`+name+`" is stale: it now declares Outputs, remove the exemption`)
		}
	}
	return out
}

// valueInputProblems is the keeper: missing outputs plus stale exemptions.
func valueInputProblems(ws []catalog.Widget) []string {
	return append(valueInputMissingOutputs(ws), valueInputExemptionProblems(ws)...)
}

// TestValueInputsDeclareOutputs requires every registered inputs/datetime
// widget that declares Inputs to declare at least one Output, unless exempt.
func TestValueInputsDeclareOutputs(t *testing.T) {
	if problems := valueInputProblems(catalog.All()); len(problems) > 0 {
		t.Errorf("value inputs without outputs:\n%s", strings.Join(problems, "\n"))
	}
}

// valueInputStub satisfies core.Widget for a synthetic catalog entry.
type valueInputStub struct {
	*core.BaseWidget
}

// TestValueInputsExemptionsAreLive requires every exemption to be live: the
// name is registered, it still declares no Outputs, and it carries a reason.
// A fake registry entry proves the failure message names the widget, like
// TestCatalogSignalProblemsFires.
func TestValueInputsExemptionsAreLive(t *testing.T) {
	for name, reason := range valueInputExemptions {
		if reason == "" {
			t.Errorf(`exemption %q carries no reason`, name)
		}
		w, ok := catalog.Get(name)
		if !ok {
			t.Errorf(`exemption %q is not a registered widget`, name)
			continue
		}
		if len(w.Outputs) > 0 {
			t.Errorf(`exemption %q is stale: it now declares Outputs %+v, remove the exemption`, name, w.Outputs)
		}
	}

	bad := catalog.Widget{
		Name:     "BadValue",
		Category: "inputs",
		Inputs:   []catalog.BindInput{{Field: "value", Type: "string", Setter: "SetValue", Property: "Value"}},
		New:      func(id string) core.Widget { return &valueInputStub{BaseWidget: core.NewBaseWidget(id)} },
	}
	got := valueInputMissingOutputs([]catalog.Widget{bad})
	if len(got) != 1 || !strings.Contains(got[0], "BadValue") {
		t.Fatalf("fake inputs widget without outputs: got %q, want one problem naming BadValue", got)
	}
	stale := catalog.Widget{
		Name:     "SelectableList",
		Category: "inputs",
		Outputs:  []catalog.BindOutput{{Field: "value", Type: "string", Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "string"}},
		New:      func(id string) core.Widget { return &valueInputStub{BaseWidget: core.NewBaseWidget(id)} },
	}
	got = valueInputExemptionProblems([]catalog.Widget{stale})
	if len(got) != 1 || !strings.Contains(got[0], "SelectableList") {
		t.Fatalf("stale exemption: got %q, want one problem naming SelectableList", got)
	}
}
