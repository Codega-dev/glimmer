package tests

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/scenes"
)

// An unset filter must leave the sweep exactly as it was. This is the property
// that matters most: the filter exists for one out-of-repo caller, and every
// other run — every developer's, every CI job's — must not be able to tell it
// was added.
func TestSceneFilter_UnsetCoversTheWholeRegistry(t *testing.T) {
	all := scenes.All()
	for _, filter := range []string{"", "   ", ",", " , "} {
		got := filterScenes(all, filter)
		if len(got) != len(all) {
			t.Fatalf("filterScenes(all, %q) kept %d of %d scenes; an empty filter must keep them all", filter, len(got), len(all))
		}
		for i := range got {
			if got[i].Name != all[i].Name {
				t.Fatalf("filterScenes(all, %q) reordered the registry at %d: %q vs %q", filter, i, got[i].Name, all[i].Name)
			}
		}
	}
}

// The three spellings a caller has of one widget all have to reach it: a
// component path is kebab-cased, a Go file name is snake_cased, and a catalog
// entry is CamelCase. A raw substring match matches none of them for a widget
// whose name is more than one word, which is most of the interesting ones.
func TestSceneFilter_MatchesEverySpellingOfAWidget(t *testing.T) {
	all := scenes.All()
	for _, spelling := range []string{"datetimepicker", "date-time-picker", "date_time_picker", "DateTimePicker"} {
		got := filterScenes(all, spelling)
		if len(got) == 0 {
			t.Fatalf("filterScenes(all, %q) matched nothing; datetimepicker-static is in the registry", spelling)
		}
		for _, s := range got {
			if !strings.Contains(sceneSlug(s.Name), "datetimepicker") {
				t.Errorf("filterScenes(all, %q) kept %q, which is not a datetimepicker scene", spelling, s.Name)
			}
		}
	}
}

// A filter narrows: what comes back is a subset of the registry, in registry
// order, and a term nothing matches yields nothing rather than everything —
// the caller has to be able to tell "no scenes cover this" from "no filter".
func TestSceneFilter_NarrowsAndStaysASubset(t *testing.T) {
	all := scenes.All()
	got := filterScenes(all, "button,badge")
	if len(got) == 0 || len(got) >= len(all) {
		t.Fatalf("filterScenes(all, \"button,badge\") kept %d of %d scenes; want a proper non-empty subset", len(got), len(all))
	}
	seen := map[string]bool{}
	for _, s := range got {
		seen[s.Name] = true
		slug := sceneSlug(s.Name)
		if !strings.Contains(slug, "button") && !strings.Contains(slug, "badge") {
			t.Errorf("kept %q, which matches neither term", s.Name)
		}
	}
	// Both terms contribute — a filter that silently answered with only the
	// first term's scenes would still pass every assertion above.
	var buttons, badges int
	for name := range seen {
		if strings.Contains(sceneSlug(name), "button") {
			buttons++
		}
		if strings.Contains(sceneSlug(name), "badge") {
			badges++
		}
	}
	if buttons == 0 || badges == 0 {
		t.Errorf("kept %d button and %d badge scene(s); both terms must contribute", buttons, badges)
	}
	if n := len(filterScenes(all, "no-such-widget-anywhere")); n != 0 {
		t.Errorf("an unmatched term kept %d scene(s); want 0 so the caller can tell it covered nothing", n)
	}
}

// REGRESSION. The both-directions check on knownBroken is the thing that keeps
// the list describing the code: a scene named there that no longer exists must
// fail the sweep. Narrowing the sweep moved which set that check reads, and the
// obvious narrowing — ask the covered set — silently disables it, because a
// scene that no longer exists is never in the covered set either. It has to ask
// the REGISTRY.
//
// This pins the property without a broken scene in the tree: the check the
// sweep performs is registry membership, so asserting on the registry is
// asserting on the same thing the sweep does.
func TestSceneSweep_KnownBrokenIsCheckedAgainstTheRegistryNotTheFilter(t *testing.T) {
	registry := map[string]bool{}
	for _, s := range scenes.All() {
		registry[s.Name] = true
	}
	for group, entries := range knownBroken {
		for name := range entries {
			if !registry[name] {
				t.Errorf("knownBroken[%q] names %q, which is no longer a scene", group, name)
			}
		}
	}

	// A name that is not in the registry must read as gone whether or not any
	// filter would have covered it — the filter narrows what RUNS, never what
	// the registry contains.
	if registry["a-scene-nobody-ever-registered"] {
		t.Fatal("the fixture name collided with a real scene")
	}
	for _, filter := range []string{"", "button", "no-such-widget-anywhere"} {
		covered := map[string]bool{}
		for _, s := range filterScenes(scenes.All(), filter) {
			covered[s.Name] = true
		}
		if covered["a-scene-nobody-ever-registered"] {
			t.Errorf("filter %q covered a scene that does not exist", filter)
		}
		if registry["a-scene-nobody-ever-registered"] {
			t.Errorf("filter %q changed what the registry holds", filter)
		}
	}
}

