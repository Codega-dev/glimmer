package main

import (
	"net/http"
	"net/http/httptest"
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

const testSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="48"><path d="M0 0h1v1z"/></svg>`

func serveBody(t *testing.T, status int, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestFetchIconMatch(t *testing.T) {
	srv := serveBody(t, http.StatusOK, []byte(testSVG))
	path := filepath.Join(t.TempDir(), "home.svg")
	m := manifest{"home": sha256Hex([]byte(testSVG))}

	if err := fetchIcon(srv.Client(), srv.URL+"/home.svg", "home", path, m, false); err != nil {
		t.Fatalf("fetchIcon: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read written icon: %v", err)
	}
	if string(got) != testSVG {
		t.Errorf("written icon = %q, want %q", got, testSVG)
	}
}

func TestFetchIconMismatchWritesNothing(t *testing.T) {
	srv := serveBody(t, http.StatusOK, []byte(testSVG))
	path := filepath.Join(t.TempDir(), "home.svg")
	m := manifest{"home": sha256Hex([]byte("tampered"))}

	err := fetchIcon(srv.Client(), srv.URL+"/home.svg", "home", path, m, false)
	if err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("fetchIcon error = %v, want mismatch", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Errorf("mismatched icon was written to %s", path)
	}
	if m["home"] != sha256Hex([]byte("tampered")) {
		t.Errorf("manifest changed on mismatch: %q", m["home"])
	}
}

func TestFetchIconMissingEntryWithoutUpdate(t *testing.T) {
	srv := serveBody(t, http.StatusOK, []byte(testSVG))
	path := filepath.Join(t.TempDir(), "home.svg")
	m := manifest{}

	err := fetchIcon(srv.Client(), srv.URL+"/home.svg", "home", path, m, false)
	if err == nil || !strings.Contains(err.Error(), "missing manifest entry") {
		t.Fatalf("fetchIcon error = %v, want missing manifest entry", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Errorf("icon missing from manifest was written to %s", path)
	}
	if len(m) != 0 {
		t.Errorf("manifest gained entries without -update-manifest: %v", m)
	}
}

func TestFetchIconMissingEntryWithUpdate(t *testing.T) {
	srv := serveBody(t, http.StatusOK, []byte(testSVG))
	path := filepath.Join(t.TempDir(), "home.svg")
	m := manifest{}

	if err := fetchIcon(srv.Client(), srv.URL+"/home.svg", "home", path, m, true); err != nil {
		t.Fatalf("fetchIcon: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("icon not written: %v", err)
	}
	want := sha256Hex([]byte(testSVG))
	if m["home"] != want {
		t.Errorf("manifest hash = %q, want %q", m["home"], want)
	}

	manifestFile := filepath.Join(t.TempDir(), "icons.sha256")
	if err := writeManifest(manifestFile, m); err != nil {
		t.Fatalf("writeManifest: %v", err)
	}
	reloaded, err := loadManifest(manifestFile)
	if err != nil {
		t.Fatalf("loadManifest: %v", err)
	}
	if len(reloaded) != 1 || reloaded["home"] != want {
		t.Errorf("reloaded manifest = %v, want home=%s", reloaded, want)
	}
}

func TestFetchIconRejectsOversizedBody(t *testing.T) {
	big := append([]byte("<svg"), []byte(strings.Repeat(" ", maxIconBytes+1))...)
	big = append(big, []byte("/>")...)
	srv := serveBody(t, http.StatusOK, big)
	path := filepath.Join(t.TempDir(), "home.svg")
	m := manifest{"home": sha256Hex(big)}

	err := fetchIcon(srv.Client(), srv.URL+"/home.svg", "home", path, m, false)
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("fetchIcon error = %v, want oversized body", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Errorf("oversized body was written to %s", path)
	}
}

func TestFetchIconRejectsNon200(t *testing.T) {
	srv := serveBody(t, http.StatusInternalServerError, []byte(testSVG))
	path := filepath.Join(t.TempDir(), "home.svg")
	m := manifest{"home": sha256Hex([]byte(testSVG))}

	err := fetchIcon(srv.Client(), srv.URL+"/home.svg", "home", path, m, false)
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("fetchIcon error = %v, want HTTP 500", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Errorf("non-200 response was written to %s", path)
	}
}

func TestFetchIconRejectsBodyWithoutSVGRoot(t *testing.T) {
	body := []byte("<html><body>not an icon</body></html>")
	srv := serveBody(t, http.StatusOK, body)
	path := filepath.Join(t.TempDir(), "home.svg")
	m := manifest{"home": sha256Hex(body)}

	err := fetchIcon(srv.Client(), srv.URL+"/home.svg", "home", path, m, false)
	if err == nil || !strings.Contains(err.Error(), "<svg") {
		t.Fatalf("fetchIcon error = %v, want missing <svg root", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Errorf("body without an <svg root was written to %s", path)
	}
}

// TestManifestMatchesCommittedIcons pins the committed manifest to the
// committed SVGs: every asset the tool manages has an entry with its hash,
// and no entry names an asset that is not committed.
func TestManifestMatchesCommittedIcons(t *testing.T) {
	m, err := loadManifest("icons.sha256")
	if err != nil {
		t.Fatalf("loadManifest: %v", err)
	}
	assetsDir := filepath.Join("..", "..", "icons", "material", "assets")
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		t.Fatalf("read assets: %v", err)
	}
	seen := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
			continue
		}
		seen++
		name := strings.TrimSuffix(e.Name(), ".svg")
		body, err := os.ReadFile(filepath.Join(assetsDir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		sum, ok := m[name]
		if !ok {
			t.Errorf("manifest has no entry for committed icon %q", name)
			continue
		}
		if want := sha256Hex(body); sum != want {
			t.Errorf("manifest hash for %q = %s, committed file is %s", name, sum, want)
		}
	}
	if len(m) != seen {
		t.Errorf("manifest has %d entries, assets holds %d SVGs", len(m), seen)
	}
}
