package glimmer_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"

	// The packages that register catalog widgets and their built-in variants.
	// The registry is only as complete as this list.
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

// TestVariantConformance enforces docs/kb/variants-and-styles.md "Every widget
// ships a variant" over the live registry:
//
//  1. every catalog widget has at least one built-in variant;
//  2. every variant's InspectorFields name specs its base registers;
//  3. no variant's FieldOverrides name a Fields (data) member;
//  4. every Style spec of a widget appears in at least one variant's
//     InspectorFields, unless some variant has an empty InspectorFields
//     (which means "show all").
//
// A widget that cannot yet meet all four sits in variantBacklog with the
// reasons. The backlog only shrinks: a widget that passes but is still listed
// fails the test, as does an entry naming no catalog widget, so the sweep
// that fixes a widget must delete its line in the same change.
func TestVariantConformance(t *testing.T) {
	failing := map[string][]string{}
	for _, w := range catalog.All() {
		if w.Category == "" {
			continue // BaseWidget: addressable by codegen, never designer-facing
		}
		if p := variantProblems(w, catalog.VariantsFor(w.Name)); len(p) > 0 {
			failing[w.Name] = p
		}
	}

	for _, msg := range backlogViolations(failing, variantBacklog, func(n string) bool { _, ok := catalog.Get(n); return ok }) {
		t.Error(msg)
	}
}

// backlogViolations compares the widgets that fail today against the backlog:
// a failing widget missing from it is new debt, a listed widget that no longer
// fails (or no longer exists) is a stale entry. exists reports whether a name
// is still a catalog widget.
func backlogViolations(failing map[string][]string, backlog map[string]string, exists func(string) bool) []string {
	unlisted, _, _, stale := compareBacklog(entriesAsCounts(failing), entriesAsCounts(backlog))
	var out []string
	for _, n := range unlisted {
		out = append(out, fmt.Sprintf("%s: %s\n\tevery widget ships a variant (docs/kb/variants-and-styles.md); variantBacklog is closed to new entries", n, strings.Join(failing[n], "; ")))
	}
	for _, n := range stale {
		if !exists(n) {
			out = append(out, fmt.Sprintf("stale variantBacklog entry %q (%s): no such catalog widget, remove it", n, backlog[n]))
			continue
		}
		out = append(out, fmt.Sprintf("stale variantBacklog entry %q (%s): the widget now conforms, remove it", n, backlog[n]))
	}
	return out
}

// variantProblems returns what is wrong with a widget's variant set against
// the four rules; empty means it conforms. Taking the variants as an argument
// keeps the rules testable without touching the registry.
func variantProblems(w catalog.Widget, vs []catalog.Variant) []string {
	var out []string
	hasBuiltin := false
	for _, v := range vs {
		if v.BuiltIn {
			hasBuiltin = true
		}
	}
	if !hasBuiltin {
		out = append(out, "no built-in variant")
	}

	specs := map[string]bool{}
	for _, f := range w.AllFields() {
		specs[f.Name] = true
	}
	inInspector := map[string]bool{}
	showsAll := false
	for _, v := range vs {
		if len(v.InspectorFields) == 0 {
			showsAll = true
		}
		for _, f := range v.InspectorFields {
			inInspector[f] = true
			if !specs[f] {
				out = append(out, fmt.Sprintf("variant %s: inspector field %q is not a spec of %s", v.Name, f, w.Name))
			}
		}
		for _, ov := range v.FieldOverrides {
			if w.IsDataField(ov.Field) {
				out = append(out, fmt.Sprintf("variant %s: override %q pins a Fields (data) member", v.Name, ov.Field))
			}
		}
	}
	if !showsAll && len(vs) > 0 {
		var unlisted []string
		for _, s := range w.Style {
			if !inInspector[s.Name] {
				unlisted = append(unlisted, s.Name)
			}
		}
		if len(unlisted) > 0 {
			out = append(out, "style specs in no variant's InspectorFields: "+strings.Join(unlisted, ", "))
		}
	}
	return out
}

// variantBacklog maps catalog widget name to why it does not yet satisfy
// TestVariantConformance. Shrink-only: see the test.
var variantBacklog = map[string]string{
	"Tree": "style specs in no variant's InspectorFields: Shape, Frameless, SuppressHeaderRule, RowFill, RowTextColor",
}

func fieldSpec(name string) catalog.FieldSpec { return catalog.FieldSpec{Name: name} }

func throwawayWidget() catalog.Widget {
	return catalog.Widget{
		Name:     "Throwaway",
		Fields:   []catalog.FieldSpec{fieldSpec("Text")},
		Features: []catalog.FieldSpec{fieldSpec("Dense")},
		Style:    []catalog.FieldSpec{fieldSpec("Fill"), fieldSpec("Gap")},
	}
}

