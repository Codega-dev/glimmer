package glimmer_test

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/cmd/fetch-icons/iconnames"
)

// TestMaterialIconNamesAreCurrent enforces the rule "generated icon names are
// current": icons/material/names_gen.go must equal what cmd/fetch-icons
// generates from its curatedNames list, and that list must match the committed
// SVG assets one-for-one. Adding or removing an SVG without updating the list,
// or changing the list without regenerating the constants, fails here.
func TestMaterialIconNamesAreCurrent(t *testing.T) {
	assetsDir := filepath.Join("icons", "material", "assets")
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		t.Fatalf("read %s: %v", assetsDir, err)
	}
	var stems []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
			continue
		}
		stems = append(stems, strings.TrimSuffix(e.Name(), ".svg"))
	}
	sort.Strings(stems)

	curated := append([]string(nil), iconnames.CuratedNames...)
	sort.Strings(curated)
	if len(curated) != len(stems) {
		t.Errorf("curatedNames has %d names, %s holds %d SVGs; update cmd/fetch-icons/iconnames/iconnames.go", len(curated), assetsDir, len(stems))
	}
	for i := 0; i < len(curated) && i < len(stems); i++ {
		if curated[i] != stems[i] {
			t.Errorf("curatedNames and committed assets disagree at %d: curated=%q asset=%q", i, curated[i], stems[i])
			break
		}
	}

	want, err := iconnames.RenderConsts(iconnames.CuratedNames)
	if err != nil {
		t.Fatalf("RenderConsts: %v", err)
	}
	got, err := os.ReadFile(filepath.Join("icons", "material", "names_gen.go"))
	if err != nil {
		t.Fatalf("read names_gen.go: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("icons/material/names_gen.go is stale: regenerate with `go run ./cmd/fetch-icons`")
	}
}
