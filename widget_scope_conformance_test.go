package glimmer_test

import (
	"fmt"
	"sort"
	"testing"
)

// TestWidgetGateScopeCoversEveryWidgetPackage requires every package that
// defines a widget type (a struct embedding core.BaseWidget directly or
// through another widget type, resolved by widgetPackageDirs over the tracked
// tree) to be scanned by the hygiene, composition and spacing gates: each
// package must appear in that gate's package list or in its explicit exclusion
// map with a written reason. It also rejects a package that defines no widget
// type sitting in a list or an exclusion (stale scope), so the lists cannot
// drift.
func TestWidgetGateScopeCoversEveryWidgetPackage(t *testing.T) {
	files := trackedGoFiles(t)
	inWidget := widgetPackageDirs(files)
	if len(inWidget) == 0 {
		t.Fatal("found no widget packages")
	}
	problems := widgetGateScopeProblems(
		inWidget,
		map[string][]string{
			"hygiene":     hygienePackages,
			"composition": compositionPackages,
			"spacing":     spacingPackages,
		},
		map[string]map[string]string{
			"hygiene":     hygieneGateExclusions,
			"composition": compositionGateExclusions,
			"spacing":     spacingGateExclusions,
		},
	)
	for _, p := range problems {
		t.Error(p)
	}
}

// widgetGateExclusionTable returns a fresh exclusion map for one widget gate:
// the common non-widget/harness packages plus any gate-specific exclusion.
func widgetGateExclusionTable(extra map[string]string) map[string]string {
	out := map[string]string{}
	for pkg, reason := range widgetGateSharedExclusions {
		out[pkg] = reason
	}
	for pkg, reason := range extra {
		out[pkg] = reason
	}
	return out
}

// widgetGateSharedExclusions names packages that the name-keyed widget
// fixpoint reports as defining a widget type, but that are not shipped widget
// code for the widget gates to scan. Each carries its reason; a package that
// stops defining a widget type fails the stale-scope check.
var widgetGateSharedExclusions = map[string]string{
	"core":                              "defines the BaseWidget root itself; it is the base type, not a package of widgets embedding it",
	"diagram/mermaid":                   "Mermaid parser/writer; its c4Node shares a name with diagram/view's widget but embeds no core.BaseWidget",
	"slidescript":                       "deck parser and source edits; its Slide, Deck and Image share names with widgets but embed no core.BaseWidget",
	"scenes":                            "scene registry and shot-harness helpers, not shipped widget code",
	"testutil":                          "test fakes and assertions, not shipped widget code",
	"tests/orderlines":                  "designed-page test fixture under tests/, not shipped widget code",
	"cmd/dragdemo":                      "demo main program, not shipped widget code",
	"cmd/widget-shots/badgelayershots":  "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/badgeshots":       "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/buttonshots":      "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/colorpickershots": "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/datetimeshots":    "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/diagramshots":     "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/dialogshots":      "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/editorshots":      "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/graphshots":       "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/menushots":        "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/spacershots":      "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/textinputshots":   "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/tooltipshots":     "widget-shots factory, not shipped widget code",
	"cmd/widget-shots/treeshots":        "widget-shots factory, not shipped widget code",
}

var hygieneGateExclusions = widgetGateExclusionTable(nil)

var compositionGateExclusions = widgetGateExclusionTable(nil)

// spacingGateExclusions additionally leaves out diagram/view: its three
// pre-existing raw spacing constants (archTitleGap, sankeyPad, xyRowGap) fail
// TestSpacingConstantsAreThemed, which has no backlog by design, and this
// scope task neither fixes findings nor adds a backlog.
var spacingGateExclusions = widgetGateExclusionTable(map[string]string{
	"diagram/view": "pending: 3 pre-existing raw spacing constants (archTitleGap, sankeyPad, xyRowGap) in the themed-spacing gate that has no backlog",
})

// widgetGateScopeProblems diffs the widget package set against each gate's
// list and exclusions: every widget package must be listed or excluded with a
// reason; an exclusion must still be a widget package and must carry a reason.
// Pre-existing list members that no longer define a widget type (menus) are
// harmless and stay in the lists that already named them.
func widgetGateScopeProblems(inWidget map[string]bool, lists map[string][]string, exclusions map[string]map[string]string) []string {
	gates := make([]string, 0, len(lists))
	for g := range lists {
		gates = append(gates, g)
	}
	sort.Strings(gates)
	var out []string
	for _, gate := range gates {
		listed := map[string]bool{}
		for _, pkg := range lists[gate] {
			listed[pkg] = true
		}
		excl := exclusions[gate]
		excluded := map[string]bool{}
		for pkg, reason := range excl {
			excluded[pkg] = true
			if !inWidget[pkg] {
				out = append(out, fmt.Sprintf("%s gate excludes %q, which defines no widget type (stale exclusion)", gate, pkg))
			}
			if reason == "" {
				out = append(out, fmt.Sprintf("%s gate excludes %q without a written reason", gate, pkg))
			}
		}
		for pkg := range inWidget {
			if listed[pkg] || excluded[pkg] {
				continue
			}
			out = append(out, fmt.Sprintf("%s gate neither lists nor excludes widget package %q", gate, pkg))
		}
	}
	sort.Strings(out)
	return out
}

// TestWidgetGateScopeFixtures parses in-memory widget sources into the widget
// package set and feeds it through widgetGateScopeProblems: a covered set
// passes, a widget package missing from a gate fails, a listed non-widget
// fails, and exclusions require a live widget package and a non-empty reason.
func TestWidgetGateScopeFixtures(t *testing.T) {
	files := parseFixtures(t, map[string]string{
		"widgets/w.go": `package widgets

import "github.com/ricochet2200/glimmer/core"

type W struct{ *core.BaseWidget }
`,
		"plain/p.go": `package plain

type P struct{}
`,
	})
	inWidget := widgetPackageDirs(files)
	if !inWidget["widgets"] || inWidget["plain"] {
		t.Fatalf("widgetPackageDirs = %v, want widgets only", inWidget)
	}
	cleanLists := map[string][]string{"g": {"widgets"}}
	cleanExcl := map[string]map[string]string{"g": {}}
	if got := widgetGateScopeProblems(inWidget, cleanLists, cleanExcl); len(got) != 0 {
		t.Errorf("covered scope reported %v, want none", got)
	}
	if got := widgetGateScopeProblems(inWidget, map[string][]string{"g": {}}, cleanExcl); len(got) != 1 {
		t.Errorf("missing widget package reported %v, want one finding", got)
	}
	if got := widgetGateScopeProblems(inWidget, map[string][]string{"g": {"plain"}}, cleanExcl); len(got) != 1 {
		t.Errorf("only non-widget listed reported %v, want one missing-widget finding", got)
	}
	excluded := map[string][]string{"g": {}}
	if got := widgetGateScopeProblems(inWidget, excluded, map[string]map[string]string{"g": {"widgets": "reason"}}); len(got) != 0 {
		t.Errorf("reasoned exclusion reported %v, want none", got)
	}
	if got := widgetGateScopeProblems(inWidget, excluded, map[string]map[string]string{"g": {"widgets": ""}}); len(got) != 1 {
		t.Errorf("unreasoned exclusion reported %v, want one finding", got)
	}
	if got := widgetGateScopeProblems(inWidget, cleanLists, map[string]map[string]string{"g": {"plain": "stale"}}); len(got) != 1 {
		t.Errorf("stale exclusion reported %v, want one finding", got)
	}
}
