package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestCuratedNamesMatchCommittedAssets pins the fetch-icons contract: the
// curated list is exactly the set of committed SVG stems, every curated
// name has a pre-rasterized PNG mask, the list holds no duplicates, and
// every filled-form and legacy key is itself curated (so writeConsts emits
// a constant for it). Touches only the working tree, never the network.
func TestCuratedNamesMatchCommittedAssets(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("..", "..", "icons", "material", "assets"))
	if err != nil {
		t.Fatalf("read assets: %v", err)
	}
	var stems []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
			continue
		}
		stems = append(stems, strings.TrimSuffix(e.Name(), ".svg"))
	}
	sort.Strings(stems)

	sorted := append([]string(nil), curatedNames...)
	sort.Strings(sorted)

	if len(sorted) != len(stems) {
		t.Fatalf("curatedNames has %d names, assets holds %d SVGs", len(sorted), len(stems))
	}
	for i := range sorted {
		if sorted[i] != stems[i] {
			t.Fatalf("curatedNames != committed assets: curated[%d]=%q assets[%d]=%q", i, sorted[i], i, stems[i])
		}
	}

	seen := map[string]bool{}
	for _, n := range curatedNames {
		if seen[n] {
			t.Errorf("duplicate curated name %q", n)
		}
		seen[n] = true
		if _, err := os.Stat(filepath.Join("..", "..", "icons", "material", "assets_png", n+".png")); err != nil {
			t.Errorf("missing PNG mask for %q: %v", n, err)
		}
	}

	for k := range filledForms {
		if !seen[k] {
			t.Errorf("filledForms key %q is not in curatedNames", k)
		}
	}
	for k := range legacyNames {
		if !seen[k] {
			t.Errorf("legacyNames key %q is not in curatedNames", k)
		}
	}
}

// TestCamelCaseIsUnique pins the writeConsts contract: every curated name
// maps to a distinct Go identifier, and none of them collides with the
// material package's API (Set, Get, Register, Names).
func TestCamelCaseIsUnique(t *testing.T) {
	seen := map[string]string{}
	for _, n := range curatedNames {
		id := camelCase(n)
		if prev, ok := seen[id]; ok {
			t.Errorf("camelCase collision: %q and %q both map to %q", prev, n, id)
			continue
		}
		seen[id] = n
	}
	for _, reserved := range []string{"Set", "Get", "Register", "Names"} {
		for _, n := range curatedNames {
			if camelCase(n) == reserved {
				t.Errorf("curated name %q maps to reserved identifier %q", n, reserved)
			}
		}
	}
}

// TestRemoteFile pins how curated names resolve to mirror file stems: a
// filled form resolves to its symbol's "-fill" file, a legacy name to its
// current symbol's file, and anything else to itself.
func TestRemoteFile(t *testing.T) {
	if got := remoteFile("star_fill"); got != "star-fill" {
		t.Errorf(`remoteFile("star_fill") = %q, want "star-fill"`, got)
	}
	if got := remoteFile("launch"); got != "open_in_new" {
		t.Errorf(`remoteFile("launch") = %q, want "open_in_new"`, got)
	}
	if got := remoteFile("inbox"); got != "inbox" {
		t.Errorf(`remoteFile("inbox") = %q, want "inbox"`, got)
	}
}

// TestURLIsPinned pins the reproducibility contract: the download URL
// carries the pinned mirrorVersion, never the floating "@latest" tag.
func TestURLIsPinned(t *testing.T) {
	if !strings.Contains(urlTemplate, "@"+mirrorVersion) {
		t.Errorf("urlTemplate %q does not contain pinned version %q", urlTemplate, mirrorVersion)
	}
	if strings.Contains(urlTemplate, "@latest") {
		t.Errorf("urlTemplate %q still references floating @latest", urlTemplate)
	}
}
