package scenes_test

import (
	"strings"
	"testing"
	"unicode"

	"github.com/ricochet2200/glimmer/catalogsnapshot"
	"github.com/ricochet2200/glimmer/scenes"
)

// TestCanvasUniformPerWidget enforces one canvas size per widget across the
// registry. The review card shows shot pairs in equal-width panes, so two
// states of one widget shot at different native sizes scale differently and
// one side reads softer (measured 2026-09-05: 128 of 190 training pairs
// mismatched, second shot bigger 3:1). Growing a canvas never reflows the
// widget — renderOne lays it out at natural size, centered — so the fix for
// a mismatch is always to raise the smaller scene to the group max.
//
// The widget grouping is the same segment-join as mci's shots.go
// namesTheSameWidget (shot prefixes hyphenate where catalog names
// camel-case); the two must agree on what "one widget's scenes" means.
func TestCanvasUniformPerWidget(t *testing.T) {
	slugs := map[string]string{}
	for _, e := range catalogsnapshot.Entries {
		slugs[slugOf(e.Name)] = e.Name
	}
	groups := map[string][]scenes.Scene{}
	var orphans []string
	for _, s := range scenes.All() {
		w, ok := widgetOf(s.Name, slugs)
		if !ok {
			orphans = append(orphans, s.Name)
			continue
		}
		groups[w] = append(groups[w], s)
	}
	for _, o := range orphans {
		t.Logf("orphan scene (no catalog widget): %s", o)
	}
	for w, ss := range groups {
		if len(ss) < 2 {
			continue
		}
		maxW, maxH := 0, 0
		for _, s := range ss {
			maxW, maxH = max(maxW, s.W), max(maxH, s.H)
		}
		for _, s := range ss {
			if s.W != maxW || s.H != maxH {
				t.Errorf("%s (%s): canvas %dx%d, want group max %dx%d (raise, never shrink: content pixels stay put)", s.Name, w, s.W, s.H, maxW, maxH)
			}
		}
	}
}

// sceneAliases maps scene-name prefixes that are states of a catalog widget
// whose full name they do not spell out ("daterange-static-1cal" is a
// DateRangePicker; the segment join would stall at "daterange"). Mirrors
// mci's auditWidgetAliases, which solves the same naming gap one repo over.
// "conditionrowconditions" is the per-row-conditions Table shot: it lives in
// the condition shots package (it demonstrates row conditionals) but depicts
// a Table, so without the alias the first-segment join would claim it for
// Condition and hold fourteen 440x64 leaves to its 440x200 canvas.
// "togglebutton" names the shot family, not a widget: the togglebutton-*
// scenes keep their names (committed shots are keyed by name) and now
// depict a Segmented ButtonGroup, but they keep a canvas family of their own
// so folding them into ButtonGroup does not raise the 220x80 switch-* shots.
// "buttongroup" names the split-button shot family, not a widget: the
// buttongroup-split-* scenes depict a Split ButtonGroup, but they keep a
// canvas family of their own (raised to the open scene's 320x190 so the
// closed shots share one canvas) so folding them into ButtonGroup does not
// raise the 220x80 switch-* shots.
// "treefilterpopupchips" keeps the one tree-filter-popup-chips scene in a
// canvas family of its own: its "Is one of" chip popup needs an 800-wide
// canvas to stay off the right edge (TestSubjectsStayOffTheCanvasEdge), and
// folding it into Tree would raise every 660x420 tree-* shot.
// "editorcomparison" is one document as long as all that a comparison can mark: a
// canvas family of its own, or every editor-* shot would grow by a third for it.
// "symbolpickerphone" shows the picker in a window as narrow as a phone's.
var sceneAliases = map[string]string{
	"togglebutton":           "togglebutton (Segmented ButtonGroup)",
	"daterange":              "DateRangePicker",
	"multisection":           "MultiSectionDigitalClock",
	"switch":                 "ButtonGroup",
	"buttongroup":            "buttongroup (Split ButtonGroup)",
	"conditionrowconditions": "Table",
	"treefilterpopupchips":   "tree-filter-popup-chips (Tree)",
	"editorcomparison":       "editor-comparison (Editor)",
	"symbolpickerphone":      "symbol-picker-phone (SymbolPicker)",
}

// widgetOf matches a scene name to its catalog widget by rejoining name
// segments until the slug is spelled out — "analog-clock-hours-12" is
// AnalogClock; a plain prefix test would hand "Date" every datefield.
// The LONGEST joined match wins (falling back to shorter ones): a scene that
// depicts widget B but lives in widget A's shot family (see sceneAliases)
// must resolve to B, not to whichever name matches first.
func widgetOf(sceneName string, slugs map[string]string) (string, bool) {
	joined := ""
	found := ""
	for _, seg := range strings.FieldsFunc(strings.ToLower(sceneName), isSceneSep) {
		joined += seg
		// The alias wins over a slug at the same join: it carves a sub-family
		// out of a widget (the "buttongroup-split-*" scenes depict a ButtonGroup
		// but keep their own canvas family, as the togglebutton scenes do).
		// No existing alias collides with a slug, so this only ever changes
		// the scene the alias was written for.
		if w, ok := sceneAliases[joined]; ok {
			found = w
		} else if w, ok := slugs[joined]; ok {
			found = w
		}
		if len(joined) > 64 {
			break
		}
	}
	if found != "" {
		return found, true
	}
	return "", false
}

func slugOf(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}

func isSceneSep(r rune) bool { return r == '-' || r == '_' || r == ' ' }