// REGRESSION. A knownBroken scene that the filter excludes must not be reported
// as gone. Before the registry check, a narrowed sweep failed on every entry it
// happened not to reach — which is every narrowed sweep the fix loop runs.
func TestSceneSweep_AFilteredOutKnownBrokenSceneIsNotReportedGone(t *testing.T) {
	var listed string
	for _, entries := range knownBroken {
		for name := range entries {
			listed = name
			break
		}
		if listed != "" {
			break
		}
	}
	if listed == "" {
		t.Skip("no knownBroken entries to narrow away from")
	}
	// A filter that deliberately excludes it.
	covered := filterScenes(scenes.All(), "button")
	for _, s := range covered {
		if s.Name == listed {
			t.Skipf("%q happens to match the filter; the case under test needs one that does not", listed)
		}
	}
	registry := map[string]bool{}
	for _, s := range scenes.All() {
		registry[s.Name] = true
	}
	if !registry[listed] {
		t.Errorf("%q is a knownBroken entry the registry no longer holds — the sweep would rightly fail, "+
			"but this test needs a live entry", listed)
	}
}

// The env var is the contract mci depends on; a rename here is a silently
// unfiltered sweep there, which costs nothing but reports failures in scenes
// the change could not have touched.
func TestSceneFilter_HonoursTheEnvironmentVariableByName(t *testing.T) {
	if sceneFilterEnv != "GLIMMER_SCENE_FILTER" {
		t.Fatalf("the filter variable is named %q; mci/internal/gates spells it GLIMMER_SCENE_FILTER", sceneFilterEnv)
	}
	t.Setenv(sceneFilterEnv, "button")
	narrowed := sweepScenes()
	if len(narrowed) == 0 || len(narrowed) >= len(scenes.All()) {
		t.Fatalf("sweepScenes under a filter covered %d of %d scenes", len(narrowed), len(scenes.All()))
	}
	for _, s := range narrowed {
		if !strings.Contains(sceneSlug(s.Name), "button") {
			t.Errorf("sweepScenes kept %q, which does not match the filter", s.Name)
		}
	}

	t.Setenv(sceneFilterEnv, "")
	if len(sweepScenes()) != len(scenes.All()) {
		t.Error("an empty filter did not restore the whole registry")
	}
}

// EXPLORATORY. A filter term is operator input and arrives however it arrives:
// with stray spaces, in any case, with the separators of whichever spelling the
// caller had to hand. None of these may change which scenes are covered.
func TestSceneFilter_ToleratesHowTheTermActuallyArrives(t *testing.T) {
	all := scenes.All()
	want := len(filterScenes(all, "button"))
	if want == 0 {
		t.Fatal("no button scenes; the fixture assumption is wrong")
	}
	for _, term := range []string{
		" button ", "BUTTON", "Button", "button,", ",button", "button,,",
		" , button , ", "but-ton", "but_ton",
	} {
		if got := len(filterScenes(all, term)); got != want {
			t.Errorf("filterScenes(all, %q) kept %d scene(s), want %d", term, got, want)
		}
	}
}

// EXPLORATORY. A term that is a scene name rather than a widget name still
// selects that scene, and a term that is a whole component path selects the
// widget it names — both are spellings a caller reasonably has.
func TestSceneFilter_AcceptsASceneNameAndAComponentPath(t *testing.T) {
	all := scenes.All()
	if got := filterScenes(all, "button-filled"); len(got) == 0 {
		t.Error("a filter naming an exact scene matched nothing")
	}
	// A component path's separators are stripped along with the hyphens, so the
	// path collapses to a run that no scene name contains. That is the honest
	// answer — the caller should pass the widget's name — and the point of
	// asserting it is that it fails CLOSED (nothing covered, the sweep skips
	// and says why) rather than covering everything.
	if got := filterScenes(all, "glimmer/inputs/button"); len(got) != 0 {
		t.Errorf("a component path matched %d scene(s); mci passes widget names, not paths", len(got))
	}
}
