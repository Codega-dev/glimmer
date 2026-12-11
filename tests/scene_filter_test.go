package tests

import (
	"os"
	"strings"

	"github.com/ricochet2200/glimmer/scenes"
)

// The scene sweep is cheap enough to run whole (a few seconds over 400-odd
// states), and that is how a developer and CI should run it. A gated fix loop
// is the one caller that wants less: mci's episode runner re-runs the sweep
// after every model attempt and reports what BROKE, so a failure in a scene the
// attempt could not have touched is noise it has to explain away rather than
// evidence about the edit.
//
// GLIMMER_SCENE_FILTER narrows the sweep to the widgets a change actually
// touched. Unset — which is every interactive and CI run — the sweep covers
// exactly what it covered before this existed.
const sceneFilterEnv = "GLIMMER_SCENE_FILTER"

// sceneFilter is the filter this run was asked for, empty when unset.
func sceneFilter() string { return os.Getenv(sceneFilterEnv) }

// sweepScenes is the scene set one sweep covers: the whole registry, or the
// subset GLIMMER_SCENE_FILTER names.
func sweepScenes() []scenes.Scene { return filterScenes(scenes.All(), sceneFilter()) }

// filterScenes keeps the scenes matching any of filter's comma-separated
// terms; an empty filter keeps every scene.
//
// Both sides are compared as SLUGS — lower-cased with '-' and '_' removed — so
// one term selects a widget however the caller spells it: "DateTimePicker",
// "date-time-picker" and "datetimepicker" all reach datetimepicker-static.
// That matters because the callers spell it differently by construction: a
// component path is kebab-cased, a Go file name is snake_cased, and a catalog
// entry is CamelCase, and a substring match over the raw strings silently
// selects nothing for every widget whose name is more than one word.
func filterScenes(all []scenes.Scene, filter string) []scenes.Scene {
	var terms []string
	for _, t := range strings.Split(filter, ",") {
		if slug := sceneSlug(t); slug != "" {
			terms = append(terms, slug)
		}
	}
	if len(terms) == 0 {
		return all
	}
	var kept []scenes.Scene
	for _, s := range all {
		name := sceneSlug(s.Name)
		for _, term := range terms {
			if strings.Contains(name, term) {
				kept = append(kept, s)
				break
			}
		}
	}
	return kept
}

// sceneSlug is the form a scene name and a filter term compare equal in.
func sceneSlug(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || r == '_' || r == ' ' {
			return -1
		}
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, s)
}