func TestVariantProblemsRules(t *testing.T) {
	w := throwawayWidget()
	conforming := catalog.Variant{Base: "Throwaway", Name: "Plain", BuiltIn: true, InspectorFields: []string{"Fill", "Gap"}}
	cases := []struct {
		name string
		vs   []catalog.Variant
		want string // substring of the single expected problem; "" = conforms
	}{
		{"conforming", []catalog.Variant{conforming}, ""},
		{"none", nil, "no built-in variant"},
		{"custom only", []catalog.Variant{{Name: "Mine", InspectorFields: []string{"Fill", "Gap"}}}, "no built-in variant"},
		{"unknown inspector field", []catalog.Variant{{Name: "Plain", BuiltIn: true, InspectorFields: []string{"Fill", "Gap", "Nope"}}}, `inspector field "Nope"`},
		{"data override", []catalog.Variant{{Name: "Plain", BuiltIn: true, FieldOverrides: []catalog.FieldOverride{{Field: "Text", Value: "x"}}, InspectorFields: []string{"Fill", "Gap"}}}, `pins a Fields (data) member`},
		{"style spec never surfaced", []catalog.Variant{{Name: "Plain", BuiltIn: true, InspectorFields: []string{"Fill"}}}, "style specs in no variant's InspectorFields: Gap"},
		{"empty inspector shows all", []catalog.Variant{{Name: "Plain", BuiltIn: true}}, ""},
		{"surfaced across two variants", []catalog.Variant{
			{Name: "A", BuiltIn: true, InspectorFields: []string{"Fill"}},
			{Name: "B", BuiltIn: true, InspectorFields: []string{"Gap"}},
		}, ""},
	}
	for _, c := range cases {
		got := variantProblems(w, c.vs)
		switch {
		case c.want == "" && len(got) != 0:
			t.Errorf("%s: want conforming, got %v", c.name, got)
		case c.want != "" && (len(got) != 1 || !strings.Contains(got[0], c.want)):
			t.Errorf("%s: want one problem containing %q, got %v", c.name, c.want, got)
		}
	}
}

// Registration itself refuses an inspector field the base lacks; the test
// registers a throwaway base to prove the registry cannot hold one, which is
// why variantProblems rule 2 is a belt-and-braces check for registrations
// that bypass validation.
func TestRegistryRefusesUnknownInspectorField(t *testing.T) {
	const base = "VariantConformanceThrowaway"
	w := throwawayWidget()
	w.Name = base
	// No Category: this throwaway base stays out of designer-facing sweeps
	// (catalog.All or the variant-shots page plan) that filter on Category.
	w.New = func(id string) core.Widget { return core.NewBaseWidget(id) }
	catalog.Register(w)
	defer func() {
		if recover() == nil {
			t.Fatal("RegisterVariant accepted an inspector field the base does not declare")
		}
	}()
	catalog.RegisterVariant(catalog.Variant{Base: base, Name: "Bad", InspectorFields: []string{"Nope"}})
}

func TestBacklogViolations(t *testing.T) {
	exists := func(n string) bool { return n != "Gone" }
	failing := map[string][]string{"A": {"no built-in variant"}, "B": {"no built-in variant"}}

	if got := backlogViolations(failing, map[string]string{"A": "x", "B": "x"}, exists); len(got) != 0 {
		t.Errorf("matching backlog must be clean, got %v", got)
	}
	// Removing an entry whose widget still fails is new debt.
	if got := backlogViolations(failing, map[string]string{"A": "x"}, exists); len(got) != 1 || !strings.HasPrefix(got[0], "B: ") {
		t.Errorf("unbacklogged failure must be reported, got %v", got)
	}
	// An entry for a widget that now conforms is stale.
	if got := backlogViolations(map[string][]string{"A": {"x"}}, map[string]string{"A": "x", "B": "x"}, exists); len(got) != 1 || !strings.Contains(got[0], `stale variantBacklog entry "B"`) {
		t.Errorf("stale entry must be reported, got %v", got)
	}
	if got := backlogViolations(nil, map[string]string{"Gone": "x"}, exists); len(got) != 1 || !strings.Contains(got[0], "no such catalog widget") {
		t.Errorf("entry for a missing widget must be reported, got %v", got)
	}
}

// The backlog can only name widgets that exist, and is closed to widgets
// added after it was seeded: this guards the seeding itself.
func TestVariantBacklogNamesRealWidgets(t *testing.T) {
	for n := range variantBacklog {
		if _, ok := catalog.Get(n); !ok {
			t.Errorf("variantBacklog names %q, which is not a catalog widget", n)
		}
	}
}
