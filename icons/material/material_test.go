package material

import (
	"bytes"
	"go/parser"
	"go/token"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	// Link the svg leaf in the test binary so the custom-SVG escape hatch
	// resolves here; `go list -deps ./icons/material` never sees
	// test-only imports, so the base package stays free of encoding/xml.
	_ "github.com/ricochet2200/glimmer/icons/svg"
)

// TestCuratedSetSize pins the Plan 641 set: 461 names, with the
// reference-screen gaps, the missing-icon placeholder, Plan 568's backlog
// names and the filled/legacy forms all resolving. It runs before
// TestRegisterEscapeHatch registers its custom name in the shared set.
func TestCuratedSetSize(t *testing.T) {
	if got := len(Names()); got != 461 {
		t.Fatalf("len(Names()) = %d, want 461", got)
	}
	for _, name := range []string{
		"inbox", "payments", "open_in_new", "indeterminate_question_box",
		"compress", "pin", "star_border", "star_fill",
	} {
		if Get(name, 24) == nil {
			t.Errorf("Get(%q, 24) returned nil", name)
		}
	}
}

func TestNamesPopulated(t *testing.T) {
	names := Names()
	if len(names) < 50 {
		t.Fatalf("expected curated set to have at least 50 icons, got %d", len(names))
	}
	want := []string{"home", "search", "settings", "menu", "close", "check", "save", "edit", "delete"}
	have := map[string]bool{}
	for _, n := range names {
		have[n] = true
	}
	for _, n := range want {
		if !have[n] {
			t.Errorf("expected %q to be in the curated set", n)
		}
	}
}

func TestGetReturnsImageAndCaches(t *testing.T) {
	img := Get("home", 24)
	if img == nil {
		t.Fatal("Get(home, 24) returned nil — rasterisation failed")
	}
	if dx, dy := img.Bounds().Dx(), img.Bounds().Dy(); dx != 24 || dy != 24 {
		t.Errorf("expected 24x24 image, got %dx%d", dx, dy)
	}
	again := Get("home", 24)
	if again != img {
		t.Errorf("cache miss — second Get returned a different *ebiten.Image")
	}
	bigger := Get("home", 48)
	if bigger == nil {
		t.Fatal("Get(home, 48) returned nil")
	}
	if bigger == img {
		t.Errorf("48px result aliased the 24px cache entry")
	}
	if dx := bigger.Bounds().Dx(); dx != 48 {
		t.Errorf("expected 48x48 image, got width %d", dx)
	}
}

func TestGetUnknownReturnsNil(t *testing.T) {
	if Get("definitely_not_a_real_icon", 24) != nil {
		t.Error("expected nil for unknown name")
	}
}

func TestRegisterEscapeHatch(t *testing.T) {
	const customName = "icons_test_custom_square"
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" fill="white"/></svg>`
	if err := Register(customName, []byte(svg)); err != nil {
		t.Fatalf("Register: %v", err)
	}
	img := Get(customName, 24)
	if img == nil {
		t.Fatal("Get on registered name returned nil")
	}
	names := Names()
	for _, n := range names {
		if n == customName {
			return
		}
	}
	t.Errorf("registered name %q not present in Names()", customName)
}

func TestSizeDefaultsTo24(t *testing.T) {
	img := Get("home", 0)
	if img == nil {
		t.Fatal("Get(home, 0) returned nil")
	}
	if dx := img.Bounds().Dx(); dx != 24 {
		t.Errorf("size 0 should fall back to 24, got %d", dx)
	}
}

func TestSemanticIconsResolvable(t *testing.T) {
	// Verify every icon name used as a theme semantic constant is in the set.
	semantic := []string{
		"add", "close", "check", "delete", "edit", "error", "description",
		"folder", "folder_open", "info", "menu", "more_vert", "redo",
		"refresh", "save", "search", "settings", "undo", "warning",
		"zoom_in", "zoom_out", "strikethrough_s",
	}
	for _, name := range semantic {
		if Get(name, 24) == nil {
			t.Errorf("semantic icon %q not found in material set", name)
		}
	}
}

// TestEveryEmbeddedMaskDecodes decodes every file under assets_png/ and
// fails by name on any that does not, because a bad file is no longer
// found at init now that build registers bytes for lazy decode.
func TestEveryEmbeddedMaskDecodes(t *testing.T) {
	entries, err := embeddedFS.ReadDir("assets_png")
	if err != nil {
		t.Fatalf("ReadDir assets_png: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no files under assets_png/")
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := embeddedFS.ReadFile("assets_png/" + e.Name())
		if err != nil {
			t.Errorf("%s: ReadFile: %v", e.Name(), err)
			continue
		}
		if _, err := png.Decode(bytes.NewReader(data)); err != nil {
			t.Errorf("%s: png.Decode: %v", e.Name(), err)
		}
	}
}

// TestBuildDoesNotDecode parses material.go and fails if it imports
// image/png: build must register bytes and decode nothing.
func TestBuildDoesNotDecode(t *testing.T) {
	// Locate material.go: prefer the test working directory (go test runs
	// with the package dir as cwd), falling back to the caller path.
	candidates := []string{"material.go"}
	if _, thisFile, _, ok := runtime.Caller(0); ok {
		candidates = append(candidates, filepath.Join(filepath.Dir(thisFile), "material.go"))
	}
	var src []byte
	var path string
	var err error
	for _, c := range candidates {
		src, err = os.ReadFile(c)
		if err == nil {
			path = c
			break
		}
	}
	if src == nil {
		t.Fatalf("could not read material.go (tried %v): %v", candidates, err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("ParseFile %s: %v", path, err)
	}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if p == "image/png" {
			t.Errorf("material.go imports %q: build must register bytes via RegisterPNG and decode nothing", p)
		}
	}
}
